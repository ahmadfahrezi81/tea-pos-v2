//go:build integration

package integration

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

func TestSettlePayout(t *testing.T) {
	pool := testkit.DB(t)
	ctx := context.Background()
	future := time.Now().AddDate(0, 0, 10).Format(time.DateOnly)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	// A finished period with one approved claim; one with a claim still pending; one not over yet.
	exec(`INSERT INTO payroll_payouts (id, tenant_id, user_id, start_date, end_date) VALUES
		('00000000-0000-0000-9b01-00000000000a', $1, $2, '2026-09-28', '2026-10-11'),
		('00000000-0000-0000-9b02-00000000000a', $1, $3, '2026-09-28', '2026-10-11'),
		('00000000-0000-0000-9b03-00000000000a', $1, $2, '2026-10-12', $4),
		('00000000-0000-0000-9b04-00000000000a', $1, $3, '2026-09-14', '2026-09-27')`,
		tenantA, testkit.SellerA, "00000000-0000-0000-0004-00000000000a", future)
	exec(`INSERT INTO payroll_claims (tenant_id, user_id, amount, date, status, payout_id) VALUES
		($1, $2, 15000, '2026-10-01', 'approved', '00000000-0000-0000-9b01-00000000000a'),
		($1, $3, 5000, '2026-10-01', 'pending', '00000000-0000-0000-9b02-00000000000a')`,
		tenantA, testkit.SellerA, "00000000-0000-0000-0004-00000000000a")

	a := testkit.NewAPI(t, pool, "")
	c := &payClient{t: t, a: a, admin: testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))}
	proof := `"paymentProofUrl":"https://supabase.test/storage/v1/object/public/payroll-proofs/` + tenantA + `/1-abc.webp"`
	settle := func(id, body string) int {
		return c.write(http.MethodPost, "/payouts/"+id+"/settle", body, nil)
	}

	for name, w := range map[string]struct {
		id, body string
		want     int
	}{
		"paid without a screenshot": {"9b01", `{"status":"paid"}`, http.StatusBadRequest},
		"another tenant's proof":    {"9b01", `{"status":"paid","paymentProofUrl":"https://supabase.test/storage/v1/object/public/payroll-proofs/00000000-0000-0000-0000-00000000000b/x.webp"}`, http.StatusBadRequest},
		"a claim still pending":     {"9b02", `{"status":"skipped"}`, http.StatusUnprocessableEntity},
		"a period not over":         {"9b03", `{"status":"skipped"}`, http.StatusUnprocessableEntity},
	} {
		if s := settle("00000000-0000-0000-"+w.id+"-00000000000a", w.body); s != w.want {
			t.Errorf("%s: %d, want %d", name, s, w.want)
		}
	}
	if s := settle("00000000-0000-0000-9b01-00000000000a", `{"status":"paid",`+proof+`,"notes":"Thanks!"}`); s != 204 {
		t.Fatalf("pay: %d", s)
	}
	var status, notes, by string
	var sent int64
	if err := pool.QueryRow(ctx, `SELECT status, notes, paid_by::text, total_pay::bigint FROM payroll_payouts WHERE id = '00000000-0000-0000-9b01-00000000000a'`).Scan(&status, &notes, &by, &sent); err != nil {
		t.Fatal(err)
	}
	// Nothing typed: what was sent is the total.
	if status != "paid" || notes != "Thanks!" || by != testkit.AdminA || sent != 15000 {
		t.Errorf("paid payout: %s %q %s %d", status, notes, by, sent)
	}
	// Rounded up: kept, and Finance and the chat card read it.
	if s := settle("00000000-0000-0000-9b04-00000000000a", `{"status":"paid",`+proof+`,"sent":20000}`); s != 204 {
		t.Fatalf("pay rounded up: %d", s)
	}
	if n := count(t, pool, `SELECT payout_pay('00000000-0000-0000-9b04-00000000000a')`); n != 20000 {
		t.Errorf("sent: %d", n)
	}
	// Settling again (another key, a stale tab) is refused: who paid it and the proof stay.
	if s := settle("00000000-0000-0000-9b01-00000000000a", `{"status":"skipped"}`); s != http.StatusUnprocessableEntity {
		t.Errorf("settled twice: %d", s)
	}
	if n := count(t, pool, `SELECT count(*) FROM tenant_activity_logs WHERE type = 'payroll_payout_updated'`); n != 2 {
		t.Errorf("activity: %d", n)
	}

	// Its payment set right (task 108): a new amount keeps the one before; the screenshot stays when left out.
	change := func(id, body string) int {
		return c.write(http.MethodPut, "/payouts/"+id+"/payment", body, nil)
	}
	if s := change("00000000-0000-0000-9b01-00000000000a", `{"sent":56000,"notes":"Rounded up"}`); s != 204 {
		t.Fatalf("change payment: %d", s)
	}
	var before int64
	var proofURL string
	var edited bool
	if err := pool.QueryRow(ctx, `SELECT total_pay::bigint, amount_before::bigint, notes, payment_proof_url, paid_by::text, payment_edited_at IS NOT NULL
		FROM payroll_payouts WHERE id = '00000000-0000-0000-9b01-00000000000a'`).Scan(&sent, &before, &notes, &proofURL, &by, &edited); err != nil {
		t.Fatal(err)
	}
	if sent != 56000 || before != 15000 || notes != "Rounded up" || proofURL == "" || by != testkit.AdminA || !edited {
		t.Errorf("changed payment: sent %d, before %d, %q, proof %q, by %s, edited %v", sent, before, notes, proofURL, by, edited)
	}
	if n := count(t, pool, `SELECT payout_pay('00000000-0000-0000-9b01-00000000000a')`); n != 56000 {
		t.Errorf("Finance reads the new amount: %d", n)
	}
	// VIP hears it, in the week's thread.
	if n := count(t, pool, `SELECT count(*) FROM chat_messages WHERE event_type = 'payout_changed' AND in_thread
		AND body LIKE '%Rp 15.000 → Rp 56.000%'`); n != 1 {
		t.Errorf("changed line in VIP's thread: %d, want 1", n)
	}
	// Changed again: the first amount recorded stays beside it.
	if s := change("00000000-0000-0000-9b01-00000000000a", `{"sent":55000}`); s != 204 {
		t.Fatalf("change again: %d", s)
	}
	if n := count(t, pool, `SELECT amount_before::bigint FROM payroll_payouts WHERE id = '00000000-0000-0000-9b01-00000000000a'`); n != 15000 {
		t.Errorf("first amount kept: %d", n)
	}
	// Only a paid payout; another tenant's screenshot is refused.
	if s := change("00000000-0000-0000-9b09-00000000000a", `{"sent":1000}`); s != http.StatusNotFound {
		t.Errorf("change a payout that isn't there: %d", s)
	}
	if s := change("00000000-0000-0000-9b02-00000000000a", `{"sent":1000}`); s != http.StatusUnprocessableEntity {
		t.Errorf("unpaid payout changed: %d", s)
	}
	if s := change("00000000-0000-0000-9b01-00000000000a", `{"sent":1000,"paymentProofUrl":"https://supabase.test/storage/v1/object/public/payroll-proofs/00000000-0000-0000-0000-00000000000b/x.webp"}`); s != http.StatusBadRequest {
		t.Errorf("another tenant's proof: %d", s)
	}
}
