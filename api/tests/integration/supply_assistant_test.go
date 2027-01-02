//go:build integration

package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/files"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/model"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/tools"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// supplyTools runs Supply's tools as one person in one app.
type supplyTools struct {
	t *testing.T
	s *tools.Session
}

func (k supplyKit) tools(user, app string) supplyTools {
	return supplyTools{k.t, turnSession(k.t, k.a, k.pool, user, app)}
}

func (x supplyTools) make(name, input string) tools.SupplyCardOutput {
	x.t.Helper()
	out, err := tools.Run(x.t.Context(), x.s, name, input)
	if err != nil {
		x.t.Fatalf("%s %s: %v", name, input, err)
	}
	return out.(tools.SupplyCardOutput)
}

func (x supplyTools) asks(name, input string, want ...string) {
	x.t.Helper()
	_, err := tools.Run(x.t.Context(), x.s, name, input)
	for _, w := range want {
		if err == nil || !strings.Contains(err.Error(), w) {
			x.t.Errorf("%s %s: %v, want %q", name, input, err, w)
		}
	}
}

func (x supplyTools) save(c tools.SupplyCardOutput) tools.ConfirmOutput {
	x.t.Helper()
	out, err := tools.Confirm(x.t.Context(), x.s, c.Preview)
	if err != nil {
		x.t.Fatalf("confirm: %v", err)
	}
	return out
}

// TestSupplyToolsBuy: a trip on one card; what must be asked is asked first; nothing is there before the
// tap, all of it after, and once.
func TestSupplyToolsBuy(t *testing.T) {
	k := newSupply(t)
	x := k.tools(testkit.AdminA, "seller")
	x.asks("buy", `{"lines":[]}`, "at least one line")
	x.asks("buy", `{"lines":[{"item":"gula","amount":5}]}`, "still empty")
	k.add(`{"name":"Sugar","unit":"pack"}`)
	k.add(`{"name":"Cups","unit":"pack"}`)
	k.add(`{"name":"Black tea","unit":"pack"}`)
	k.add(`{"name":"Green tea","unit":"pack"}`)

	// The business's own names come back, so the model can see which one is meant.
	x.asks("buy", `{"lines":[{"item":"gula","amount":5}]}`, "Sugar", "Cups", `"new": true`)
	x.asks("buy", `{"lines":[{"item":"tea","amount":1}]}`, "Black tea", "Green tea")
	x.asks("buy", `{"lines":[{"item":"Sugar","amount":2,"unit":"karung"}]}`, "counted by the pack, not by the karung")
	x.asks("check", `{"lines":[{"item":"Sugar","counted":5,"unit":"kg"}]}`, "counted by the pack, not by the kg")
	// A receipt says pcs of anything: taken as the item's own, and the card says so.
	if c := x.make("buy", `{"lines":[{"item":"Sugar","amount":5,"unit":"pcs"},{"item":"Cups","amount":2,"unit":"pak"}]}`); c.Lines[0].Unit != "pack" || c.Lines[0].Said != "5 pcs" || c.Lines[1].Said != "" {
		t.Errorf("pcs of sugar: %+v", c.Lines)
	}
	if c := x.make("check", `{"lines":[{"item":"Sugar","counted":3,"unit":"botol"}]}`); c.Lines[0].Unit != "pack" || c.Lines[0].Said != "3 botol" {
		t.Errorf("a bottle of sugar: %+v", c.Lines)
	}
	x.asks("buy", `{"lines":[{"item":"Honey","amount":3,"unit":"kg","new":true}]}`, "Honey is new", "whole packs")
	x.asks("buy", `{"lines":[{"item":"Syrup","amount":3,"new":true}]}`, "Syrup is new")
	// The first price ever: from which pocket.
	trip := `{"lines":[{"item":"sugar","amount":5,"unit":"bungkus","price":90000},{"item":"cups","amount":4,"unit":"pak","price":60000},
		{"item":"Lychee syrup","amount":3,"unit":"botol","new":true,"price":75000}],"leftOut":["Chips"],"also":[{"name":"Soap","price":15000}]FROM}`
	x.asks("buy", strings.Replace(trip, "FROM", "", 1), "where was it paid from", "Bank")

	c := x.make("buy", strings.Replace(trip, "FROM", `,"from":"bank"`, 1))
	if len(c.Lines) != 3 || c.Amount != 240000 || c.PaidFrom != "Bank" || c.Prices != 0 || c.Date != wibDay(0) || len(c.LeftOut) != 1 || len(c.Also) != 1 ||
		c.Lines[1].Amount != 4 || c.Lines[1].Unit != "pack" || !c.Lines[2].New || c.Lines[0].Name != "Sugar" {
		t.Fatalf("card: %+v", c)
	}
	if n := count(t, k.pool, `SELECT (SELECT count(*) FROM supply_entries) + (SELECT count(*) FROM finance_entries)`); n != 0 {
		t.Fatalf("%d rows before the tap", n)
	}
	saved := x.save(c)
	if again := x.save(c); !saved.Saved || len(saved.Purchases) != 3 || !again.AlreadySaved || len(again.Purchases) != 3 {
		t.Errorf("saved %+v, again %+v", saved, again)
	}
	if n := count(t, k.pool, `SELECT count(*) FROM supply_items WHERE name = 'Lychee syrup' AND watched`); n != 1 {
		t.Error("VIP is not told about a new item")
	}
	if n := count(t, k.pool, `SELECT count(*) FROM supply_entries`); n != 3 {
		t.Errorf("%d purchases", n)
	}
	if n := count(t, k.pool, `SELECT count(*) FROM finance_entries WHERE amount = 240000 AND type = 'supply' AND note LIKE '%Soap%'`); n != 1 {
		t.Errorf("one spending with the soap in its note: %d", n)
	}
	// From now on the pocket is known, and the same trip says it is there already.
	c = x.make("buy", `{"lines":[{"item":"Sugar","amount":5}],"total":90000}`)
	if c.PaidFrom != "Bank" || !c.Lines[0].Same {
		t.Errorf("the pocket last used, and the same again: %+v", c)
	}
	// Prices that don't add up are said, never corrected.
	if c = x.make("buy", `{"lines":[{"item":"Sugar","amount":1,"price":20000}],"total":25000}`); c.Prices != 20000 || c.Amount != 25000 {
		t.Errorf("adds up to something else: %+v", c)
	}
	x.asks("buy", `{"lines":[{"item":"Sugar","amount":1,"price":20000},{"item":"Cups","amount":1,"unit":"pack"}]}`, "only some lines have a price")

	// Bought on the day of the count: whether the count saw it is theirs to say.
	x.save(x.make("check", `{"lines":[{"item":"Sugar","counted":4}]}`))
	x.asks("buy", `{"lines":[{"item":"Sugar","amount":1}]}`, "inCount")
	if c = x.make("buy", `{"lines":[{"item":"Sugar","amount":1,"inCount":"yes"}]}`); c.Lines[0].CountedOn != wibDay(0) {
		t.Errorf("in the count: %+v", c.Lines[0])
	}

	long := `{"lines":[` + strings.TrimSuffix(strings.Repeat(`{"item":"Sugar","amount":1},`, 31), ",") + `]}`
	x.asks("buy", long, "in two parts")
}

// TestSupplyToolsChanged: a card stands while only cups are sold; anything a person changed ends it.
func TestSupplyToolsChanged(t *testing.T) {
	k := newSupply(t)
	sugar := k.add(`{"name":"Sugar","unit":"pack"}`)
	k.enough(tenantA, sugar, 20)
	tea := k.add(`{"name":"Tea","unit":"pack"}`)
	k.check(`{"lines":[{"itemId":"` + sugar + `","counted":10}]}`)
	k.exec(`UPDATE supply_checks SET at = $1`, wib(2, 9))
	x := k.tools(testkit.AdminA, "backoffice")
	changed := func(what string, c tools.SupplyCardOutput) {
		t.Helper()
		if _, err := tools.Confirm(t.Context(), x.s, c.Preview); err != tools.ErrPreviewChanged {
			t.Errorf("%s: %v", what, err)
		}
	}
	c := x.make("check", `{"lines":[{"item":"Sugar","counted":7}]}`)
	if l := c.Lines[0]; show(l.Expected) != "10" || l.Amount != 7 {
		t.Errorf("fewer: %+v", l)
	}
	k.sold(storeACentral, 1, nil, map[time.Time]int{wib(1, 14): 20})
	x.save(c)
	k.left("Sugar", 7)

	k.check(`{"lines":[{"itemId":"` + tea + `","counted":1}]}`)
	k.exec(`UPDATE supply_checks SET at = $1 WHERE item_id = $2`, wib(2, 9), tea)
	buy, check := x.make("buy", `{"lines":[{"item":"Tea","amount":2}]}`), x.make("check", `{"lines":[{"item":"Tea","counted":2}]}`)
	k.buy(`{"date":"` + wibDay(1) + `","lines":[{"itemId":"` + tea + `","amount":3}]}`)
	changed("yesterday's purchase, written down since, for a count", check)
	// Another purchase of it says nothing about this one.
	x.save(buy)
	buy = x.make("buy", `{"lines":[{"item":"Tea","amount":4}]}`)
	k.check(`{"lines":[{"itemId":"` + tea + `","counted":9}]}`)
	changed("a count since, for a purchase", buy)

	c = x.make("buy", `{"lines":[{"item":"Straws","unit":"pcs","amount":100,"new":true}]}`)
	k.add(`{"name":"straws","unit":"pcs"}`)
	changed("someone added it", c)
	c = x.make("check", `{"lines":[{"item":"Straws","counted":100}]}`)
	k.must(http.MethodDelete, "/supply/items/"+k.item("straws").ID, "", nil)
	changed("the item is gone", c)
}

// TestSupplyToolsCost: the price of what is saved; and who may do what: a guest looks, the Tea-Center
// has no prices.
func TestSupplyToolsCost(t *testing.T) {
	k := newSupply(t)
	cash := placeOf(t, k)
	k.must(http.MethodPost, "/finance/checks", `{"places":[{"placeId":"`+cash+`","counted":1000000}]}`, nil)
	k.add(`{"name":"Sugar","unit":"pack"}`)
	setLevel(t, k.pool, testkit.SellerA, "center", "member")
	center := k.tools(testkit.SellerA, "center")
	c := center.make("buy", `{"lines":[{"item":"Sugar","amount":5,"price":90000}]}`)
	if !c.NoPriceHere || c.Amount != 0 || c.Lines[0].Price != 0 {
		t.Errorf("a price in the Tea-Center: %+v", c)
	}
	center.save(c)
	out, _, err := tools.RunForModel(t.Context(), center.s, "supply", `{"purchases":true}`)
	if err != nil || !strings.Contains(out, `"item":"Sugar"`) || strings.Contains(out, "price") {
		t.Errorf("the Tea-Center reads %s %v", out, err)
	}
	center.asks("supply", `{"withoutPrice":true}`, "only for the Office")

	x := k.tools(testkit.AdminA, "backoffice")
	waiting, err := tools.Run(t.Context(), x.s, "supply", `{"withoutPrice":true}`)
	if err != nil || len(waiting.(tools.SupplyOutput).WithoutPrice) != 1 {
		t.Fatalf("without a price: %+v %v", waiting, err)
	}
	id := waiting.(tools.SupplyOutput).WithoutPrice[0].ID
	x.asks("cost", `{"purchases":[{"id":"`+tenantA+`"}],"total":1}`, "not a purchase without a price")
	x.asks("cost", `{"purchases":[{"id":"`+id+`"}],"from":"cash"}`, "say what they cost")
	c = x.make("cost", `{"purchases":[{"id":"`+id+`"}],"total":88000,"from":"tunai"}`)
	if c.Amount != 88000 || c.PaidFrom != "Cash" && c.PaidFrom != "Tunai" || c.Lines[0].Date != wibDay(0) {
		t.Errorf("a price: %+v", c)
	}
	x.save(c)
	if n := count(t, k.pool, `SELECT count(*) FROM supply_entries e JOIN finance_entries f ON f.id = e.entry_id WHERE f.amount = 88000`); n != 1 {
		t.Errorf("paid: %d", n)
	}
	x.asks("cost", `{"purchases":[{"id":"`+id+`"}],"total":88000}`, "not a purchase without a price")

	// The pocket was short by what this cost: asked once, and counted once.
	k.exec(`UPDATE finance_entries SET deleted_at = now()`)
	k.must(http.MethodPost, "/finance/checks", `{"places":[{"placeId":"`+cash+`","counted":900000}]}`, nil)
	x.asks("cost", `{"purchases":[{"id":"`+id+`"}],"total":88000,"from":"cash"}`, "wasMissing", "100000")
	x.save(x.make("cost", `{"purchases":[{"id":"`+id+`"}],"total":88000,"from":"cash","wasMissing":"yes"}`))
	if n := count(t, k.pool, `SELECT count(*) FROM finance_entries WHERE amount = 88000 AND deleted_at IS NULL AND check_id IS NOT NULL`); n != 1 {
		t.Errorf("explains the count: %d", n)
	}

	// Someone else's card, and a guest's.
	other := x.make("buy", `{"lines":[{"item":"Sugar","amount":9}]}`)
	if _, err := tools.Confirm(t.Context(), center.s, other.Preview); err == nil {
		t.Error("saved someone else's card")
	}
	setLevel(t, k.pool, testkit.GuestA, "backoffice", "guest")
	guest := k.tools(testkit.GuestA, "backoffice")
	if _, err := tools.Run(t.Context(), guest.s, "supply", `{}`); err != nil {
		t.Errorf("a guest looks: %v", err)
	}
	for _, name := range []string{"buy", "check", "cost"} {
		if _, _, err := tools.RunForModel(t.Context(), guest.s, name, `{}`); err == nil || !strings.Contains(err.Error(), "not_allowed") {
			t.Errorf("a guest, %s: %v", name, err)
		}
	}
}

// TestSupplyCards: the card in the chat: a corrected one closes the old, the photo becomes the receipt
// or nothing is saved, and the price is asked for until there is one.
func TestSupplyCards(t *testing.T) {
	broken, copied := false, ""
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/storage/v1/object/copy" || strings.HasSuffix(r.URL.Path, "/object/copy") {
			if broken {
				http.Error(w, "down", http.StatusInternalServerError)
				return
			}
			var in map[string]string
			_ = json.NewDecoder(r.Body).Decode(&in)
			copied = in["bucketId"] + " " + in["sourceKey"] + " " + in["destinationBucket"]
			_, _ = w.Write([]byte(`{}`))
			return
		}
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte("\xff\xd8\xff photo"))
			return
		}
		_, _ = w.Write([]byte("[]"))
	}))
	t.Cleanup(storage.Close)
	photos := files.NewStorage(storage.URL, "test-secret-key")
	pool := testkit.DB(t)
	giveChat(t, pool, testkit.AdminA, "admin")
	a := testkit.NewAPIWith(t, pool, testkit.Options{StorageURL: storage.URL})
	k := &assistantKit{t: t, pool: pool, a: a, cookie: testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))}
	n := 0
	sk := supplyKit{t: t, a: a, pool: pool, app: "backoffice", who: k.cookie, n: &n}
	sk.add(`{"name":"Sugar","unit":"pack"}`)

	path := tenantA + "/assistant/" + testkit.AdminA + "/1.webp"
	ask := func(body, call string) contract.AssistantMessage {
		t.Helper()
		r := k.runner(&script{steps: []func(int) (model.Answer, error){use(call), say("Tap Save on the card.")}})
		r.Photos = photos
		status, out := k.ask(body)
		if status != http.StatusOK {
			t.Fatalf("ask: %d %s", status, out.Body.Turn)
		}
		if err := r.Run(t.Context(), uuid(t, out.Body.Turn)); err != nil {
			t.Fatal(err)
		}
		c := k.list("").Items[1]
		if c.Role != "card" || c.Card == nil {
			t.Fatalf("no card: %+v", k.list("").Items)
		}
		return c
	}
	old := ask(`{"text":"bought this","photos":[{"path":"`+path+`","previewPath":"`+path+`","width":10,"height":10}]}`,
		`buy {"lines":[{"item":"Sugar","amount":5}],"total":90000,"from":"cash","receipt":1}`)
	if old.Card.Action != "buy" || !old.Card.Receipt || old.Card.Amount != 90000 || len(old.Card.Lines) != 1 {
		t.Fatalf("card: %+v", old.Card)
	}
	// The correction has no photo of its own: it is still that receipt.
	card := ask(`{"text":"sugar was 6"}`, `buy {"lines":[{"item":"Sugar","amount":6}],"total":90000,"from":"cash","receipt":1}`)
	if status, code := k.post("/cards/"+old.ID+"/confirm", ""); status != http.StatusOK || code != "cancelled" {
		t.Errorf("the old card: %d %s", status, code)
	}
	broken = true
	if status, _ := k.post("/cards/"+card.ID+"/confirm", ""); status < 500 {
		t.Errorf("saved without its receipt: %d", status)
	}
	if n := count(t, pool, `SELECT count(*) FROM supply_entries`); n != 0 {
		t.Errorf("%d purchases without the receipt", n)
	}
	broken = false
	for range 2 {
		if status, code := k.post("/cards/"+card.ID+"/confirm", ""); status != http.StatusOK || code != "confirmed" {
			t.Fatalf("confirm: %d %s", status, code)
		}
	}
	if !strings.Contains(copied, path) {
		t.Errorf("copied %q", copied)
	}
	if n := count(t, pool, `SELECT count(*) FROM finance_entries WHERE photo_path LIKE `+quote("%/reimbursements/"+tenantA+"/%")+` AND photo_path NOT LIKE '%assistant%'`); n != 1 {
		t.Errorf("the receipt in Finance: %d", n)
	}
	if got := k.list("").Items[1].Card; len(got.NoPrice) != 0 {
		t.Errorf("asks for a price it has: %+v", got)
	}

	// No price said: asked on the saved card, until someone gives it.
	card = ask(`{"text":"sugar 2 packs yesterday"}`, `buy {"lines":[{"item":"Sugar","amount":2}],"date":"yesterday"}`)
	if len(card.Card.NoPrice) != 0 {
		t.Error("asked before it is saved")
	}
	k.post("/cards/"+card.ID+"/confirm", "")
	ids := k.list("").Items[1].Card.NoPrice
	if len(ids) != 1 {
		t.Fatalf("does not ask for the price: %+v", k.list("").Items[1].Card)
	}
	sk.must(http.MethodPost, "/supply/costs", `{"total":30000,"from":"`+placeOf(t, sk)+`","entries":[{"id":"`+ids[0]+`"}]}`, nil)
	if got := k.list("").Items[1].Card.NoPrice; len(got) != 0 {
		t.Errorf("still asks: %v", got)
	}
}

func placeOf(t *testing.T, k supplyKit) string {
	t.Helper()
	var f contract.FinanceOutput
	k.must(http.MethodGet, "/finance", "", &f.Body)
	return f.Body.Places[0].ID
}
