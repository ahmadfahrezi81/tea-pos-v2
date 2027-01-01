// Package model is the Assistant's one way to a model: OpenRouter's chat completions, in its
// OpenAI shape, with no SDK (RFC: Assistant and MCP, item 8 and the OpenRouter section, task 135).
// Every failure is sorted once into a Kind (item 64); a call is retried once at most (item 65);
// after 5 failed calls in a row the breaker answers at once for a minute (item 66).
package model

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// URL is OpenRouter's chat completions.
const URL = "https://openrouter.ai/api/v1/chat/completions"

// Message is one entry of the conversation, in the OpenAI shape.
type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	Name       string     `json:"name,omitempty"`
	// Images go with the words, as data: addresses.
	Images []string `json:"-"`
}

// MarshalJSON writes a message with images as parts, the only shape that takes them.
func (m Message) MarshalJSON() ([]byte, error) {
	type plain Message
	if len(m.Images) == 0 {
		return json.Marshal(plain(m))
	}
	type part struct {
		Type  string            `json:"type"`
		Text  string            `json:"text,omitempty"`
		Image map[string]string `json:"image_url,omitempty"`
	}
	var parts []part
	// A photo without words: an empty text part is refused.
	if m.Content != "" {
		parts = append(parts, part{Type: "text", Text: m.Content})
	}
	for _, url := range m.Images {
		parts = append(parts, part{Type: "image_url", Image: map[string]string{"url": url}})
	}
	return json.Marshal(map[string]any{"role": m.Role, "content": parts})
}

// ToolCall is the model asking for one tool.
type ToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

// Tool is one tool the model may call.
type Tool struct {
	Type     string `json:"type"`
	Function struct {
		Name        string          `json:"name"`
		Description string          `json:"description"`
		Parameters  json.RawMessage `json:"parameters"`
	} `json:"function"`
}

// NewTool is a function tool.
func NewTool(name, description string, parameters json.RawMessage) Tool {
	t := Tool{Type: "function"}
	t.Function.Name, t.Function.Description, t.Function.Parameters = name, description, parameters
	return t
}

// Usage is what one call cost.
type Usage struct {
	In, Cached, Out int
	// Cost is OpenRouter's charge in US dollars.
	Cost float64
}

// Answer is the model's reply to one call.
type Answer struct {
	Message Message
	// Finish is why it stopped: stop, tool_calls, length.
	Finish string
	Model  string
	// Host is the provider OpenRouter sent it to.
	Host  string
	Usage Usage
}

// Kind sorts a failure by what happens next (item 64).
type Kind string

const (
	// Retry: a timeout, 429, 5xx (503: no host meets the rules now), an error mid-answer; tried once
	// more, then the turn stops.
	Retry Kind = "retry"
	// Budget: a spending limit is reached (403 with OpenRouter's limit_source), or no credit is left (402).
	Budget Kind = "budget"
	// Unavailable: a wrong key, a guardrail (401, 403, 404), or the breaker.
	Unavailable Kind = "unavailable"
	// Bug: we sent something wrong (400): logged with the request.
	Bug Kind = "bug"
)

// Error is a failed call.
type Error struct {
	Kind    Kind
	Status  int
	Message string
	// after is OpenRouter's Retry-After, for the one retry.
	after time.Duration
}

func (e *Error) Error() string {
	return fmt.Sprintf("model %s (%d): %s", e.Kind, e.Status, e.Message)
}

// Client calls OpenRouter. Models is the model and its fallbacks (OpenRouter's models), Hosts the
// providers allowed (empty: any that keeps no data).
type Client struct {
	Key    string
	URL    string
	Models []string
	Hosts  []string
	HTTP   *http.Client
	// Wait is how long before the one retry; 0 is 1.5 s (tests pass a millisecond).
	Wait time.Duration
	// MaxOut caps one answer, thinking included; 0 is maxOut.
	MaxOut int

	mu        sync.Mutex
	failures  int
	openUntil time.Time
	// why is what the breaker opened on: a used up budget is still that while it is open.
	why Kind
}

const (
	breakerFailures = 5
	breakerOpen     = time.Minute
	maxRetryAfter   = 10 * time.Second
)

// Chat sends one call: the conversation, the tools and the session (one chat, so the cache stays
// on one host). A failure that may pass is tried once more.
func (c *Client) Chat(ctx context.Context, session string, messages []Message, tools []Tool) (Answer, error) {
	if err := c.closed(); err != nil {
		return Answer{}, err
	}
	a, err := c.once(ctx, session, messages, tools)
	var e *Error
	if errors.As(err, &e) && e.Kind == Retry && ctx.Err() == nil {
		wait := c.Wait
		if wait == 0 {
			wait = 1500 * time.Millisecond
		}
		if e.after > 0 {
			wait = min(e.after, maxRetryAfter)
		}
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return Answer{}, err
		}
		a, err = c.once(ctx, session, messages, tools)
	}
	c.count(err)
	return a, err
}

// closed is the breaker: open, it answers at once without calling.
func (c *Client) closed() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Now().Before(c.openUntil) {
		return &Error{Kind: c.why, Message: "the model failed again and again: not called for a minute"}
	}
	return nil
}

func (c *Client) count(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var e *Error
	if err == nil || (errors.As(err, &e) && e.Kind == Bug) {
		c.failures = 0
		return
	}
	c.failures++
	if c.failures >= breakerFailures {
		c.failures, c.openUntil, c.why = 0, time.Now().Add(breakerOpen), Unavailable
		if e != nil && e.Kind == Budget {
			c.why = Budget
		}
	}
}

type request struct {
	Model     string    `json:"model,omitempty"`
	Models    []string  `json:"models,omitempty"`
	Session   string    `json:"session_id,omitempty"`
	Messages  []Message `json:"messages"`
	Tools     []Tool    `json:"tools,omitempty"`
	MaxTokens int       `json:"max_tokens"`
	Provider  provider  `json:"provider"`
	Usage     struct {
		Include bool `json:"include"`
	} `json:"usage"`
}

type provider struct {
	ZDR               bool     `json:"zdr"`
	DataCollection    string   `json:"data_collection"`
	RequireParameters bool     `json:"require_parameters"`
	Only              []string `json:"only,omitempty"`
}

type response struct {
	Model    string `json:"model"`
	Provider string `json:"provider"`
	Choices  []struct {
		Message      Message `json:"message"`
		FinishReason string  `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens        int     `json:"prompt_tokens"`
		CompletionTokens    int     `json:"completion_tokens"`
		Cost                float64 `json:"cost"`
		PromptTokensDetails struct {
			CachedTokens int `json:"cached_tokens"`
		} `json:"prompt_tokens_details"`
	} `json:"usage"`
	Error *struct {
		Code     int    `json:"code"`
		Message  string `json:"message"`
		Metadata struct {
			LimitSource string `json:"limit_source"`
		} `json:"metadata"`
	} `json:"error"`
}

// maxOut caps one answer, thinking included: 2000 was too little for a message that asks eight things.
const maxOut = 4000

func (c *Client) once(ctx context.Context, session string, messages []Message, tools []Tool) (Answer, error) {
	body := request{Session: session, Messages: messages, Tools: tools, MaxTokens: cmp.Or(c.MaxOut, maxOut),
		Provider: provider{ZDR: true, DataCollection: "deny", RequireParameters: true, Only: c.Hosts}}
	if len(c.Models) == 1 {
		body.Model = c.Models[0]
	} else {
		body.Models = c.Models
	}
	body.Usage.Include = true
	raw, err := json.Marshal(body)
	if err != nil {
		return Answer{}, err
	}
	url := c.URL
	if url == "" {
		url = URL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return Answer{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	req.Header.Set("Content-Type", "application/json")
	httpc := c.HTTP
	if httpc == nil {
		httpc = http.DefaultClient
	}
	res, err := httpc.Do(req)
	if err != nil {
		return Answer{}, &Error{Kind: Retry, Message: err.Error()}
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return Answer{}, &Error{Kind: Retry, Status: res.StatusCode, Message: err.Error()}
	}
	var r response
	_ = json.Unmarshal(data, &r)
	status := res.StatusCode
	// OpenRouter can answer 200 with an error from the host inside.
	if status == http.StatusOK && r.Error != nil {
		status = r.Error.Code
		if status == 0 {
			status = http.StatusBadGateway
		}
	}
	if status != http.StatusOK {
		msg, limit := http.StatusText(status), ""
		if r.Error != nil {
			if r.Error.Message != "" {
				msg = r.Error.Message
			}
			limit = r.Error.Metadata.LimitSource
		}
		e := &Error{Kind: kindOf(status, limit), Status: status, Message: msg}
		if secs, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil {
			e.after = time.Duration(secs) * time.Second
		}
		return Answer{}, e
	}
	if len(r.Choices) == 0 || r.Choices[0].FinishReason == "error" {
		return Answer{}, &Error{Kind: Retry, Status: status, Message: "no answer in the reply"}
	}
	ch := r.Choices[0]
	return Answer{Message: ch.Message, Finish: ch.FinishReason, Model: r.Model, Host: r.Provider, Usage: Usage{
		In: r.Usage.PromptTokens, Cached: r.Usage.PromptTokensDetails.CachedTokens,
		Out: r.Usage.CompletionTokens, Cost: r.Usage.Cost,
	}}, nil
}

// kindOf sorts OpenRouter's status codes (its Errors and Debugging page, read 2026-12-20): 403 is a
// spending limit when limit_source says so (else a guardrail), 402 no credit unless only the
// in-flight budget is full (wait), 503 no host meets the rules, which may pass.
func kindOf(status int, limit string) Kind {
	switch {
	case status == http.StatusForbidden && strings.HasSuffix(limit, "budget"), status == http.StatusForbidden && limit == "openrouter_key_limit":
		return Budget
	case status == http.StatusPaymentRequired && limit == "openrouter_in_flight_budget":
		return Retry
	case status == http.StatusPaymentRequired:
		return Budget
	case status == http.StatusUnauthorized, status == http.StatusForbidden, status == http.StatusNotFound:
		return Unavailable
	case status == http.StatusRequestTimeout, status == http.StatusTooManyRequests, status >= 500:
		return Retry
	default:
		return Bug
	}
}
