package domain

import "testing"

func TestMarks(t *testing.T) {
	for in, want := range map[string]string{
		"You are *Rp 3.000 short*, **really**.": "You are Rp 3.000 short, really.",
		"*a* *b* *c*":                           "a b c",
		"> Hi *all*\n> pay `123 456`":           "Hi all\npay 123 456",
		"2*3*4, promo*, * a *, >.<":             "2*3*4, promo*, * a *, >.<",
	} {
		if got := PlainMarks(in); got != want {
			t.Errorf("PlainMarks(%q) = %q, want %q", in, got, want)
		}
	}
	if got := OneStar("**Rp 5**, Rp *1.500* and *six*"); got != "*Rp 5*, *Rp 1.500* and *six*" {
		t.Errorf("OneStar = %q", got)
	}
}

func TestTagPerson(t *testing.T) {
	for body, want := range map[string]string{
		"Two orders today.":         "@Budi Santoso Two orders today.",
		"Budi — two orders.":        "@Budi Santoso two orders.",
		"Budi, two orders.":         "@Budi Santoso two orders.",
		"@Budi Santoso two orders.": "@Budi Santoso two orders.",
		"Budi Santoso: two orders.": "@Budi Santoso two orders.",
		"Budi sold 5 cups.":         "@Budi Santoso Budi sold 5 cups.",
		"Budiman, two orders.":      "@Budi Santoso Budiman, two orders.",
		"@Budi Hartono sold 5.":     "@Budi Santoso @Budi Hartono sold 5.",
		"> Hi team":                 "@Budi Santoso\n> Hi team",
		"- Kedai A: 5":              "@Budi Santoso\n- Kedai A: 5",
		"*Rp 5.000* so far.":        "@Budi Santoso *Rp 5.000* so far.",
	} {
		if got := TagPerson(body, "Budi Santoso"); got != want {
			t.Errorf("%q: %q, want %q", body, got, want)
		}
	}
}
