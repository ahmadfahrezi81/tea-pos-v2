package domain

import (
	"strings"
	"testing"
)

func TestNames(t *testing.T) {
	if got := OneLine("  Budi\n Santoso "); got != "Budi Santoso" {
		t.Errorf("one line: %q", got)
	}
	if got := ShortName(strings.Repeat("é", 39) + " bc"); got != strings.Repeat("é", 39) {
		t.Errorf("cut: %q", got)
	}
	if got := ShortName("Budi"); got != "Budi" {
		t.Errorf("a short one: %q", got)
	}
}
