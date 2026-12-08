//go:build integration

package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// TestFinance: a closed day, its expense and a paid payout land by themselves; spending and moves are
// typed; a balance check starts a place, and later shows the gap nobody explained.
func TestFinance(t *testing.T) {
	pool := testkit.DB(t)
	a := testkit.NewAPI(t, pool, "")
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
				if p.Balance == nil {
					t.Fatalf("%s has no balance", p.Name)
				}
				return *p.Balance
			}
		}
		t.Fatalf("no place %s", id)
		return 0
	}
	today := time.Now().In(domain.WIB).Format(time.DateOnly)

	var places contract.FinancePlacesOutput
	must(http.MethodPost, "/places", `{"name":"Cash in hand","kind":"cash","getsDays":true}`, &places.Body)
	must(http.MethodPost, "/places", `{"name":" BCA ","kind":"bank","paysPayouts":true}`, &places.Body)
	if len(places.Body.Places) != 2 || places.Body.Places[0].Name != "Cash in hand" || places.Body.Places[1].Name != "BCA" {
		t.Fatalf("places: %+v", places.Body.Places)
	}
	cash, bank := places.Body.Places[0].ID, places.Body.Places[1].ID
	if places.Body.Places[0].Balance != nil {
		t.Error("a place never counted has a balance")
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
	if _, err := pool.Exec(t.Context(), `
		INSERT INTO payroll_payouts (tenant_id, user_id, status, total_pay, start_date, end_date, paid_at)
		VALUES ($1, $2, 'paid', 300000, $3, $3, now())`, tenantA, testkit.SellerA, today); err != nil {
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
	if m.In != 1000000 || out["pay"] != 300000 || out["rent"] != 200000 || out["store"] != 50000 || m.NotRecorded != 0 || m.Left != 450000 {
		t.Errorf("month: %+v", m)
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

	var lines contract.FinanceLinesOutput
	must(http.MethodGet, "/lines", "", &lines.Body)
	kinds := map[string]int{}
	for _, l := range lines.Body.Lines {
		kinds[l.Kind]++
		if l.Kind == "day" && (l.Amount != 1000000 || l.Label != "A Central") {
			t.Errorf("day line: %+v", l)
		}
	}
	if kinds["day"] != 1 || kinds["payout"] != 1 || kinds["spending"] != 2 || kinds["move"] != 1 || kinds["check"] != 3 {
		t.Errorf("lines: %v", kinds)
	}

	// Changing needs a reason; removing too, and it is gone from the month.
	change := `{"date":"` + today + `","amount":250000,"from":"` + bank + `","type":"rent"`
	if s, c := send(admin, http.MethodPut, "/entries/"+rent.ID, change+`}`, nil); s != 400 || c != "reason_needed" {
		t.Errorf("a change without a reason: %d %s", s, c)
	}
	must(http.MethodPut, "/entries/"+rent.ID, change+`,"reason":"wrong amount"}`, &rent)
	if rent.Amount != 250000 || rent.ChangeReason != "wrong amount" || rent.ChangedBy == "" {
		t.Errorf("changed: %+v", rent)
	}
	must(http.MethodDelete, "/entries/"+rent.ID, `{"reason":"typed twice"}`, nil)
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
	} {
		if s, c := send(admin, http.MethodPost, "/entries", bad, nil); s != 400 || c != "bad_entry" {
			t.Errorf("%s: %d %s", bad, s, c)
		}
	}

	// The days move to another place: the first one lets them go.
	must(http.MethodPost, "/places", `{"name":"Safe","kind":"cash","getsDays":true}`, &places.Body)
	days := 0
	for _, p := range places.Body.Places {
		if p.GetsDays {
			days++
			if p.Name != "Safe" {
				t.Errorf("days still on %s", p.Name)
			}
		}
	}
	if days != 1 {
		t.Errorf("%d places get the days", days)
	}

	if s, _ := send(guest, http.MethodGet, "", "", nil); s != 403 {
		t.Errorf("a guest reading Finance: %d", s)
	}
}
