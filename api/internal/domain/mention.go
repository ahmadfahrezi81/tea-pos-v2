package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Person is someone a message may name: their id and full name.
type Person struct {
	ID   string
	Name string
}

// Mentions reads who body names (task 102): @everyone, and each "@Full Name" of people. At each
// @ the longest name wins and must end there, so "@Ahmad Fahrezi" does not name "Ahmad" too;
// people sharing that name are all named.
func Mentions(body string, people []Person) (everyone bool, ids []string) {
	seen := map[string]bool{}
	for i := strings.IndexByte(body, '@'); i >= 0; {
		rest := body[i+1:]
		if ends(rest, "everyone") {
			everyone = true
		} else {
			best := ""
			for _, p := range people {
				if len(p.Name) > len(best) && ends(rest, p.Name) {
					best = p.Name
				}
			}
			for _, p := range people {
				if best != "" && p.Name == best && !seen[p.ID] {
					seen[p.ID] = true
					ids = append(ids, p.ID)
				}
			}
		}
		next := strings.IndexByte(rest, '@')
		if next < 0 {
			break
		}
		i += 1 + next
	}
	return everyone, ids
}

// ends: s starts with name, and no letter or digit follows it.
func ends(s, name string) bool {
	if name == "" || !strings.HasPrefix(s, name) {
		return false
	}
	r, _ := utf8.DecodeRuneInString(s[len(name):])
	return r == utf8.RuneError || !(unicode.IsLetter(r) || unicode.IsDigit(r))
}
