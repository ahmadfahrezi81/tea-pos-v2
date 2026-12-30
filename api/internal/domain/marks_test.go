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
