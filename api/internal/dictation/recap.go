package dictation

import (
	"cmp"
	"context"
	_ "embed"
	"fmt"
	"strings"
)

// The evals (recap_test.go) try it: run them before changing it.
//
//go:embed recap.md
var recapRules string

const chatURL = "https://openrouter.ai/api/v1/chat/completions"

// Recap is what was said, once and clean: fillers, repeats and restarts gone, misheard words put right.
func (c *Client) Recap(ctx context.Context, said string, words []string) (text string, cost float64, err error) {
	type message struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	var out struct {
		Choices []struct {
			Message      message `json:"message"`
			FinishReason string  `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			Cost float64 `json:"cost"`
		} `json:"usage"`
	}
	err = c.post(ctx, cmp.Or(c.ChatURL, chatURL), c.OpenRouterKey, map[string]any{
		"models": c.Models,
		"messages": []message{
			{"system", strings.Replace(recapRules, "{words}", strings.Join(words, ", "), 1)},
			{"user", "<said>" + said + "</said>"},
		},
		"max_tokens":  1000,
		"temperature": 0,
		"reasoning":   map[string]any{"enabled": false},
		"provider":    map[string]any{"zdr": true, "data_collection": "deny", "only": c.Hosts},
		"usage":       map[string]any{"include": true},
	}, &out)
	if err == nil && (len(out.Choices) == 0 || out.Choices[0].FinishReason != "stop") {
		err = fmt.Errorf("no whole answer in the reply")
	}
	if err != nil {
		return "", out.Usage.Cost, err
	}
	return unquoted(out.Choices[0].Message.Content), out.Usage.Cost, nil
}
