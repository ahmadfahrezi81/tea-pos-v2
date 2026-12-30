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
