//go:build integration

package integration

import (
	"net/http"
	"strings"
	"testing"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/model"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// TestAssistantChangeCards (task 162): a change's card in the chat, one put right, one tapped.
func TestAssistantChangeCards(t *testing.T) {
	k := newAssistantKit(t)
	cards := func() map[string]contract.AssistantMessage {
		out := map[string]contract.AssistantMessage{}
		for _, m := range k.list("").Items {
			if m.Card != nil {
				var now []string
				for _, r := range m.Card.Rows {
					now = append(now, r.Now)
				}
				out[strings.Join(now, "|")] = m
			}
		}
		return out
	}
	find := func(words ...string) *contract.AssistantMessage {
		t.Helper()
		for text, m := range cards() {
			ok := true
			for _, w := range words {
				ok = ok && strings.Contains(text, w)
			}
			if ok {
				return &m
			}
		}
		t.Fatalf("no card with %v: %v", words, cards())
		return nil
	}

	// Two at once: two cards, both waiting.
	k.turn(&script{steps: []func(int) (model.Answer, error){
		use(`change_tasks {"action":"add","person":"Seller A","title":"Buy ice"}`, `change_tasks {"action":"add","person":"Seller A","title":"Call the plumber"}`), say("Two tasks.")}},
		`{"text":"two tasks"}`)
	if c := find("Buy ice").Card; c.Action != "change" || c.Title != "New task" || c.Result != "" || c.Delete {
		t.Errorf("the card: %+v", c)
	}
	// One put right: only that one closes.
	k.turn(&script{steps: []func(int) (model.Answer, error){
		use(`change_tasks {"action":"add","person":"Seller A","title":"Buy ice","at":"09:00","replaces":"Buy ice"}`), say("At 9.")}}, `{"text":"the ice at 9"}`)
	if n := count(t, k.pool, `SELECT count(*) FROM assistant_messages WHERE preview IS NOT NULL AND result = 'cancelled' AND content LIKE '%Buy ice%'`); n != 1 {
		t.Errorf("%d cards replaced", n)
	}
	if c := find("Call the plumber"); c.Card.Result != "" {
		t.Errorf("the other task's card closed too: %+v", c.Card)
	}
	ice := find("Buy ice", "09:00")
	for range 2 {
		if status, code := k.post("/cards/"+ice.ID+"/confirm", ""); status != http.StatusOK || code != "confirmed" {
			t.Fatalf("the tap: %d %s", status, code)
		}
	}
	if n := count(t, k.pool, `SELECT count(*) FROM tasks WHERE title = 'Buy ice' AND at = '09:00'`); n != 1 {
		t.Errorf("%d tasks after two taps", n)
	}
	// Changed since the card was made: it says so and saves nothing.
	k.turn(&script{steps: []func(int) (model.Answer, error){use(`change_stores {"action":"change","store":"A Central","opens":"09:00"}`), say("Tap Save.")}}, `{"text":"A Central opens at 9"}`)
	store := find("A Central", "09:00")
	if _, err := k.pool.Exec(t.Context(), `UPDATE stores SET name = 'A Middle' WHERE name = 'A Central'`); err != nil {
		t.Fatal(err)
	}
	if status, code := k.post("/cards/"+store.ID+"/confirm", ""); status != http.StatusConflict || code != "preview_changed" {
		t.Errorf("changed since: %d %s", status, code)
	}
}

// TestAssistantPutRight: a corrected message closes the one before it and no other, several cards have
// one line above them that counts nothing, and what was refused keeps the model's own words.
func TestAssistantPutRight(t *testing.T) {
	k := newAssistantKit(t)
	said := func(want string) {
		t.Helper()
		for _, m := range k.list("").Items {
			if m.Role == "assistant" {
				if m.Text != want {
					t.Errorf("said %q, want %q", m.Text, want)
				}
				return
			}
		}
		t.Error("no answer")
	}
	do := func(answer string, calls ...string) {
		t.Helper()
		k.turn(&script{steps: []func(int) (model.Answer, error){use(calls...), say(answer)}}, `{"text":"do this please"}`)
	}
	do("Three cards are ready.", `post {"channel":"VIP","message":"We close at 8pm"}`, `post {"channel":"VIP","message":"Bring the keys"}`)
	said("Check each one, then tap its button.")
	do("At nine.", `post {"channel":"VIP","message":"We close at 9pm","replaces":"close at 8pm"}`)
	said("Tap Post if it's right.")
	if n := count(t, k.pool, `SELECT count(*) FROM assistant_messages WHERE result = 'cancelled' AND content LIKE '%8pm%'`); n != 1 {
		t.Errorf("the old message: %d closed", n)
	}
	if n := count(t, k.pool, `SELECT count(*) FROM assistant_messages WHERE preview IS NOT NULL AND result IS NULL`); n != 2 {
		t.Errorf("%d still waiting, want the new one and the other", n)
	}
	// Put right within the same answer: the first one was never a card.
	k.turn(&script{steps: []func(int) (model.Answer, error){
		use(`post {"channel":"VIP","message":"Lights off at 7"}`),
		use(`post {"channel":"VIP","message":"Lights off at 8","replaces":"Lights off at 7"}`), say("Ready.")}}, `{"text":"do this please"}`)
	if n := count(t, k.pool, `SELECT count(*) FROM assistant_messages WHERE preview IS NOT NULL AND content LIKE '%Lights off%'`); n != 1 {
		t.Errorf("%d cards for one message put right in the same answer", n)
	}
	// Without a word about it too, when both change the same thing of the same store; two things both stand.
	waiting := func(what string) int {
		t.Helper()
		return count(t, k.pool, `SELECT count(*) FROM assistant_messages WHERE preview IS NOT NULL AND result IS NULL AND content LIKE '%`+what+`%'`)
	}
	do("Ready.", `change_stores {"action":"change","store":"A Central","name":"First"}`, `change_stores {"action":"change","store":"A Central","name":"Second"}`)
	said("Tap Save if it's right.")
	if a, b := waiting(`"now":"First"`), waiting(`"now":"Second"`); a != 0 || b != 1 {
		t.Errorf("one rename put right: %d and %d cards", a, b)
	}
	do("Ready.", `change_stores {"action":"change","store":"A North","opens":"09:00"}`, `change_stores {"action":"change","store":"A North","closes":"21:00"}`)
	if a, b := waiting(`"now":"09:00"`), waiting(`"now":"21:00"`); a != 1 || b != 1 {
		t.Errorf("two things of one store: %d and %d cards", a, b)
	}
	do("Ready.", `change_tasks {"action":"add","person":"Seller A","title":"Clean up"}`, `change_tasks {"action":"add","person":"Seller A","title":"Clean up"}`)
	if n := waiting("Clean up"); n != 1 {
		t.Errorf("the very same twice: %d cards", n)
	}
	// A purchase with its price put right is one card, also from a price for one to one for all; the same
	// bought twice, said at once, is two; an item counted again is one.
	supplyKit{t: t, a: k.a, pool: k.pool, app: "backoffice", who: k.cookie, n: new(int)}.add(`{"name":"Sugar","unit":"pack"}`)
	k.turn(&script{steps: []func(int) (model.Answer, error){
		use(`buy {"lines":[{"item":"Sugar","amount":5,"price":17500}],"from":"cash"}`),
		use(`buy {"lines":[{"item":"Sugar","amount":5,"price":87500}],"from":"cash"}`), say("Ready.")}}, `{"text":"do this please"}`)
	said("Tap Save if it's right.")
	if a, b := waiting(`"amount":17500`), waiting(`"amount":87500`); a != 0 || b != 1 {
		t.Errorf("a price put right: %d and %d cards", a, b)
	}
	do("Ready.", `buy {"lines":[{"item":"Sugar","amount":2,"price":31000}],"from":"cash"}`, `buy {"lines":[{"item":"Sugar","amount":2,"price":32000}],"from":"cash"}`)
	if a, b := waiting(`"amount":31000`), waiting(`"amount":32000`); a != 1 || b != 1 {
		t.Errorf("two purchases of the same: %d and %d cards", a, b)
	}
	do("Ready.", `check {"lines":[{"item":"Sugar","counted":71}]}`, `check {"lines":[{"item":"Sugar","counted":72}]}`)
	if a, b := waiting(`"amount":71`), waiting(`"amount":72`); a != 0 || b != 1 {
		t.Errorf("one count put right: %d and %d cards", a, b)
	}
	do("The task is ready, the spending is not.", `change_tasks {"action":"add","person":"Seller A","title":"Buy ice"}`, `change_money {"action":"spend","amount":1000,"type":"utilities","from":"cash","date":"tomorrow"}`)
	said("The task is ready, the spending is not.")
	// Refused first, and never put right: still its own words.
	k.turn(&script{steps: []func(int) (model.Answer, error){
		use(`change_money {"action":"spend","amount":1000,"type":"utilities","from":"cash","date":"tomorrow"}`),
		use(`change_tasks {"action":"add","person":"Seller A","title":"Buy ice"}`), say("Not the spending.")}}, `{"text":"do this please"}`)
	said("Not the spending.")
	// Five are the most in one answer: only its own words say what is still to do (task 169).
	five := []string{}
	for _, name := range []string{"Melon", "Mango", "Peach", "Grape", "Apple"} {
		five = append(five, `change_stock {"action":"add_item","item":"`+name+`","unit":"bottle"}`)
	}
	do("Here are the first 4.", five[:4]...)
	said("Check each one, then tap its button.")
	do("Here are the first 5. Tell me when to do Lemon.", five...)
	said("Here are the first 5. Tell me when to do Lemon.")
	// A pocket's name after English is no Indonesian message.
	k.turn(&script{steps: []func(int) (model.Answer, error){use(`change_money {"action":"spend","amount":1000,"type":"utilities","from":"cash"}`), say("Siap.")}}, `{"text":"Tunai"}`)
	said("Tap Save if it's right.")
}

// TestAssistantChangeInVIP: a colleague without the Office sees that a card is there, not the money on it.
func TestAssistantChangeInVIP(t *testing.T) {
	k := newVip(t, testkit.Options{})
	root := k.say(testkit.AdminA, "New menu", "")
	got := k.asks(&script{steps: []func(int) (model.Answer, error){use(`change_products {"action":"add","product":"Lychee","price":13000}`), say("Tap Save.")}},
		testkit.AdminA, "@Assistant new product Lychee 13rb", root.ID)
	if c := got.Answer.Cards[0]; len(c.Rows) == 0 || c.Title == "" {
		t.Errorf("for the admin: %+v", c)
	}
	seen := k.last(testkit.SellerA, root.ID).Answer
	if c := seen.Cards[0]; len(c.Rows) != 0 || len(c.Warn) != 0 {
		t.Errorf("for a seller: %+v", c)
	}
	if status, _ := k.tap(testkit.SellerA, seen.Cards[0].ID, "confirm"); status == http.StatusOK && count(t, k.pool, `SELECT count(*) FROM tenant_products WHERE name = 'Lychee'`) != 0 {
		t.Error("a seller saved the admin's change")
	}
}
