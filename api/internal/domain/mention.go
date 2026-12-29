package domain

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Mentions reads who body names (task 102): @everyone, and the indexes of names written as
// "@Full Name". At each @ the longest name wins and must end there, so "@Ahmad Fahrezi" does not
// name "Ahmad" too; everyone sharing that name is named.
func Mentions(body string, names []string) (everyone bool, named []int) {
	seen := map[int]bool{}
	for i := strings.IndexByte(body, '@'); i >= 0; {
		rest := body[i+1:]
		if ends(rest, "everyone") {
			everyone = true
		} else {
			var best []int
			for j, name := range names {
				switch {
				case !ends(rest, name):
				case len(best) == 0 || len(name) > len(names[best[0]]):
					best = []int{j}
				case len(name) == len(names[best[0]]):
					best = append(best, j)
				}
			}
			for _, j := range best {
				if !seen[j] {
					seen[j] = true
					named = append(named, j)
				}
			}
		}
		next := strings.IndexByte(rest, '@')
		if next < 0 {
			break
		}
		i += 1 + next
	}
	return everyone, named
}

// ends: s starts with name, and no letter or digit follows it.
func ends(s, name string) bool {
	if name == "" || !strings.HasPrefix(s, name) {
		return false
	}
	r, _ := utf8.DecodeRuneInString(s[len(name):])
	return r == utf8.RuneError || !(unicode.IsLetter(r) || unicode.IsDigit(r))
}

// TagsAssistant: body tags the Assistant, @Assistant as picked or typed small, and not someone whose
// longer name starts so.
func TagsAssistant(body string, names []string) bool {
	_, named := Mentions(body, append(slices.Clone(names), "Assistant", "assistant", "Asisten", "asisten"))
	return slices.ContainsFunc(named, func(i int) bool { return i >= len(names) })
}
