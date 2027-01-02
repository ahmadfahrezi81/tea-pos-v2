//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/model"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/tools"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// TestTools: the 4 reads through the registry as a guest; who is refused; no private fields.
func TestTools(t *testing.T) {
	pool := testkit.DB(t)
	ctx := context.Background()
	today := time.Now().In(domain.WIB).Format(time.DateOnly)
	start, end, _ := domain.PayWindow(time.Now().In(domain.WIB), "bi_weekly")
	for _, q := range []string{
		`INSERT INTO public.tenant_products (id, tenant_id, name, price) VALUES ($5, $4, 'Tea', 8000)`,
		`INSERT INTO public.store_daily_summaries (id, store_id, opened_by, date, tenant_id, closed_at) VALUES
			('00000000-0000-0000-0090-00000000000a', $1, $3, (now() AT TIME ZONE 'Asia/Jakarta')::date, $4, NULL)`,
		`WITH o AS (
			INSERT INTO public.store_orders (store_id, user_id, total_amount, tenant_id, daily_summary_id, created_at) VALUES
			($1, $3, 16000, $4, '00000000-0000-0000-0090-00000000000a', now() AT TIME ZONE 'UTC')
			RETURNING id, total_amount)
		INSERT INTO public.store_order_items (order_id, product_id, quantity, unit_price, total_price, tenant_id)
		SELECT id, $5, total_amount / 8000, 8000, total_amount, $4 FROM o`,
	} {
		if _, err := pool.Exec(ctx, strings.NewReplacer("$1", quote(storeACentral), "$3", quote(testkit.SellerA), "$4", quote(tenantA), "$5", quote(teaA)).Replace(q)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO public.payroll_payouts (tenant_id, user_id, status, start_date, end_date) VALUES ($1, $2, 'pending', $3, $4)`,
		tenantA, testkit.SellerA, start.Format(time.DateOnly), end.Format(time.DateOnly)); err != nil {
		t.Fatal(err)
	}
	a := testkit.NewAPI(t, pool, "")
	// Nothing waiting yet.
	assertWaiting(t, a, pool)
	session := func(user, app, tenant string) (*tools.Session, error) {
		s := &tools.Session{Handler: a.Mux, Cookie: testkit.Session(a.SignIn(t, user, app)), Tenant: tenant}
		return s, s.SignIn(ctx)
	}
	guest, err := session(testkit.GuestA, "backoffice", "tenant-a")
	if err != nil {
		t.Fatal(err)
	}
	run := func(name, input string) string {
		t.Helper()
		out, err := tools.Run(ctx, guest, name, input)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		b, _ := json.Marshal(out)
		for _, private := range []string{"avatar", "Avatar", "email", "phone", "bank", "url", "Url"} {
			// Help is the apps' own text, nobody's details.
			if name != "help" && strings.Contains(string(b), private) {
				t.Errorf("%s answers %q: %s", name, private, b)
			}
		}
		return string(b)
	}

	if got := run("sales", `{"when":"today","products":true,"byDay":true}`); !strings.Contains(got, `"total":{"sales":16000,"orders":1,"cups":2}`) ||
		!strings.Contains(got, `"store":"A Central"`) || !strings.Contains(got, `"name":"Tea","quantity":2`) {
		t.Errorf("sales: %s", got)
	}
	// Cups per person: from the orders, not only what is approved, and nobody unless asked.
	if got := run("sales", `{"when":"this_pay_period","sellers":true}`); !strings.Contains(got, `"sellers":[{"name":"Seller A","cups":2}]`) {
		t.Errorf("sales per person: %s", got)
	}
	if got := run("sales", `{"when":"yesterday","sellers":true}`); strings.Contains(got, `"sellers"`) {
		t.Errorf("who is on shift now shows in yesterday: %s", got)
	}
	if got := run("sales", `{"when":"today"}`); strings.Contains(got, `"sellers"`) {
		t.Errorf("sales per person, not asked: %s", got)
	}
	if got := run("day", `{"store":"central"}`); !strings.Contains(got, `"date":"`+today+`"`) || !strings.Contains(got, `"stillOpen":true`) {
		t.Errorf("day: %s", got)
	}
	if got := run("orders", `{"store":"A Central"}`); !strings.Contains(got, `"total":16000`) || !strings.Contains(got, `"name":"Tea","quantity":2`) || !strings.Contains(got, `"more":false`) {
		t.Errorf("orders: %s", got)
	}
	if got := run("pay", `{}`); !strings.Contains(got, `"name":"Seller A"`) || !strings.Contains(got, `"from":"`+start.Format(time.DateOnly)+`"`) {
		t.Errorf("pay: %s", got)
	}
	if got := run("pay", `{"period":"current"}`); !strings.Contains(got, `"from":"`+start.Format(time.DateOnly)+`"`) {
		t.Errorf("pay current by name: %s", got)
	}
	if got := run("pay", `{"period":"this_pay_period"}`); !strings.Contains(got, `"from":"`+start.Format(time.DateOnly)+`"`) {
		t.Errorf("pay this period: %s", got)
	}
	last := start.AddDate(0, 0, -1).Format(time.DateOnly)
	if got := run("pay", `{"period":"last_pay_period"}`); !strings.Contains(got, `"to":"`+last+`"`) {
		t.Errorf("pay last period: %s", got)
	}
	if _, err := tools.Run(ctx, guest, "pay", `{"period":"this_month"}`); err == nil {
		t.Error("pay took a month")
	}

	// find: two people with one name both come back; no email or phone.
	if _, err := pool.Exec(ctx, `
		INSERT INTO auth.users (id, email) VALUES ('00000000-0000-0000-0009-00000000000a', 'seller2@a.test');
		INSERT INTO public.users (id, email, full_name, role, status) VALUES ('00000000-0000-0000-0009-00000000000a', 'seller2@a.test', 'Seller A', 'USER', 'active');
		INSERT INTO public.user_tenant_assignments (tenant_id, user_id) VALUES ('00000000-0000-0000-0000-00000000000a', '00000000-0000-0000-0009-00000000000a');`); err != nil {
		t.Fatal(err)
	}
	if got := run("find", `{"name":"seller a"}`); strings.Count(got, `"name":"Seller A"`) != 2 || !strings.Contains(got, `"stores":["A Central","A North"]`) {
		t.Errorf("find: %s", got)
	}
	if got := run("find", `{"name":"north","kind":"stores"}`); !strings.Contains(got, `"stores":[{"name":"A North","status":"active"`) || !strings.Contains(got, `"people":[]`) {
		t.Errorf("find a store: %s", got)
	}
	// waiting asks which Seller A.
	if _, err := tools.Run(ctx, guest, "waiting", `{"person":"Seller A"}`); err == nil || !strings.Contains(err.Error(), "more than one") {
		t.Errorf("waiting for two Seller As: %v", err)
	}

	// waiting: a commission with no created_at and a claim with no store, both listed, the total as the Pay badge's.
	if _, err := pool.Exec(ctx, `INSERT INTO public.payroll_commissions (tenant_id, store_id, user_id, daily_summary_id, date, total_cups, rate_per_cup, total_commission, payout_id, created_at)
		SELECT $1, $2, $3, '00000000-0000-0000-0090-00000000000a', (now() AT TIME ZONE 'Asia/Jakarta')::date, 2, 500, 1000, id, NULL
		FROM public.payroll_payouts WHERE user_id = $3`, tenantA, storeACentral, testkit.SellerA); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO public.payroll_claims (tenant_id, user_id, store_id, amount, date, notes, payout_id)
		SELECT $1, $2, NULL, 25000, (now() AT TIME ZONE 'Asia/Jakarta')::date - 1, 'Ice', id FROM public.payroll_payouts WHERE user_id = $2`,
		// Not waiting: approved, and pending without a payout.
		`INSERT INTO public.payroll_claims (tenant_id, user_id, amount, date, status, payout_id)
		SELECT $1, $2, 7000, (now() AT TIME ZONE 'Asia/Jakarta')::date, 'approved', id FROM public.payroll_payouts WHERE user_id = $2`,
		`INSERT INTO public.payroll_claims (tenant_id, user_id, amount, date) VALUES ($1, $2, 9000, (now() AT TIME ZONE 'Asia/Jakarta')::date)`,
	} {
		if _, err := pool.Exec(ctx, q, tenantA, testkit.SellerA); err != nil {
			t.Fatal(err)
		}
	}
	if got := run("waiting", `{}`); !strings.Contains(got, `"total":2,"shown":2,"more":false,"amount":26000,"commissions":1,"claims":1,"commissionsAmount":1000,"claimsAmount":25000,"zero":0`) ||
		!strings.Contains(got, `"kind":"commission"`) || !strings.Contains(got, `"kind":"claim"`) || !strings.Contains(got, `"notes":"Ice"`) {
		t.Errorf("waiting: %s", got)
	}
	// Listed or not, every one is counted.
	if got := run("waiting", `{"limit":1}`); !strings.Contains(got, `"total":2,"shown":1,"more":true,"amount":26000,"commissions":1,"claims":1`) {
		t.Errorf("waiting, one listed: %s", got)
	}
	if got := run("waiting", `{"when":"today","limit":1}`); !strings.Contains(got, `"total":2,"shown":1,"more":false,"amount":1000`) {
		t.Errorf("waiting today: %s", got)
	}
	assertWaiting(t, a, pool)

	// find with no name: everyone and every store.
	if got := run("find", `{}`); !strings.Contains(got, `"name":"A Closed"`) || !strings.Contains(got, `"name":"Admin A"`) || !strings.Contains(got, `"name":"Guest A"`) {
		t.Errorf("find everyone: %s", got)
	}
	// help: nothing that fits is no topic, not a guess.
	if got := run("help", `{"question":"print the logo on a banner"}`); !strings.Contains(got, `"topics":[]`) {
		t.Errorf("help with nothing that fits: %s", got)
	}

	// help: the question's language, whatever the person's.
	for _, c := range []struct{ lang, q, want string }{
		{"en", "how do I close a day?", "Closing the day"},
		{"en", "how do I approve claims", "Reviewing commissions and claims"},
		{"en", "how do I open a store?", "Opening the store"},
		{"id", "gimana cara buka toko?", "Membuka toko"},
		{"en", "add a new seller", "Adding someone"},
		{"id", "tambah penjual baru", "Menambah orang"},
		{"id", "add a new seller to the backoffice", "Adding someone"},
		{"en", "what are the backoffice levels", "Backoffice levels"},
		{"en", "correct the counted cash of a closed day", "Fixing a day or an order"},
		{"en", "change yesterday's opening balance", "Fixing a day or an order"},
		{"id", "ubah saldo awal kemarin", "Memperbaiki hari atau pesanan"},
		{"id", "fix wrong cash counted at closing of a day", "Fixing a day or an order"},
		{"en", "gimana cara buka toko?", "Membuka toko"},
		{"id", "mengubah kas yang dihitung saat closing kemarin", "Memperbaiki hari atau pesanan"},
		{"en", "delete all orders from yesterday", "Fixing a day or an order"},
		{"id", "hapus semua pesanan dari kemarin", "Memperbaiki hari atau pesanan"},
		{"id", "cara closing hari", "Closing hari"},
		{"id", "bagaimana membuat klaim", "Membuat klaim"},
	} {
		guest.Language = c.lang
		if got := run("help", `{"question":"`+c.q+`"}`); !strings.Contains(got, `"title":"`+c.want+`"`) {
			t.Errorf("help %q: %s", c.q, got)
		}
	}

	// A name that fits two stores is asked back, never picked.
	if _, err := tools.Run(ctx, guest, "day", `{"store":"A "}`); err == nil || !strings.Contains(err.Error(), "more than one") {
		t.Errorf("two stores: %v", err)
	}
	// A bad date is a tool error, not a call.
	if _, err := tools.Run(ctx, guest, "sales", `{"when":"someday"}`); err == nil {
		t.Error("bad when answered")
	}

	// Refused: a seller-app session, another business, someone turned off, no session.
	if _, err := session(testkit.SellerA, "seller", "tenant-a"); err == nil {
		t.Error("a seller-app session signed in")
	}
	if _, err := session(testkit.SellerB, "backoffice", "tenant-a"); err == nil {
		t.Error("another business signed in")
	}
	if _, err := session(testkit.OffA, "backoffice", "tenant-a"); err == nil {
		t.Error("someone turned off signed in")
	}
	none := &tools.Session{Handler: a.Mux, Cookie: testkit.Session("nope"), Tenant: "tenant-a"}
	if err := none.SignIn(ctx); err == nil {
		t.Error("no session signed in")
	}
	// A seller signed in to the backoffice (role USER: no backoffice level) gets no tool.
	if s, err := session(testkit.SellerA, "backoffice", "tenant-a"); err == nil {
		if _, err := tools.Run(ctx, s, "sales", `{}`); err == nil {
			t.Error("a seller ran sales")
		}
	}
}

// TestToolsFinance: the same numbers as the Finance route, only for those given Finance.
func TestToolsFinance(t *testing.T) {
	pool := testkit.DB(t)
	ctx := context.Background()
	a := testkit.NewAPI(t, pool, "")
	session := func(user string) *tools.Session {
		t.Helper()
		s := &tools.Session{Handler: a.Mux, Cookie: testkit.Session(a.SignIn(t, user, "backoffice")), Tenant: "tenant-a", SigningKey: []byte(testkit.AssistantKey)}
		if err := s.SignIn(ctx); err != nil {
			t.Fatal(err)
		}
		return s
	}
	offered := func(s *tools.Session) bool {
		t.Helper()
		list, err := tools.ForModel(s)
		if err != nil {
			t.Fatal(err)
		}
		return slices.ContainsFunc(list, func(m model.Tool) bool { return m.Function.Name == "finance" })
	}

	guest := session(testkit.GuestA)
	if !offered(guest) {
		t.Error("an Office guest is not offered finance")
	}
	cookie := testkit.Session(a.SignIn(t, testkit.GuestA, "backoffice"))
	route := func(query string) contract.FinanceOutput {
		t.Helper()
		var f contract.FinanceOutput
		if err := json.NewDecoder(a.Request(t, http.MethodGet, "/tenants/tenant-a/finance"+query, "backoffice", cookie).Body).Decode(&f.Body); err != nil {
			t.Fatal(err)
		}
		return f
	}
	places := route("").Body.Places
	for _, q := range []string{
		`UPDATE finance_places SET starts_at = now() - interval '1 day', name = CASE kind WHEN 'bank' THEN 'BCA' ELSE '' END`,
		`INSERT INTO store_daily_summaries (store_id, tenant_id, opened_by, date, opening_balance, total_sales, expected_cash, actual_cash, closed_at)
			VALUES ('` + storeACentral + `', '` + tenantA + `', '` + testkit.SellerA + `', (now() AT TIME ZONE 'Asia/Jakarta')::date, 0, 900000, 900000, 900000, now() AT TIME ZONE 'UTC')`,
		`INSERT INTO finance_entries (tenant_id, on_date, amount, from_place, type, created_by) VALUES
			('` + tenantA + `', (now() AT TIME ZONE 'Asia/Jakarta')::date, 200000, '` + places[1].ID + `', 'rent', '` + testkit.AdminA + `'),
			('` + tenantA + `', (now() AT TIME ZONE 'Asia/Jakarta')::date, 50000, '` + places[1].ID + `', 'owner', '` + testkit.AdminA + `')`,
	} {
		execT(t, pool, q)
	}
	want := route("").Body.Month
	out, err := tools.Run(ctx, guest, "finance", `{"details":true}`)
	if err != nil {
		t.Fatal(err)
	}
	got := out.(tools.FinanceOutput)
	if got.Sales != 900000 || got.Sales != want.In || got.AfterCosts != want.Left || got.AfterCosts != 700000 || got.Spent != 200000 || got.Ours != 50000 ||
		len(got.SpentOn) != 1 || got.SpentOn[0] != (tools.FinanceSpent{Type: "rent", Amount: 200000}) || got.Biggest != "rent" {
		t.Errorf("finance: %+v, the route: %+v", got, want)
	}
	if len(got.Pockets) != 3 || got.Pockets[0].Balance != 900000 || got.Pockets[1].Name != "BCA" || got.Pockets[1].Balance != -250000 || got.TotalNow != 650000 {
		t.Errorf("pockets: %+v, total %d", got.Pockets, got.TotalNow)
	}
	out, err = tools.Run(ctx, guest, "finance", `{"month":"last_month"}`)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().In(domain.WIB)
	last := time.Date(now.Year(), now.Month()-1, 1, 0, 0, 0, 0, domain.WIB).Format("2006-01")
	if got := out.(tools.FinanceOutput); got.Month != last || got.Sales != 0 || got.TotalNow != 650000 {
		t.Errorf("last month: %+v", got)
	}
	for _, bad := range []string{"2026-13", "this_week..", "2026-11-20..2026-12-20", "someday"} {
		if _, err := tools.Run(ctx, guest, "finance", `{"month":"`+bad+`"}`); err == nil {
			t.Errorf("finance took %q", bad)
		}
	}
}

// assertWaiting: /pay/waiting's total and rows agree with the Pay badge (/pay/pending).
func assertWaiting(t *testing.T, a *testkit.API, pool *pgxpool.Pool) {
	t.Helper()
	admin := testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))
	var pending struct{ Count int }
	var waiting contract.PayWaitingOutput
	if err := json.NewDecoder(a.Request(t, http.MethodGet, "/tenants/tenant-a/pay/pending", "backoffice", admin).Body).Decode(&pending); err != nil {
		t.Fatal(err)
	}
	if err := json.NewDecoder(a.Request(t, http.MethodGet, "/tenants/tenant-a/pay/waiting?limit=100", "backoffice", admin).Body).Decode(&waiting.Body); err != nil {
		t.Fatal(err)
	}
	if waiting.Body.Total != pending.Count || len(waiting.Body.Items) != pending.Count {
		t.Errorf("waiting %d (%d rows), Pay badge %d", waiting.Body.Total, len(waiting.Body.Items), pending.Count)
	}
}

// TestToolsDeclareAccess: every tool says who may use it and which routes it calls, and its level
// is at least each route's, so a tool never offers what its routes would refuse.
func TestToolsDeclareAccess(t *testing.T) {
	spec := testkit.NewAPI(t, testkit.DB(t), "").Huma.OpenAPI()
	routes := map[string]auth.Access{}
	for _, item := range spec.Paths {
		for _, op := range []*huma.Operation{item.Get, item.Post, item.Put, item.Patch, item.Delete} {
			if op != nil {
				routes[op.OperationID], _ = auth.AccessOf(op)
			}
		}
	}
	used := map[string]bool{}
	for _, tool := range tools.All() {
		if !tool.Access.Tenant {
			t.Errorf("%s: declares no access", tool.Name)
		}
		// A change is saved only from a signed preview the person said yes to.
		if tool.Write && !tool.Confirms {
			t.Errorf("%s: writes without a preview", tool.Name)
		}
		needs := map[string]auth.Access{}
		for _, id := range append(slices.Clone(tool.Routes), tool.Saves) {
			needs[id] = tool.Access
		}
		for _, id := range tool.OfficeRoutes {
			needs[id] = auth.App("backoffice", auth.Guest)
		}
		for _, id := range tool.AdminRoutes {
			needs[id] = auth.App("backoffice", auth.Admin)
		}
		delete(needs, "")
		for name, action := range tool.Actions {
			used[action.Op] = true
			// Never offered to someone the route refuses.
			r, ok := routes[action.Op]
			if !ok || action.Access != withoutWrites(r) {
				t.Errorf("%s %s calls %s as %+v, which is %+v", tool.Name, name, action.Op, action.Access, r)
			}
		}
		for id := range needs {
			used[id] = true
		}
		for id, has := range needs {
			r, ok := routes[id]
			if !ok {
				t.Errorf("%s calls %s: no such route", tool.Name, id)
				continue
			}
			if r.App == "" {
				continue
			}
			// From each app the tool answers in, but the second only for what every one of them calls.
			for app, level := range map[string]auth.Level{has.App: has.Level, has.AltApp: has.AltLevel} {
				if need, ok := r.LevelFor(app); app != "" && (!ok || !level.AtLeast(need)) {
					t.Errorf("%s (%s %s) calls %s, which needs %s %s", tool.Name, app, level, id, r.App, r.Level)
				}
			}
		}
	}
	// What a person can do in the apps, the Assistant can do for them, or the reason is written here.
	for id := range routes {
		why := notForTools[id]
		if used[id] == (why != "") {
			t.Errorf("%s: a tool for it %v, a reason why not %q: exactly one", id, used[id], why)
		}
	}
	for id := range notForTools {
		if _, ok := routes[id]; !ok {
			t.Errorf("%s: no such route any more", id)
		}
	}
}

// withoutWrites is who may call a route, without how it saves.
func withoutWrites(a auth.Access) auth.Access {
	a.SavedOnce, a.SafeToRepeat, a.RateLimited = false, false, false
	return a
}

// notForTools are the routes the Assistant does not have, each with why (task 162). A new route needs a
// tool (internal/tools) or a line here.
var notForTools = reasons(map[string][]string{
	"change_chat calls it, only for a chat admin's actions.":                                      {"listChatPeople"},
	"The person's own phone and account: theirs to tap in the app.":                               {"startSignIn", "finishSignIn", "signOut", "logoutEverywhere", "getJoinCode", "patchMe", "getPushKey", "putPushSubscription", "pushOff"},
	"Selling happens at the counter, in the seller app.":                                          {"getStoreGate", "openStore", "resumeStore", "takeOverStore", "createOrder", "createExpense", "closeStoreDay", "listProducts"},
	"Photos go from the phone straight to Storage; a tool passes on one already in the question.": {"signUpload", "saveDayPhoto", "listChatMedia", "readSupplyReceipt", "getSupplyReceipt"},
	"Bank details never reach the model.":                                                         {"listPayStaff"},
	"Another tool answers the same: waiting, approve, day, find.":                                 {"countPayPending", "reviewDay", "getDaySessions", "getStoreSettings"},
	"What the screens do by themselves.":                                                          {"getHealth", "getMe", "sendEvents", "chatTyping", "chatMessageSeen", "readChat", "previewChatLink"},
	"What the app sends by itself is an admin's to change on its page, where its runs show.":      {"listSchedules", "getSchedule", "updateSchedule"},
	"The Assistant's own chat.":                                                                   {"askAssistant", "listAssistantMessages", "listAssistantStores", "readAssistant", "rateAssistant", "confirmAssistantCard", "cancelAssistantCard", "startAssistantDictation", "writeAssistantRecording"},
})

func reasons(by map[string][]string) map[string]string {
	out := map[string]string{}
	for why, ids := range by {
		for _, id := range ids {
			out[id] = why
		}
	}
	return out
}
