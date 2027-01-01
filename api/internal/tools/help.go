package tools

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
)

// The apps' Help, copied in by generate (api/package.json) so Go and the screens never differ.
//
//go:embed help/*.json
var helpFiles embed.FS

type helpGroup struct {
	Title  string `json:"title"`
	Topics []struct {
		Title  string   `json:"title"`
		Points []string `json:"points"`
		If     string   `json:"if"`
	} `json:"topics"`
}

type HelpInput struct {
	Question string `json:"question" jsonschema:"what the person wants to do, in their own words and language, nothing added"`
}

type HelpOutput struct {
	Topics []HelpTopic `json:"topics" jsonschema:"the best matches, at most 3; empty when Help has nothing on it: then say so, never guess"`
}

type HelpTopic struct {
	App    string   `json:"app" jsonschema:"where it is done: seller (the selling phone app), backoffice (the Office) or center (the Tea-Center); say which when it is not the app they are in"`
	Group  string   `json:"group"`
	Title  string   `json:"title"`
	Points []string `json:"points"`
	If     string   `json:"if,omitempty" jsonschema:"what to do when it does not work"`
}

var helpTool = define(Tool{
	Name: "help",
	Description: "How to do something in the apps, from their own Help screens (only the apps this person has, English and Indonesian): " +
		"the 3 best topics for a question, never a whole file. Answer from these points; if none fit, say Help has nothing on it.",
	Access: auth.SignedIn.InTenant(),
}, func(_ context.Context, s *Session, in HelpInput) (HelpOutput, error) {
	words := helpWords(in.Question)
	if len(words) == 0 {
		return HelpOutput{}, fmt.Errorf("question: say what the person wants to do")
	}
	apps := s.helpApps()
	langs := []string{"en", "id"}
	if s.Language == "id" {
		langs = []string{"id", "en"}
	}
	best, top := HelpOutput{Topics: []HelpTopic{}}, 0
	for _, lang := range langs {
		type scored struct {
			topic HelpTopic
			score int
		}
		var found []scored
		for _, app := range apps {
			raw, err := helpFiles.ReadFile("help/" + app + "." + lang + ".json")
			if err != nil {
				return HelpOutput{}, err
			}
			var groups []helpGroup
			if err := json.Unmarshal(raw, &groups); err != nil {
				return HelpOutput{}, err
			}
			for _, g := range groups {
				for _, t := range g.Topics {
					title := helpWords(t.Title + " " + g.Title)
					body := helpWords(strings.Join(t.Points, " ") + " " + t.If)
					score := 0
					for _, w := range words {
						if slices.Contains(title, w) {
							score += 3
						} else if slices.Contains(body, w) {
							score++
						}
					}
					// A title word, or two words of its points: one stray word is no answer.
					if score >= 2 {
						found = append(found, scored{HelpTopic{app, g.Title, t.Title, t.Points, t.If}, score})
					}
				}
			}
		}
		if len(found) == 0 {
			continue
		}
		slices.SortStableFunc(found, func(a, b scored) int { return b.score - a.score })
		// The question's own language matches best; a tie goes to the person's.
		if found[0].score <= top {
			continue
		}
		top = found[0].score
		best = HelpOutput{Topics: []HelpTopic{}}
		for i, f := range found {
			if i == 3 || f.score < found[0].score/2 {
				break
			}
			best.Topics = append(best.Topics, f.topic)
		}
	}
	return best, nil
})

// helpApps is whose Help the person reads: the app they are in first (it wins a tie); with an Office
// level also the others', since they show their staff how.
func (s *Session) helpApps() []string {
	apps := []string{s.App}
	if s.Office() {
		for _, app := range []string{office, "seller", "center"} {
			if app != s.App {
				apps = append(apps, app)
			}
		}
	}
	return apps
}

// stop is the words too common to tell topics apart, in both languages.
var stop = map[string]bool{
	"how": true, "like": true, "the": true, "and": true, "can": true, "what": true, "when": true, "why": true, "does": true,
	"for": true, "with": true, "this": true, "that": true, "you": true, "your": true, "are": true, "not": true, "new": true, "all": true, "from": true,
	// The app they are using, not what they want to do.
	"backoffice": true,
	"bagaimana":  true, "gimana": true, "cara": true, "yang": true, "dan": true, "untuk": true, "dengan": true, "ini": true,
	"itu": true, "apa": true, "kenapa": true, "tidak": true, "bisa": true, "saya": true, "kamu": true, "baru": true, "semua": true, "dari": true,
}

// helpWords is a text's words, folded, three letters or more, without the common ones, cut to a
// rough stem so close, closed and closing meet, add and adding, and membuka and buka.
func helpWords(s string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(folded(s), func(r rune) bool { return !('a' <= r && r <= 'z' || '0' <= r && r <= '9') }) {
		if len(w) < 3 || stop[w] {
			continue
		}
		for _, end := range []string{"ing", "ed", "s", "e"} {
			if len(w) >= len(end)+3 && strings.HasSuffix(w, end) {
				w = strings.TrimSuffix(w, end)
			}
		}
		out = append(out, root(w))
	}
	return out
}

// root drops an Indonesian verb's me- prefix, so buka and membuka, tutup and menutup meet.
func root(w string) string {
	for _, p := range []struct{ prefix, lost string }{{"meny", "s"}, {"meng", ""}, {"mem", "p"}, {"men", "t"}} {
		rest, ok := strings.CutPrefix(w, p.prefix)
		if !ok || len(rest) < 3 {
			continue
		}
		if strings.ContainsRune("aiueo", rune(rest[0])) {
			rest = p.lost + rest
		}
		if len(rest) >= 4 {
			return rest
		}
	}
	return w
}
