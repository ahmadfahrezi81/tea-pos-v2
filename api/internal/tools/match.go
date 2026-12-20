package tools

import (
	"fmt"
	"strings"
)

// match finds what a name means among names: an exact match (case ignored) wins, else every name
// containing it. More than one is returned as choices, never picked (item 34).
func match[T any](name string, items []T, nameOf func(T) string, what string) (T, error) {
	var zero T
	want := strings.ToLower(strings.TrimSpace(name))
	var found []T
	for _, it := range items {
		if strings.ToLower(nameOf(it)) == want {
			return it, nil
		}
		if want != "" && strings.Contains(strings.ToLower(nameOf(it)), want) {
			found = append(found, it)
		}
	}
	switch len(found) {
	case 1:
		return found[0], nil
	case 0:
		all := make([]string, len(items))
		for i, it := range items {
			all[i] = nameOf(it)
		}
		return zero, fmt.Errorf("no %s called %q; there are: %s", what, name, strings.Join(all, ", "))
	default:
		names := make([]string, len(found))
		for i, it := range found {
			names[i] = nameOf(it)
		}
		return zero, fmt.Errorf("%q matches more than one %s: %s. Ask which one", name, what, strings.Join(names, ", "))
	}
}
