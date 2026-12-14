//go:build integration

package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// TestFinanceCheckRemove: a balance check opens on its own; only a pocket's latest can be removed, softly,
// with what explained it; the pocket's balance and the month's not recorded go back as before it.
func TestFinanceCheckRemove(t *testing.T) {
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
			[]string{fmt.Sprintf("Idempotency-Key: checks-%04d", n)}, who)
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
	var f contract.FinanceOutput
	must(http.MethodGet, "", "", &f.Body)
	savings := f.Body.Places[2].ID
	savingsNow := func() (int64, int64) {
		t.Helper()
		var out contract.FinanceOutput
		must(http.MethodGet, "", "", &out.Body)
		return out.Body.Places[2].Balance, out.Body.Month.NotRecorded
	}
	checks := func() []string {
		t.Helper()
		var out contract.FinanceLinesOutput
		must(http.MethodGet, "/lines", "", &out.Body)
		var ids []string
		for _, l := range out.Body.Lines {
			if l.Kind == "check" {
				ids = append(ids, l.ID)
			}
		}
		return ids
	}

	// The owner's morning: 522,000 counted, then 0 (100,000 of it explained), then 522,000 again.
	must(http.MethodPost, "/checks", `{"places":[{"placeId":"`+savings+`","counted":522000}]}`, nil)
	must(http.MethodPost, "/checks", `{"places":[{"placeId":"`+savings+`","counted":0,"explained":[{"type":"rent","amount":100000}]}]}`, nil)
	must(http.MethodPost, "/checks", `{"places":[{"placeId":"`+savings+`","counted":522000}]}`, nil)
	ids := checks() // newest first
	if len(ids) != 3 {
		t.Fatalf("checks: %v", ids)
	}
	if b, nr := savingsNow(); b != 522000 || nr != 422000-522000 {
		t.Fatalf("before: balance %d, not recorded %d", b, nr)
	}

	// A check opens for a guest too; only the newest is the latest.
	var c contract.FinanceCheck
	if s, code := send(guest, http.MethodGet, "/checks/"+ids[1], "", &c); s != 200 {
		t.Fatalf("guest reads a check: %d %s", s, code)
	}
	if c.Counted != 0 || c.Expected != 522000 || c.Explained != 100000 || c.Latest || c.First || c.PlaceKind != "savings" {
		t.Errorf("middle check: %+v", c)
	}

	// A guest can't remove; an older check can't be removed.
	if s, code := send(guest, http.MethodDelete, "/checks/"+ids[0], "", nil); s != 403 {
		t.Errorf("guest removes: %d %s", s, code)
	}
	if s, code := send(admin, http.MethodDelete, "/checks/"+ids[1], "", nil); s != 422 || code != "check_not_latest" {
		t.Errorf("older removed: %d %s", s, code)
	}

	// The newest goes, then the one before with its explanation: back to the first count alone.
	must(http.MethodDelete, "/checks/"+ids[0], "", nil)
	if b, _ := savingsNow(); b != 0 {
		t.Errorf("after removing the newest: balance %d, want 0", b)
	}
	must(http.MethodDelete, "/checks/"+ids[1], "", nil)
	if b, nr := savingsNow(); b != 522000 || nr != 0 {
		t.Errorf("after removing both: balance %d, not recorded %d", b, nr)
	}
	if left := checks(); len(left) != 1 || left[0] != ids[2] {
		t.Errorf("checks left: %v", left)
	}
	var explained int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM finance_entries WHERE check_id = $1 AND deleted_at IS NULL`, ids[1]).Scan(&explained); err != nil || explained != 0 {
		t.Errorf("explanations left: %d %v", explained, err)
	}
	var kept int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM finance_checks WHERE deleted_at IS NOT NULL`).Scan(&kept); err != nil || kept != 2 {
		t.Errorf("removed checks kept: %d %v", kept, err)
	}
	if s, code := send(admin, http.MethodGet, "/checks/"+ids[0], "", nil); s != 404 || code != "check_not_found" {
		t.Errorf("a removed check: %d %s", s, code)
	}
}
