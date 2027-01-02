//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// TestSupplyRecipe: only an Office admin's; free lines, kept as typed; what can be read says how many cups one is
// enough for, which the stock then goes down by; nobody's change is written over.
func TestSupplyRecipe(t *testing.T) {
	k := newSupply(t)
	setLevel(t, k.pool, testkit.SellerA, "center", "member")
	k.as(testkit.SellerA, "center").refused("not_allowed", http.MethodGet, "/supply/recipe", "")
	setLevel(t, k.pool, testkit.SellerA, "backoffice", "member")
	for _, user := range []string{testkit.GuestA, testkit.SellerA} {
		k.as(user, "backoffice").refused("not_allowed", http.MethodGet, "/supply/recipe", "")
		k.as(user, "backoffice").refused("not_allowed", http.MethodPut, "/supply/recipe", `{"groups":[]}`)
	}
	get := func() contract.SupplyRecipe {
		t.Helper()
		var out contract.SupplyRecipeOutput
		k.must(http.MethodGet, "/supply/recipe", "", &out.Body)
		return out.Body
	}
	if r := get(); r.Groups == nil || len(r.Groups) != 0 || r.UpdatedAt != "" {
		t.Errorf("none yet: %+v", r)
	}

	sugar := k.add(`{"name":"Sugar","unit":"pack"}`)
	lychee := k.add(`{"name":"Lychee syrup","unit":"bottle"}`)
	peach := k.add(`{"name":"Peach syrup","unit":"bottle"}`)
	groups := `[{"title":" Every tea ","lines":[
		{"what":" Sugar ","amount":"about 40 g","holds":"1 kg","items":["` + sugar + `"]},
		{"what":"Ice","amount":"to taste"},{"what":"A bit less for Lemon"},{"what":"  "}]},
		{"title":"Flavoured","lines":[
		{"what":"Any syrup","amount":"20 ml","holds":"25 cups","items":["` + lychee + `","` + peach + `"]},
		{"what":"Sugar again","amount":"10 g","holds":"1 kg","items":["` + sugar + `"]}]}]`
	k.must(http.MethodPut, "/supply/recipe", `{"groups":`+groups+`}`, nil)
	r := get()
	if len(r.Groups) != 2 || r.Groups[0].Title != "Every tea" || len(r.Groups[0].Lines) != 3 || r.UpdatedBy != "Admin A" {
		t.Fatalf("saved: %+v", r)
	}
	if l := r.Groups[0].Lines[0]; l.What != "Sugar" || l.Amount != "about 40 g" || l.Cups != 25 || l.Again {
		t.Errorf("sugar: %+v", l)
	}
	if l := r.Groups[0].Lines[1]; l.Amount != "to taste" || l.Cups != 0 {
		t.Errorf("to taste: %+v", l)
	}
	if l := r.Groups[1].Lines[0]; l.Cups != 25 || len(l.Items) != 2 || l.Again {
		t.Errorf("every syrup: %+v", l)
	}
	if l := r.Groups[1].Lines[1]; !l.Again {
		t.Errorf("sugar a second time: %+v", l)
	}

	// From an older one, or as if there were none: refused, and nothing is lost.
	k.refused("supply_recipe_changed", http.MethodPut, "/supply/recipe", `{"groups":[]}`)
	k.refused("supply_recipe_changed", http.MethodPut, "/supply/recipe", `{"groups":[],"seen":"2026-01-01T00:00:00Z"}`)
	if len(get().Groups) != 2 {
		t.Error("written over")
	}

	k.must(http.MethodDelete, "/supply/items/"+peach, "", nil)
	if l := get().Groups[1].Lines[0]; len(l.Items) != 1 || l.Items[0] != lychee {
		t.Errorf("a removed item stays on its line: %+v", l)
	}
	k.must(http.MethodPut, "/supply/recipe", `{"groups":[],"seen":"`+r.UpdatedAt+`"}`, nil)
	if len(get().Groups) != 0 {
		t.Error("not emptied")
	}
}

// TestSupplyGrams: something weighed takes a cup's own grams, whatever one pack holds.
func TestSupplyGrams(t *testing.T) {
	k := newSupply(t)
	giveChat(t, k.pool, testkit.AdminA, "admin")
	tea, sugar := k.add(`{"name":"Loose tea","unit":"gram","watched":true}`), k.add(`{"name":"Sugar","unit":"pack"}`)
	k.must(http.MethodPut, "/supply/recipe", `{"groups":[{"title":"Every tea","lines":[
		{"what":"Tea","amount":"2 g","items":["`+tea+`"]},{"what":"Both","amount":"4 g","holds":"100 g","items":["`+tea+`","`+sugar+`"]}]}]}`, nil)
	var r contract.SupplyRecipeOutput
	k.must(http.MethodGet, "/supply/recipe", "", &r.Body)
	if l := r.Body.Groups[0].Lines[0]; l.Grams != 2 || l.Cups != 0 || l.Again {
		t.Errorf("tea: %+v", l)
	}
	if l := r.Body.Groups[0].Lines[1]; l.Grams != 4 || l.Cups != 25 || l.Again {
		t.Errorf("both: %+v", l)
	}

	k.exec(`INSERT INTO supply_item_products (item_id, product_id, tenant_id) VALUES ($1, $2, $3)`, tea, k.drink(tenantA), tenantA)
	k.hundredADay(tenantA, storeACentral, testkit.SellerA, "2026-09-20", "2026-10-20")
	k.counted(tenantA, tea, "2026-10-10 20:00", 1500)
	if _, err := (chatevent.Poster{Pool: k.pool}).SupplyWarning(t.Context(), uuid(t, tenantA), clockAt("2026-10-16 08:00")); err != nil {
		t.Fatal(err)
	}
	if got := k.vip("backoffice", chatevent.SupplyLow); len(got) != 1 || got[0].Body != "Loose tea: about 500 g left, 2 days." {
		t.Errorf("told: %+v", got)
	}
}
