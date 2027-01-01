package domain

import "testing"

func TestLanguage(t *testing.T) {
	for text, want := range map[string]string{
		"@Assistant sisa 5":                              "id",
		"@Assistant eh salah, 4":                         "id",
		"@Assistant baru masuk setelahnya":               "id",
		"tadi beli gula 5 kg 90rb dari kas":              "id",
		"@Assistant 5 left":                              "en",
		"We bought 10 kg of sugar for 180rb":             "en",
		"Post in General: we are closed for the holiday": "en",
		"kasnya, sejak kapan?":                           "id",
		"gajinya Rudi":                                   "id",
		"cash":                                           "",
		"Gula 5":                                         "id",
		"":                                               "",
	} {
		if got := Language(text); got != want {
			t.Errorf("Language(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestLanguageAfter(t *testing.T) {
	english := []string{"Which pocket was it paid from: Tunai, Bank or Tabungan?", "catat ya"}
	indonesian := []string{"Gula", "Dibayar dari mana: Cash atau Bank?"}
	for _, c := range []struct {
		text   string
		before []string
		want   string
	}{
		{"Tunai", english, "en"},
		{"Kedai Melati", english, "en"},
		{"Gula 5", english, "en"},
		{"gula habis", english, "id"},
		{"dari kas", english, "id"},
		{"ya", english, "id"},
		{"cash", indonesian, "id"},
		{"cash please", indonesian, "en"},
		{"ok", indonesian, "id"},
		{"", english, "en"},
		{"Tunai", nil, "id"},
		{"cash", nil, ""},
	} {
		if got := LanguageAfter(c.text, c.before); got != c.want {
			t.Errorf("LanguageAfter(%q, %q) = %q, want %q", c.text, c.before, got, c.want)
		}
	}
}
