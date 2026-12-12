//go:build integration

package integration

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// TestCorrections: an admin fixes a closed day (task 106): every fix counts the day and the unpaid
// commission again, is logged and said in the store's chat; a deleted order stays in the table.
func TestCorrections(t *testing.T) {
	pool := testkit.DB(t)
	a := testkit.NewAPI(t, pool, "")
	seller := testkit.Session(a.SignIn(t, testkit.SellerA, "seller"))
	admin := testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))
	ctx := t.Context()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO user_store_assignments (user_id, store_id) SELECT $1, $2
		WHERE NOT EXISTS (SELECT 1 FROM user_store_assignments WHERE user_id = $1 AND store_id = $2)`, testkit.SellerA, storeACentral)
	var tea, cake, rate string
	if err := pool.QueryRow(ctx, `INSERT INTO tenant_products (name, price, tenant_id, status) VALUES ('Tea', 5000, $1, 'active') RETURNING id::text`, tenantA).Scan(&tea); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO tenant_products (name, price, tenant_id, status) VALUES ('Cake', 8000, $1, 'active') RETURNING id::text`, tenantA).Scan(&cake); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO payroll_commission_configs (tenant_id, name, slug, rate_per_cup) VALUES ($1, 'Rate', 'SELLER_500', 500) RETURNING id::text`, tenantA).Scan(&rate); err != nil {
		t.Fatal(err)
	}
	exec(`DELETE FROM payroll_user_info WHERE user_id = $1 AND tenant_id = $2`, testkit.SellerA, tenantA)
	exec(`INSERT INTO payroll_user_info (tenant_id, user_id, commission_config_id) VALUES ($1, $2, $3)`, tenantA, testkit.SellerA, rate)

	n := 0
	send := func(who, method, path, body string) (int, []byte) {
		n++
		app, cookie := "seller", seller
		if who == "admin" {
			app, cookie = "backoffice", admin
		}
		resp := a.Send(t, method, path, app, body, []string{fmt.Sprintf("Idempotency-Key: fix-%04d", n)}, cookie)
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, data
	}
	must := func(who, method, path, body string) []byte {
		t.Helper()
		s, b := send(who, method, path, body)
		if s >= 300 {
			t.Fatalf("%s %s: %d %s", method, path, s, b)
		}
		return b
	}
	storePath := "/tenants/tenant-a/stores/" + storeACentral
	must("seller", http.MethodPost, storePath+"/open", `{"openingBalance":10000}`)
	var g contract.StoreGate
	decode(t, a.Request(t, http.MethodGet, storePath+"/gate", "seller", seller), &g)
	order := func(qty int) string {
		var out contract.CreateOrderOutput
		_ = json.Unmarshal(must("seller", http.MethodPost, storePath+"/orders", fmt.Sprintf(`{"items":[{"productId":%q,"quantity":%d,"unitPrice":5000}]}`, tea, qty)), &out.Body)
		return out.Body.ID
	}
	first, second := order(3), order(2)
	must("seller", http.MethodPost, storePath+"/days/"+g.DayID+"/expenses", `{"type":"Ice","amount":2000}`)
	must("seller", http.MethodPost, storePath+"/days/"+g.DayID+"/close", `{"actualCash":33000}`)

	day := func() (sales, orders, cups, expenses, expected, actual, variance int, commission float64) {
		t.Helper()
		if err := pool.QueryRow(ctx, `SELECT d.total_sales, d.total_orders, d.total_cups, d.total_expenses::int, d.expected_cash, d.actual_cash, d.variance,
			(SELECT total_commission::float8 FROM payroll_commissions WHERE daily_summary_id = d.id)
			FROM store_daily_summaries d WHERE d.id = $1`, g.DayID).Scan(&sales, &orders, &cups, &expenses, &expected, &actual, &variance, &commission); err != nil {
			t.Fatal(err)
		}
		return
	}
	check := func(what string, sales, orders, cups, expenses, expected, actual, variance int, commission float64) {
		t.Helper()
		s, o, c, e, x, ac, v, cm := day()
		if s != sales || o != orders || c != cups || e != expenses || x != expected || ac != actual || v != variance || cm != commission {
			t.Errorf("%s: sales %d orders %d cups %d expenses %d expected %d actual %d variance %d commission %v", what, s, o, c, e, x, ac, v, cm)
		}
	}
	check("closed", 25000, 2, 5, 2000, 33000, 33000, 0, 2500)

	fixDay := "/tenants/tenant-a/days/" + g.DayID
	if s, _ := send("seller", http.MethodPatch, fixDay, `{"field":"counted","amount":1,"reason":"counted_wrong"}`); s != 403 {
		t.Errorf("a seller fixing: %d", s)
	}
	if s, b := send("admin", http.MethodPatch, fixDay, `{"field":"counted","amount":1,"reason":"other"}`); s != 400 {
		t.Errorf("something else without a note: %d %s", s, b)
	}
	must("admin", http.MethodPatch, fixDay, `{"field":"counted","amount":32000,"reason":"counted_wrong"}`)
	check("counted", 25000, 2, 5, 2000, 33000, 32000, -1000, 2500)

	must("admin", http.MethodDelete, "/tenants/tenant-a/orders/"+second, `{"reason":"twice"}`)
	check("an order deleted", 15000, 1, 3, 2000, 23000, 32000, 9000, 1500)
	var kept bool
	if err := pool.QueryRow(ctx, `SELECT deleted_at IS NOT NULL AND deleted_by = $2 FROM store_orders WHERE id = $1`, second, testkit.AdminA).Scan(&kept); err != nil || !kept {
		t.Errorf("the deleted order is kept, marked: %v %v", kept, err)
	}
	if s, _ := send("admin", http.MethodDelete, "/tenants/tenant-a/orders/"+second, `{"reason":"twice"}`); s != 404 {
		t.Errorf("deleting it again: %d", s)
	}
	today := time.Now().In(domain.WIB).Format(time.DateOnly)
	var list struct {
		Items []contract.Order `json:"items"`
	}
	decode(t, a.Request(t, http.MethodGet, "/tenants/tenant-a/orders?from="+today+"&to="+today+"&storeId="+storeACentral, "backoffice", admin), &list)
	if len(list.Items) != 1 || list.Items[0].ID != first {
		t.Errorf("orders after a delete: %+v", list.Items)
	}

	var fix contract.OrderFixOutput
	decode(t, a.Request(t, http.MethodGet, "/tenants/tenant-a/orders/"+first, "backoffice", admin), &fix.Body)
	if len(fix.Body.Items) != 1 || fix.Body.Items[0].Quantity != 3 || fix.Body.DayID != g.DayID || len(fix.Body.Products) < 2 {
		t.Errorf("the order to fix: %+v", fix.Body)
	}
	// The kept tea keeps the price it was sold at, the new cake takes today's.
	exec(`UPDATE tenant_products SET price = 6000 WHERE id = $1`, tea)
	must("admin", http.MethodPut, "/tenants/tenant-a/orders/"+first, fmt.Sprintf(`{"items":[{"productId":%q,"quantity":4},{"productId":%q,"quantity":1}],"reason":"wrong_items"}`, tea, cake))
	check("an order changed", 28000, 1, 5, 2000, 36000, 32000, -4000, 2500)

	var expense string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM store_expenses WHERE daily_summary_id = $1`, g.DayID).Scan(&expense); err != nil {
		t.Fatal(err)
	}
	must("admin", http.MethodPatch, "/tenants/tenant-a/expenses/"+expense, `{"type":"Ice","amount":3000,"reason":"wrong_amount"}`)
	must("admin", http.MethodDelete, "/tenants/tenant-a/expenses/"+expense, `{"reason":"other","note":"Paid from home"}`)
	must("admin", http.MethodPost, fixDay+"/expenses", `{"type":"Gas","amount":1000,"reason":"forgot"}`)
	must("admin", http.MethodPatch, fixDay, `{"field":"opening","amount":20000,"reason":"counted_wrong"}`)
	check("expenses and opening", 28000, 1, 5, 1000, 47000, 32000, -15000, 2500)

	// Once the pay is sent, the commission stays as paid.
	exec(`UPDATE payroll_payouts SET status = 'paid' WHERE user_id = $1 AND tenant_id = $2`, testkit.SellerA, tenantA)
	var out contract.FixOutput
	_ = json.Unmarshal(must("admin", http.MethodPut, "/tenants/tenant-a/orders/"+first, fmt.Sprintf(`{"items":[{"productId":%q,"quantity":1}],"reason":"wrong_items"}`, tea)), &out.Body)
	if !out.Body.PaySent {
		t.Error("the answer says the pay was sent")
	}
	check("pay sent", 5000, 1, 1, 1000, 24000, 32000, 8000, 2500)

	var logged, said int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM tenant_activity_logs WHERE daily_summary_id = $1
		AND type IN ('actual_cash_updated', 'expense_created', 'order_deleted', 'order_updated', 'expense_updated', 'expense_deleted', 'opening_balance_updated')
		AND metadata ? 'reason'`, g.DayID).Scan(&logged); err != nil || logged != 8 {
		t.Errorf("fixes logged: %d %v", logged, err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM chat_messages m JOIN chat_channels c ON c.id = m.channel_id
		WHERE c.kind = 'store' AND c.store_id = $1 AND m.event_type = 'day_fixed'`, storeACentral).Scan(&said); err != nil || said != 8 {
		t.Errorf("fixes said in the store's chat: %d %v", said, err)
	}

	exec(`UPDATE store_daily_summaries SET date = date - interval '4 months' WHERE id = $1`, g.DayID)
	if s, _ := send("admin", http.MethodPatch, fixDay, `{"field":"opening","amount":1,"reason":"test"}`); s != 422 {
		t.Errorf("a day too old: %d", s)
	}
}
