package domain

import "testing"

func TestRecapKeeps(t *testing.T) {
	for _, c := range []struct {
		name, said, clean string
		want              bool
	}{
		{"fillers gone", "um berapa cups, eh, berapa cups kemarin", "Berapa cups kemarin?", true},
		{"the correction stays", "3 packs, no, 5 packs of sugar", "5 packs of sugar.", true},
		{"number words", "tiga, eh bukan, lima pack gula", "Lima pack gula.", true},
		{"thousands written the other way", "harganya 50,000 per pack", "Harganya 50.000 per pack.", true},
		{"a number nobody said", "3 packs, no, 5 packs", "8 packs.", false},
		{"a word nobody said", "lima pack gula", "Lima puluh pack gula.", false},
		{"a decimal is not a whole number", "2.5 kg gula", "25 kg gula.", false},
		{"a time", "buka jam 9:30", "Buka jam 9:30.", true},
		{"a time changed", "buka jam 9:30", "Buka jam 9:00.", false},
		{"nothing left", "um, eh", "", false},
		{"an answer", "apa itu variance", "Variance adalah selisih antara cups yang terjual dan cups yang dihitung saat closing.", false},
	} {
		if got := RecapKeeps(c.said, c.clean); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}
