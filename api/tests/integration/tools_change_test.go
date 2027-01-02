//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/tools"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// changeKit makes changes through the tools as one person, and looks at the database around each.
type changeKit struct {
	t    *testing.T
	pool *pgxpool.Pool
	s    *tools.Session
	// did is every change saved: "tool action".
	did map[string]bool
}

// one is a query's first value as text; none is "".
func (k *changeKit) one(sql string, args ...any) string {
	k.t.Helper()
	var out *string
	if err := k.pool.QueryRow(k.t.Context(), "SELECT ("+sql+")::text", args...).Scan(&out); err != nil {
		k.t.Fatalf("%s: %v", sql, err)
	}
	if out == nil {
		return ""
	}
	return *out
}

// card is a change's card; what it says it must hold.
func (k *changeKit) card(tool, input string, says ...string) tools.ChangeOutput {
	k.t.Helper()
	out, err := tools.Run(k.t.Context(), k.s, tool, input)
	if err != nil {
		k.t.Fatalf("%s %s: %v", tool, input, err)
	}
	raw, _ := json.Marshal(out)
	c := out.(tools.ChangeOutput)
	for _, want := range says {
		if !strings.Contains(string(raw), want) {
			k.t.Errorf("%s %s: no %s in %s", tool, input, want, raw)
		}
	}
	if c.Title == "" || c.Preview == "" {
		k.t.Errorf("%s %s: %s", tool, input, raw)
	}
	return c
}

// save makes a change: nothing is saved by its card, everything by its confirm, and nothing twice.
// check is a query for a text: before it is not want, after it is.
func (k *changeKit) save(tool, input, check, want string, says ...string) {
	k.t.Helper()
	var in struct{ Action string }
	_ = json.Unmarshal([]byte(input), &in)
	name := tool + " " + in.Action
	c := k.card(tool, input, says...)
	if got := k.one(check); got == want {
		k.t.Errorf("%s: already %q before it was saved", name, got)
	}
	out, err := tools.Confirm(k.t.Context(), k.s, c.Preview)
	if err != nil || !out.Saved || out.Did != c.Title {
		k.t.Fatalf("%s: confirm: %+v %v", name, out, err)
	}
	if got := k.one(check); got != want {
		k.t.Errorf("%s: %q after it, want %q", name, got, want)
	}
	if again, err := tools.Confirm(k.t.Context(), k.s, c.Preview); again.Saved {
		k.t.Errorf("%s: saved twice: %+v %v", name, again, err)
	}
	if got := k.one(check); got != want {
		k.t.Errorf("%s: %q after a second tap, want %q", name, got, want)
	}
	k.did[name] = true
}

// refused is a change that gives no card, and why.
func (k *changeKit) refused(tool, input, why string) {
	k.t.Helper()
	if out, err := tools.Run(k.t.Context(), k.s, tool, input); err == nil || !strings.Contains(err.Error(), why) {
		k.t.Errorf("%s %s: %v %+v, want %q", tool, input, err, out, why)
	}
}

// TestToolsChanges saves every change a tool can make once, and fails when one is not tried here.
func TestToolsChanges(t *testing.T) {
	copied := 0
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/object/copy") {
			copied++
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(storage.Close)
	pool := testkit.DB(t)
	execT(t, pool, `UPDATE tenants SET owner_id = $1 WHERE id = $2`, testkit.AdminA, tenantA)
	for app, level := range map[string]string{"backoffice": "admin", "chat": "admin", "seller": "member"} {
		setLevel(t, pool, testkit.AdminA, app, level)
	}
	for _, app := range []string{"seller", "chat"} {
		setLevel(t, pool, testkit.SellerA, app, "member")
	}
	const newcomer = "00000000-0000-0000-0009-00000000000a"
	execT(t, pool, `INSERT INTO auth.users (id, email) VALUES ($1::uuid, 'new@new.test')`, newcomer)
	execT(t, pool, `INSERT INTO users (id, email, full_name, role, status) VALUES ($1::uuid, 'new@new.test', 'Newcomer', 'USER', 'pending')`, newcomer)
	var tea, cake, rate string
	for _, x := range []struct {
		out *string
		sql string
	}{
		{&tea, `INSERT INTO tenant_products (name, price, tenant_id, status) VALUES ('Tea', 5000, $1, 'active') RETURNING id::text`},
		{&cake, `INSERT INTO tenant_products (name, price, tenant_id, status) VALUES ('Cake', 8000, $1, 'active') RETURNING id::text`},
		{&rate, `INSERT INTO payroll_commission_configs (tenant_id, name, slug, rate_per_cup) VALUES ($1, 'Rate', 'SELLER_500', 500) RETURNING id::text`},
	} {
		if err := pool.QueryRow(t.Context(), x.sql, tenantA).Scan(x.out); err != nil {
			t.Fatal(err)
		}
	}
	execT(t, pool, `INSERT INTO payroll_user_info (tenant_id, user_id, commission_config_id) VALUES ($1, $2, $3)`, tenantA, testkit.SellerA, rate)

	a := testkit.NewAPIWith(t, pool, testkit.Options{StorageURL: storage.URL})
	seller, code := testkit.Session(a.SignIn(t, testkit.SellerA, "seller")), testkit.Session(a.SignIn(t, newcomer, "seller"))
	n := 0
	sell := func(method, path, body string, out any) {
		t.Helper()
		n++
		resp := a.Send(t, method, "/tenants/tenant-a"+path, "seller", body, []string{fmt.Sprintf("Idempotency-Key: change-%04d", n)}, seller)
		if resp.StatusCode >= 300 {
			t.Fatalf("%s %s: %d", method, path, resp.StatusCode)
		}
		if out != nil {
			_ = json.NewDecoder(resp.Body).Decode(out)
		}
	}
	// A closed day with two orders and an expense.
	store := "/stores/" + storeACentral
	sell(http.MethodPost, store+"/open", `{"openingBalance":10000}`, nil)
	var g contract.StoreGate
	sell(http.MethodGet, store+"/gate", "", &g)
	var first, second contract.CreateOrderOutput
	sell(http.MethodPost, store+"/orders", `{"items":[{"productId":"`+tea+`","quantity":3,"unitPrice":5000}]}`, &first.Body)
	sell(http.MethodPost, store+"/orders", `{"items":[{"productId":"`+tea+`","quantity":2,"unitPrice":5000}]}`, &second.Body)
	sell(http.MethodPost, store+"/days/"+g.DayID+"/expenses", `{"type":"Ice","amount":2000}`, nil)
	sell(http.MethodPost, store+"/days/"+g.DayID+"/close", `{"actualCash":33000}`, nil)

	k := &changeKit{t: t, pool: pool, s: turnSession(t, a, pool, testkit.AdminA, "backoffice"), did: map[string]bool{}}
	k.s.Photos = []string{tenantA + "/assistant/" + testkit.AdminA + "/1.webp"}

	// --- a store's day ---
	const day = `(SELECT %s FROM store_daily_summaries WHERE store_id = '` + storeACentral + `')`
	k.save("change_day", `{"action":"opening","store":"A Central","amount":12000,"note":"typed wrong"}`, fmt.Sprintf(day, "opening_balance::int"), "12000", `"was":"Rp 10.000"`, `"now":"Rp 12.000"`)
	k.save("change_day", `{"action":"counted","store":"A Central","amount":32000,"note":"counted again"}`, fmt.Sprintf(day, "actual_cash::int"), "32000")
	k.save("change_day", `{"action":"add_expense","store":"A Central","type":"Straws","amount":3000,"note":"forgot it"}`, `SELECT count(*) FROM store_expenses WHERE type = 'Straws'`, "1")
	straws := k.one(`SELECT id FROM store_expenses WHERE type = 'Straws'`)
	k.save("change_day", `{"action":"change_expense","store":"A Central","expense":"`+straws+`","amount":4000,"note":"it was 4"}`, `SELECT amount::int FROM store_expenses WHERE type = 'Straws'`, "4000")
	k.save("change_day", `{"action":"remove_expense","store":"A Central","expense":"`+straws+`","note":"not ours"}`, `SELECT deleted_at IS NOT NULL FROM store_expenses WHERE type = 'Straws'`, "true", `"button":"delete"`)
	k.save("change_day", `{"action":"change_order","order":"`+first.Body.ID+`","items":[{"product":"Tea","quantity":1},{"product":"Cake","quantity":1}],"note":"wrong amount"}`, `SELECT total_amount::int FROM store_orders WHERE id = '`+first.Body.ID+`'`, "13000", `"label":"Total"`)
	k.save("change_day", `{"action":"remove_order","order":"`+second.Body.ID+`","note":"twice"}`, `SELECT deleted_at IS NOT NULL FROM store_orders WHERE id = '`+second.Body.ID+`'`, "true")
	k.refused("change_day", `{"action":"opening","store":"A Central","amount":1}`, "what happened")
	// A forgotten amount is asked, never saved as 0.
	k.refused("change_day", `{"action":"opening","store":"A Central","note":"typed wrong"}`, "how much should it be")
	k.refused("change_day", `{"action":"opening","store":"A Central","amount":12000,"note":"again"}`, "nothing would change")

	// --- tasks ---
	const task = `SELECT %s FROM tasks WHERE title LIKE 'Buy%%' ORDER BY created_at DESC LIMIT 1`
	k.save("change_tasks", `{"action":"add","title":"Buy ice","store":"A Central"}`, `SELECT count(*) FROM tasks WHERE title = 'Buy ice'`, "1", `"now":"A Central"`)
	ice := k.one(fmt.Sprintf(task, "id"))
	k.save("change_tasks", `{"action":"tick","task":"`+ice+`"}`, `SELECT count(*) FROM task_ticks`, "1")
	k.save("change_tasks", `{"action":"untick","task":"`+ice+`"}`, `SELECT count(*) FROM task_ticks`, "0")
	k.save("change_tasks", `{"action":"change","task":"`+ice+`","title":"Buy more ice","person":"Seller A","days":["mon","thu"],"at":"07:00"}`,
		fmt.Sprintf(task, "title || ' ' || repeat || ' ' || weekdays"), "Buy more ice weekly 9", `"now":"Every Mon, Thu"`, `"was":"A Central"`)
	k.save("change_tasks", `{"action":"delete","task":"`+ice+`"}`, fmt.Sprintf(task, "deleted_at IS NOT NULL"), "true")
	k.refused("change_tasks", `{"action":"add","title":"Clean"}`, "who is it for")

	// --- Finance ---
	const money = `SELECT %s FROM finance_entries WHERE check_id IS NULL AND deleted_at IS NULL ORDER BY created_at DESC LIMIT 1`
	entries := `SELECT count(*) FROM finance_entries WHERE check_id IS NULL AND deleted_at IS NULL`
	k.save("change_money", `{"action":"spend","amount":150000,"type":"rent","from":"cash","photo":1}`, entries, "1", `"now":"Rent"`, `"now":"Cash"`)
	rent := k.one(fmt.Sprintf(money, "id"))
	if k.one(fmt.Sprintf(money, "photo_path IS NOT NULL")) != "true" || copied != 1 {
		t.Errorf("the receipt was not kept once: %d copies", copied)
	}
	k.save("change_money", `{"action":"move","amount":50000,"from":"cash","to":"bank"}`, entries, "2")
	k.save("change_money", `{"action":"money_in","amount":70000,"type":"owner","to":"cash"}`, entries, "3")
	k.save("change_money", `{"action":"change","id":"`+rent+`","amount":160000,"note":"with the water"}`, `SELECT amount::int || note FROM finance_entries WHERE id = '`+rent+`'`, "160000with the water", `"was":"Rp 150.000"`)
	k.save("change_money", `{"action":"delete","id":"`+rent+`"}`, entries, "2")
	k.save("change_money", `{"action":"count","counts":[{"pocket":"cash","counted":500000}]}`, `SELECT count(*) FROM finance_checks`, "1", "first count")
	k.save("change_money", `{"action":"delete_count","id":"`+k.one(`SELECT id FROM finance_checks`)+`"}`, `SELECT deleted_at IS NOT NULL FROM finance_checks`, "true")
	k.save("change_money", `{"action":"rename_pocket","from":"bank","name":"BCA"}`, `SELECT name FROM finance_places WHERE kind = 'bank'`, "BCA")
	k.refused("change_money", `{"action":"spend","amount":150000,"type":"rent"}`, "paid from")
	k.refused("change_money", `{"action":"count","counts":[{"pocket":"cash"}]}`, "counted in line 1")
	k.refused("check", `{"lines":[{"item":"White sugar","unit":"pack","counted":9},{"item":"Lemon"}]}`, "in line 2")

	// --- Supply ---
	k.save("change_stock", `{"action":"add_item","item":"Sugar","unit":"pack","goesIn":["Tea"]}`, `SELECT count(*) FROM supply_items WHERE name = 'Sugar' AND watched`, "1", `"now":"Tea"`, `"Tell VIP when it's low","now":"Yes"`)
	k.card("change_stock", `{"action":"add_item","item":"Lids","unit":"pcs","tellVip":"no"}`, `"Tell VIP when it's low","now":"No"`)
	k.save("change_stock", `{"action":"change_item","item":"Sugar","name":"White sugar","tellVip":"yes","goesIn":["every"]}`, `SELECT i.name || i.watched || (SELECT count(*) FROM supply_item_products p WHERE p.item_id = i.id) FROM supply_items i`, "White sugartrue2")
	buy, err := tools.Run(t.Context(), k.s, "buy", `{"lines":[{"item":"White sugar","unit":"pack","amount":5}]}`)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(buy)
	var bought struct{ Preview string }
	_ = json.Unmarshal(raw, &bought)
	if _, err := tools.Confirm(t.Context(), k.s, bought.Preview); err != nil {
		t.Fatal(err)
	}
	purchase := k.one(`SELECT id FROM supply_entries`)
	k.save("change_stock", `{"action":"change_purchase","id":"`+purchase+`","amount":4}`, `SELECT amount::int FROM supply_entries`, "4", `"was":"5 packs"`)
	k.save("change_stock", `{"action":"delete_purchase","id":"`+purchase+`"}`, `SELECT deleted_at IS NOT NULL FROM supply_entries`, "true")
	count, err := tools.Run(t.Context(), k.s, "check", `{"lines":[{"item":"White sugar","unit":"pack","counted":9}]}`)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ = json.Marshal(count)
	_ = json.Unmarshal(raw, &bought)
	if _, err := tools.Confirm(t.Context(), k.s, bought.Preview); err != nil {
		t.Fatal(err)
	}
	k.save("change_stock", `{"action":"delete_count","item":"White sugar","id":"`+k.one(`SELECT id FROM supply_checks`)+`"}`, `SELECT deleted_at IS NOT NULL FROM supply_checks`, "true")
	k.save("change_stock", `{"action":"low_days","days":5}`, `SELECT low_days FROM supply_settings`, "5", `"now":"5 days"`)

	// --- the recipe ---
	recipe := `SELECT groups FROM supply_recipes`
	lines := `SELECT string_agg(g->>'title' || ':' || coalesce((SELECT string_agg(l->>'what' || ' ' || coalesce(l->>'amount', ''), ',') FROM jsonb_array_elements(g->'lines') l), ''), ';') FROM supply_recipes, jsonb_array_elements(groups) g`
	k.save("change_recipe", `{"action":"add_group","group":"Base"}`, lines, "Base:")
	k.save("change_recipe", `{"action":"add_line","group":"Base","what":"Sugar","amount":"40 g","holds":"1 kg","items":["White sugar"]}`, lines, "Base:Sugar 40 g")
	k.save("change_recipe", `{"action":"change_line","group":"Base","line":"Sugar","amount":"about 40 g"}`, lines, "Base:Sugar about 40 g", `"was":"40 g"`)
	k.save("change_recipe", `{"action":"rename_group","group":"Base","title":"Every cup"}`, lines, "Every cup:Sugar about 40 g")
	k.save("change_recipe", `{"action":"remove_line","group":"Every cup","line":"Sugar"}`, lines, "Every cup:")
	k.save("change_recipe", `{"action":"remove_group","group":"Every cup"}`, recipe, "[]")
	k.save("change_stock", `{"action":"delete_item","item":"White sugar"}`, `SELECT deleted_at IS NOT NULL FROM supply_items`, "true")

	// --- products ---
	const product = `SELECT %s FROM tenant_products WHERE name LIKE '%%emon tea'`
	k.save("change_products", `{"action":"add","product":"Lemon tea","price":7000}`, fmt.Sprintf(product, "price::int"), "7000")
	k.save("change_products", `{"action":"change","product":"Lemon tea","name":"Big lemon tea","price":8000}`, fmt.Sprintf(product, "name || price::int"), "Big lemon tea8000", "the new price at once")
	k.save("change_products", `{"action":"stop_selling","product":"Big lemon tea"}`, fmt.Sprintf(product, "status"), "inactive")
	k.save("change_products", `{"action":"sell_again","product":"Big lemon tea"}`, fmt.Sprintf(product, "status"), "active")

	// --- stores ---
	const place = `SELECT %s FROM stores WHERE name LIKE 'A South%%'`
	k.save("change_stores", `{"action":"add","store":"A South","opens":"08:00","closes":"20:00"}`, fmt.Sprintf(place, "status"), "active")
	k.save("change_stores", `{"action":"change","store":"A South","name":"A South 2","status":"fake"}`, fmt.Sprintf(place, "name || status"), "A South 2fake", `"now":"Demo"`)
	k.refused("change_stores", `{"action":"change","store":"A South 2","name":"`+strings.Repeat("z", 300)+`"}`, "expected length <= 40")
	k.refused("change_money", `{"action":"spend","amount":1000000001,"type":"utilities","from":"cash"}`, "expected number <= 1e+09")
	// A person with a store's name: the card says which one it is about, and a tagged person is never a store.
	execT(t, pool, `UPDATE users SET full_name = 'A South 2' WHERE id = $1`, testkit.GuestA)
	rename := `{"action":"change","store":"A South 2","name":"A South 3"}`
	k.card("change_stores", rename, "Rename a store", "about the store, not them")
	k.s.Tagged = []tools.Tag{{ID: testkit.GuestA, Name: "A South 2"}}
	k.refused("change_stores", rename, "tagged as a person")
	k.card("change_people", `{"action":"details","person":"A South 2","name":"Guest A"}`, "Rename a person")
	k.s.Tagged = nil
	execT(t, pool, `UPDATE users SET full_name = 'Guest A' WHERE id = $1`, testkit.GuestA)
	k.save("change_stores", `{"action":"delete","store":"A South 2"}`, fmt.Sprintf(place, "status"), "inactive", "nobody can bring it back")

	// --- people ---
	level := func(user, app string) string {
		return `SELECT access FROM user_app_access WHERE user_id = '` + user + `' AND app = '` + app + `'`
	}
	k.save("change_people", `{"action":"access","person":"Seller A","office":"guest","removeStores":["A North"]}`, level(testkit.SellerA, "backoffice"), "guest", `"label":"Office"`, `"now":"Guest"`)
	k.save("change_people", `{"action":"notifications","person":"Seller A","app":"seller","on":"no"}`, `SELECT count(*) FROM push_off`, "1")
	k.save("change_people", `{"action":"details","person":"Seller A","name":"Seller Ayu"}`, `SELECT full_name FROM users WHERE id = '`+testkit.SellerA+`'`, "Seller Ayu")
	k.save("change_people", `{"action":"details","person":"Seller Ayu","name":"Seller A"}`, `SELECT full_name FROM users WHERE id = '`+testkit.SellerA+`'`, "Seller A")
	phones := `SELECT count(*) FROM sessions WHERE user_id = '` + testkit.SellerA + `'`
	k.save("change_people", `{"action":"end_session","person":"Seller A","session":"`+k.one(`SELECT id FROM sessions WHERE user_id = '`+testkit.SellerA+`' LIMIT 1`)+`"}`, phones, "0")
	a.SignIn(t, testkit.SellerA, "seller")
	k.save("change_people", `{"action":"log_out","person":"Seller A"}`, phones, "0")
	active := `SELECT status FROM user_tenant_assignments WHERE tenant_id = '` + tenantA + `' AND user_id = '` + testkit.GuestA + `'`
	k.save("change_people", `{"action":"turn_off","person":"Guest A"}`, active, "inactive", `"button":"delete"`)
	k.save("change_people", `{"action":"turn_on","person":"Guest A","seller":"member","addStores":["every"]}`, active, "active", `"now":"A Central, A North"`)
	var join contract.JoinCode
	resp := a.Request(t, http.MethodGet, "/join-code", "seller", code)
	_ = json.NewDecoder(resp.Body).Decode(&join)
	k.refused("change_people", `{"action":"let_in","code":"`+join.Code+`"}`, "what may they use")
	k.save("change_people", `{"action":"let_in","code":"`+join.Code+`","seller":"member","addStores":["A Central"]}`, level(newcomer, "seller"), "member", `"now":"Newcomer"`)

	// --- pay ---
	k.save("change_pay", `{"action":"add_commission_type","type":"Senior","rate":700}`, `SELECT rate_per_cup::int FROM payroll_commission_configs WHERE name = 'Senior'`, "700")
	k.save("change_pay", `{"action":"change_commission_type","type":"Senior","rate":800}`, `SELECT rate_per_cup::int FROM payroll_commission_configs WHERE name = 'Senior'`, "800")
	k.save("change_pay", `{"action":"person_commission","person":"Seller A","type":"Senior"}`, `SELECT c.name FROM payroll_user_info i JOIN payroll_commission_configs c ON c.id = i.commission_config_id WHERE i.user_id = '`+testkit.SellerA+`'`, "Senior", `"was":"Rate, Rp 500/cup"`)
	k.save("change_pay", `{"action":"add_claim_type","type":"Meals","amount":15000,"every":"daily"}`, `SELECT amount::int FROM payroll_claim_configs WHERE name = 'Meals'`, "15000")
	k.save("change_pay", `{"action":"change_claim_type","type":"Meals","name":"Lunch"}`, `SELECT name FROM payroll_claim_configs`, "Lunch")
	may := `SELECT count(*) FROM payroll_user_claim_assignments`
	k.save("change_pay", `{"action":"claim_people","type":"Lunch","add":["Seller A"]}`, may, "1")
	k.save("change_pay", `{"action":"person_claims","person":"Admin A","add":["Lunch"]}`, may, "2")
	k.save("change_claims", `{"action":"add","type":"Lunch","note":"noodles","photo":1}`, `SELECT count(*) FROM payroll_claims WHERE user_id = '`+testkit.AdminA+`'`, "1", `"now":"Rp 15.000"`)
	k.save("change_pay", `{"action":"decide_commission","person":"Seller A","id":"`+k.one(`SELECT id FROM payroll_commissions`)+`","status":"approved"}`, `SELECT status FROM payroll_commissions`, "approved")
	claim := k.one(`SELECT id FROM payroll_claims`)
	k.save("change_pay", `{"action":"decide_claim","person":"Admin A","id":"`+claim+`","status":"rejected"}`, `SELECT status FROM payroll_claims`, "rejected")
	// Pay is sent once its period is over: the one before.
	start, _, _ := domain.PayWindow(time.Now().In(domain.WIB), "bi_weekly")
	start, end, _ := domain.PayWindow(start.AddDate(0, 0, -1), "bi_weekly")
	for _, user := range []string{testkit.SellerA, testkit.AdminA} {
		execT(t, pool, `INSERT INTO payroll_payouts (tenant_id, user_id, status, start_date, end_date) VALUES ($1, $2, 'pending', $3, $4)`, tenantA, user, start.Format(time.DateOnly), end.Format(time.DateOnly))
	}
	execT(t, pool, `INSERT INTO payroll_claims (tenant_id, user_id, amount, date, status, payout_id) SELECT $1, user_id, 20000, $3::date, 'approved', id FROM payroll_payouts WHERE user_id = $2 AND start_date = $3::date`, tenantA, testkit.SellerA, start.Format(time.DateOnly))
	paid := func(user string) string {
		return `SELECT status || total_pay::int FROM payroll_payouts WHERE user_id = '` + user + `' AND start_date = '` + start.Format(time.DateOnly) + `'`
	}
	k.refused("change_pay", `{"action":"paid","person":"Seller A","period":"last_pay_period"}`, "photo of the transfer")
	k.save("change_pay", `{"action":"paid","person":"Seller A","period":"last_pay_period","photo":1}`, paid(testkit.SellerA), "paid20000", `"now":"Rp 20.000"`, "does not send money")
	k.save("change_pay", `{"action":"change_payment","person":"Seller A","period":"last_pay_period","amount":1234,"note":"rounded"}`, `SELECT notes FROM payroll_payouts WHERE status = 'paid'`, "rounded", `"now":"Rp 1.234"`)
	k.save("change_pay", `{"action":"skip","person":"Admin A","period":"last_pay_period"}`, paid(testkit.AdminA), "skipped0")
	k.save("change_pay", `{"action":"schedule","every":"weekly"}`, `SELECT pay_frequency FROM tenants WHERE id = '`+tenantA+`'`, "weekly")

	// --- chat ---
	k.save("change_chat", `{"action":"new_group","chat":"Kitchen","add":["Admin A"]}`, `SELECT name FROM chat_channels WHERE kind = 'group'`, "Kitchen")
	k.save("change_chat", `{"action":"rename_group","chat":"Kitchen","name":"Tea kitchen"}`, `SELECT name FROM chat_channels WHERE kind = 'group'`, "Tea kitchen")
	members := `SELECT count(*) FROM chat_channel_members`
	k.save("change_chat", `{"action":"group_people","chat":"Tea kitchen","add":["Seller A"]}`, members, "2")
	k.save("change_people", `{"action":"groups","person":"Seller A","removeGroups":["Tea kitchen"]}`, members, "1")
	post := func(text string) string {
		t.Helper()
		out, err := tools.Run(t.Context(), k.s, "post", `{"channel":"Tea kitchen","message":"`+text+`"}`)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(out)
		_ = json.Unmarshal(raw, &bought)
		if _, err := tools.Confirm(t.Context(), k.s, bought.Preview); err != nil {
			t.Fatal(err)
		}
		return k.one(`SELECT id FROM chat_messages WHERE body = '` + text + `'`)
	}
	hello := post("hello")
	about := `"chat":"Tea kitchen","message":"` + hello + `"`
	k.save("change_chat", `{"action":"edit",`+about+`,"text":"hello all"}`, `SELECT body FROM chat_messages WHERE id = '`+hello+`'`, "hello all")
	k.save("change_chat", `{"action":"reply",`+about+`,"text":"and more"}`, `SELECT count(*) FROM chat_messages WHERE thread_root_id = '`+hello+`'`, "1")
	k.save("change_chat", `{"action":"react",`+about+`,"emoji":"👍"}`, `SELECT count(*) FROM chat_message_reactions`, "1")
	k.save("change_chat", `{"action":"unreact",`+about+`,"emoji":"👍"}`, `SELECT count(*) FROM chat_message_reactions`, "0")
	k.save("change_chat", `{"action":"delete",`+about+`}`, `SELECT deleted_at IS NOT NULL FROM chat_messages WHERE id = '`+hello+`'`, "true")
	k.save("change_chat", `{"action":"archive_group","chat":"Tea kitchen"}`, `SELECT archived_at IS NOT NULL FROM chat_channels WHERE kind = 'group'`, "true")
	k.save("change_chat", `{"action":"bring_back_group","chat":"Tea kitchen"}`, `SELECT archived_at IS NOT NULL FROM chat_channels WHERE kind = 'group'`, "false")
	execT(t, pool, `DELETE FROM user_store_assignments WHERE user_id = $1`, testkit.AdminA)
	k.save("change_chat", `{"action":"follow","chat":"A North"}`, `SELECT count(*) FROM chat_reads WHERE followed_at IS NOT NULL`, "1")
	k.save("change_chat", `{"action":"unfollow","chat":"A North"}`, `SELECT count(*) FROM chat_reads WHERE followed_at IS NOT NULL`, "0")
	post("one more")
	k.save("change_chat", `{"action":"clear","chat":"Tea kitchen"}`, `SELECT cleared_at IS NOT NULL FROM chat_channels WHERE kind = 'group'`, "true", "Every message goes")

	for _, tool := range tools.All() {
		for _, action := range slices.Sorted(maps.Keys(tool.Actions)) {
			if !k.did[tool.Name+" "+action] {
				t.Errorf("%s %s: never tried here", tool.Name, action)
			}
		}
	}
}

// TestToolsChangeGuards: what must stop a card before it saves: something changed since, someone else's
// tap, an access taken away, and anyone who may not.
func TestToolsChangeGuards(t *testing.T) {
	pool := testkit.DB(t)
	a := testkit.NewAPI(t, pool, "")
	ctx := context.Background()
	setLevel(t, pool, testkit.SellerA, "seller", "member")
	k := &changeKit{t: t, pool: pool, s: turnSession(t, a, pool, testkit.AdminA, "backoffice"), did: map[string]bool{}}
	k.save("change_tasks", `{"action":"add","title":"Wash","store":"A Central"}`, `SELECT count(*) FROM tasks`, "1")
	task := k.one(`SELECT id FROM tasks`)

	// It changed between the card and the tap: nothing is saved over it.
	rename := k.card("change_tasks", `{"action":"change","task":"`+task+`","title":"Wash all"}`)
	execT(t, pool, `UPDATE tasks SET title = 'Dry' WHERE id = $1`, task)
	if out, err := tools.Confirm(ctx, k.s, rename.Preview); err == nil || out.Saved || k.one(`SELECT title FROM tasks`) != "Dry" {
		t.Errorf("saved over a newer change: %+v %v", out, err)
	}

	// Two taps at once save once.
	add := k.card("change_tasks", `{"action":"add","title":"Twice","store":"A Central"}`)
	done := make(chan error, 4)
	for range 4 {
		go func() {
			_, err := tools.Confirm(ctx, k.s, add.Preview)
			done <- err
		}()
	}
	for range 4 {
		if err := <-done; err != nil {
			t.Errorf("a double tap: %v", err)
		}
	}
	if n := k.one(`SELECT count(*) FROM tasks WHERE title = 'Twice'`); n != "1" {
		t.Errorf("four taps made %s tasks", n)
	}

	// Someone else's card, and one whose person lost their access.
	mine := k.card("change_tasks", `{"action":"add","title":"Mine","store":"A Central"}`)
	setLevel(t, pool, testkit.SellerA, "backoffice", "member")
	member := turnSession(t, a, pool, testkit.SellerA, "backoffice")
	if out, err := tools.Confirm(ctx, member, mine.Preview); err == nil || out.Saved {
		t.Errorf("someone else saved it: %+v", out)
	}
	theirs := (&changeKit{t: t, pool: pool, s: member}).card("change_tasks", `{"action":"add","title":"Theirs","store":"A Central"}`)
	setLevel(t, pool, testkit.SellerA, "backoffice", "guest")
	if out, err := tools.Confirm(ctx, turnSession(t, a, pool, testkit.SellerA, "backoffice"), theirs.Preview); err == nil || out.Saved {
		t.Errorf("saved without the access: %+v", out)
	}
	if n := k.one(`SELECT count(*) FROM tasks WHERE title IN ('Mine', 'Theirs')`); n != "0" {
		t.Errorf("%s of them saved", n)
	}

	// Each action asks its own level: a member runs the shop, a guest only ticks, a seller too.
	try := func(s *tools.Session, tool, action string) string {
		_, err := tools.Run(ctx, s, tool, `{"action":"`+action+`"}`)
		if err == nil {
			return ""
		}
		return err.Error()
	}
	setLevel(t, pool, testkit.SellerA, "backoffice", "member")
	member = turnSession(t, a, pool, testkit.SellerA, "backoffice")
	execT(t, pool, `DELETE FROM user_app_access WHERE user_id = $1 AND app = 'backoffice'`, testkit.SellerA)
	who := map[string]*tools.Session{"seller": turnSession(t, a, pool, testkit.SellerA, "seller"), "guest": turnSession(t, a, pool, testkit.GuestA, "backoffice")}
	setLevel(t, pool, testkit.SellerA, "backoffice", "member")
	who["member"] = member
	for _, c := range []struct {
		tool, action string
		may          []string
	}{
		{"change_tasks", "tick", []string{"seller", "guest", "member"}},
		{"change_tasks", "add", []string{"member"}},
		{"change_tasks", "delete", []string{"member"}},
		{"change_day", "opening", []string{"member"}},
		{"change_money", "spend", []string{"member"}},
		{"change_stock", "add_item", []string{"member"}},
		{"change_stock", "low_days", nil},
		{"change_recipe", "add_group", []string{"member"}},
		{"change_pay", "paid", nil},
		{"change_products", "add", nil},
		{"change_stores", "delete", nil},
		{"change_people", "access", nil},
		{"change_chat", "new_group", nil},
	} {
		for name, s := range who {
			got := try(s, c.tool, c.action)
			if may := !strings.Contains(got, "not_allowed"); may != slices.Contains(c.may, name) {
				t.Errorf("%s, %s %s: %q", name, c.tool, c.action, got)
			}
		}
	}
	// The owner's own rules hold here too: an admin never touches another admin.
	execT(t, pool, `UPDATE tenants SET owner_id = $1 WHERE id = $2`, testkit.DriverA, tenantA)
	k.s = turnSession(t, a, pool, testkit.AdminA, "backoffice")
	k.refused("change_people", `{"action":"access","person":"Seller A","office":"admin"}`, "owner")
	k.refused("change_people", `{"action":"turn_off","person":"Driver A"}`, "owner")
	k.refused("change_people", `{"action":"details","person":"Driver A","name":"Boss"}`, "Only the owner can change their own name")
}
