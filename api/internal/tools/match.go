package tools

import (
	"fmt"
	"strings"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
)

// fold makes names comparable: case and the common accents ignored (Désy is desy).
var fold = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ä", "a", "ã", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "ö", "o", "õ", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u", "ñ", "n", "ç", "c",
)

func folded(s string) string { return fold.Replace(strings.ToLower(strings.TrimSpace(s))) }

// matches is every item a name means: an exact match (case and accents ignored) wins alone, else
// every item whose name contains it. Two people with one name both come back (item 34).
func matches[T any](name string, items []T, nameOf func(T) string) []T {
	want := folded(name)
	var exact, part []T
	for _, it := range items {
		got := folded(nameOf(it))
		switch {
		case got == want:
			exact = append(exact, it)
		case want != "" && strings.Contains(got, want):
			part = append(part, it)
		}
	}
	if len(exact) > 0 {
		return exact
	}
	return part
}

// match is the one item a name means; none or several is an error that lists the choices, never a pick.
func match[T any](name string, items []T, nameOf func(T) string, what string) (T, error) {
	var zero T
	found := matches(name, items, nameOf)
	names := func(list []T) string {
		var out []string
		for i, it := range list {
			if i == 20 {
				return strings.Join(out, ", ") + fmt.Sprintf(" and %d more: use find", len(list)-20)
			}
			out = append(out, nameOf(it))
		}
		return strings.Join(out, ", ")
	}
	switch len(found) {
	case 1:
		return found[0], nil
	case 0:
		return zero, fmt.Errorf("no %s called %q; there are: %s", what, name, names(items))
	default:
		return zero, fmt.Errorf("%q matches more than one %s: %s. Ask which one", name, what, names(found))
	}
}

// tagged is the person tagged in the question with exactly this name; nil when there is none, or
// more than one. Never by a part of it: "Dewi" may be somebody else.
func (s *Session) tagged(name string) *Tag { return s.picked(name, "") }

func (s *Session) picked(name, kind string) *Tag {
	want := folded(strings.TrimPrefix(strings.TrimSpace(name), "@"))
	var found *Tag
	for i, p := range s.Tagged {
		if p.Kind != kind || folded(p.Name) != want {
			continue
		}
		if found != nil {
			return nil
		}
		found = &s.Tagged[i]
	}
	return found
}

// matchPerson is match for people: someone tagged is found by their id, so two people with one name
// are never mixed up.
func matchPerson[T any](s *Session, name string, items []T, nameOf, idOf func(T) string, what string) (T, error) {
	if p := s.tagged(name); p != nil {
		for _, it := range items {
			if idOf(it) == p.ID {
				return it, nil
			}
		}
		var zero T
		return zero, fmt.Errorf("%s, tagged in the question, is not a %s", p.Name, what)
	}
	return match(strings.TrimPrefix(strings.TrimSpace(name), "@"), items, nameOf, what)
}

func uacName(p contract.UacPerson) string { return p.Name }
func uacID(p contract.UacPerson) string   { return p.ID }

func payoutName(p contract.Payout) string { return p.Name }
func payoutUser(p contract.Payout) string { return p.UserID }
