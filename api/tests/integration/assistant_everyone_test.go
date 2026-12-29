//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/handler"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/tools"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// turnSession is a tools session as a turn makes it: by the session's id, from the app it is of.
func turnSession(t *testing.T, a *testkit.API, pool *pgxpool.Pool, user, app string) *tools.Session {
	t.Helper()
	a.SignIn(t, user, app)
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `SELECT id FROM sessions WHERE user_id = $1 AND app = $2 ORDER BY created_at DESC LIMIT 1`, user, app).Scan(&id); err != nil {
		t.Fatal(err)
	}
	s := &tools.Session{Handler: a.Mux, SessionID: id, App: app, Tenant: "tenant-a", SigningKey: []byte(testkit.AssistantKey)}
	if err := s.SignIn(t.Context()); err != nil {
		t.Fatalf("%s in %s: %v", user, app, err)
	}
	return s
}

// TestToolsFollowThePerson: what each level is offered, the same in every app they use; a tool they
// are not offered is refused by name too.
func TestToolsFollowThePerson(t *testing.T) {
	pool := testkit.DB(t)
	a := testkit.NewAPI(t, pool, "")
	execT(t, pool, `UPDATE tenants SET owner_id = $1 WHERE id = $2`, testkit.DriverA, tenantA)
	const (
		everyone = "change_claims,change_tasks,chats,help,mine,tasks,weather"
		chat     = ",change_chat,post"
		stock    = ",buy,change_stock,check,supply"
		read     = ",day,finance,find,orders,pay,pay_settings,products,sales,supply,waiting"
		work     = stock + ",change_day,change_money,change_recipe,cost" + read
		admin    = work + ",approve,change_pay,change_people,change_products,change_stores"
	)
	for _, c := range []struct {
		name   string
		levels map[string]string
		user   string
		apps   []string
		want   string
	}{
		{"seller", map[string]string{"seller": "member"}, testkit.SellerA, []string{"seller"}, everyone},
		{"seller with chat", map[string]string{"seller": "member", "chat": "member"}, testkit.SellerA, []string{"seller"}, everyone + chat},
		{"center member", map[string]string{"seller": "member", "center": "member"}, testkit.SellerA, []string{"seller", "center"}, everyone + stock},
		{"office guest", map[string]string{"seller": "member", "backoffice": "guest"}, testkit.SellerA, []string{"seller", "backoffice"}, everyone + read},
		{"office guest and center member", map[string]string{"seller": "member", "backoffice": "guest", "center": "member"}, testkit.SellerA, []string{"center", "backoffice"}, everyone + stock + read},
		{"office member", map[string]string{"seller": "member", "backoffice": "member", "chat": "vip"}, testkit.SellerA, []string{"seller", "backoffice"}, everyone + chat + work},
		{"office admin", map[string]string{"seller": "member", "backoffice": "admin"}, testkit.SellerA, []string{"seller", "backoffice"}, everyone + admin},
		{"owner", map[string]string{"seller": "member", "backoffice": "admin"}, testkit.DriverA, []string{"seller", "backoffice"}, everyone + chat + admin},
	} {
		want := strings.Split(c.want, ",")
		slices.Sort(want)
		c.want = strings.Join(slices.Compact(want), ",")
		execT(t, pool, `DELETE FROM user_app_access WHERE user_id = $1`, c.user)
		for app, level := range c.levels {
			setLevel(t, pool, c.user, app, level)
		}
		for _, app := range c.apps {
			s := turnSession(t, a, pool, c.user, app)
			list, err := tools.ForModel(s)
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, tool := range list {
				names = append(names, tool.Function.Name)
			}
			if got := strings.Join(names, ","); got != c.want {
				t.Errorf("%s in %s: %s, want %s", c.name, app, got, c.want)
			}
			for _, tool := range tools.All() {
				if tool.Confirms || strings.Contains(","+c.want+",", ","+tool.Name+",") {
					continue
				}
				if _, _, err := tools.RunForModel(t.Context(), s, tool.Name, `{}`); err == nil || !strings.Contains(err.Error(), "not_allowed") {
					t.Errorf("%s in %s ran %s: %v", c.name, app, tool.Name, err)
				}
			}
			// What they are offered works from there: the routes hear the right app.
			for _, name := range names {
				input := map[string]string{"help": `{"question":"open a store"}`, "day": `{"store":"A Central"}`, "approve": `{"decision":"approve","all":true}`,
					"post":  `{"channel":"General","message":"hi"}`,
					"buy":   `{"lines":[{"item":"Sugar","unit":"pack","amount":1,"new":true}]}`,
					"check": `{"lines":[{"item":"Sugar","unit":"pack","counted":1,"new":true}]}`}[name]
				if input == "" {
					input = `{}`
				}
				if _, _, err := tools.RunForModel(t.Context(), s, name, input); err != nil && !strings.Contains(err.Error(), "did not open") && !strings.Contains(err.Error(), "nothing waiting") && !strings.Contains(err.Error(), "at least one line") &&
					!strings.Contains(err.Error(), "action: one of") && !strings.Contains(err.Error(), "no claim they can make") {
					t.Errorf("%s in %s, %s: %v", c.name, app, name, err)
				}
			}
		}
	}
}

// TestAssistantInTheSellerApp: an Office member gets their Office answers there, a card for a day
// included; a seller gets help with their own app, and posts words alone.
func TestAssistantInTheSellerApp(t *testing.T) {
	pool := testkit.DB(t)
	ctx := context.Background()
	giveChat(t, pool, testkit.SellerA, "member")
	giveChat(t, pool, testkit.GuestA, "member")
	setLevel(t, pool, testkit.GuestA, "seller", "member")
	setLevel(t, pool, testkit.GuestA, "backoffice", "guest")
	a := testkit.NewAPIWith(t, pool, testkit.Options{Flags: testkit.Flags{handler.AssistantFlag: true}})
	_, store := seedDay(t, pool)
	day := `{"store":"` + store + `"}`

	manager := turnSession(t, a, pool, testkit.GuestA, "seller")
	inSeller, _, err := tools.RunForModel(ctx, manager, "day", day)
	if err != nil {
		t.Fatal(err)
	}
	inOffice, _, err := tools.RunForModel(ctx, turnSession(t, a, pool, testkit.GuestA, "backoffice"), "day", day)
	if err != nil {
		t.Fatal(err)
	}
	// The same day, but only the Office has the screen its card opens.
	if !strings.Contains(inOffice, `,"card":"day:`) || strings.Contains(inSeller, `"card"`) || !strings.HasPrefix(inOffice, strings.TrimSuffix(inSeller, "}")) {
		t.Errorf("in the seller app %s\nin the Office %s", inSeller, inOffice)
	}
	_, preview, err := tools.RunForModel(ctx, manager, "post", `{"channel":"General","message":"look","card":{"kind":"day","store":"`+store+`"}}`)
	if err != nil || preview == "" {
		t.Fatalf("post a day from the seller app: %v", err)
	}
	if out, err := tools.Confirm(ctx, manager, preview); err != nil || !out.Saved {
		t.Errorf("confirm: %+v %v", out, err)
	}

	seller := turnSession(t, a, pool, testkit.SellerA, "seller")
	if _, _, err := tools.RunForModel(ctx, seller, "post", `{"channel":"General","message":"look","card":{"kind":"day","store":"`+store+`"}}`); err == nil || !strings.Contains(err.Error(), "no access") {
		t.Errorf("a seller posts a day: %v", err)
	}
	for user, want := range map[*tools.Session]string{seller: "seller", manager: "backoffice"} {
		out, err := tools.Run(ctx, user, "help", `{"question":"approve claims and commissions in pay"}`)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(out)
		if office := strings.Contains(string(raw), `"app":"backoffice"`); office != (want == "backoffice") {
			t.Errorf("help for a %s: %s", want, raw)
		}
	}

	// Two stores with one name: the one picked is meant, and only the Office picks.
	execT(t, pool, `UPDATE stores SET name = 'A Central' WHERE name = 'A North'`)
	manager = turnSession(t, a, pool, testkit.GuestA, "seller")
	if _, _, err := tools.RunForModel(ctx, manager, "sales", `{"store":"A Central"}`); err == nil || !strings.Contains(err.Error(), "more than one") {
		t.Errorf("two stores with one name: %v", err)
	}
	manager.Tagged = []tools.Tag{{ID: storeACentral, Name: "A Central", Kind: tools.TagStore}}
	if out, _, err := tools.RunForModel(ctx, manager, "sales", `{"store":"A Central"}`); err != nil || strings.Count(out, `"store":"A Central"`) != 1 {
		t.Errorf("the picked store: %s %v", out, err)
	}
	ask := func(user string) (int, string) {
		resp := a.Send(t, http.MethodPost, "/tenants/tenant-a/assistant/messages", "seller", `{"text":"A Central?","tagged":["`+storeACentral+`"]}`,
			[]string{"Idempotency-Key: " + randomKey()}, testkit.Session(a.SignIn(t, user, "seller")))
		return resp.StatusCode, code(t, resp)
	}
	if s, c := ask(testkit.SellerA); s != http.StatusForbidden {
		t.Errorf("a seller picks a store: %d %s", s, c)
	}
	if s, c := ask(testkit.GuestA); s != http.StatusOK {
		t.Errorf("a guest picks a store: %d %s", s, c)
	}
	var list contract.AssistantMessagesOutput
	getInto(t, a, "/tenants/tenant-a/assistant/messages", "seller", testkit.Session(a.SignIn(t, testkit.GuestA, "seller")), &list.Body)
	if q := list.Body.Items[0]; len(q.Tagged) != 1 || q.Tagged[0].Kind != "store" {
		t.Errorf("the question: %+v", q)
	}
	// Neither a demo store nor a closed one is offered.
	execT(t, pool, `INSERT INTO stores (tenant_id, name, status) SELECT tenant_id, name || ' ' || s, s FROM stores, unnest(ARRAY['fake', 'inactive']) s WHERE id = $1`, storeACentral)
	var stores contract.AssistantStoresOutput
	getInto(t, a, "/tenants/tenant-a/assistant/stores", "seller", testkit.Session(a.SignIn(t, testkit.GuestA, "seller")), &stores.Body)
	if len(stores.Body.Stores) != 2 {
		t.Errorf("stores: %+v", stores.Body)
	}
	if resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/assistant/stores", "seller", testkit.Session(a.SignIn(t, testkit.SellerA, "seller"))); resp.StatusCode != http.StatusForbidden {
		t.Errorf("a seller reads the stores: %d", resp.StatusCode)
	}
}
