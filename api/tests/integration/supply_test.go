//go:build integration

package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// supplyKit calls the API as one person in one app.
type supplyKit struct {
	t    *testing.T
	a    *testkit.API
	pool *pgxpool.Pool
	app  string
	who  *http.Cookie
	n    *int
}

func newSupply(t *testing.T) supplyKit {
	pool := testkit.DB(t)
	a := testkit.NewAPI(t, pool, "")
	return supplyKit{t: t, a: a, pool: pool, app: "backoffice", who: testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice")), n: new(int)}
}

func (k supplyKit) as(user, app string) supplyKit {
	k.app, k.who = app, testkit.Session(k.a.SignIn(k.t, user, app))
	return k
}

// raw is the status and the whole answer.
func (k supplyKit) raw(key, method, path, body string) (int, string) {
	k.t.Helper()
	resp := k.a.Send(k.t, method, "/tenants/tenant-a"+path, k.app, body, []string{"Idempotency-Key: " + key}, k.who)
	defer resp.Body.Close()
	var b strings.Builder
	buf := make([]byte, 4096)
	for {
		n, err := resp.Body.Read(buf)
		b.Write(buf[:n])
		if err != nil {
			return resp.StatusCode, b.String()
		}
	}
}

func (k supplyKit) send(method, path, body string, out any) (int, string) {
	k.t.Helper()
	*k.n++
	status, got := k.raw(fmt.Sprintf("supply-%05d", *k.n), method, path, body)
	var e struct{ Code string }
	if status >= 300 {
		_ = json.Unmarshal([]byte(got), &e)
	} else if out != nil {
		if err := json.Unmarshal([]byte(got), out); err != nil {
			k.t.Fatalf("%s %s: %v in %s", method, path, err, got)
		}
	}
	return status, e.Code
}

func (k supplyKit) must(method, path, body string, out any) {
	k.t.Helper()
	if s, c := k.send(method, path, body, out); s >= 300 {
		k.t.Fatalf("%s %s %s: %d %s", method, path, body, s, c)
	}
}

func (k supplyKit) refused(want, method, path, body string) {
	k.t.Helper()
	if s, c := k.send(method, path, body, nil); c != want {
		k.t.Errorf("%s %s %s: %d %q, want %s", method, path, body, s, c, want)
	}
}

func (k supplyKit) item(name string) contract.SupplyItem {
	k.t.Helper()
	var out contract.SupplyOutput
	k.must(http.MethodGet, "/supply", "", &out.Body)
	for _, i := range out.Body.Items {
		if i.Name == name {
			return i
		}
	}
	k.t.Fatalf("no item %s in %+v", name, out.Body.Items)
	return contract.SupplyItem{}
}

func (k supplyKit) left(name string, want int) {
	k.t.Helper()
	if got := k.item(name).Left; got == nil || *got != want {
		k.t.Errorf("%s left: %s, want %v", name, show(got), want)
	}
}

func show[T any](v *T) string {
	if v == nil {
		return "none"
	}
	return fmt.Sprint(*v)
}

func (k supplyKit) add(body string) string {
	k.t.Helper()
	var out contract.SupplyItemOutput
	k.must(http.MethodPost, "/supply/items", body, &out.Body)
	return out.Body.ID
}

func (k supplyKit) buy(body string) contract.SupplyBuyOutput {
	k.t.Helper()
	var out contract.SupplyBuyOutput
	k.must(http.MethodPost, "/supply/entries", body, &out.Body)
	return out
}

func (k supplyKit) check(body string) contract.SupplyCheckOutput {
	k.t.Helper()
	var out contract.SupplyCheckOutput
	k.must(http.MethodPost, "/supply/checks", body, &out.Body)
	return out
}

func (k supplyKit) exec(sql string, args ...any) {
	k.t.Helper()
	execT(k.t, k.pool, sql, args...)
}

// drink is the one product a business sells here, made when first asked for.
func (k supplyKit) drink(tenant string) string {
	k.t.Helper()
	k.exec(`INSERT INTO tenant_products (name, price, tenant_id, status) SELECT 'Drink', 5000, $1::uuid, 'active'
		WHERE NOT EXISTS (SELECT 1 FROM tenant_products WHERE tenant_id = $1::uuid AND name = 'Drink')`, tenant)
	var id string
	if err := k.pool.QueryRow(k.t.Context(), `SELECT id::text FROM tenant_products WHERE tenant_id = $1 AND name = 'Drink'`, tenant).Scan(&id); err != nil {
		k.t.Fatal(err)
	}
	return id
}

// enough says by the recipe how many drinks one of an item is enough for.
func (k supplyKit) enough(tenant, item string, cups int) {
	k.t.Helper()
	k.exec(`INSERT INTO supply_item_products (tenant_id, item_id, product_id) VALUES ($1, $2, $3)`, tenant, item, k.drink(tenant))
	k.exec(`INSERT INTO supply_recipes (tenant_id, groups, updated_by) VALUES ($1, jsonb_build_array(jsonb_build_object('title', 'Drink', 'lines',
			jsonb_build_array(jsonb_build_object('what', 'It', 'holds', $3::int || ' cups', 'items', jsonb_build_array($2::text))))), $4)
		ON CONFLICT (tenant_id) DO UPDATE SET groups = supply_recipes.groups || excluded.groups`, tenant, item, cups, testkit.AdminA)
}

// wib is an hour n days ago.
func wib(daysAgo, hour int) time.Time {
	y, m, d := time.Now().In(domain.WIB).AddDate(0, 0, -daysAgo).Date()
	return time.Date(y, m, d, hour, 0, 0, 0, domain.WIB)
}

func wibDay(daysAgo int) string { return wib(daysAgo, 12).Format(time.DateOnly) }

// sold is a day at a store with its orders: at what time, how many cups; closed at that time, or still open.
func (k supplyKit) sold(storeID string, daysAgo int, closed *time.Time, orders map[time.Time]int) {
	k.t.Helper()
	total := 0
	for _, n := range orders {
		total += n
	}
	var utc *time.Time
	if closed != nil {
		c := closed.UTC()
		utc = &c
	} else {
		// Only closing counts the total.
		total = 0
	}
	var day string
	if err := k.pool.QueryRow(k.t.Context(), `INSERT INTO store_daily_summaries (store_id, tenant_id, opened_by, date, closed_at, total_cups)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id::text`, storeID, tenantA, testkit.SellerA, wibDay(daysAgo), utc, total).Scan(&day); err != nil {
		k.t.Fatal(err)
	}
	for at, n := range orders {
		k.exec(`WITH o AS (INSERT INTO store_orders (store_id, tenant_id, user_id, daily_summary_id, total_amount, created_at)
				VALUES ($1, $2, $3, $4, $5, $6) RETURNING id)
			INSERT INTO store_order_items (order_id, tenant_id, quantity, unit_price, total_price, product_id) SELECT o.id, $2, $7, 5000, $5, $8 FROM o`,
			storeID, tenantA, testkit.SellerA, day, n*5000, at.UTC(), n, k.drink(tenantA))
	}
}

// TestSupplyLeft is the RFC's example: 1.000 cups counted, 20 packs bought, 360 sold: 1.640 left.
func TestSupplyLeft(t *testing.T) {
	k := newSupply(t)
	cups := k.add(`{"name":" Cups ","unit":"pcs"}`)
	k.enough(tenantA, cups, 1)
	k.add(`{"name":"Sugar","unit":"pack","watched":true,"icon":"sugar"}`)
	if got := k.item("Sugar").Icon; got != "sugar" {
		t.Errorf("icon: %q", got)
	}
	k.refused("supply_name_taken", http.MethodPost, "/supply/items", `{"name":"sugar","unit":"box"}`)
	k.refused("supply_bad_item", http.MethodPost, "/supply/items", `{"name":"  ","unit":"pcs"}`)

	// Never counted: only what was bought.
	k.buy(`{"date":"` + wibDay(9) + `","lines":[{"itemId":"` + cups + `","amount":100,"unit":"pieces"}]}`)
	if c := k.item("Cups"); c.Left != nil || c.DaysLeft != nil || c.Bought != 100 || c.Unit != "pcs" {
		t.Errorf("never counted: %+v", c)
	}
	first := k.check(`{"lines":[{"itemId":"` + cups + `","counted":1000}]}`)
	if l := first.Body.Lines[0]; l.Expected != nil {
		t.Errorf("first count: %+v", l)
	}
	k.left("Cups", 1000)

	// Three evenings ago, in the middle of a day.
	k.exec(`UPDATE supply_checks SET at = $1`, wib(3, 20))
	closing := wib(3, 22)
	k.sold(storeACentral, 3, &closing, map[time.Time]int{wib(3, 14): 500, wib(3, 21): 20})
	closing2 := wib(2, 22)
	k.sold(storeACentral, 2, &closing2, map[time.Time]int{wib(2, 14): 150})
	// A store closed for good sold that day too.
	k.sold("00000000-0000-0000-0012-00000000000a", 2, &closing2, map[time.Time]int{wib(2, 15): 50})
	// Another drink takes nothing from it.
	k.exec(`WITH p AS (INSERT INTO tenant_products (name, price, tenant_id, status) VALUES ('Tawar', 4500, $1, 'active') RETURNING id)
		INSERT INTO store_order_items (order_id, tenant_id, quantity, unit_price, total_price, product_id)
		SELECT o.id, $1, 500, 4500, 1, p.id FROM p, store_orders o WHERE o.store_id = $2 AND o.created_at = $3`, tenantA, storeACentral, wib(2, 14).UTC())
	// Left open since: its orders count.
	k.sold(storeACentral, 1, nil, map[time.Time]int{wib(1, 14): 100, wib(1, 15): 40})
	// A test store sells nothing real, a removed order was never sold, another business is not ours.
	k.exec(`INSERT INTO stores (id, tenant_id, name, status) VALUES ('00000000-0000-0000-0019-00000000000a', $1, 'Fake', 'fake')`, tenantA)
	k.sold("00000000-0000-0000-0019-00000000000a", 2, &closing2, map[time.Time]int{wib(2, 16): 999})
	k.sold(storeANorth, 1, nil, map[time.Time]int{wib(1, 16): 77})
	k.exec(`UPDATE store_orders SET deleted_at = now() WHERE store_id = $1`, storeANorth)

	k.buy(`{"date":"` + wibDay(1) + `","lines":[{"itemId":"` + cups + `","amount":1000}]}`)
	k.left("Cups", 1640)
	// A normal day: 520 + 200 + 140 over the three days there have been.
	if c := k.item("Cups"); c.PerWeek != 2006.7 || c.RecipePerWeek != 0 || show(c.DaysLeft) != "5" {
		t.Errorf("a normal week: %v, days left %s", c.PerWeek, show(c.DaysLeft))
	}
	// An order corrected later is followed by itself.
	k.exec(`UPDATE store_order_items SET quantity = 30 WHERE quantity = 40`)
	k.left("Cups", 1650)
	// What runs out first is on top.
	k.check(`{"lines":[{"itemId":"` + cups + `","counted":500}]}`)
	k.left("Cups", 500)
	var out contract.SupplyOutput
	k.must(http.MethodGet, "/supply", "", &out.Body)
	if out.Body.Items[0].Name != "Cups" || !out.Body.CheckDue || out.Body.LastCheck != nil {
		t.Errorf("list: %+v", out.Body)
	}
}

// TestSupplyBuy: many lines at once, new items, no unit but the item's own, all or none; and when the last count saw it.
func TestSupplyBuy(t *testing.T) {
	k := newSupply(t)
	sugar := k.add(`{"name":"Sugar","unit":"pack"}`)
	tea := k.add(`{"name":"Tea","unit":"pack"}`)
	k.check(`{"lines":[{"itemId":"` + sugar + `","counted":10},{"itemId":"` + tea + `","counted":4}]}`)
	k.exec(`UPDATE supply_checks SET at = $1`, wib(2, 9))

	list := `{"lines":[{"itemId":"` + sugar + `","amount":2,"unit":"pak"},{"itemId":"` + tea + `","amount":2,"unit":"kg"},
		{"new":{"name":"Lychee syrup","unit":"bottle"},"amount":3},{"new":{"name":"SUGAR","unit":"pack"},"amount":1}]}`
	var p contract.SupplyBuyOutput
	k.must(http.MethodPost, "/supply/entries/preview", list, &p.Body)
	l := p.Body.Lines
	if show(l[0].Left) != "13" || l[0].Amount != 2 || l[1].Unclear != "unit" || l[2].Name != "Lychee syrup" || l[2].Unit != "bottle" ||
		l[2].ItemID != "" || l[3].ItemID != sugar || l[0].EntryID != "" {
		t.Errorf("preview: %+v", l)
	}
	// Nothing of it was kept, and a line that can't be read refuses them all.
	k.left("Sugar", 10)
	k.refused("supply_bad_unit", http.MethodPost, "/supply/entries", list)
	k.left("Sugar", 10)
	var items contract.SupplyOutput
	k.must(http.MethodGet, "/supply", "", &items.Body)
	if len(items.Body.Items) != 2 {
		t.Errorf("a preview left something behind: %+v", items.Body)
	}
	k.buy(strings.Replace(list, `"unit":"kg"},`, `"unit":"Packs"},`, 1))
	k.left("Sugar", 13)
	k.left("Tea", 6)

	// The same item, amount and day: a warning, not a refusal.
	if l := k.buy(`{"lines":[{"itemId":"` + tea + `","amount":2}]}`).Body.Lines[0]; !l.Same {
		t.Errorf("the same twice: %+v", l)
	}
	// Bought before the count: it was on the shelf, unless said otherwise.
	early := func(day int, more string) contract.SupplyBoughtLine {
		return k.buy(`{"date":"` + wibDay(day) + `","lines":[{"itemId":"` + sugar + `","amount":3` + more + `}]}`).Body.Lines[0]
	}
	if l := early(5, ""); !l.Counted || l.Ask || l.CountedOn != wibDay(2) || *l.Left != 13 {
		t.Errorf("before the count: %+v", l)
	}
	if l := early(6, `,"inCount":false`); l.Counted || *l.Left != 16 {
		t.Errorf("not on the shelf then: %+v", l)
	}
	if l := early(2, ""); !l.Ask || l.Counted {
		t.Errorf("the day of the count: %+v", l)
	}
	k.left("Sugar", 19)
	k.refused("supply_bad_date", http.MethodPost, "/supply/entries", `{"date":"`+wibDay(-1)+`","lines":[{"itemId":"`+sugar+`","amount":1}]}`)
	k.refused("supply_item_not_found", http.MethodPost, "/supply/entries", `{"lines":[{"itemId":"`+tenantA+`","amount":1}]}`)
	k.refused("supply_bad_line", http.MethodPost, "/supply/entries", `{"lines":[{"amount":1}]}`)

	// Changed, moved into the count, removed.
	var list2 contract.SupplyEntriesOutput
	k.must(http.MethodGet, "/supply/entries?limit=1", "", &list2.Body)
	e := list2.Body.Items[0]
	if e.Item != "Sugar" || e.Amount != 3 || e.Counted || e.CountedOn != wibDay(2) || list2.Body.Next == "" {
		t.Errorf("newest first: %+v", list2.Body)
	}
	var one contract.SupplyEntryOutput
	k.must(http.MethodPut, "/supply/entries/"+e.ID, `{"amount":4,"date":"`+e.Date+`"}`, &one.Body)
	if one.Body.Amount != 4 || one.Body.AmountBefore != 3 || one.Body.ChangedBy != "Admin A" {
		t.Errorf("changed: %+v", one.Body)
	}
	k.left("Sugar", 20)
	k.must(http.MethodPut, "/supply/entries/"+e.ID, `{"amount":4,"date":"`+e.Date+`","inCount":true}`, &one.Body)
	if !one.Body.Counted {
		t.Errorf("in the count: %+v", one.Body)
	}
	k.left("Sugar", 16)
	k.must(http.MethodPut, "/supply/entries/"+e.ID, `{"amount":4,"date":"`+wibDay(1)+`"}`, &one.Body)
	k.left("Sugar", 20)
	k.must(http.MethodDelete, "/supply/entries/"+e.ID, "", nil)
	k.left("Sugar", 16)
	k.refused("supply_entry_not_found", http.MethodDelete, "/supply/entries/"+e.ID, "")

	// Once there is something to its name, its unit stays.
	k.refused("supply_unit_locked", http.MethodPut, "/supply/items/"+sugar, `{"name":"Sugar","unit":"box"}`)
	k.refused("supply_name_taken", http.MethodPut, "/supply/items/"+sugar, `{"name":"tea","unit":"pack"}`)
	k.must(http.MethodPut, "/supply/items/"+k.add(`{"name":"Lids","unit":"box"}`), `{"name":"Lids","unit":"pack"}`, nil)
	k.must(http.MethodDelete, "/supply/items/"+sugar, "", nil)
	k.refused("supply_item_not_found", http.MethodDelete, "/supply/items/"+sugar, "")
	// Its name is free again.
	k.add(`{"name":"Sugar","unit":"pack"}`)
}

// TestSupplyChecks: higher or lower is only an adjustment, a count is dated when it was made, one can be
// taken back, and only the whole stock check is this week's.
func TestSupplyChecks(t *testing.T) {
	k := newSupply(t)
	sugar := k.add(`{"name":"Sugar","unit":"pack"}`)
	adjust := func(counted string) string { return `{"lines":[{"itemId":"` + sugar + `","counted":` + counted + `}]}` }
	k.check(adjust("40"))
	k.exec(`UPDATE supply_checks SET at = at - interval '3 hours'`)

	var p contract.SupplyCheckOutput
	k.must(http.MethodPost, "/supply/checks/preview", adjust("34"), &p.Body)
	if l := p.Body.Lines[0]; show(l.Expected) != "40" || l.Counted != 34 || l.CheckID != "" {
		t.Errorf("preview: %+v", l)
	}
	k.left("Sugar", 40)
	k.refused("supply_bad_line", http.MethodPost, "/supply/checks", `{"lines":[{"itemId":"`+sugar+`","counted":1},{"itemId":"`+sugar+`","counted":2}]}`)

	// Counted an hour ago, saved now: what was bought in between adds to it.
	k.buy(`{"lines":[{"itemId":"` + sugar + `","amount":5}]}`)
	ago := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	two := k.check(`{"at":"` + ago + `",` + adjust("34")[1:])
	k.left("Sugar", 39)
	old := time.Now().Add(-25 * time.Hour).UTC().Format(time.RFC3339)
	for _, at := range []string{old, ago, time.Now().Add(time.Hour).UTC().Format(time.RFC3339)} {
		k.refused("supply_check_late", http.MethodPost, "/supply/checks", `{"at":"`+at+`",`+adjust("1")[1:])
	}

	// More than the app thought: no purchase of it.
	k.exec(`UPDATE supply_entries SET at = at - interval '1 minute'`)
	three := k.check(adjust("49"))
	if l := three.Body.Lines[0]; show(l.Expected) != "39" {
		t.Errorf("higher: %+v", l)
	}
	k.left("Sugar", 49)
	if n := count(t, k.pool, `SELECT count(*) FROM supply_entries`); n != 1 {
		t.Errorf("%d purchases, want the one that was bought", n)
	}

	var h contract.SupplyHistoryOutput
	k.must(http.MethodGet, "/supply/history?item="+sugar, "", &h.Body)
	kinds := ""
	for _, l := range h.Body.Items {
		kinds += fmt.Sprintf("%s %v %v; ", l.Kind, l.Amount, l.Latest)
	}
	if kinds != "check 49 true; bought 5 false; check 34 false; check 40 false; " {
		t.Errorf("history: %s", kinds)
	}
	if l := h.Body.Items[2]; show(l.Expected) != "40" || l.CreatedBy != "Admin A" || l.StockCheckID != "" {
		t.Errorf("a count in history: %+v", l)
	}
	// A month at a time, by the day it was bought.
	k.buy(`{"date":"` + wibDay(40) + `","lines":[{"itemId":"` + sugar + `","amount":7}]}`)
	month := wib(40, 12).Format("2006-01")
	var past contract.SupplyHistoryOutput
	k.must(http.MethodGet, "/supply/history?item="+sugar+"&month="+month, "", &past.Body)
	if len(past.Body.Items) != 1 || past.Body.Items[0].Amount != 7 || past.Body.Items[0].Date != wibDay(40) {
		t.Errorf("a month: %+v", past.Body)
	}
	k.must(http.MethodDelete, "/supply/entries/"+past.Body.Items[0].ID, "", nil)

	// Taken back: the one before counts again.
	k.refused("supply_check_not_latest", http.MethodDelete, "/supply/checks/"+two.Body.Lines[0].CheckID, "")
	k.must(http.MethodDelete, "/supply/checks/"+three.Body.Lines[0].CheckID, "", nil)
	k.left("Sugar", 39)
	k.refused("supply_check_not_found", http.MethodDelete, "/supply/checks/"+three.Body.Lines[0].CheckID, "")

	// One item adjusted is not the stock check; all of them is, and it is one thing in the history.
	due := func(want bool) contract.SupplyOutput {
		t.Helper()
		var out contract.SupplyOutput
		k.must(http.MethodGet, "/supply", "", &out.Body)
		if out.Body.CheckDue != want {
			t.Errorf("stock check due: %v, want %v", out.Body.CheckDue, want)
		}
		return out
	}
	due(true)
	lids := k.add(`{"name":"Lids","unit":"pcs"}`)
	k.check(`{"stockCheck":true,"lines":[{"itemId":"` + sugar + `","counted":39},{"itemId":"` + lids + `","counted":3}]}`)
	if last := due(false).Body.LastCheck; last == nil || last.By != "Admin A" {
		t.Errorf("the last stock check: %+v", last)
	}
	k.must(http.MethodGet, "/supply/history", "", &h.Body)
	if a, b := h.Body.Items[0], h.Body.Items[1]; a.StockCheckID == "" || a.StockCheckID != b.StockCheckID || a.Item == b.Item || h.Body.Items[2].StockCheckID != "" {
		t.Errorf("a stock check in history: %+v", h.Body.Items[:3])
	}
	k.exec(`UPDATE supply_stock_checks SET at = at - interval '7 days'`)
	due(true)
}

// TestSupplyLearns: the counts put the recipe right, and the item says when the two are far apart.
func TestSupplyLearns(t *testing.T) {
	k := newSupply(t)
	sugar := k.add(`{"name":"Sugar","unit":"pack"}`)
	k.enough(tenantA, sugar, 20)
	k.exec(`INSERT INTO supply_checks (tenant_id, item_id, counted, at, created_by) VALUES ($1, $2, 100, $3, $4)`, tenantA, sugar, wib(3, 8), testkit.AdminA)
	k.sold(storeACentral, 3, nil, map[time.Time]int{wib(3, 14): 400})
	k.sold(storeACentral, 2, nil, map[time.Time]int{wib(2, 14): 200})
	k.left("Sugar", 70)
	// 40 gone in 400 cups, where the recipe says 20.
	k.exec(`INSERT INTO supply_checks (tenant_id, item_id, counted, expected, at, created_by) VALUES ($1, $2, 60, 80, $3, $4)`, tenantA, sugar, wib(2, 8), testkit.AdminA)
	k.left("Sugar", 40)
	if i := k.item("Sugar"); i.PerWeek != 140 || i.RecipePerWeek != 70 || show(i.DaysLeft) != "2" {
		t.Errorf("what a week uses: %+v", i)
	}
	setLevel(t, k.pool, testkit.SellerA, "center", "member")
	if i := k.as(testkit.SellerA, "center").item("Sugar"); i.RecipePerWeek != 0 || i.PerWeek != 140 {
		t.Errorf("the Tea-Center reads the recipe: %+v", i)
	}
	setLevel(t, k.pool, testkit.SellerA, "backoffice", "member")
	if i := k.as(testkit.SellerA, "backoffice").item("Sugar"); i.RecipePerWeek != 0 || i.PerWeek != 140 {
		t.Errorf("an Office member reads the recipe: %+v", i)
	}
	for _, app := range []string{"backoffice", "center"} {
		var saved contract.SupplyItemOutput
		k.as(testkit.SellerA, app).must(http.MethodPut, "/supply/items/"+sugar, `{"name":"Sugar","unit":"pack"}`, &saved.Body)
		if saved.Body.RecipePerWeek != 0 {
			t.Errorf("saving in %s tells the recipe: %+v", app, saved.Body)
		}
	}
}

// TestSupplyOpen: only full ones are counted, and a count that is right leaves the open one as far as it was.
func TestSupplyOpen(t *testing.T) {
	k := newSupply(t)
	syrup := k.add(`{"name":"Syrup","unit":"bottle"}`)
	k.enough(tenantA, syrup, 100)
	k.check(`{"lines":[{"itemId":"` + syrup + `","counted":3}]}`)
	k.exec(`UPDATE supply_checks SET at = $1`, wib(2, 9))
	k.sold(storeACentral, 1, nil, map[time.Time]int{wib(1, 14): 140})
	k.left("Syrup", 2)

	count := func(n int) {
		t.Helper()
		if l := k.check(fmt.Sprintf(`{"lines":[{"itemId":%q,"counted":%d}]}`, syrup, n)).Body.Lines[0]; l.Counted != n {
			t.Errorf("counted %d: %+v", n, l)
		}
	}
	kept := func(want float64) {
		t.Helper()
		var got float64
		if err := k.pool.QueryRow(t.Context(), `SELECT counted::float8 FROM supply_checks ORDER BY created_at DESC LIMIT 1`).Scan(&got); err != nil || got != want {
			t.Errorf("kept %v, want %v (%v)", got, want, err)
		}
	}
	count(2)
	kept(1.6)
	k.left("Syrup", 2)
	count(0)
	kept(0)
	if i := k.item("Syrup"); i.LastOpen {
		t.Errorf("nothing left, and still one open: %+v", i)
	}

	milk := k.add(`{"name":"Milk","unit":"bottle"}`)
	k.enough(tenantA, milk, 200)
	k.check(`{"lines":[{"itemId":"` + milk + `","counted":1}]}`)
	k.exec(`UPDATE supply_checks SET at = $1 WHERE item_id = $2`, wib(2, 9), milk)
	if i := k.item("Milk"); show(i.Left) != "0" || !i.LastOpen {
		t.Errorf("one open: %+v", i)
	}
}

// TestSupplyCosts: a cost is one spending in Finance, once, and never counted twice.
func TestSupplyCosts(t *testing.T) {
	k := newSupply(t)
	var f contract.FinanceOutput
	k.must(http.MethodGet, "/finance", "", &f.Body)
	cash, bank := f.Body.Places[0].ID, f.Body.Places[1].ID
	balance := func(want int64) {
		t.Helper()
		k.must(http.MethodGet, "/finance", "", &f.Body)
		if got := f.Body.Places[0].Balance; got != want {
			t.Errorf("cash %d, want %d", got, want)
		}
	}
	pocket := func(counted string) string {
		k.must(http.MethodPost, "/finance/checks", `{"places":[{"placeId":"`+cash+`","counted":`+counted+`}]}`, nil)
		var id string
		if err := k.pool.QueryRow(t.Context(), `SELECT id::text FROM finance_checks WHERE deleted_at IS NULL ORDER BY at DESC LIMIT 1`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	pocket("1000000")

	sugar := k.add(`{"name":"Sugar","unit":"pack"}`)
	tea := k.add(`{"name":"Tea","unit":"pack"}`)
	both := `"lines":[{"itemId":"` + sugar + `","amount":5,"price":95000},{"itemId":"` + tea + `","amount":2,"price":60000}]`
	k.refused("supply_bad_cost", http.MethodPost, "/supply/entries", `{"lines":[{"itemId":"`+sugar+`","amount":5}],"cost":{"from":"`+cash+`"}}`)
	k.refused("bad_entry", http.MethodPost, "/supply/entries", `{`+both+`,"cost":{"from":"`+tenantA+`"}}`)
	k.refused("bad_receipt", http.MethodPost, "/supply/entries", `{`+both+`,"cost":{"from":"`+cash+`","photo":"https://elsewhere.test/x.jpg"}}`)
	balance(1000000)

	b := k.buy(`{` + both + `,"cost":{"from":"` + cash + `"}}`)
	if c := b.Body.Cost; c == nil || c.Total != 155000 || c.Prices != 155000 || c.SpendingID == "" || c.Missing != nil {
		t.Fatalf("cost: %+v", c)
	}
	balance(845000)
	var e contract.FinanceEntryOutput
	k.must(http.MethodGet, "/finance/entries/"+b.Body.Cost.SpendingID, "", &e.Body)
	if e.Body.Type != "supply" || e.Body.Note != "Sugar 5 pack, Tea 2 pack" || e.Body.Amount != 155000 {
		t.Errorf("the spending: %+v", e.Body)
	}
	var list contract.SupplyEntriesOutput
	k.must(http.MethodGet, "/supply/entries", "", &list.Body)
	for _, x := range list.Body.Items {
		if x.SpendingID != b.Body.Cost.SpendingID || x.Spending != 155000 || x.SpendingItems != 2 || x.Price == 0 || x.ChangedBy != "" {
			t.Errorf("a purchase with its price: %+v", x)
		}
	}

	// Two purchases in one spending: another total says nothing about either price.
	k.must(http.MethodPut, "/finance/entries/"+b.Body.Cost.SpendingID, `{"date":"`+wibDay(0)+`","amount":156000,"from":"`+cash+`","type":"supply"}`, nil)
	k.must(http.MethodPut, "/finance/entries/"+b.Body.Cost.SpendingID, `{"date":"`+wibDay(0)+`","amount":155000,"from":"`+cash+`","type":"supply"}`, nil)
	k.must(http.MethodGet, "/supply/entries", "", &list.Body)
	if a, b := list.Body.Items[0].Price, list.Body.Items[1].Price; a+b != 155000 || a != 95000 && b != 95000 {
		t.Errorf("their own prices: %d, %d", a, b)
	}

	// Later: the same request twice saves once, another one is refused.
	late := k.buy(`{"lines":[{"itemId":"` + sugar + `","amount":10}]}`).Body.Lines[0].EntryID
	k.must(http.MethodGet, "/supply/entries?noPrice=true", "", &list.Body)
	if len(list.Body.Items) != 1 || list.Body.Items[0].ID != late {
		t.Errorf("without a price: %+v", list.Body.Items)
	}
	cost := `{"entries":[{"id":"` + late + `"}],"total":190000,"from":"` + cash + `"}`
	k.must(http.MethodPost, "/supply/costs/preview", cost, nil)
	balance(845000)
	for range 2 {
		if s, got := k.raw("supply-cost-once", http.MethodPost, "/supply/costs", cost); s != http.StatusOK {
			t.Errorf("the cost: %d %s", s, got)
		}
	}
	balance(655000)
	k.refused("supply_has_cost", http.MethodPost, "/supply/costs", cost)
	var one contract.SupplyEntryOutput
	k.must(http.MethodGet, "/supply/entries/"+late, "", &one.Body)
	if one.Body.Price != 190000 || one.Body.ChangedBy != "Admin A" {
		t.Errorf("the only one has the whole price: %+v", one.Body)
	}

	// It stays a Supply spending; removed there, the stock stays and the price is open again.
	k.refused("supply_entry_type", http.MethodPut, "/finance/entries/"+one.Body.SpendingID, `{"date":"`+wibDay(0)+`","amount":190000,"from":"`+cash+`","type":"rent"}`)
	k.must(http.MethodPut, "/finance/entries/"+one.Body.SpendingID, `{"date":"`+wibDay(0)+`","amount":180000,"from":"`+bank+`","type":"supply"}`, nil)
	k.must(http.MethodGet, "/supply/entries/"+late, "", &one.Body)
	if one.Body.Price != 180000 {
		t.Errorf("put right in Finance, its price follows: %+v", one.Body)
	}
	k.must(http.MethodDelete, "/finance/entries/"+one.Body.SpendingID, "", nil)
	k.must(http.MethodGet, "/supply/entries/"+late, "", &one.Body)
	if one.Body.Amount != 10 {
		t.Errorf("the purchase went with its spending: %+v", one.Body)
	}
	balance(845000)

	// Bought before the pocket was counted 200.000 short: that was it, so it is not taken out again.
	short := pocket("645000")
	var c contract.SupplyCostOutput
	k.must(http.MethodPost, "/supply/costs/preview", cost, &c.Body)
	if m := c.Body.Missing; m == nil || m.CheckID != short || m.Amount != 200000 || c.Body.SpendingID != "" {
		t.Fatalf("missing: %+v", c.Body)
	}
	part := strings.Replace(cost, `"total"`, `"checkId":"`+short+`","total"`, 1)
	k.refused("too_much_explained", http.MethodPost, "/supply/costs", strings.Replace(part, "190000", "210000", 1))
	k.must(http.MethodPost, "/supply/costs", part, nil)
	balance(645000)
	// That count taken back: the sugar was still paid for.
	k.must(http.MethodDelete, "/finance/checks/"+short, "", nil)
	balance(655000)
	k.refused("supply_has_cost", http.MethodPost, "/supply/costs", cost)

	// The purchase removed: its money was still spent.
	k.must(http.MethodDelete, "/supply/entries/"+late, "", nil)
	balance(655000)
}

// TestSupplyAccess: two apps, one stock; the Tea-Center never sees or types what things cost.
func TestSupplyAccess(t *testing.T) {
	k := newSupply(t)
	setLevel(t, k.pool, testkit.SellerA, "center", "member")
	var f contract.FinanceOutput
	k.must(http.MethodGet, "/finance", "", &f.Body)
	cash := f.Body.Places[0].ID
	sugar := k.add(`{"name":"Sugar","unit":"pack"}`)
	k.check(`{"lines":[{"itemId":"` + sugar + `","counted":10}]}`)
	paid := k.buy(`{"lines":[{"itemId":"` + sugar + `","amount":5}],"cost":{"total":95123,"from":"` + cash + `"}}`)
	unpaid := k.buy(`{"lines":[{"itemId":"` + sugar + `","amount":7}]}`).Body.Lines[0].EntryID
	entry := paid.Body.Lines[0].EntryID
	line := `{"lines":[{"itemId":"` + sugar + `","amount":1}]}`
	count := `{"lines":[{"itemId":"` + sugar + `","counted":20}]}`
	change := `{"amount":5,"date":"` + wibDay(0) + `"}`

	guest, center, seller := k.as(testkit.GuestA, "backoffice"), k.as(testkit.SellerA, "center"), k.as(testkit.SellerA, "seller")
	reads := []string{"/supply", "/supply/entries", "/supply/entries/" + entry, "/supply/history", "/supply/history?item=" + sugar}
	writes := [][3]string{
		{http.MethodPost, "/supply/entries/preview", line}, {http.MethodPost, "/supply/entries", line},
		{http.MethodPut, "/supply/entries/" + entry, change},
		{http.MethodPost, "/supply/checks/preview", count}, {http.MethodPost, "/supply/checks", count},
		{http.MethodPost, "/supply/items", `{"name":"Tea","unit":"pack"}`}, {http.MethodPut, "/supply/items/" + sugar, `{"name":"Sugar","unit":"pack"}`},
	}
	for _, path := range reads {
		if s, got := guest.raw("supply-guest-read", http.MethodGet, path, ""); s != http.StatusOK || path != "/supply" && !strings.Contains(got, "95123") {
			t.Errorf("a guest looks at %s: %d %s", path, s, got)
		}
		s, got := center.raw("supply-center-read", http.MethodGet, path, "")
		if s != http.StatusOK {
			t.Errorf("the Tea-Center looks at %s: %d %s", path, s, got)
		}
		for _, word := range []string{"95123", "rice", "pending"} {
			if strings.Contains(got, word) {
				t.Errorf("the Tea-Center reads %q at %s: %s", word, path, got)
			}
		}
		seller.refused("not_allowed", http.MethodGet, path, "")
	}
	for _, w := range writes {
		guest.refused("not_allowed", w[0], w[1], w[2])
		seller.refused("not_allowed", w[0], w[1], w[2])
		*k.n++
		s, got := center.raw(fmt.Sprintf("supply-%05d", *k.n), w[0], w[1], w[2])
		if s >= 300 || strings.Contains(got, "95123") || strings.Contains(got, "pending") {
			t.Errorf("the Tea-Center %s %s: %d %s", w[0], w[1], s, got)
		}
	}
	center.refused("not_allowed", http.MethodGet, "/supply/entries?noPrice=true", "")
	withCost := `{"lines":[{"itemId":"` + sugar + `","amount":1}],"cost":{"total":1000,"from":"` + cash + `"}}`
	cost := `{"entries":[{"id":"` + unpaid + `"}],"total":1000,"from":"` + cash + `"}`
	for _, path := range []string{"/supply/entries", "/supply/entries/preview"} {
		center.refused("not_allowed", http.MethodPost, path, withCost)
	}
	for _, path := range []string{"/supply/costs", "/supply/costs/preview"} {
		center.refused("not_allowed", http.MethodPost, path, cost)
		guest.refused("not_allowed", http.MethodPost, path, cost)
	}
	center.must(http.MethodDelete, "/supply/entries/"+entry, "", nil)

	// Another business has its own.
	other := testkit.Session(k.a.SignIn(t, testkit.SellerB, "seller"))
	resp := k.a.Request(t, http.MethodGet, "/tenants/tenant-a/supply", "center", other)
	if resp.StatusCode < 400 {
		t.Errorf("another business: %d", resp.StatusCode)
	}
}

// TestSupplyFast: the sums stay quick over a year of days.
func TestSupplyFast(t *testing.T) {
	k := newSupply(t)
	for i := range 8 {
		k.enough(tenantA, k.add(fmt.Sprintf(`{"name":"Item %d","unit":"pack"}`, i)), 20)
	}
	k.exec(`INSERT INTO supply_checks (tenant_id, item_id, counted, at, created_by)
		SELECT tenant_id, id, 100000, now() - n * interval '30 days' + random() * interval '1 day', created_by FROM supply_items, generate_series(1, 12) n`)
	k.exec(`INSERT INTO store_daily_summaries (store_id, tenant_id, opened_by, date, closed_at, total_cups)
		SELECT s.id, $1, $2, current_date - n, (current_date - n)::timestamp + interval '15 hours', 150
		FROM generate_series(1, 370) n, stores s WHERE s.tenant_id = $1 AND s.status = 'active'`, tenantA, testkit.SellerA)
	k.exec(`WITH o AS (INSERT INTO store_orders (store_id, tenant_id, user_id, daily_summary_id, total_amount, created_at)
			SELECT d.store_id, d.tenant_id, d.opened_by, d.id, 10000, d.closed_at - n * interval '3 minutes' FROM store_daily_summaries d, generate_series(1, 75) n RETURNING id)
		INSERT INTO store_order_items (order_id, tenant_id, quantity, unit_price, total_price, product_id) SELECT o.id, $1, 2, 5000, 10000, $2 FROM o`, tenantA, k.drink(tenantA))
	k.exec(`ANALYZE store_orders, store_order_items, store_daily_summaries`)
	k.item("Item 0")
	start := time.Now()
	k.item("Item 0")
	if took := time.Since(start); took > 50*time.Millisecond {
		t.Errorf("Supply took %v", took)
	} else {
		t.Logf("Supply took %v", took)
	}
}
