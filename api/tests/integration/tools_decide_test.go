//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/tools"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// TestToolsDecide: approve previews, confirm saves all or nothing, once, only for whoever previewed.
func TestToolsDecide(t *testing.T) {
	pool := testkit.DB(t)
	ctx := context.Background()
	start, end, _ := domain.PayWindow(time.Now().In(domain.WIB), "bi_weekly")
	// One commission per day and person: one at each store.
	execT(t, pool, `INSERT INTO public.store_daily_summaries (id, store_id, opened_by, date, tenant_id) VALUES
		('00000000-0000-0000-0091-00000000000a', $1, $3, (now() AT TIME ZONE 'Asia/Jakarta')::date, $4),
		('00000000-0000-0000-0091-00000000000b', $2, $3, (now() AT TIME ZONE 'Asia/Jakarta')::date, $4)`, storeACentral, storeANorth, testkit.SellerA, tenantA)
	execT(t, pool, `INSERT INTO public.payroll_payouts (id, tenant_id, user_id, status, start_date, end_date) VALUES
		('00000000-0000-0000-0092-00000000000a', $1, $2, 'pending', $3, $4)`, tenantA, testkit.SellerA, start.Format(time.DateOnly), end.Format(time.DateOnly))
	// A second admin, to try someone else's preview.
	execT(t, pool, `INSERT INTO public.user_app_access (tenant_id, user_id, app, access) VALUES ($1, $2, 'backoffice', 'admin')`, tenantA, testkit.DriverA)
	summaries := []string{"00000000-0000-0000-0091-00000000000a", "00000000-0000-0000-0091-00000000000b"}
	addPending := func(kind string, amount int) string {
		t.Helper()
		var id string
		q := `INSERT INTO public.payroll_claims (tenant_id, user_id, amount, date, payout_id)
			VALUES ($1, $2, $3, (now() AT TIME ZONE 'Asia/Jakarta')::date, '00000000-0000-0000-0092-00000000000a') RETURNING id`
		if kind == "commission" {
			q = `INSERT INTO public.payroll_commissions (tenant_id, store_id, user_id, daily_summary_id, date, total_cups, rate_per_cup, total_commission, payout_id)
				SELECT $1, store_id, $2, id, (now() AT TIME ZONE 'Asia/Jakarta')::date, 2, 500, $3, '00000000-0000-0000-0092-00000000000a'
				FROM public.store_daily_summaries WHERE id = '` + summaries[0] + `' RETURNING id`
			summaries = summaries[1:]
		}
		if err := pool.QueryRow(ctx, q, tenantA, testkit.SellerA, amount).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	c1, c2, cl1 := addPending("commission", 1000), addPending("commission", 1500), addPending("claim", 20000)

	a := testkit.NewAPI(t, pool, "")
	session := func(user string, key string) *tools.Session {
		t.Helper()
		s := &tools.Session{Handler: a.Mux, Cookie: testkit.Session(a.SignIn(t, user, "backoffice")), Tenant: "tenant-a", SigningKey: []byte(key)}
		if err := s.SignIn(ctx); err != nil {
			t.Fatal(err)
		}
		return s
	}
	admin, other := session(testkit.AdminA, testkit.AssistantKey), session(testkit.DriverA, testkit.AssistantKey)
	run := func(s *tools.Session, name, input string) (string, error) {
		out, err := tools.Run(ctx, s, name, input)
		b, _ := json.Marshal(out)
		return string(b), err
	}
	preview := func(got string) string {
		t.Helper()
		var out tools.ApproveOutput
		if err := json.Unmarshal([]byte(got), &out); err != nil || out.Preview == "" {
			t.Fatalf("no preview: %s", got)
		}
		return `{"preview":"` + out.Preview + `"}`
	}
	statuses := func() string {
		t.Helper()
		var s string
		if err := pool.QueryRow(ctx, `SELECT string_agg(status, ',' ORDER BY amount) FROM (
			SELECT status, total_commission AS amount FROM payroll_commissions WHERE payout_id = '00000000-0000-0000-0092-00000000000a'
			UNION ALL SELECT status, amount FROM payroll_claims WHERE payout_id = '00000000-0000-0000-0092-00000000000a') x`).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}

	// Refused: a guest, and anyone without the signing key (the tools are not offered).
	if _, err := run(session(testkit.GuestA, testkit.AssistantKey), "approve", `{"decision":"approve","all":true}`); err == nil {
		t.Error("a guest approved")
	}
	if _, err := run(session(testkit.AdminA, ""), "approve", `{"decision":"approve","all":true}`); err == nil {
		t.Error("approve without a signing key")
	}
	// Two ways at once says to choose one; a capital decision is read and answered in lower case.
	if _, err := run(admin, "approve", `{"decision":"approve","all":true,"ids":["`+c1+`"]}`); err == nil || !strings.Contains(err.Error(), "one way only") {
		t.Errorf("ids and all: %v", err)
	}
	if got, err := run(admin, "approve", `{"decision":"Approve","all":true}`); err != nil || !strings.Contains(got, `"decision":"approve"`) || !strings.Contains(got, ` WIB"`) {
		t.Errorf("Approve: %s %v", got, err)
	}
	// An amount keeps it to the items of exactly that amount.
	if got, err := run(admin, "approve", `{"decision":"reject","person":"Seller A","amount":1500}`); err != nil || !strings.Contains(got, `"count":1,"amount":1500,`) {
		t.Errorf("the 1.500 one: %s %v", got, err)
	}
	if got, err := run(admin, "approve", `{"decision":"reject","person":"Seller A","amount":1501}`); err == nil {
		t.Errorf("no such amount: %s", got)
	}
	if got, err := run(admin, "approve", `{"decision":"reject","person":"Seller A","over":1499,"under":1501}`); err != nil || !strings.Contains(got, `"count":1,"amount":1500,`) {
		t.Errorf("between two amounts: %v\n%s", err, got)
	}
	if got, err := run(admin, "approve", `{"decision":"reject","person":"Seller A","over":1499,"under":1500}`); err == nil {
		t.Errorf("under 1500 is not 1500: %s", got)
	}
	// Bad input, and more than 50.
	for _, in := range []string{`{"decision":"maybe","all":true}`, `{"decision":"approve"}`, `{"decision":"approve","all":true,"ids":["` + c1 + `"]}`,
		`{"decision":"approve","ids":["00000000-0000-0000-0000-000000000000"]}`} {
		if _, err := run(admin, "approve", in); err == nil {
			t.Errorf("approve %s: accepted", in)
		}
	}
	ids := make([]string, 51)
	for i := range ids {
		ids[i] = fmt.Sprintf(`"00000000-0000-0000-0000-%012d"`, i)
	}
	if _, err := run(admin, "approve", `{"decision":"approve","ids":[`+strings.Join(ids, ",")+`]}`); err == nil || !strings.Contains(err.Error(), "smaller groups") {
		t.Errorf("51 ids: %v", err)
	}

	// One kind only, alone or with the other ways.
	for in, want := range map[string]string{
		`"kind":"claims"`:                         `"commissions":0,"claims":1`,
		`"kind":"claim","all":true`:               `"commissions":0,"claims":1`,
		`"kind":"commission","person":"Seller A"`: `"commissions":2,"claims":0`,
		`"kind":"claim","ids":["` + cl1 + `"]`:    `"commissions":0,"claims":1`,
	} {
		if got, err := run(admin, "approve", `{"decision":"approve",`+in+`}`); err != nil || !strings.Contains(got, want) {
			t.Errorf("approve %s: %s %v", in, got, err)
		}
	}
	for _, in := range []string{`"kind":"payouts"`, `"kind":"claim","ids":["` + c1 + `"]`} {
		if _, err := run(admin, "approve", `{"decision":"approve",`+in+`}`); err == nil {
			t.Errorf("approve %s: accepted", in)
		}
	}

	// A preview by ids saves nothing; another admin can't confirm it.
	got, err := run(admin, "approve", `{"decision":"approve","ids":["`+c1+`","`+cl1+`"]}`)
	if err != nil || !strings.Contains(got, `"count":2,"amount":21000,"people":[{"name":"Seller A","commissions":1,"claims":1,"amount":21000}]`) {
		t.Fatalf("approve by ids: %s %v", got, err)
	}
	byIDs := preview(got)
	if s := statuses(); s != "pending,pending,pending" {
		t.Fatalf("a preview saved: %s", s)
	}
	if _, err := run(other, "confirm", byIDs); err == nil || !strings.Contains(err.Error(), "someone else") {
		t.Errorf("another admin confirmed: %v", err)
	}
	if _, err := run(session(testkit.AdminA, "another-key-another-key-another-key-00"), "confirm", byIDs); err == nil {
		t.Error("confirmed with another key")
	}

	// Confirmed: saved, marked as the Assistant's; a second confirm is answered, not saved again.
	if got, err := run(admin, "confirm", byIDs); err != nil || !strings.Contains(got, `"saved":true,"decision":"approve","commissions":1,"claims":1`) {
		t.Fatalf("confirm: %s %v", got, err)
	}
	if s := statuses(); s != "approved,pending,approved" {
		t.Errorf("after confirm: %s", s)
	}
	if got, err := run(admin, "confirm", byIDs); err != nil || !strings.Contains(got, `"saved":false,"alreadySaved":true`) || !strings.Contains(got, `"commissions":1,"claims":1`) {
		t.Errorf("second confirm: %s %v", got, err)
	}
	var logs, via int
	if err := pool.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE metadata->>'via' = 'assistant' AND (metadata->>'count')::int = 1)
		FROM tenant_activity_logs WHERE tenant_id = $1 AND type IN ('payroll_commission_updated', 'claim_status_updated')`, tenantA).Scan(&logs, &via); err != nil {
		t.Fatal(err)
	}
	if logs != 2 || via != 2 {
		t.Errorf("activity: %d rows, %d marked as the Assistant's", logs, via)
	}

	// Decided in the app between preview and confirm: nothing saved.
	cl2 := addPending("claim", 3000)
	all := preview(mustRun(t, run, admin, `{"decision":"reject","person":"Seller A","when":"this_pay_period"}`))
	if r := a.Send(t, http.MethodPut, "/tenants/tenant-a/pay/claims/"+cl2, "backoffice", `{"status":"approved"}`,
		[]string{"Idempotency-Key: decided-in-the-app"}, testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))); r.StatusCode != http.StatusNoContent {
		t.Fatalf("decide in the app: %d", r.StatusCode)
	}
	if _, err := run(admin, "confirm", all); err == nil || !strings.Contains(err.Error(), "preview_changed") {
		t.Errorf("confirm after a change: %v", err)
	}
	if s := statuses(); s != "approved,pending,approved,approved" {
		t.Errorf("after a refused confirm: %s", s)
	}

	assertDecisionsRoute(t, a, c2)

	// The payout settled between them (v1 can): refused, nothing saved.
	again := preview(mustRun(t, run, admin, `{"decision":"reject","all":true}`))
	execT(t, pool, `UPDATE payroll_payouts SET status = 'skipped' WHERE id = '00000000-0000-0000-0092-00000000000a'`)
	if _, err := run(admin, "confirm", again); err == nil || !strings.Contains(err.Error(), "preview_changed") {
		t.Errorf("confirm after settling: %v", err)
	}
	if s := statuses(); s != "approved,pending,approved,approved" {
		t.Errorf("after settling: %s", s)
	}
}

func mustRun(t *testing.T, run func(*tools.Session, string, string) (string, error), s *tools.Session, input string) string {
	t.Helper()
	got, err := run(s, "approve", input)
	if err != nil {
		t.Fatalf("approve %s: %v", input, err)
	}
	return got
}

// assertDecisionsRoute: the route itself refuses more than 50 rows and a digest that doesn't match.
func assertDecisionsRoute(t *testing.T, a *testkit.API, id string) {
	t.Helper()
	admin := testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))
	send := func(body, key string) int {
		return a.Send(t, http.MethodPost, "/tenants/tenant-a/pay/decisions", "backoffice", body, []string{"Idempotency-Key: " + key}, admin).StatusCode
	}
	items := make([]string, 51)
	for i := range items {
		items[i] = fmt.Sprintf(`{"kind":"claim","id":"00000000-0000-0000-0000-%012d"}`, i)
	}
	if code := send(`{"status":"approved","expect":"`+strings.Repeat("0", 64)+`","items":[`+strings.Join(items, ",")+`]}`, "fifty-one-items"); code != http.StatusBadRequest {
		t.Errorf("51 items: %d", code)
	}
	if code := send(`{"status":"approved","expect":"`+strings.Repeat("0", 64)+`","items":[{"kind":"commission","id":"`+id+`"}]}`, "wrong-digest"); code != http.StatusConflict {
		t.Errorf("wrong digest: %d", code)
	}
}

// TestToolsButtonWords: what the Assistant calls a card's button is what the button says.
func TestToolsButtonWords(t *testing.T) {
	for i, lang := range []string{"en", "id"} {
		raw, err := os.ReadFile("../../../packages/i18n/areas/chat." + lang + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var words struct {
			Chat map[string]any `json:"chat"`
		}
		if err := json.Unmarshal(raw, &words); err != nil {
			t.Fatal(err)
		}
		for key, w := range tools.Buttons {
			if words.Chat[key] != w[i] {
				t.Errorf("%s, chat.%s: the app says %q, the Assistant %q", lang, key, words.Chat[key], w[i])
			}
		}
	}
}
