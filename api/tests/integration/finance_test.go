//go:build integration

package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// TestFinance: a closed day, its expense and a paid payout land by themselves; spending, moves and money
// in are typed; a pocket counts from 0 until a balance check sets it, and later checks show the gap nobody explained.
func TestFinance(t *testing.T) {
	pool := testkit.DB(t)
	a := testkit.NewAPI(t, pool, "")
	grantArea(t, pool, testkit.AdminA, "finance", "admin")
	grantArea(t, pool, testkit.GuestA, "finance", "guest")
	admin := testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))
	guest := testkit.Session(a.SignIn(t, testkit.GuestA, "backoffice"))
	n := 0
	send := func(who *http.Cookie, method, path, body string, out any) (int, string) {
		n++
		resp := a.Send(t, method, "/tenants/tenant-a/finance"+path, "backoffice", body,
			[]string{fmt.Sprintf("Idempotency-Key: finance-%04d", n)}, who)
		defer resp.Body.Close()
		var e struct{ Code string }
		if out != nil && resp.StatusCode < 300 {
			_ = json.NewDecoder(resp.Body).Decode(out)
		} else {
			_ = json.NewDecoder(resp.Body).Decode(&e)
		}
		return resp.StatusCode, e.Code
	}
	must := func(method, path, body string, out any) {
		t.Helper()
		if s, c := send(admin, method, path, body, out); s >= 300 {
			t.Fatalf("%s %s %s: %d %s", method, path, body, s, c)
		}
	}
	get := func() contract.FinanceOutput {
		t.Helper()
		var out contract.FinanceOutput
		must(http.MethodGet, "", "", &out.Body)
		return out
	}
	balance := func(f contract.FinanceOutput, id string) int64 {
		t.Helper()
		for _, p := range f.Body.Places {
			if p.ID == id {
				return p.Balance
			}
		}
		t.Fatalf("no place %s", id)
		return 0
	}
	today := time.Now().In(domain.WIB).Format(time.DateOnly)

	// The cash, the bank and savings are made the first time, once, each from 0.
	get()
	first := get().Body.Places
	if len(first) != 3 || first[0].Kind != "cash" || first[1].Kind != "bank" || first[2].Kind != "savings" || first[0].Name != "" {
		t.Fatalf("places: %+v", first)
	}
	cash, bank, savings := first[0].ID, first[1].ID, first[2].ID
	if first[0].Balance != 0 || first[0].CheckedAt != "" {
		t.Errorf("a pocket never counted: %+v", first[0])
	}
	// Their start is now, so the chart has only now.
	if _, err := pool.Exec(t.Context(), `UPDATE finance_places SET starts_at = now() - interval '1 second'`); err != nil {
		t.Fatal(err)
	}
	// Money in from outside fills a pocket before any count; it is not sales, nor out.
	must(http.MethodPost, "/entries", `{"date":"`+today+`","amount":1000000,"to":"`+savings+`","type":"owner"}`, nil)
	if b := balance(get(), savings); b != 1000000 {
		t.Errorf("savings after money in: %d", b)
	}
	var places contract.FinancePlacesOutput
	must(http.MethodPut, "/places/"+bank, `{"name":" BCA "}`, &places.Body)
	if places.Body.Places[1].Name != "BCA" {
		t.Errorf("renamed: %+v", places.Body.Places)
	}

	// The first counts start each place: no gap.
	must(http.MethodPost, "/checks", `{"places":[{"placeId":"`+cash+`","counted":500000},{"placeId":"`+bank+`","counted":2000000}]}`, nil)

	// By itself: a closed day (its cash less the morning float), its expense, a paid payout.
	if _, err := pool.Exec(t.Context(), `
		WITH d AS (
			INSERT INTO store_daily_summaries (store_id, tenant_id, opened_by, date, opening_balance, total_sales, expected_cash, actual_cash, closed_at)
			VALUES ($1, $2, $3, $4, 100000, 1000000, 1050000, 1100000, now() AT TIME ZONE 'UTC') RETURNING id)
		INSERT INTO store_expenses (daily_summary_id, store_id, tenant_id, type, amount) SELECT d.id, $1, $2, 'ice', 50000 FROM d`,
		storeACentral, tenantA, testkit.SellerA, today); err != nil {
		t.Fatal(err)
	}
	// Pay is its approved commissions and claims; the stored total_pay stays 0, as v1 leaves it.
	if _, err := pool.Exec(t.Context(), `
		WITH o AS (
			INSERT INTO payroll_payouts (tenant_id, user_id, status, start_date, end_date, paid_at)
			VALUES ($1, $2, 'paid', $3, $3, now()) RETURNING id),
		c AS (
			INSERT INTO payroll_commissions (tenant_id, store_id, user_id, daily_summary_id, date, total_cups, rate_per_cup, total_commission, status, payout_id)
			SELECT $1, $4, $2, d.id, $3, 250, 1000, 250000, 'approved', o.id
			FROM o, store_daily_summaries d WHERE d.store_id = $4 AND d.date = $3)
		INSERT INTO payroll_claims (tenant_id, user_id, amount, date, status, payout_id)
		SELECT $1, $2, a, $3, s, o.id FROM o, (VALUES (50000, 'approved'), (9000, 'pending')) AS x(a, s)`,
		tenantA, testkit.SellerA, today, storeACentral); err != nil {
		t.Fatal(err)
	}

	// Typed: rent from the bank, cash taken to the bank.
	var rent contract.FinanceEntry
	must(http.MethodPost, "/entries", `{"date":"`+today+`","amount":200000,"from":"`+bank+`","type":"rent","note":" Dec "}`, &rent)
	must(http.MethodPost, "/entries", `{"date":"`+today+`","amount":400000,"from":"`+cash+`","to":"`+bank+`"}`, nil)
	if rent.Note != "Dec" || rent.CreatedBy == "" || rent.FromCheck {
		t.Errorf("rent as saved: %+v", rent)
	}

	f := get()
	if b := balance(f, cash); b != 500000+1000000-400000 {
		t.Errorf("cash: %d", b)
	}
	if b := balance(f, bank); b != 2000000-300000-200000+400000 {
		t.Errorf("bank: %d", b)
	}
	m := f.Body.Month
	out := map[string]int64{}
	for _, o := range m.Out {
		out[o.Type] = o.Amount
	}
	if m.In != 1000000 || out["pay"] != 300000 || out["rent"] != 200000 || out["store"] != 50000 || m.OutTotal != 550000 || m.NotRecorded != 0 || m.Left != 450000 || m.Ours != 0 {
		t.Errorf("month: %+v", m)
	}

	// More explained than is missing is refused.
	if s, c := send(admin, http.MethodPost, "/checks", `{"places":[{"placeId":"`+cash+`","counted":1000000,"explained":[{"type":"rent","amount":999999}]}]}`, nil); s != 400 || c != "too_much_explained" {
		t.Errorf("too much explained: %d %s", s, c)
	}
	// A check with a gap: part explained, the rest Not recorded; the place starts again from the count.
	must(http.MethodPost, "/checks", `{"places":[{"placeId":"`+cash+`","counted":1000000,"explained":[{"type":"utilities","amount":60000}]}]}`, nil)
	f = get()
	if b := balance(f, cash); b != 1000000 {
		t.Errorf("cash after the check: %d", b)
	}
	if f.Body.Month.NotRecorded != 40000 || f.Body.Month.Left != 450000-60000-40000 {
		t.Errorf("month after the check: %+v", f.Body.Month)
	}
	// What explains a check stays spending from its pocket, within the gap (100000).
	var explain string
	if err := pool.QueryRow(t.Context(), `SELECT id FROM finance_entries WHERE check_id IS NOT NULL`).Scan(&explain); err != nil {
		t.Fatal(err)
	}
	for body, code := range map[string]string{
		`{"date":"` + today + `","amount":100001,"from":"` + cash + `","type":"utilities"}`: "too_much_explained",
		`{"date":"` + today + `","amount":60000,"from":"` + bank + `","type":"utilities"}`:  "bad_entry",
		`{"date":"` + today + `","amount":60000,"to":"` + cash + `","type":"owner"}`:        "bad_entry",
	} {
		if s, c := send(admin, http.MethodPut, "/entries/"+explain, body, nil); s != 400 || c != code {
			t.Errorf("explanation changed to %s: %d %s", body, s, c)
		}
	}
	// One place counted twice in one go is refused.
	if s, c := send(admin, http.MethodPost, "/checks", `{"places":[{"placeId":"`+bank+`","counted":1},{"placeId":"`+bank+`","counted":2}]}`, nil); s != 400 || c != "bad_entry" {
		t.Errorf("a place twice: %d %s", s, c)
	}
	// The chart: nothing before the first counts (today), then now is both places together.
	if tt := f.Body.Totals; len(tt) != 1 || tt[0].Date != today || tt[0].Total != balance(f, cash)+balance(f, bank)+balance(f, savings) {
		t.Errorf("totals: %+v", tt)
	}

	var lines contract.FinanceLinesOutput
	must(http.MethodGet, "/lines", "", &lines.Body)
	kinds := map[string]int{}
	for _, l := range lines.Body.Lines {
		kinds[l.Kind]++
		if l.Kind == "day" && (l.Amount != 1000000 || l.Label != "A Central") {
			t.Errorf("day line: %+v", l)
		}
		if l.Kind == "payout" && l.Amount != 300000 {
			t.Errorf("payout line: %+v", l)
		}
	}
	if kinds["day"] != 1 || kinds["payout"] != 1 || kinds["spending"] != 2 || kinds["move"] != 1 || kinds["in"] != 1 || kinds["check"] != 3 {
		t.Errorf("lines: %v", kinds)
	}

	// A change keeps the old amount beside it, and the line says it was edited; removing takes it out of the month.
	was := rent.Amount
	change := `{"date":"` + today + `","amount":250000,"from":"` + bank + `","type":"rent"}`
	must(http.MethodPut, "/entries/"+rent.ID, change, &rent)
	if rent.Amount != 250000 || rent.AmountBefore != was || rent.ChangedBy == "" {
		t.Errorf("changed: %+v", rent)
	}
	var again contract.FinanceEntry
	must(http.MethodPut, "/entries/"+rent.ID, change, &again)
	if again.AmountBefore != was {
		t.Errorf("the same amount again kept %d, want %d", again.AmountBefore, was)
	}
	must(http.MethodGet, "/lines", "", &lines.Body)
	for _, l := range lines.Body.Lines {
		if l.ID == rent.ID && (!l.Edited || l.Was != was) {
			t.Errorf("edited line: %+v", l)
		}
	}
	must(http.MethodDelete, "/entries/"+rent.ID, "", nil)
	if s, _ := send(admin, http.MethodGet, "/entries/"+rent.ID, "", nil); s != 404 {
		t.Errorf("a removed entry: %d", s)
	}
	for _, o := range get().Body.Month.Out {
		if o.Type == "rent" {
			t.Errorf("removed rent still out: %+v", o)
		}
	}

	for _, bad := range []string{
		`{"date":"` + today + `","amount":1000,"from":"` + bank + `"}`,
		`{"date":"` + today + `","amount":1000,"from":"` + bank + `","to":"` + bank + `"}`,
		`{"date":"` + today + `","amount":1000,"from":"` + cash + `","to":"` + bank + `","type":"rent"}`,
		`{"date":"` + today + `","amount":1000,"from":"00000000-0000-0000-0000-000000000001","type":"rent"}`,
		`{"date":"` + today + `","amount":1000,"to":"` + savings + `","type":"rent"}`,
		`{"date":"` + today + `","amount":1000}`,
	} {
		if s, c := send(admin, http.MethodPost, "/entries", bad, nil); s != 400 || c != "bad_entry" {
			t.Errorf("%s: %d %s", bad, s, c)
		}
	}

	// For ourselves (owner) is not a cost: apart from Out and Left, still out of the pocket. Other keeps its own name.
	before := get()
	must(http.MethodPost, "/entries", `{"date":"`+today+`","amount":70000,"from":"`+bank+`","type":"owner","title":"ignored"}`, nil)
	var gas contract.FinanceEntry
	must(http.MethodPost, "/entries", `{"date":"`+today+`","amount":30000,"from":"`+bank+`","type":"other","title":" Gas "}`, &gas)
	after := get()
	if after.Body.Month.Ours != before.Body.Month.Ours+70000 || after.Body.Month.OutTotal != before.Body.Month.OutTotal+30000 ||
		after.Body.Month.Left != before.Body.Month.Left-30000 || balance(after, bank) != balance(before, bank)-100000 {
		t.Errorf("ours and other: %+v, then %+v", before.Body.Month, after.Body.Month)
	}
	for _, o := range after.Body.Month.Out {
		if o.Type == "owner" {
			t.Errorf("owner counted as a cost: %+v", o)
		}
	}
	if gas.Title != "Gas" {
		t.Errorf("other's name: %+v", gas)
	}
	must(http.MethodGet, "/lines", "", &lines.Body)
	for _, l := range lines.Body.Lines {
		if l.Kind == "spending" && l.Type == "owner" && l.Title != "" || l.ID == gas.ID && l.Title != "Gas" {
			t.Errorf("line's name: %+v", l)
		}
	}

	var months contract.FinanceMonthsOutput
	must(http.MethodGet, "/months", "", &months.Body)
	if n := len(months.Body.Months); n != 12 || months.Body.Months[11].Month != today[:7] ||
		!reflect.DeepEqual(months.Body.Months[11], get().Body.Month) || months.Body.Months[10].In != 0 {
		t.Errorf("months: %+v", months.Body.Months)
	}

	if s, _ := send(guest, http.MethodGet, "", "", nil); s != 200 {
		t.Errorf("a Finance guest reading: %d", s)
	}
	if s, _ := send(guest, http.MethodPut, "/places/"+bank, `{"name":"x"}`, nil); s != 403 {
		t.Errorf("a Finance guest renaming: %d", s)
	}
}
