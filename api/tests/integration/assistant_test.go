//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/assistant"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/handler"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/jobs"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/model"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// script is the fake model (layer 3, item 69): each call answers with the next step; past the
// last it says "done". It keeps what each call was sent.
type script struct {
	mu    sync.Mutex
	steps []func(n int) (model.Answer, error)
	// repeat, when set, answers every call past the steps.
	repeat func(n int) (model.Answer, error)
	sent   [][]model.Message
	tools  [][]model.Tool
}

func (s *script) Chat(ctx context.Context, _ string, messages []model.Message, tools []model.Tool) (model.Answer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(s.sent)
	s.sent = append(s.sent, append([]model.Message(nil), messages...))
	s.tools = append(s.tools, tools)
	if err := ctx.Err(); err != nil {
		return model.Answer{}, err
	}
	switch {
	case n < len(s.steps):
		return s.steps[n](n)
	case s.repeat != nil:
		return s.repeat(n)
	}
	return say("done")(n)
}

func usage() model.Usage { return model.Usage{In: 1000, Cached: 800, Out: 50, Cost: 0.0005} }

func say(text string) func(int) (model.Answer, error) {
	return func(int) (model.Answer, error) {
		return model.Answer{Message: model.Message{Role: "assistant", Content: text}, Finish: "stop", Model: "fake", Host: "Fake", Usage: usage()}, nil
	}
}

func use(calls ...string) func(int) (model.Answer, error) {
	return func(n int) (model.Answer, error) {
		a := model.Answer{Message: model.Message{Role: "assistant"}, Finish: "tool_calls", Model: "fake", Host: "Fake", Usage: usage()}
		for i, c := range calls {
			name, args, _ := strings.Cut(c, " ")
			tc := model.ToolCall{ID: fmt.Sprintf("call_%d_%d", n, i), Type: "function"}
			tc.Function.Name, tc.Function.Arguments = name, args
			a.Message.ToolCalls = append(a.Message.ToolCalls, tc)
		}
		return a, nil
	}
}

func fail(kind model.Kind) func(int) (model.Answer, error) {
	return func(int) (model.Answer, error) {
		return model.Answer{}, &model.Error{Kind: kind, Status: 503, Message: "fake"}
	}
}

type assistantKit struct {
	t      *testing.T
	pool   *pgxpool.Pool
	a      *testkit.API
	cookie *http.Cookie
}

func newAssistantKit(t *testing.T, f testkit.Flags) *assistantKit {
	pool := testkit.DB(t)
	giveChat(t, pool, testkit.AdminA, "admin")
	a := testkit.NewAPIWith(t, pool, testkit.Options{Flags: f})
	return &assistantKit{t: t, pool: pool, a: a, cookie: testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))}
}

// ask sends a question; status is the route's answer, chat and turn its ids.
func (k *assistantKit) ask(body string) (status int, out contract.AssistantAskOutput) {
	k.t.Helper()
	resp := k.a.Send(k.t, http.MethodPost, "/tenants/tenant-a/assistant/messages", "backoffice", body,
		[]string{"Idempotency-Key: " + randomKey()}, k.cookie)
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		if err := json.NewDecoder(resp.Body).Decode(&out.Body); err != nil {
			k.t.Fatal(err)
		}
	} else {
		var e struct{ Code string }
		_ = json.NewDecoder(resp.Body).Decode(&e)
		out.Body.Turn = e.Code
	}
	return resp.StatusCode, out
}

// turn asks and runs the turn with m, returning the turn's row.
func (k *assistantKit) turn(m assistant.Model, body string) (contract.AssistantAskOutput, turnRow) {
	k.t.Helper()
	status, out := k.ask(body)
	if status != http.StatusOK {
		k.t.Fatalf("ask: %d %s", status, out.Body.Turn)
	}
	if err := k.runner(m).Run(context.Background(), uuid(k.t, out.Body.Turn)); err != nil {
		k.t.Fatalf("run: %v", err)
	}
	return out, k.row(out.Body.Turn)
}

func (k *assistantKit) runner(m assistant.Model) *assistant.Runner {
	return &assistant.Runner{Queries: store.New(k.pool), Model: m, Handler: k.a.Mux, SigningKey: []byte(testkit.AssistantKey)}
}

type turnRow struct {
	Status, Error         string
	Calls, Tools, In, Out int
	Cost                  float64
}

func (k *assistantKit) row(id string) turnRow {
	k.t.Helper()
	var r turnRow
	if err := k.pool.QueryRow(context.Background(), `SELECT status, coalesce(error, ''), model_calls, tool_calls, tokens_in, tokens_out, cost::float8
		FROM assistant_turns WHERE id = $1`, id).Scan(&r.Status, &r.Error, &r.Calls, &r.Tools, &r.In, &r.Out, &r.Cost); err != nil {
		k.t.Fatal(err)
	}
	return r
}

func (k *assistantKit) chat(id string) contract.AssistantChat {
	k.t.Helper()
	var out contract.AssistantChat
	decode(k.t, k.a.Request(k.t, http.MethodGet, "/tenants/tenant-a/assistant/chats/"+id, "backoffice", k.cookie), &out)
	return out
}

func uuid(t *testing.T, s string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := id.Scan(s); err != nil {
		t.Fatal(err)
	}
	return id
}

var keyN int
var keyMu sync.Mutex

func randomKey() string {
	keyMu.Lock()
	defer keyMu.Unlock()
	keyN++
	return fmt.Sprintf("assistant-test-%d", keyN)
}

// TestAssistantTurn: a question is saved and queued at once; the turn reads with the tools as the
// person, saves each step, and the phone sees only the question and the answer.
func TestAssistantTurn(t *testing.T) {
	off := newAssistantKit(t, testkit.Flags{})
	if status, out := off.ask(`{"text":"hi"}`); status != http.StatusForbidden || out.Body.Turn != "assistant_off" {
		t.Fatalf("flag off: %d %s", status, out.Body.Turn)
	}

	k := newAssistantKit(t, testkit.Flags{handler.AssistantFlag: true})
	status, first := k.ask(`{"text":"What is waiting?"}`)
	if status != http.StatusOK {
		t.Fatalf("ask: %d %s", status, first.Body.Turn)
	}
	if n := count(t, k.pool, `SELECT count(*) FROM river.river_job WHERE kind = 'assistant_turn' AND queue = $1 AND args->>'turn_id' = $2`,
		jobs.AssistantQueue, first.Body.Turn); n != 1 {
		t.Errorf("%d jobs queued, want 1", n)
	}
	// One turn at a time in a chat.
	if status, out := k.ask(`{"text":"And now?"}`); status != http.StatusConflict || out.Body.Turn != "assistant_busy" {
		t.Errorf("second question: %d %s", status, out.Body.Turn)
	}

	m := &script{steps: []func(int) (model.Answer, error){use(`waiting {}`), say("Nothing is waiting.")}}
	if err := k.runner(m).Run(context.Background(), uuid(t, first.Body.Turn)); err != nil {
		t.Fatal(err)
	}
	if r := k.row(first.Body.Turn); r.Status != "done" || r.Calls != 2 || r.Tools != 1 || r.In != 2000 || r.Cost != 0.001 {
		t.Errorf("turn: %+v", r)
	}
	if got := k.chat(first.Body.Chat); len(got.Messages) != 2 || got.Messages[0].Role != "user" || got.Messages[1].Text != "Nothing is waiting." ||
		len(got.Turns) != 1 || got.Turns[0].Status != "done" {
		t.Errorf("chat: %+v", got)
	}
	sent := m.sent[0]
	if sent[0].Role != "system" || !strings.Contains(sent[0].Content, "You are the Assistant") {
		t.Errorf("first message: %+v", sent[0])
	}
	if who := sent[1].Content; !strings.Contains(who, "Admin A") || !strings.Contains(who, "WIB") || !strings.Contains(who, "backoffice admin") {
		t.Errorf("who and when: %s", who)
	}
	var names []string
	for _, tl := range m.tools[0] {
		names = append(names, tl.Function.Name)
	}
	if got := strings.Join(names, ","); got != "approve,day,find,help,orders,pay,post,sales,waiting" {
		t.Errorf("tools: %s (never confirm: the person taps it)", got)
	}
	if tool := m.sent[1][len(m.sent[1])-1]; tool.Role != "tool" || tool.Name != "waiting" || !strings.Contains(tool.Content, "{") {
		t.Errorf("the tool's answer: %+v", tool)
	}

	// The next question carries on the chat, with the last question and answer.
	m2 := &script{steps: []func(int) (model.Answer, error){say("Still nothing.")}}
	next, _ := k.turn(m2, `{"text":"And now?"}`)
	if next.Body.Chat != first.Body.Chat {
		t.Errorf("a new chat within 30 minutes")
	}
	var said []string
	for _, msg := range m2.sent[0] {
		said = append(said, msg.Role+":"+msg.Content)
	}
	if got := strings.Join(said[1:], "|"); !strings.HasPrefix(got, "user:What is waiting?|assistant:Nothing is waiting.|system:Now:") || !strings.HasSuffix(got, "|user:And now?") {
		t.Errorf("carried on: %s", got)
	}
	if fresh, _ := k.turn(&script{}, `{"text":"hello","new":true}`); fresh.Body.Chat == first.Body.Chat {
		t.Errorf("new: same chat")
	}
	// Someone else's chat is not found.
	var theirs string
	if err := k.pool.QueryRow(context.Background(), `INSERT INTO assistant_chats (tenant_id, user_id) VALUES ($1, $2) RETURNING id`,
		tenantA, testkit.SellerA).Scan(&theirs); err != nil {
		t.Fatal(err)
	}
	if r := k.a.Request(t, http.MethodGet, "/tenants/tenant-a/assistant/chats/"+theirs, "backoffice", k.cookie); r.StatusCode != http.StatusNotFound {
		t.Errorf("another person's chat: %d", r.StatusCode)
	}
	if status, out := k.ask(`{"text":"hi","chat":"` + theirs + `"}`); status != http.StatusNotFound {
		t.Errorf("asking in another person's chat: %d %s", status, out.Body.Turn)
	}
}

// TestAssistantPreview: a write stops at a preview; its signed id is kept for the Confirm card and
// never reaches the model.
func TestAssistantPreview(t *testing.T) {
	k := newAssistantKit(t, testkit.Flags{handler.AssistantFlag: true})
	giveChat(t, k.pool, testkit.SellerA, "member")
	makeGroup(t, k.a, "Office", testkit.SellerA)
	m := &script{steps: []func(int) (model.Answer, error){
		use(`post {"channel":"Office","message":"Please check the cups","tag":["Seller A"]}`),
		say("Ready: tap Confirm to post it."),
	}}
	out, r := k.turn(m, `{"text":"Tell Seller A in Office to check the cups"}`)
	if r.Status != "done" {
		t.Fatalf("turn: %+v", r)
	}
	var token string
	if err := k.pool.QueryRow(context.Background(), `SELECT preview FROM assistant_messages WHERE turn_id = $1 AND role = 'tool'`, out.Body.Turn).Scan(&token); err != nil || len(token) < 40 {
		t.Fatalf("preview kept: %q %v", token, err)
	}
	for _, msg := range m.sent[1] {
		if strings.Contains(msg.Content, token) {
			t.Fatalf("the model saw the preview's id")
		}
	}
	if last := m.sent[1][len(m.sent[1])-1].Content; !strings.Contains(last, "Confirm card") || strings.Contains(last, "Call confirm") || !strings.Contains(last, "@Seller A Please check the cups") {
		t.Errorf("what the model read: %s", last)
	}
	got := k.chat(out.Body.Chat)
	if len(got.Messages) != 3 || got.Messages[1].Role != "preview" || got.Messages[1].Tool != "post" || strings.Contains(got.Messages[1].Text, token) {
		t.Errorf("chat: %+v", got.Messages)
	}
	if n := count(t, k.pool, `SELECT count(*) FROM chat_messages WHERE body LIKE '%check the cups%'`); n != 0 {
		t.Errorf("posted without Confirm: %d", n)
	}

	// The next question knows of the card, but not its signed id; a new chat knows nothing of it.
	for _, c := range []struct {
		body  string
		knows bool
	}{{`{"text":"wait no"}`, true}, {`{"text":"wait no","new":true}`, false}} {
		next := &script{}
		k.turn(next, c.body)
		var all strings.Builder
		for _, msg := range next.sent[0] {
			all.WriteString(msg.Content)
		}
		if strings.Contains(all.String(), `- post: {"channel":"Office"`) != c.knows || strings.Contains(all.String(), token) {
			t.Errorf("%s: sent %s", c.body, all.String())
		}
	}
}

// TestAssistantFailures: every row of the Errors table a turn can meet ends it with its code,
// and every limit holds (item 33).
func TestAssistantFailures(t *testing.T) {
	k := newAssistantKit(t, testkit.Flags{handler.AssistantFlag: true})
	always := func(f func(int) (model.Answer, error)) *script { return &script{repeat: f} }
	for _, c := range []struct {
		name         string
		model        *script
		status, code string
		calls, tools int
	}{
		{"host down", &script{steps: []func(int) (model.Answer, error){fail(model.Retry)}}, "failed", assistant.ErrUnavailable, 0, 0},
		{"budget", &script{steps: []func(int) (model.Answer, error){fail(model.Budget)}}, "failed", assistant.ErrBudget, 0, 0},
		{"our bug", &script{steps: []func(int) (model.Answer, error){fail(model.Bug)}}, "failed", assistant.ErrFailed, 0, 0},
		{"after a tool", &script{steps: []func(int) (model.Answer, error){use(`help {"question":"close a day"}`), fail(model.Unavailable)}}, "failed", assistant.ErrUnavailable, 1, 1},
		{"loops", always(use(`help {"question":"pay"}`)), "failed", assistant.ErrTooMuch, assistant.MaxModelCalls, assistant.MaxModelCalls},
		{"too many tools at once", &script{steps: []func(int) (model.Answer, error){use(manyHelps(11)...)}}, "failed", assistant.ErrTooMuch, 1, assistant.MaxToolCalls},
		{"empty twice", always(say("")), "failed", assistant.ErrCutOff, 2, 0},
		{"empty once", &script{steps: []func(int) (model.Answer, error){say(""), say("Here it is.")}}, "done", "", 2, 0},
		{"unknown tool", &script{steps: []func(int) (model.Answer, error){use(`refund {}`), say("I can't do refunds.")}}, "done", "", 2, 1},
		{"broken input", &script{steps: []func(int) (model.Answer, error){use(`sales {"when":`), say("Sorry.")}}, "done", "", 2, 1},
		{"refused input", &script{steps: []func(int) (model.Answer, error){use(`sales {"when":"someday"}`), say("Which day?")}}, "done", "", 2, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, r := k.turn(c.model, `{"text":"`+c.name+`","new":true}`)
			if r.Status != c.status || r.Error != c.code || r.Calls != c.calls || r.Tools != c.tools {
				t.Errorf("got %+v, want %s %s, %d calls, %d tools", r, c.status, c.code, c.calls, c.tools)
			}
			if c.name == "unknown tool" || c.name == "broken input" || c.name == "refused input" {
				if back := c.model.sent[1][len(c.model.sent[1])-1]; !strings.HasPrefix(back.Content, "error: ") {
					t.Errorf("the model was not told: %+v", back)
				}
			}
		})
	}

	// Signed out since asking: the turn ends without calling the model.
	m := &script{}
	status, out := k.ask(`{"text":"hello","new":true}`)
	if status != http.StatusOK {
		t.Fatal(status)
	}
	if _, err := k.pool.Exec(context.Background(), `DELETE FROM sessions WHERE user_id = $1`, testkit.AdminA); err != nil {
		t.Fatal(err)
	}
	if err := k.runner(m).Run(context.Background(), uuid(t, out.Body.Turn)); err != nil {
		t.Fatal(err)
	}
	if r := k.row(out.Body.Turn); r.Error != assistant.ErrSignedOut || len(m.sent) != 0 {
		t.Errorf("signed out: %+v, %d calls", r, len(m.sent))
	}

	// The day's spend reached: refused before any model call.
	k.cookie = testkit.Session(k.a.SignIn(t, testkit.AdminA, "backoffice"))
	if _, err := k.pool.Exec(context.Background(), `UPDATE assistant_turns SET cost = 1`); err != nil {
		t.Fatal(err)
	}
	if status, out := k.ask(`{"text":"hello","new":true}`); status != http.StatusTooManyRequests || out.Body.Turn != "assistant_daily_limit" {
		t.Errorf("daily cap: %d %s", status, out.Body.Turn)
	}
}

func manyHelps(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = `help {"question":"pay"}`
	}
	return out
}

// TestAssistantCarriesOn: a turn cut mid-way (a deploy) carries on from its last saved step on
// the retry: no tool runs twice and no model call is paid twice (item 65).
func TestAssistantCarriesOn(t *testing.T) {
	k := newAssistantKit(t, testkit.Flags{handler.AssistantFlag: true})
	status, out := k.ask(`{"text":"How do I close a day?"}`)
	if status != http.StatusOK {
		t.Fatal(status)
	}
	ctx, cancel := context.WithCancel(context.Background())
	first := &script{steps: []func(int) (model.Answer, error){
		use(`help {"question":"close a day"}`),
		func(int) (model.Answer, error) { cancel(); return model.Answer{}, context.Canceled },
	}}
	if err := k.runner(first).Run(ctx, uuid(t, out.Body.Turn)); err == nil {
		t.Fatal("a stopped worker's turn ended")
	}
	if r := k.row(out.Body.Turn); r.Status != "running" {
		t.Fatalf("after the stop: %+v", r)
	}
	second := &script{steps: []func(int) (model.Answer, error){say("Tap Close day.")}}
	if err := k.runner(second).Run(context.Background(), uuid(t, out.Body.Turn)); err != nil {
		t.Fatal(err)
	}
	r := k.row(out.Body.Turn)
	if r.Status != "done" || r.Calls != 2 || r.Tools != 1 || len(second.sent) != 1 {
		t.Errorf("carried on: %+v, %d calls", r, len(second.sent))
	}
	if last := second.sent[0][len(second.sent[0])-1]; last.Role != "tool" || last.Name != "help" {
		t.Errorf("the saved step was not sent: %+v", last)
	}

	// River's last try failed: the turn ends, so the chat takes the next question.
	_, again := k.ask(`{"text":"again"}`)
	if err := k.runner(&script{}).Fail(context.Background(), uuid(t, again.Body.Turn)); err != nil {
		t.Fatal(err)
	}
	if r := k.row(again.Body.Turn); r.Status != "failed" || r.Error != assistant.ErrFailed {
		t.Errorf("given up: %+v", r)
	}
}

// TestAssistantCleanup: chats unused for 30 days go, with their turns and messages; newer stay.
func TestAssistantCleanup(t *testing.T) {
	k := newAssistantKit(t, testkit.Flags{handler.AssistantFlag: true})
	old, _ := k.turn(&script{}, `{"text":"old"}`)
	recent, _ := k.turn(&script{}, `{"text":"recent","new":true}`)
	if _, err := k.pool.Exec(context.Background(), `UPDATE assistant_chats SET last_at = now() - interval '31 days' WHERE id = $1`, old.Body.Chat); err != nil {
		t.Fatal(err)
	}
	w := &jobs.CleanupWorker{Queries: store.New(k.pool)}
	if err := w.Work(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	for table, want := range map[string]int{"assistant_chats": 1, "assistant_turns": 1, "assistant_messages": 2} {
		if n := count(t, k.pool, `SELECT count(*) FROM `+table); n != want {
			t.Errorf("%s: %d left, want %d", table, n, want)
		}
	}
	if n := count(t, k.pool, `SELECT count(*) FROM assistant_chats WHERE id = $1`, recent.Body.Chat); n != 1 {
		t.Errorf("the recent chat went")
	}
}
