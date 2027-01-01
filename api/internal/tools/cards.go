package tools

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
)

// cardRef names a screen in a tool's answer (its card field): the model ends its answer with the
// one it wants under it, and Go fills the card from the database.
func cardRef(kind, id string) string { return kind + ":" + id }

var cardLine = regexp.MustCompile(`(?mi)^[ \t]*[*_` + "`" + `\[(]*card:[ \t]*([a-z_]+:[^\n]*?)[*_` + "`" + `\]).]*[ \t]*$`)

// cardField is a cardRef in a tool's answer; never the first field, and never words with a space.
var cardField = regexp.MustCompile(`,"card":"[a-z_]+:[0-9a-z-]+"`)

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

// CardOf is a preview as the phone draws it, from the tool's answer it was made by at made.
func CardOf(tool, content string, made time.Time) *contract.AssistantCard {
	c := &contract.AssistantCard{Action: "post", ExpiresAt: made.Add(domain.PreviewTTL).UTC().Format(time.RFC3339)}
	switch tool {
	case "buy", "check", "cost":
		fillSupplyCard(c, tool, content)
		return c
	case "post":
		var p PostOutput
		_ = json.Unmarshal([]byte(content), &p)
		c.Channel, c.Thread, c.Text, c.Tagged, c.Screen = p.Channel, p.Thread, p.Text, p.Tagged, p.Card
		return c
	}
	if strings.HasPrefix(tool, "change_") {
		c.Action = "change"
		_ = json.Unmarshal([]byte(content), &c.AssistantChange)
		return c
	}
	var p ApproveOutput
	_ = json.Unmarshal([]byte(content), &p)
	c.Action, c.Count, c.Amount = p.Decision, p.Count, p.Amount
	for _, x := range p.People {
		c.People = append(c.People, contract.AssistantCardPerson(x))
	}
	return c
}
