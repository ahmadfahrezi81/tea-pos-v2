// Package dictation writes down what a person says to the Assistant (task 170). Live, the phone talks
// to Soniox itself with a key that works once, for a minute; when that fails, the whole recording is
// written down by Voxtral through OpenRouter. Neither keeps the sound, and nor do we.
package dictation

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	// Model is Soniox's live one.
	Model = "stt-rt-v6"
	// MinuteCost is what a minute of it costs, in US dollars; each start counts as a full one.
	MinuteCost = 0.002

	writeModel = "mistralai/voxtral-small-transcribe-3-1"
	sonioxURL  = "https://api.soniox.com/v1/auth/temporary-api-key"
	writeURL   = "https://openrouter.ai/api/v1/audio/transcriptions"
	// maxSeconds is the phone's own 60 and a little for the last words.
	maxSeconds = 65
)

var (
	Languages = []string{"id", "en"}
	// Words people say here that are heard wrong without help, beside the stores' and drinks' names.
	Words = []string{"VIP", "cups", "opening", "closing", "stock check", "sedotan", "karung"}
)

type Client struct {
	SonioxKey, OpenRouterKey string
	// The services' addresses; tests pass their own.
	SonioxURL, WriteURL string
	HTTP                *http.Client
}

// New is nil without Soniox's key: dictation is off.
func New(sonioxKey, openRouterKey string) *Client {
	if sonioxKey == "" {
		return nil
	}
	return &Client{SonioxKey: sonioxKey, OpenRouterKey: openRouterKey, HTTP: &http.Client{}}
}

// Key is a phone's own: one stream, started within a minute.
func (c *Client) Key(ctx context.Context) (string, error) {
	// The phone is already recording: better the other way soon than this one late.
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var out struct {
		Key string `json:"api_key"`
	}
	err := c.post(ctx, cmp.Or(c.SonioxURL, sonioxURL), c.SonioxKey, map[string]any{
		"usage_type": "transcribe_websocket", "expires_in_seconds": 60, "single_use": true, "max_session_duration_seconds": maxSeconds,
	}, &out)
	if err == nil && out.Key == "" {
		err = fmt.Errorf("no key in the answer")
	}
	return out.Key, err
}

// Write writes down a whole recording; empty when nothing was said.
func (c *Client) Write(ctx context.Context, audio []byte, format string, words []string) (text string, cost float64, err error) {
	var out struct {
		Text  string `json:"text"`
		Usage struct {
			Cost float64 `json:"cost"`
		} `json:"usage"`
	}
	err = c.post(ctx, cmp.Or(c.WriteURL, writeURL), c.OpenRouterKey, map[string]any{
		"model":       writeModel,
		"input_audio": map[string]any{"data": audio, "format": format},
		"provider": map[string]any{
			"zdr": true, "data_collection": "deny",
			"options": map[string]any{"mistral": map[string]any{"context_bias": single(words)}},
		},
	}, &out)
	return unquoted(out.Text), out.Usage.Cost, err
}

// unquoted: Voxtral sometimes puts the whole of it in quotation marks.
func unquoted(text string) string {
	text = strings.TrimSpace(text)
	if in, ok := strings.CutPrefix(text, `"`); ok && strings.Count(text, `"`) == 2 {
		if in, ok := strings.CutSuffix(in, `"`); ok {
			return in
		}
	}
	return text
}

// single splits names into words: Voxtral takes no spaces, and at most 100.
func single(words []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, w := range strings.Fields(strings.Join(words, " ")) {
		if !seen[w] && len(out) < 100 {
			seen[w] = true
			out = append(out, w)
		}
	}
	return out
}

func (c *Client) post(ctx context.Context, url, key string, body, out any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return err
	}
	if res.StatusCode >= 300 {
		return fmt.Errorf("%d: %.300s", res.StatusCode, data)
	}
	return json.Unmarshal(data, out)
}
