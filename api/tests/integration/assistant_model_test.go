//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/model"
)

// TestModelClient: OpenRouter's answers and failures, sorted once (item 64); one retry at most,
// after its Retry-After; the breaker stops calling after 5 failures in a row (item 66).
func TestModelClient(t *testing.T) {
	ok := `{"model":"deepseek/x","provider":"Fake","choices":[{"message":{"role":"assistant","content":"hi"},"finish_reason":"stop"}],
		"usage":{"prompt_tokens":1200,"completion_tokens":10,"cost":0.0004,"prompt_tokens_details":{"cached_tokens":1000}}}`
	type reply struct {
		status int
		body   string
		header string
	}
	serve := func(replies ...reply) (*model.Client, *atomic.Int32, *[]map[string]any) {
		var hits atomic.Int32
		var sent []map[string]any
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := int(hits.Add(1)) - 1
			var body map[string]any
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &body)
			sent = append(sent, body)
			if r.Header.Get("Authorization") != "Bearer key" {
				t.Errorf("no key")
			}
			rp := replies[min(n, len(replies)-1)]
			if rp.header != "" {
				k, v, _ := strings.Cut(rp.header, ": ")
				w.Header().Set(k, v)
			}
			w.WriteHeader(rp.status)
			_, _ = w.Write([]byte(rp.body))
		}))
		t.Cleanup(srv.Close)
		return &model.Client{Key: "key", URL: srv.URL, Models: []string{"deepseek/x"}, Hosts: []string{"fake/us"}, Wait: time.Millisecond}, &hits, &sent
	}
	ctx := context.Background()
	kind := func(err error) model.Kind {
		var e *model.Error
		if errors.As(err, &e) {
			return e.Kind
		}
		return "none"
	}

	c, hits, sent := serve(reply{200, ok, ""})
	a, err := c.Chat(ctx, "chat-1", []model.Message{{Role: "user", Content: "hi"}}, nil)
	if err != nil || a.Message.Content != "hi" || a.Host != "Fake" || a.Usage != (model.Usage{In: 1200, Cached: 1000, Out: 10, Cost: 0.0004}) {
		t.Fatalf("answer: %+v %v", a, err)
	}
	body := (*sent)[0]
	p, _ := body["provider"].(map[string]any)
	if body["model"] != "deepseek/x" || body["session_id"] != "chat-1" || p["zdr"] != true || p["data_collection"] != "deny" ||
		p["require_parameters"] != true || hits.Load() != 1 {
		t.Errorf("request: %v", body)
	}

	for _, c := range []struct {
		name    string
		replies []reply
		kind    model.Kind
		hits    int32
	}{
		{"503 then fine", []reply{{503, `{"error":{"code":503,"message":"no provider"}}`, ""}, {200, ok, ""}}, "none", 2},
		{"429 twice", []reply{{429, `{"error":{"code":429,"message":"slow down"}}`, "Retry-After: 0"}}, model.Retry, 2},
		{"error inside a 200", []reply{{200, `{"error":{"code":502,"message":"host died"}}`, ""}}, model.Retry, 2},
		{"cut mid-answer", []reply{{200, `{"choices":[{"message":{"role":"assistant","content":"par"},"finish_reason":"error"}]}`, ""}}, model.Retry, 2},
		{"key limit", []reply{{403, `{"error":{"code":403,"message":"limit","metadata":{"limit_source":"openrouter_key_limit"}}}`, ""}}, model.Budget, 1},
		{"workspace budget", []reply{{403, `{"error":{"code":403,"message":"limit","metadata":{"limit_source":"openrouter_workspace_budget"}}}`, ""}}, model.Budget, 1},
		{"guardrail", []reply{{403, `{"error":{"code":403,"message":"blocked"}}`, ""}}, model.Unavailable, 1},
		{"no credit", []reply{{402, `{"error":{"code":402,"message":"credits"}}`, ""}}, model.Budget, 1},
		{"in-flight budget", []reply{{402, `{"error":{"code":402,"message":"busy","metadata":{"limit_source":"openrouter_in_flight_budget"}}}`, "Retry-After: 0"}, {200, ok, ""}}, "none", 2},
		{"wrong key", []reply{{401, `{"error":{"code":401,"message":"bad key"}}`, ""}}, model.Unavailable, 1},
		{"bad request", []reply{{400, `{"error":{"code":400,"message":"bad"}}`, ""}}, model.Bug, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			client, hits, _ := serve(c.replies...)
			_, err := client.Chat(ctx, "chat", []model.Message{{Role: "user", Content: "hi"}}, nil)
			if kind(err) != c.kind || hits.Load() != c.hits {
				t.Errorf("got %v (%s), %d calls; want %s, %d calls", err, kind(err), hits.Load(), c.kind, c.hits)
			}
		})
	}

	// 5 failed calls in a row: the breaker answers the next at once, without calling.
	client, hits, _ := serve(reply{401, `{"error":{"code":401,"message":"bad key"}}`, ""})
	for range 5 {
		_, _ = client.Chat(ctx, "chat", nil, nil)
	}
	if _, err := client.Chat(ctx, "chat", nil, nil); kind(err) != model.Unavailable || hits.Load() != 5 {
		t.Errorf("breaker: %v after %d calls", err, hits.Load())
	}
	// Opened by a used up budget, it still says that.
	client, _, _ = serve(reply{402, `{"error":{"code":402,"message":"credits"}}`, ""})
	for range 6 {
		_, err = client.Chat(ctx, "chat", nil, nil)
	}
	if kind(err) != model.Budget {
		t.Errorf("breaker on a used up budget: %v", err)
	}
}
