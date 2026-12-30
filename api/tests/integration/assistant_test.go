//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/assistant"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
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

// list is the person's chat as the phone reads it, newest first.
func (k *assistantKit) list(query string) (out struct {
	Items  []contract.AssistantMessage
	Next   string
	Closed bool
}) {
	k.t.Helper()
	decode(k.t, k.a.Request(k.t, http.MethodGet, "/tenants/tenant-a/assistant/messages"+query, "backoffice", k.cookie), &out)
	return out
}

// post calls one of the chat's own routes: its status, and the code or the card's result.
func (k *assistantKit) post(path, body string, cookies ...*http.Cookie) (int, string) {
	k.t.Helper()
	return k.send(http.MethodPost, path, body, cookies...)
}

func (k *assistantKit) send(method, path, body string, cookies ...*http.Cookie) (int, string) {
	k.t.Helper()
	if len(cookies) == 0 {
		cookies = []*http.Cookie{k.cookie}
	}
	resp := k.a.Send(k.t, method, "/tenants/tenant-a/assistant"+path, "backoffice", body, nil, cookies...)
	defer resp.Body.Close()
	var out struct{ Code, Result string }
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out.Code + out.Result
}

// unread is the count on the Chats list; -1 when the Assistant is not there.
func (k *assistantKit) unread() int {
	k.t.Helper()
	var out struct {
		Assistant *contract.AssistantRow
	}
	decode(k.t, k.a.Request(k.t, http.MethodGet, "/tenants/tenant-a/chat/channels", "backoffice", k.cookie), &out)
	if out.Assistant == nil {
		return -1
	}
	return out.Assistant.Unread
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

	if status, code := off.post("/read", `{"at":"2026-12-23T10:00:00Z"}`); status != http.StatusForbidden || code != "assistant_off" || off.unread() != -1 {
		t.Errorf("flag off: read %d %s, on the list %d", status, code, off.unread())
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
	if got := k.list(""); len(got.Items) != 2 || got.Items[1].Role != "user" || got.Items[0].Text != "Nothing is waiting." || got.Items[0].Status != "done" || got.Closed {
		t.Errorf("chat: %+v", got)
	}
	sent := m.sent[0]
	if sent[0].Role != "system" || !strings.Contains(sent[0].Content, "You are the Assistant") {
		t.Errorf("first message: %+v", sent[0])
	}
	if who := sent[1].Content; !strings.Contains(who, "Admin A") || !strings.Contains(who, "WIB") || !strings.Contains(who, "Office admin") {
		t.Errorf("who and when: %s", who)
	}
	var names []string
	for _, tl := range m.tools[0] {
		names = append(names, tl.Function.Name)
	}
	if got := strings.Join(names, ","); got != "approve,buy,change_chat,change_claims,change_day,change_money,change_pay,change_people,change_products,change_recipe,change_stock,change_stores,change_tasks,chats,check,cost,day,finance,find,help,mine,orders,pay,pay_settings,post,products,sales,supply,tasks,waiting,weather" {
		t.Errorf("tools: %s (never confirm: the person taps it)", got)
	}
	if tool := m.sent[1][len(m.sent[1])-1]; tool.Role != "tool" || tool.Name != "waiting" || !strings.Contains(tool.Content, "{") {
		t.Errorf("the tool's answer: %+v", tool)
	}

	// The next question carries on the chat, with the last question, when it was asked, and its answer.
	m2 := &script{steps: []func(int) (model.Answer, error){say("Still nothing.")}}
	k.turn(m2, `{"text":"And now?"}`)
	var said []string
	for _, msg := range m2.sent[0] {
		said = append(said, msg.Role+":"+msg.Content)
	}
	if got := strings.Join(said[1:], "|"); !regexp.MustCompile(`^user:\[\w{3} \d+ \w{3}, \d\d:\d\d\] What is waiting\?\|assistant:Nothing is waiting\.\|system:Now:`).MatchString(got) || !strings.HasSuffix(got, "|user:And now?") {
		t.Errorf("carried on: %s", got)
	}
	// Someone else's chat is never in the list.
	var theirs string
	if err := k.pool.QueryRow(context.Background(), `WITH c AS (INSERT INTO assistant_chats (tenant_id, user_id) VALUES ($1, $2) RETURNING id),
		t AS (INSERT INTO assistant_turns (chat_id, tenant_id, user_id, session_id, status) SELECT id, $1, $2, gen_random_uuid(), 'done' FROM c RETURNING id, chat_id)
		INSERT INTO assistant_messages (chat_id, turn_id, role, content) SELECT chat_id, id, 'user', 'theirs' FROM t RETURNING turn_id`,
		tenantA, testkit.SellerA).Scan(&theirs); err != nil {
		t.Fatal(err)
	}
	if got := k.list(""); len(got.Items) != 4 {
		t.Errorf("with another person's chat: %+v", got.Items)
	}
	if status, code := k.send(http.MethodPut, "/turns/"+theirs+"/rating", `{"rating":"bad"}`); status != http.StatusNotFound || code != "assistant_not_found" {
		t.Errorf("another person's answer: %d %s", status, code)
	}
}

// TestAssistantLongChat: one chat that never starts over. The 12th question still has all its model
// calls (the chat's earlier answers never count as this turn's), and the list pages.
func TestAssistantLongChat(t *testing.T) {
	k := newAssistantKit(t, testkit.Flags{handler.AssistantFlag: true})
	for i := range 12 {
		m := &script{steps: []func(int) (model.Answer, error){use(`help {"question":"pay"}`), use(`help {"question":"close a day"}`), say(fmt.Sprintf("answer %d", i))}}
		if _, r := k.turn(m, fmt.Sprintf(`{"text":"question %d"}`, i)); r.Status != "done" || r.Calls != 3 || r.Tools != 2 {
			t.Fatalf("question %d: %+v", i, r)
		}
	}
	if n := count(t, k.pool, `SELECT count(*) FROM assistant_chats`); n != 1 {
		t.Errorf("%d chats, want one long one", n)
	}
	var got []string
	next := ""
	for {
		p := k.list("?limit=5&cursor=" + next)
		for _, m := range p.Items {
			got = append(got, m.Text)
		}
		if next = p.Next; next == "" {
			break
		}
	}
	if len(got) != 24 || got[0] != "answer 11" || got[23] != "question 0" {
		t.Errorf("paged: %v", got)
	}
}

// TestAssistantUnread: an answer counts on the Chats list until it is read, never past now.
func TestAssistantUnread(t *testing.T) {
	k := newAssistantKit(t, testkit.Flags{handler.AssistantFlag: true})
	if n := k.unread(); n != 0 {
		t.Errorf("no chat yet: %d", n)
	}
	k.turn(&script{steps: []func(int) (model.Answer, error){use(`help {"question":"pay"}`), say("one")}}, `{"text":"first"}`)
	if n := k.unread(); n != 1 {
		t.Errorf("after an answer: %d, want 1 (no question, no tool step)", n)
	}
	at := k.list("").Items[0].At
	if status, code := k.post("/read", `{"at":"`+at+`"}`); status != http.StatusNoContent || k.unread() != 0 {
		t.Errorf("read: %d %s, %d left", status, code, k.unread())
	}
	if status, _ := k.post("/read", `{"at":"2099-01-01T00:00:00Z"}`); status != http.StatusNoContent {
		t.Errorf("read the future: %d", status)
	}
	k.turn(&script{}, `{"text":"second"}`)
	if n := k.unread(); n != 1 {
		t.Errorf("after reading past now: %d, want 1", n)
	}
	// A push's app badge counts it too.
	if n, err := store.New(k.pool).ChatUnreadTotal(context.Background(), store.ChatUnreadTotalParams{
		UserID: uuid(t, testkit.AdminA), TenantID: uuid(t, tenantA),
	}); err != nil || n != 1 {
		t.Errorf("badge: %d %v", n, err)
	}
	// Thumbs: one of the two, the last one tapped, or none once it is taken back.
	last := k.list("").Items[0]
	for _, c := range []struct{ send, want string }{{"bad", "bad"}, {"bad", "bad"}, {"good", "good"}, {"none", ""}} {
		if status, code := k.send(http.MethodPut, "/turns/"+last.Turn+"/rating", `{"rating":"`+c.send+`"}`); status != http.StatusNoContent {
			t.Fatalf("rate %s: %d %s", c.send, status, code)
		}
		if got := k.list("").Items; got[0].Rating != c.want || got[2].Rating != "" {
			t.Errorf("rated %s: %+v", c.send, got)
		}
	}
}

// seedDay opens a store today: the day's id and the store's name.
func seedDay(t *testing.T, pool *pgxpool.Pool) (id, store string) {
	t.Helper()
	if err := pool.QueryRow(context.Background(), `WITH d AS (INSERT INTO store_daily_summaries (store_id, opened_by, date, tenant_id)
		VALUES ($1, $2, (now() AT TIME ZONE 'Asia/Jakarta')::date, $3) RETURNING id, store_id)
		SELECT d.id, s.name FROM d JOIN stores s ON s.id = d.store_id`, storeACentral, testkit.SellerA, tenantA).Scan(&id, &store); err != nil {
		t.Fatal(err)
	}
	return id, store
}

// TestAssistantLink: the card the model picks opens the screen a tool of its own turn named; one
// from anywhere else is dropped, and its line never shows.
func TestAssistantLink(t *testing.T) {
	k := newAssistantKit(t, testkit.Flags{handler.AssistantFlag: true})
	day, name := seedDay(t, k.pool)
	k.turn(&script{steps: []func(int) (model.Answer, error){
		use(fmt.Sprintf(`day {"store":%q}`, name)), say("It sold well.\n\ncard: day:" + day),
	}}, `{"text":"how was it?"}`)
	got := k.list("").Items[0]
	if got.Text != "It sold well." || got.Link == nil || got.Link.Kind != "day" || !got.Link.Open || got.Link.Day == nil || got.Link.Store != name {
		t.Errorf("with its card: %+v %+v", got, got.Link)
	}
	k.turn(&script{steps: []func(int) (model.Answer, error){say("Same as before.\n`card: day:" + day + "`")}}, `{"text":"again?"}`)
	if got := k.list("").Items[0]; got.Text != "Same as before." || got.Link != nil {
		t.Errorf("a card no tool of this turn named: %+v", got)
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
		say("Ready: tap Post on the card."),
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
	if last := m.sent[1][len(m.sent[1])-1].Content; !strings.Contains(last, "until they tap Post on it") || strings.Contains(last, "Call confirm") || !strings.Contains(last, "@Seller A Please check the cups") {
		t.Errorf("what the model read: %s", last)
	}
	got := k.list("").Items
	card := got[1]
	if len(got) != 3 || card.Role != "card" || card.Text != "" || card.Card.Action != "post" || card.Card.Channel != "Office" ||
		card.Card.Text != "@Seller A Please check the cups" || card.Card.Result != "" {
		t.Fatalf("chat: %+v %+v", got, card.Card)
	}
	posted := func() int {
		return count(t, k.pool, `SELECT count(*) FROM chat_messages WHERE body LIKE '%check the cups%'`)
	}
	if n := posted(); n != 0 {
		t.Errorf("posted without a tap: %d", n)
	}

	// told is what the next question's model hears of the card.
	told := func() string {
		next := &script{}
		k.turn(next, `{"text":"did that go through?"}`)
		var all strings.Builder
		for _, msg := range next.sent[0] {
			all.WriteString(msg.Content)
		}
		if strings.Contains(all.String(), token) {
			t.Fatal("the model saw the preview's id")
		}
		_, after, _ := strings.Cut(all.String(), "- post, made ")
		return after
	}
	if got := told(); !strings.Contains(got, "still waiting for their tap") || !strings.Contains(got, `{"channel":"Office"`) {
		t.Errorf("waiting: %s", got)
	}

	// Someone else's tap finds no card; the person's own saves once, however often.
	execT(t, k.pool, `INSERT INTO user_app_access (tenant_id, user_id, app, access) VALUES ($1, $2, 'backoffice', 'admin')`, tenantA, testkit.DriverA)
	theirs := testkit.Session(k.a.SignIn(t, testkit.DriverA, "backoffice"))
	for _, what := range []string{"confirm", "cancel"} {
		if status, code := k.post("/cards/"+card.ID+"/"+what, "", theirs); status != http.StatusNotFound || code != "assistant_not_found" {
			t.Errorf("%s someone else's card: %d %s", what, status, code)
		}
	}
	for range 2 {
		if status, code := k.post("/cards/"+card.ID+"/confirm", ""); status != http.StatusOK || code != "confirmed" {
			t.Fatalf("confirm: %d %s", status, code)
		}
	}
	// The save went through but its mark did not: the next tap repairs it, and posts nothing new.
	if _, err := k.pool.Exec(context.Background(), `UPDATE assistant_messages SET result = NULL, decided_at = NULL WHERE id = $1`, card.ID); err != nil {
		t.Fatal(err)
	}
	if status, code := k.post("/cards/"+card.ID+"/confirm", ""); status != http.StatusOK || code != "confirmed" {
		t.Errorf("the tap after: %d %s", status, code)
	}
	if n := posted(); n != 1 {
		t.Errorf("posted %d times", n)
	}
	if n := count(t, k.pool, `SELECT count(*) FROM chat_messages WHERE body LIKE '%check the cups%' AND metadata->>'via' = 'assistant'`); n != 1 {
		t.Errorf("not marked via Assistant")
	}
	if status, code := k.post("/cards/"+card.ID+"/cancel", ""); status != http.StatusOK || code != "confirmed" {
		t.Errorf("cancel after the save: %d %s", status, code)
	}
	if got := told(); !strings.Contains(got, "tapped the button: saved") {
		t.Errorf("saved: %s", got)
	}
}

// TestAssistantCards: a card cancelled, ended or changed saves nothing, and says which.
func TestAssistantCards(t *testing.T) {
	k := newAssistantKit(t, testkit.Flags{handler.AssistantFlag: true})
	start, end, _ := domain.PayWindow(time.Now().In(domain.WIB), "bi_weekly")
	execT(t, k.pool, `WITH p AS (INSERT INTO payroll_payouts (tenant_id, user_id, status, start_date, end_date) VALUES ($1, $2, 'pending', $3, $4) RETURNING id)
		INSERT INTO payroll_claims (tenant_id, user_id, amount, date, payout_id) SELECT $1, $2, 20000, (now() AT TIME ZONE 'Asia/Jakarta')::date, id FROM p`,
		tenantA, testkit.SellerA, start.Format(time.DateOnly), end.Format(time.DateOnly))
	card := func() contract.AssistantMessage {
		k.turn(&script{steps: []func(int) (model.Answer, error){use(`approve {"decision":"approve","all":true}`), say("Tap Approve on the card.")}}, `{"text":"approve all"}`)
		c := k.list("").Items[1]
		if c.Role != "card" || c.Card.Action != "approve" || c.Card.Count == 0 || c.Card.Amount == 0 || len(c.Card.People) == 0 {
			t.Fatalf("card: %+v %+v", c, c.Card)
		}
		return c
	}
	left := func() int {
		return count(t, k.pool, `SELECT (SELECT count(*) FROM payroll_commissions WHERE status = 'pending') + (SELECT count(*) FROM payroll_claims WHERE status = 'pending')`)
	}
	before := left()

	c := card()
	for _, what := range []string{"cancel", "confirm"} {
		if status, code := k.post("/cards/"+c.ID+"/"+what, ""); status != http.StatusOK || code != "cancelled" {
			t.Errorf("%s: %d %s", what, status, code)
		}
	}

	c = card()
	if _, err := k.pool.Exec(context.Background(), `UPDATE payroll_claims SET amount = amount + 1 WHERE status = 'pending'`); err != nil {
		t.Fatal(err)
	}
	if status, code := k.post("/cards/"+c.ID+"/confirm", ""); status != http.StatusConflict || code != "preview_changed" {
		t.Errorf("changed: %d %s", status, code)
	}
	if got := k.list("").Items[1].Card.Result; got != "changed" {
		t.Errorf("changed card: %q", got)
	}

	// Signed an hour and a bit ago.
	c = card()
	p := domain.NewDecisionPreview(testkit.AdminA, "tenant-a", time.Now().Add(-domain.PreviewTTL-time.Minute))
	p.Status, p.Digest = "approved", domain.DecisionDigest(nil)
	token, err := p.Sign([]byte(testkit.AssistantKey))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := k.pool.Exec(context.Background(), `UPDATE assistant_messages SET preview = $2 WHERE id = $1`, c.ID, token); err != nil {
		t.Fatal(err)
	}
	if status, code := k.post("/cards/"+c.ID+"/confirm", ""); status != http.StatusConflict || code != "preview_expired" {
		t.Errorf("ended: %d %s", status, code)
	}
	if n := left(); n != before {
		t.Errorf("%d still waiting, want %d: nothing was saved", n, before)
	}

	// One we can no longer read (the key changed) has ended too, not broken.
	c = card()
	if _, err := k.pool.Exec(context.Background(), `UPDATE assistant_messages SET preview = 'other' WHERE id = $1`, c.ID); err != nil {
		t.Fatal(err)
	}
	if status, code := k.post("/cards/"+c.ID+"/confirm", ""); status != http.StatusConflict || code != "preview_expired" {
		t.Errorf("unreadable: %d %s", status, code)
	}

	// Its turn failed, so the person never saw this one: the model does not hear of it.
	if _, err := k.pool.Exec(context.Background(), `DELETE FROM assistant_messages`); err != nil {
		t.Fatal(err)
	}
	k.turn(&script{steps: []func(int) (model.Answer, error){use(`approve {"decision":"approve","all":true}`), fail(model.Unavailable)}}, `{"text":"approve all"}`)
	next := &script{}
	k.turn(next, `{"text":"and now?"}`)
	for _, m := range next.sent[0] {
		if strings.Contains(m.Content, "Cards you made earlier") {
			t.Errorf("told of a card nobody saw: %s", m.Content)
		}
	}

	c = card()
	if status, code := k.post("/cards/"+c.ID+"/confirm", ""); status != http.StatusOK || code != "confirmed" || left() != 0 {
		t.Errorf("confirm: %d %s, %d still waiting", status, code, left())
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
		// Past a limit it answers with what it has, without tools; only when that fails too is it too much.
		{"never answers", always(use(`help {"question":"pay"}`)), "failed", assistant.ErrTooMuch, assistant.MaxModelCalls + 2, assistant.MaxModelCalls},
		{"loops", &script{steps: slices.Repeat([]func(int) (model.Answer, error){use(`help {"question":"pay"}`)}, assistant.MaxModelCalls)}, "done", "", assistant.MaxModelCalls + 1, assistant.MaxModelCalls},
		{"too many tools at once", &script{steps: []func(int) (model.Answer, error){use(manyHelps(assistant.MaxToolCalls + 2)...)}}, "done", "", 2, assistant.MaxToolCalls},
		// Refused the same way three times: the last call has no tools, so it asks.
		{"stuck", &script{steps: []func(int) (model.Answer, error){use(`change_tasks {"action":"add","person":"Seller A"}`), use(`change_tasks {"action":"add","person":"Seller A"}`),
			use(`change_tasks {"action":"add","person":"Seller A"}`), say("What is the task?")}}, "done", "", 4, 3},
		{"empty twice", always(say("")), "failed", assistant.ErrCutOff, 2, 0},
		{"empty once", &script{steps: []func(int) (model.Answer, error){say(""), say("Here it is.")}}, "done", "", 2, 0},
		{"unknown tool", &script{steps: []func(int) (model.Answer, error){use(`refund {}`), say("I can't do refunds.")}}, "done", "", 2, 1},
		{"broken input", &script{steps: []func(int) (model.Answer, error){use(`sales {"when":`), say("Sorry.")}}, "done", "", 2, 1},
		{"refused input", &script{steps: []func(int) (model.Answer, error){use(`sales {"when":"someday"}`), say("Which day?")}}, "done", "", 2, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, r := k.turn(c.model, `{"text":"`+c.name+`"}`)
			if r.Status != c.status || r.Error != c.code || r.Calls != c.calls || r.Tools != c.tools {
				t.Errorf("got %+v, want %s %s, %d calls, %d tools", r, c.status, c.code, c.calls, c.tools)
			}
			if c.name == "stuck" && (len(c.model.tools[2]) == 0 || len(c.model.tools[3]) != 0) {
				t.Errorf("tools on its last calls: %d, then %d", len(c.model.tools[2]), len(c.model.tools[3]))
			}
			if last := len(c.model.sent) - 1; c.name == "loops" || c.name == "too many tools at once" {
				said := c.model.sent[last][len(c.model.sent[last])-1]
				if len(c.model.tools[last]) != 0 || !strings.Contains(said.Content, "what you did not get to") {
					t.Errorf("its last call: %d tools, told %q", len(c.model.tools[last]), said.Content)
				}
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
	status, out := k.ask(`{"text":"hello"}`)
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
	if status, out := k.ask(`{"text":"hello"}`); status != http.StatusTooManyRequests || out.Body.Turn != "assistant_daily_limit" {
		t.Errorf("daily cap: %d %s", status, out.Body.Turn)
	}
}

// TestAssistantSteps: while a question is being answered its phone is told of each step and lists them;
// what was refused is left out, and an answered question has none.
func TestAssistantSteps(t *testing.T) {
	k := newAssistantKit(t, testkit.Flags{handler.AssistantFlag: true})
	conn, err := k.pool.Acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(t.Context(), "LISTEN changes"); err != nil {
		t.Fatal(err)
	}
	status, out := k.ask(`{"text":"sales, and what is waiting"}`)
	if status != http.StatusOK {
		t.Fatal(status)
	}
	if got := k.list("").Items; got[0].Steps != nil {
		t.Errorf("queued: %+v", got[0].Steps)
	}
	var during []contract.AssistantStep
	m := &script{steps: []func(int) (model.Answer, error){
		use(`sales {"store":"A Central","when":"last_month"}`, `sales {"when":"someday"}`, `waiting {}`),
		func(n int) (model.Answer, error) { during = k.list("").Items[0].Steps; return say("Here.")(n) },
	}}
	if err := k.runner(m).Run(t.Context(), uuid(t, out.Body.Turn)); err != nil {
		t.Fatal(err)
	}
	want := []contract.AssistantStep{{Tool: "sales", About: "A Central", When: "last_month", Done: true}, {Tool: "waiting", Done: true}}
	if !slices.Equal(during, want) {
		t.Errorf("while it works: %+v", during)
	}
	for _, m := range k.list("").Items {
		if m.Steps != nil {
			t.Errorf("answered: %+v", m.Steps)
		}
	}
	steps := 0
	for {
		ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
		n, err := conn.Conn().WaitForNotification(ctx)
		cancel()
		if err != nil {
			break
		}
		if strings.Contains(n.Payload, `"kind":"assistant_step"`) && strings.Contains(n.Payload, "user:"+testkit.AdminA) {
			steps++
		}
	}
	if steps != 2 {
		t.Errorf("told of steps %d times, want when it starts them and when they are done", steps)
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

// TestAssistantCleanup: messages go 30 days after they were written, though the chat is still in
// use; a chat left with none goes too.
func TestAssistantCleanup(t *testing.T) {
	k := newAssistantKit(t, testkit.Flags{handler.AssistantFlag: true})
	old, _ := k.turn(&script{}, `{"text":"old"}`)
	k.turn(&script{}, `{"text":"recent"}`)
	ctx := context.Background()
	for _, q := range []string{
		`UPDATE assistant_messages SET created_at = now() - interval '31 days' WHERE turn_id = $1`,
		`UPDATE assistant_turns SET created_at = now() - interval '31 days' WHERE id = $1`,
	} {
		if _, err := k.pool.Exec(ctx, q, old.Body.Turn); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := k.pool.Exec(ctx, `INSERT INTO assistant_chats (tenant_id, user_id, last_at) VALUES ($1, $2, now() - interval '31 days')`, tenantA, testkit.SellerA); err != nil {
		t.Fatal(err)
	}
	w := &jobs.CleanupWorker{Queries: store.New(k.pool)}
	if err := w.Work(ctx, nil); err != nil {
		t.Fatal(err)
	}
	for table, want := range map[string]int{"assistant_chats": 1, "assistant_turns": 1, "assistant_messages": 2} {
		if n := count(t, k.pool, `SELECT count(*) FROM `+table); n != want {
			t.Errorf("%s: %d left, want %d", table, n, want)
		}
	}
	if got := k.list("").Items; len(got) != 2 || got[1].Text != "recent" {
		t.Errorf("left: %+v", got)
	}
}
