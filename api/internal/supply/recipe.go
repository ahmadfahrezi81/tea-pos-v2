package supply

import (
	"encoding/json"
	"math"
	"slices"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
)

// ReadRecipe is the recipe with what each line says worked out, and how much of one of each item a cup takes by
// it: an item on two lines goes by the first. listed leaves out the ones no longer on the list; nil: all stay.
func ReadRecipe(raw []byte, listed func(id string) bool) ([]contract.SupplyRecipeGroup, map[string]float64, error) {
	kept := []contract.SupplyRecipeGroupFields{}
	if err := json.Unmarshal(raw, &kept); err != nil {
		return nil, nil, err
	}
	takes := map[string]float64{}
	groups := make([]contract.SupplyRecipeGroup, len(kept))
	for i, g := range kept {
		groups[i] = contract.SupplyRecipeGroup{Title: g.Title, Lines: make([]contract.SupplyRecipeLine, len(g.Lines))}
		for j, f := range g.Lines {
			if listed != nil {
				f.Items = slices.DeleteFunc(f.Items, func(id string) bool { return !listed(id) })
			}
			l := contract.SupplyRecipeLine{SupplyRecipeLineFields: f}
			if cups := domain.RecipeCups(f.Amount, f.Holds); cups > 0 {
				l.Cups = int(math.Round(cups))
				l.Again = len(f.Items) > 0
				for _, id := range f.Items {
					if takes[id] == 0 {
						takes[id], l.Again = 1/cups, false
					}
				}
			}
			groups[i].Lines[j] = l
		}
	}
	return groups, takes, nil
}
