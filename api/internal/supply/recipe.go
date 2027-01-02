package supply

import (
	"encoding/json"
	"math"
	"slices"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
)

// ReadRecipe is the recipe with what each line says worked out, and how much of one of each item a cup takes by
// it: an item on two lines goes by the first. unit is what an item is counted in; empty leaves it out, as one no
// longer on the list.
func ReadRecipe(raw []byte, unit func(id string) string) ([]contract.SupplyRecipeGroup, map[string]float64, error) {
	kept := []contract.SupplyRecipeGroupFields{}
	if err := json.Unmarshal(raw, &kept); err != nil {
		return nil, nil, err
	}
	byItem := map[string]float64{}
	groups := make([]contract.SupplyRecipeGroup, len(kept))
	for i, g := range kept {
		groups[i] = contract.SupplyRecipeGroup{Title: g.Title, Lines: make([]contract.SupplyRecipeLine, len(g.Lines))}
		for j, f := range g.Lines {
			f.Items = slices.DeleteFunc(f.Items, func(id string) bool { return unit(id) == "" })
			l := contract.SupplyRecipeLine{SupplyRecipeLineFields: f}
			cups, grams := domain.RecipeCups(f.Amount, f.Holds), domain.RecipeGrams(f.Amount)
			if len(f.Items) == 0 {
				l.Cups = int(math.Round(cups))
			}
			first := false
			for _, id := range f.Items {
				takes := 0.0
				if unit(id) == domain.Gram {
					l.Grams, takes = grams, grams
				} else if cups > 0 {
					l.Cups, takes = int(math.Round(cups)), 1/cups
				}
				if takes > 0 && byItem[id] == 0 {
					byItem[id], first = takes, true
				}
			}
			l.Again = (l.Cups > 0 || l.Grams > 0) && len(f.Items) > 0 && !first
			groups[i].Lines[j] = l
		}
	}
	return groups, byItem, nil
}
