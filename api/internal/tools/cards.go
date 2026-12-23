package tools

import (
	"regexp"
	"strings"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
)

// cardRef names a screen in a tool's answer (its card field): the model ends its answer with the
// one it wants under it, and Go fills the card from the database.
func cardRef(kind, id string) string { return kind + ":" + id }

var cardLine = regexp.MustCompile(`(?mi)^[ \t]*[*_` + "`" + `\[(]*card:[ \t]*([a-z_]+:[0-9a-z-]+)[*_` + "`" + `\]).]*[ \t]*$`)

// TakeCard takes the card's line out of the model's answer. The card counts only when one of the
// turn's own tool answers (results) named it.
func TakeCard(answer string, results []string) (string, *chatevent.Link) {
	found := cardLine.FindAllStringSubmatch(answer, -1)
	if len(found) == 0 {
		return answer, nil
	}
	answer = strings.TrimSpace(cardLine.ReplaceAllString(answer, ""))
	ref := found[len(found)-1][1]
	for _, r := range results {
		if strings.Contains(r, `"card":"`+ref+`"`) {
			kind, id, _ := strings.Cut(ref, ":")
			return answer, &chatevent.Link{Kind: kind, ID: id}
		}
	}
	return answer, nil
}
