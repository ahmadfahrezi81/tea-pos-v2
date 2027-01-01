//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// TestSupplyRecipe: only the Office's; free lines, kept as typed; what can be read says how many cups one is
// enough for, which the stock then goes down by; nobody's change is written over.
func TestSupplyRecipe(t *testing.T) {
	k := newSupply(t)
	setLevel(t, k.pool, testkit.SellerA, "center", "member")
	k.as(testkit.SellerA, "center").refused("not_allowed", http.MethodGet, "/supply/recipe", "")
	k.as(testkit.GuestA, "backoffice").refused("not_allowed", http.MethodPut, "/supply/recipe", `{"groups":[]}`)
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
