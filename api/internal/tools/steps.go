package tools

import (
	"encoding/json"
	"strings"
)

// stepAbout and stepWhen are the fields of the tools' inputs that say, in a few words, what a call is
// about: the first two and the first one that are there.
var (
	stepAbout = []string{"title", "item", "product", "name", "person", "store", "chat", "channel"}
	stepWhen  = []string{"when", "period", "month", "date", "day"}
)

// maxStepWord is how much of one a phone's line has room for.
const maxStepWord = 40

// StepWords is what a call the model made is about, for the person waiting on it.
func StepWords(input string) (about, when string) {
	var in map[string]any
	if json.Unmarshal([]byte(input), &in) != nil {
		return "", ""
	}
	said := func(fields []string, most int) string {
		var out []string
		for _, f := range fields {
			if v, _ := in[f].(string); v != "" && len(out) < most {
				if r := []rune(v); len(r) > maxStepWord {
					v = string(r[:maxStepWord]) + "…"
				}
				out = append(out, v)
			}
		}
		return strings.Join(out, " · ")
	}
	return said(stepAbout, 2), said(stepWhen, 1)
}
