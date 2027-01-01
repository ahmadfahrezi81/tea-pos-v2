package domain

import "strings"

// NameMax is the most letters in a person's or a store's name; the contract's maxLength says the same.
const NameMax = 40

// OneLine is a name on one line, its spaces single.
func OneLine(name string) string { return strings.Join(strings.Fields(name), " ") }

// ShortName is a name nobody typed here (Google's), cut to what we keep.
func ShortName(name string) string {
	letters := []rune(OneLine(name))
	return strings.TrimSpace(string(letters[:min(len(letters), NameMax)]))
}
