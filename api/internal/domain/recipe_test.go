package domain

import (
	"math"
	"testing"
)

func TestRecipeCups(t *testing.T) {
	for _, c := range []struct {
		amount, holds string
		want          float64
	}{
		{"40 g", "1 kg", 25},
		{"About 40 grams", "1kg", 25},
		{"2,5 g", "100 g", 40},
		{"2.5g", "100 gr", 40},
		{"40-60 g", "1.000 g", 20},
		{"20 ml", "0,5 liter", 25},
		{"20 ml", "25 cups", 25},
		{"", "25 cups", 25},
		{"to taste", "25 cups", 25},
		{"1", "50", 50},
		{"1 cup", "50 cups", 50},
		{"2", "50 cups", 25},
		{"1 pcs", "1.000", 1000},
		{"1/2 scoop", "20 scoops", 40},
		// Not known: a word against another, nothing to go by, or less than a cup.
		{"2 scoops", "1 kg", 0},
		{"40 g", "", 0},
		{"to taste", "1 kg", 0},
		{"", "", 0},
		{"1 kg", "40 g", 0},
		{"0 g", "1 kg", 0},
	} {
		if got := RecipeCups(c.amount, c.holds); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%q of %q: %v, want %v", c.amount, c.holds, got, c.want)
		}
	}
}

func TestRecipeGrams(t *testing.T) {
	for amount, want := range map[string]float64{"2 g": 2, "about 2,5 gram": 2.5, "3": 3, "2-3 g": 2.5, "0.01 kg": 10, "20 ml": 0, "to taste": 0, "": 0} {
		if got := RecipeGrams(amount); math.Abs(got-want) > 1e-9 {
			t.Errorf("%q: %v, want %v", amount, got, want)
		}
	}
}
