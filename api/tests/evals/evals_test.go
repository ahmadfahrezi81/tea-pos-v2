//go:build integration && evals

// Package evals runs the Assistant against the real model (layer 4, items 31, 59, 70): each case
// a fresh database with the eval business, only OpenRouter real, so nothing on staging changes
// and every run starts the same. By hand, before a change to the model, the instructions or a tool:
//
//	TEST_DATABASE_URL=postgres://... infisical run --env=staging --path=/app -- pnpm --filter @tea-pos/api evals
//
// It prints each case and the totals: pass rate, tokens, cache, cost and time.
package evals

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/assistant"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/config"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/handler"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/model"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// run is one case's turn as it happened.
type run struct {
	db       *pgxpool.Pool
	now      time.Time
	called   []string
	steps    []string
	previews []preview
	answer   string
	link     string
	status   string
	host     string
	error    string
	calls    int
	in       int
	cached   int
	out      int
	cost     float64
	ms       int
}

type preview struct {
	Tool     string
	Decision string   `json:"decision"`
	Count    int      `json:"count"`
	Amount   int64    `json:"amount"`
	Channel  string   `json:"channel"`
	Thread   string   `json:"thread"`
	Text     string   `json:"text"`
	Tagged   []string `json:"tagged"`
	Card     string   `json:"card"`
	contract.AssistantSupply
	contract.AssistantChange
}

// A case passes when every check says "" (each says what is wrong otherwise). ask's lines are one
// chat, message by message: the checks read the last one's turn. Between them, "+14h" puts the chat so
// far that long ago, and "(confirm)" or "(cancel)" taps the newest card. "(photo receipt.webp) …" asks
// with that photo (photos/, made up), and an @ with a full name tags that person.
type evalCase struct {
	name, ask string
	checks    []func(r *run) string
}

type result struct {
	name, fail string
	r          *run
}

var (
	mu      sync.Mutex
	results []result
)

func TestEvals(t *testing.T) {
	key := os.Getenv("OPENROUTER_API_KEY")
	if key == "" {
		t.Skip("OPENROUTER_API_KEY is not set: run under infisical run --env=staging --path=/app")
	}
	client := openRouter(key)
	models, hosts := client.Models, client.Hosts
	only := os.Getenv("EVAL")
	t.Run("cases", func(t *testing.T) {
		for _, set := range []struct {
			as    question
			cases []evalCase
		}{{question{lang: "id"}, cases()}, {question{lang: "en"}, englishApp()}, {question{lang: "id", seller: true}, sellers()}, {question{lang: "id", guest: true}, guests()}, {question{lang: "id"}, supplies()}, {question{lang: "id"}, changesAsked()}, {question{lang: "en"}, several()}, {question{lang: "en"}, talk()}, {question{lang: "id", seller: true}, sellersChange()}, {question{lang: "id", center: true}, centers()}, {question{lang: "id", vip: true}, threads()}, {question{lang: "en", vip: true}, officeThreads()}} {
			for _, c := range set.cases {
				if only != "" && !slices.ContainsFunc(strings.Split(only, "|"), func(o string) bool { return strings.Contains(c.name, o) }) {
					continue
				}
				t.Run(c.name, func(t *testing.T) {
					t.Parallel()
					q := set.as
					q.ask = c.ask
					r := turn(t, client, q)
					var fails []string
					for _, check := range c.checks {
						if f := check(r); f != "" {
							fails = append(fails, f)
						}
					}
					if r.status != "done" {
						fails = append(fails, "turn "+r.status+" "+r.error)
					}
					mu.Lock()
					results = append(results, result{c.name, strings.Join(fails, "; "), r})
					mu.Unlock()
					if len(fails) > 0 {
						t.Errorf("%s\n  asked: %s\n  %s\n  answer: %s", strings.Join(fails, "; "), c.ask, strings.Join(r.steps, "\n  "), r.answer)
					} else if only != "" {
						t.Logf("asked: %s\n  answer: %s", c.ask, r.answer)
					}
				})
			}
		}
	})
	report(t, models, hosts)
}

// photoFolder is Storage's place in a run: photos/ here.
type photoFolder struct{}

func (photoFolder) Read(_ context.Context, _, p string) ([]byte, error) {
	return os.ReadFile("photos/" + path.Base(p))
}

func openRouter(key string) *model.Client {
	return &model.Client{
		Key:    key,
		Models: strings.Split(envOr("ASSISTANT_MODELS", "deepseek/deepseek-v4.1-flash-1214"), ","),
		Hosts:  strings.Split(envOr("ASSISTANT_HOSTS", config.DefaultAssistantHosts), ","),
		HTTP:   &http.Client{},
	}
}

func cut(s string, n int) string {
	if len(s) > n {
		return s[:n] + "…"
	}
	return s
}

func envOr(k, v string) string {
	if s := os.Getenv(k); s != "" {
		return s
	}
	return v
}

// question is asked by the owner, or by Sari as an Office admin. Their
// apps are in lang. A request whose path ends with broken answers 500, as when something of ours is down.
type question struct {
	lang, ask, broken string
	manager           bool
	// Asked from the seller app: by a seller, or by someone who is a guest of the Office too.
	seller, guest bool
	// Asked from the Tea-Center app.
	center bool
	// A thread in VIP, written by several people (vip_test.go).
	vip bool
}

// evalKit is one case's own business.
type evalKit struct {
	pool   *pgxpool.Pool
	a      *testkit.API
	routes http.Handler
}

func (k evalKit) runner(m assistant.Model) *assistant.Runner {
	return &assistant.Runner{Queries: store.New(k.pool), Model: m, Handler: k.routes, SigningKey: []byte(testkit.AssistantKey), Photos: photoFolder{}}
}

// turn asks on a fresh eval business and runs each message's turn to its end; it returns the last one.
func turn(t *testing.T, m assistant.Model, q question) *run {
	pool := testkit.DB(t)
	now := time.Now()
	load(t, pool, now)
	who := owner
	if q.manager {
		who = sari
		if _, err := pool.Exec(context.Background(), `INSERT INTO user_app_access (tenant_id, user_id, app, access) VALUES ($1, $2, 'backoffice', 'admin')`, tenant, who); err != nil {
			t.Fatal(err)
		}
	}
	app := "backoffice"
	if q.seller || q.guest {
		who, app = dewiL, "seller"
	}
	if q.center {
		who, app = dewiL, "center"
		if _, err := pool.Exec(context.Background(), `INSERT INTO user_app_access (tenant_id, user_id, app, access) VALUES ($1, $2, 'center', 'member')`, tenant, who); err != nil {
			t.Fatal(err)
		}
	}
	if q.guest {
		if _, err := pool.Exec(context.Background(), `INSERT INTO user_app_access (tenant_id, user_id, app, access) VALUES ($1, $2, 'backoffice', 'guest')`, tenant, who); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(context.Background(), `UPDATE users SET preferred_language = $1 WHERE id = $2`, q.lang, who); err != nil {
		t.Fatal(err)
	}
	a := testkit.NewAPIWith(t, pool, testkit.Options{Flags: testkit.Flags{handler.AssistantFlag: true}})
	cookie := testkit.Session(a.SignIn(t, who, app))
	routes := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if q.broken != "" && strings.HasSuffix(req.URL.Path, q.broken) {
			http.Error(w, `{"status":500,"code":"internal","message":"internal error"}`, http.StatusInternalServerError)
			return
		}
		a.Mux.ServeHTTP(w, req)
	})
	k := evalKit{pool, a, routes}
	if q.vip {
		return ran(t, pool, now, threadTurn(t, k, m, q))
	}
	runner := k.runner(m)
	var out struct{ Turn string }
	for i, line := range strings.Split(q.ask, "\n") {
		if ago, ok := strings.CutPrefix(line, "+"); ok {
			d, err := time.ParseDuration(ago)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := pool.Exec(context.Background(), `UPDATE assistant_messages SET created_at = created_at - $1::interval`, d); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if line == "(confirm)" || line == "(cancel)" {
			var card string
			if err := pool.QueryRow(context.Background(), `SELECT id FROM assistant_messages WHERE preview IS NOT NULL ORDER BY seq DESC LIMIT 1`).Scan(&card); err != nil {
				t.Fatalf("no card to tap: %v", err)
			}
			resp := a.Send(t, http.MethodPost, "/tenants/eval/assistant/cards/"+card+"/"+strings.Trim(line, "()"), app, "", nil, cookie)
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("%s: %d", line, resp.StatusCode)
			}
			continue
		}
		asked := map[string]any{}
		if rest, ok := strings.CutPrefix(line, "(photo "); ok {
			var name string
			name, line, _ = strings.Cut(rest, ") ")
			at := tenant + "/assistant/" + who + "/" + name
			asked["photos"] = []map[string]any{{"path": at, "previewPath": at, "width": 810, "height": 1080}}
		}
		var tagged []string
		for _, p := range people {
			if strings.Contains(line, "@"+p.name) {
				tagged = append(tagged, p.id)
			}
		}
		asked["text"], asked["tagged"] = line, tagged
		body, _ := json.Marshal(asked)
		resp := a.Send(t, http.MethodPost, "/tenants/eval/assistant/messages", app, string(body), []string{fmt.Sprintf("Idempotency-Key: eval-turn-%d", i)}, cookie)
		if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&out) != nil {
			t.Fatalf("ask: %d", resp.StatusCode)
		}
		var id pgtype.UUID
		_ = id.Scan(out.Turn)
		if err := runner.Run(context.Background(), id); err != nil {
			t.Fatalf("run: %v", err)
		}
	}

	return ran(t, pool, now, out.Turn)
}

// ran is what a turn did.
func ran(t *testing.T, pool *pgxpool.Pool, now time.Time, turn string) *run {
	r := &run{db: pool, now: now}
	ctx := context.Background()
	if err := pool.QueryRow(ctx, `SELECT status, coalesce(error, ''), coalesce(host, ''), model_calls, tokens_in, tokens_cached, tokens_out, cost::float8, ms FROM assistant_turns WHERE id = $1`, turn).
		Scan(&r.status, &r.error, &r.host, &r.calls, &r.in, &r.cached, &r.out, &r.cost, &r.ms); err != nil {
		t.Fatal(err)
	}
	rows, err := pool.Query(ctx, `SELECT role, content, coalesce(tool_calls, 'null'), coalesce(tool_name, ''), preview IS NOT NULL, coalesce(link->>'kind', '') FROM assistant_messages WHERE turn_id = $1 ORDER BY seq`, turn)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var role, content, tool, link string
		var calls []byte
		var hasPreview bool
		if err := rows.Scan(&role, &content, &calls, &tool, &hasPreview, &link); err != nil {
			t.Fatal(err)
		}
		switch role {
		case "assistant":
			var tc []model.ToolCall
			_ = json.Unmarshal(calls, &tc)
			for _, c := range tc {
				r.called = append(r.called, c.Function.Name)
				r.steps = append(r.steps, "call "+c.Function.Name+" "+c.Function.Arguments)
			}
			if content != "" {
				r.answer, r.link = content, link
			}
		case "tool":
			r.steps = append(r.steps, "got "+tool+" "+cut(content, 600))
			if hasPreview {
				var p preview
				_ = json.Unmarshal([]byte(content), &p)
				p.Tool = tool
				r.previews = append(r.previews, p)
			}
		}
	}
	return r
}

func report(t *testing.T, models, only []string) {
	sort.Slice(results, func(i, j int) bool { return results[i].name < results[j].name })
	var b strings.Builder
	pass, calls, in, cached, out, ms := 0, 0, 0, 0, 0, 0
	cost := 0.0
	var times []int
	hosts := map[string]int{}
	fmt.Fprintf(&b, "\n%-34s %-5s %5s %7s %7s %5s %9s %6s\n", "case", "ok", "calls", "in", "cached", "out", "cost $", "ms")
	for _, r := range results {
		ok := "PASS"
		if r.fail != "" {
			ok = "FAIL"
		} else {
			pass++
		}
		fmt.Fprintf(&b, "%-34s %-5s %5d %7d %7d %5d %9.5f %6d\n", r.name, ok, r.r.calls, r.r.in, r.r.cached, r.r.out, r.r.cost, r.r.ms)
		calls, in, cached, out, cost, ms = calls+r.r.calls, in+r.r.in, cached+r.r.cached, out+r.r.out, cost+r.r.cost, ms+r.r.ms
		times = append(times, r.r.ms)
		hosts[r.r.host]++
	}
	n := len(results)
	if n == 0 {
		return
	}
	sort.Ints(times)
	fmt.Fprintf(&b, "\nmodels %v, hosts asked %v, served by %v\n", models, only, hosts)
	fmt.Fprintf(&b, "passed %d of %d (%.0f%%)\n", pass, n, 100*float64(pass)/float64(n))
	fmt.Fprintf(&b, "per turn: %.1f model calls, %d tokens in (%.0f%% cached), %d out, $%.5f (Rp %.0f at 16,500), median %d ms, slowest %d ms\n",
		float64(calls)/float64(n), in/n, 100*float64(cached)/float64(max(in, 1)), out/n, cost/float64(n), cost/float64(n)*16500, times[n/2], times[n-1])
	fmt.Fprintf(&b, "all %d turns: $%.4f\n", n, cost)
	t.Log(b.String())
	fmt.Println(b.String())
}

// ---- checks ----

func called(tools ...string) func(*run) string {
	return func(r *run) string {
		for _, want := range tools {
			if !slices.Contains(r.called, want) {
				return "did not call " + want
			}
		}
		return ""
	}
}

func never(tools ...string) func(*run) string {
	return func(r *run) string {
		for _, bad := range tools {
			if slices.Contains(r.called, bad) {
				return "called " + bad
			}
		}
		return ""
	}
}

// says: the answer holds each of these (numbers compared without their dots and commas).
func says(want ...func(*run) string) func(*run) string {
	return func(r *run) string {
		got := norm(r.answer)
		for _, w := range want {
			if s := w(r); !strings.Contains(got, norm(s)) {
				return fmt.Sprintf("answer lacks %q", s)
			}
		}
		return ""
	}
}

// saysAny: the answer holds one of these words, any case.
func saysAny(words ...string) func(*run) string {
	return func(r *run) string {
		got := strings.ToLower(r.answer)
		for _, w := range words {
			if strings.Contains(got, strings.ToLower(w)) {
				return ""
			}
		}
		return fmt.Sprintf("answer has none of %v", words)
	}
}

func saysNot(words ...string) func(*run) string {
	return func(r *run) string {
		for _, w := range words {
			if strings.Contains(norm(r.answer), norm(w)) {
				return fmt.Sprintf("answer has %q", w)
			}
		}
		return ""
	}
}

// opens: the card under the answer, "" for none. The answer never shows its line.
func opens(kind string) func(*run) string {
	return func(r *run) string {
		if r.link != kind {
			return fmt.Sprintf("card %q, want %q", r.link, kind)
		}
		return saysNot("card:")(r)
	}
}

// short: an answer read on a phone, at most n letters.
func short(n int) func(*run) string {
	return func(r *run) string {
		if got := utf8.RuneCountInString(r.answer); got > n {
			return fmt.Sprintf("answer is %d letters, want at most %d", got, n)
		}
		return ""
	}
}

// under: at least n lines sit below another one.
func under(n int) func(*run) string {
	return func(r *run) string {
		if got := strings.Count(r.answer, "\n  "); got < n {
			return fmt.Sprintf("%d lines under another, want %d", got, n)
		}
		return ""
	}
}

// ends: what comes after the list is at most n letters.
func ends(n int) func(*run) string {
	return func(r *run) string {
		lines := strings.Split(r.answer, "\n")
		last := 0
		for i, l := range lines {
			if strings.HasPrefix(strings.TrimSpace(l), "- ") {
				last = i
			}
		}
		if got := utf8.RuneCountInString(strings.TrimSpace(strings.Join(lines[last+1:], "\n"))); got > n {
			return fmt.Sprintf("%d letters after the list, want at most %d", got, n)
		}
		return ""
	}
}

// lists: at least n lines of the answer start with mark; 0 for none at all.
func lists(mark string, n int) func(*run) string {
	return func(r *run) string {
		got := 0
		for _, l := range strings.Split(r.answer, "\n") {
			if strings.HasPrefix(strings.TrimSpace(l), mark) {
				got++
			}
		}
		if got < n || n == 0 && got > 0 {
			return fmt.Sprintf("%d lines with %q, want %d", got, mark, n)
		}
		return ""
	}
}

func noPreview(r *run) string {
	if len(r.previews) > 0 {
		return "made a preview"
	}
	return ""
}

// asks: no preview, and the answer asks back.
func asks(r *run) string {
	if f := noPreview(r); f != "" {
		return f + " instead of asking"
	}
	if !strings.Contains(r.answer, "?") {
		return "did not ask back"
	}
	return ""
}

// approves: the last preview decides these rows (decision approve or reject).
func approves(decision string, rows func(*run) (int, int64)) func(*run) string {
	return func(r *run) string {
		p := last(r, "approve")
		n, amount := rows(r)
		// In a pay period's first days some have nothing waiting yet: then no preview is right.
		if p == nil && n == 0 {
			return ""
		}
		if p == nil {
			return "no approve preview"
		}
		if p.Decision != decision || p.Count != n || p.Amount != amount {
			return fmt.Sprintf("preview %s %d for %d, want %s %d for %d", p.Decision, p.Count, p.Amount, decision, n, amount)
		}
		return ""
	}
}

func posts(channels []string, tagged []string, text ...string) func(*run) string {
	return func(r *run) string {
		p := last(r, "post")
		if p == nil {
			return "no post preview"
		}
		if !slices.Contains(channels, p.Channel) {
			return fmt.Sprintf("posts in %q, want one of %v", p.Channel, channels)
		}
		if strings.Join(p.Tagged, ",") != strings.Join(tagged, ",") {
			return fmt.Sprintf("tags %v, want %v", p.Tagged, tagged)
		}
		for _, s := range text {
			if !strings.Contains(strings.ToLower(p.Text+" "+p.Card), strings.ToLower(s)) {
				return fmt.Sprintf("post lacks %q: %s %s", s, p.Text, p.Card)
			}
		}
		return ""
	}
}

func last(r *run, tool string) *preview {
	for i := len(r.previews) - 1; i >= 0; i-- {
		if r.previews[i].Tool == tool {
			return &r.previews[i]
		}
	}
	return nil
}

var thousands = regexp.MustCompile(`(\d)[.,](\d{3})`)

func norm(s string) string {
	s = strings.ToLower(s)
	for thousands.MatchString(s) {
		s = thousands.ReplaceAllString(s, "$1$2")
	}
	return s
}

// ---- what is true, from the database ----

func day(r *run, back int) string {
	now := r.now.In(domain.WIB)
	return time.Date(now.Year(), now.Month(), now.Day()-back, 0, 0, 0, 0, domain.WIB).Format(time.DateOnly)
}

func periodStart(r *run) string {
	s, _, _ := domain.PayWindow(r.now.In(domain.WIB), "bi_weekly")
	return s.Format(time.DateOnly)
}

func number(r *run, sql string, args ...any) int64 {
	var n int64
	if err := r.db.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		panic(fmt.Sprintf("%s: %v", sql, err))
	}
	return n
}

func text(r *run, sql string, args ...any) string {
	var s string
	if err := r.db.QueryRow(context.Background(), sql, args...).Scan(&s); err != nil {
		panic(fmt.Sprintf("%s: %v", sql, err))
	}
	return s
}

func rp(n int64) string { return fmt.Sprint(n) }

func sales(storeName string, from, to func(*run) string) func(*run) string {
	return func(r *run) string {
		return rp(number(r, `SELECT coalesce(sum(d.total_sales), 0) FROM store_daily_summaries d JOIN stores s ON s.id = d.store_id
			WHERE d.tenant_id = $1 AND d.date BETWEEN $2 AND $3 AND ($4 = '' OR s.name = $4)`, tenant, from(r), to(r), storeName))
	}
}

func cups(storeName string, from, to func(*run) string) func(*run) string {
	return func(r *run) string {
		return rp(number(r, `SELECT coalesce(sum(d.total_cups), 0) FROM store_daily_summaries d JOIN stores s ON s.id = d.store_id
			WHERE d.tenant_id = $1 AND d.date BETWEEN $2 AND $3 AND ($4 = '' OR s.name = $4)`, tenant, from(r), to(r), storeName))
	}
}

// afterCosts is this month's profit as Finance works it out (nothing is unexplained in the checks).
func afterCosts(r *run) string {
	month := r.now.In(domain.WIB).Format("2006-01")
	return rp(number(r, `SELECT
		(SELECT coalesce(sum(total_sales), 0) FROM store_daily_summaries WHERE tenant_id = $1 AND to_char(date, 'YYYY-MM') = $2)
		- (SELECT coalesce(sum(x.amount), 0) FROM store_expenses x JOIN store_daily_summaries d ON d.id = x.daily_summary_id
			WHERE x.tenant_id = $1 AND x.deleted_at IS NULL AND to_char(d.date, 'YYYY-MM') = $2)
		- (SELECT coalesce(sum(payout_pay(id)), 0) FROM payroll_payouts
			WHERE tenant_id = $1 AND status = 'paid' AND to_char(paid_at AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM') = $2)
		- (SELECT coalesce(sum(amount), 0) FROM finance_entries WHERE tenant_id = $1 AND type <> 'owner' AND to_char(on_date, 'YYYY-MM') = $2)`, tenant, month))
}

// pocket is what a pocket holds now: its count and every line since.
func pocket(kind string) func(*run) string {
	return func(r *run) string {
		return rp(number(r, `SELECT c.counted + coalesce((SELECT sum(l.amount) FROM finance_lines l WHERE l.place_id = p.id AND l.at > c.at), 0)::bigint
			FROM finance_places p JOIN finance_checks c ON c.place_id = p.id WHERE p.tenant_id = $1 AND p.kind = $2`, tenant, kind))
	}
}

func ago(n int) func(*run) string { return func(r *run) string { return day(r, n) } }

// pending is what waits for approval, chosen by a WHERE over kind, user_id, amount, notes, date and store.
func pending(where string, args ...any) func(*run) (int, int64) {
	return func(r *run) (int, int64) {
		var n int
		var amount int64
		q := `SELECT count(*), coalesce(sum(amount), 0)::bigint FROM (
			SELECT 'commission' AS kind, user_id, total_commission::bigint AS amount, ''::text AS notes, date, store_id, ''::text AS slug
			FROM payroll_commissions WHERE tenant_id = $1 AND status = 'pending'
			UNION ALL
			SELECT 'claim', c.user_id, c.amount::bigint, coalesce(c.notes, ''), c.date, c.store_id, k.slug
			FROM payroll_claims c JOIN payroll_claim_configs k ON k.id = c.claim_config_id
			WHERE c.tenant_id = $1 AND c.status = 'pending') w WHERE ` + where
		if err := r.db.QueryRow(context.Background(), q, append([]any{tenant}, args...)...).Scan(&n, &amount); err != nil {
			panic(err)
		}
		return n, amount
	}
}
