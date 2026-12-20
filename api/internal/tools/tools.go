// Package tools is the Assistant's and /mcp's one set of tools (RFC: Assistant and MCP, task 131).
// Each tool calls our own routes in memory as the person, so access, errors and limits are the
// apps' own, and answers with a small type of its own: only what a model needs.
package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/middleware"
)

// callTimeout is one route call's limit, as the apps' requests have.
const callTimeout = 10 * time.Second

// Session is one person in one business, calling our routes in memory.
type Session struct {
	// Handler is the API's own router (handler.NewAPI's mux): Huma's auth and save-once run, the outer chain does not.
	Handler http.Handler
	Cookie  *http.Cookie
	// Tenant is the business's slug.
	Tenant string
	// Me is the person's /me in this business, read by SignIn.
	Me contract.MeTenant
	// Language is the person's, en or id: what help answers in first.
	Language string
}

// RouteError is a route's refusal, as {status, code, message}.
type RouteError struct {
	Status  int    `json:"status"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *RouteError) Error() string { return e.Code + ": " + e.Message }

// SignIn reads the person's /me and keeps this business's part. A refusal comes back as the route
// gave it (not signed in, shut out), or not_in_tenant when they are not in the business.
func (s *Session) SignIn(ctx context.Context) error {
	var me contract.Me
	if err := s.get(ctx, "/me", nil, &me); err != nil {
		return err
	}
	if me.Shut != "" {
		return &RouteError{Status: http.StatusForbidden, Code: "not_allowed", Message: "Not allowed"}
	}
	for _, t := range me.Tenants {
		if t.Slug == s.Tenant {
			s.Me, s.Language = t, me.User.Language
			return nil
		}
	}
	return &RouteError{Status: http.StatusForbidden, Code: "not_in_tenant", Message: "Not allowed in this tenant"}
}

// get calls GET path (under /tenants/{tenant} unless it starts with /me) and decodes the answer into out.
func (s *Session) get(ctx context.Context, path string, query url.Values, out any) error {
	if path != "/me" {
		path = "/tenants/" + url.PathEscape(s.Tenant) + path
	}
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(middleware.WithApp(ctx, "backoffice"), http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	req.AddCookie(s.Cookie)
	rec := httptest.NewRecorder()
	middleware.Recover(s.Handler).ServeHTTP(rec, req)
	res := rec.Result()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 300 {
		e := &RouteError{Status: res.StatusCode, Code: "error", Message: http.StatusText(res.StatusCode)}
		_ = json.Unmarshal(body, e)
		return e
	}
	return json.Unmarshal(body, out)
}

// Tool is one entry of the registry.
type Tool struct {
	Name        string
	Description string
	// Access is what the person needs, as a route declares it; a tool's level is at least every route's it calls.
	Access auth.Access
	// Routes are the operation ids it calls, for the permission test.
	Routes []string
	Write  bool
	add    func(*mcp.Server, *Session)
	run    func(context.Context, *Session, json.RawMessage) (any, error)
}

// define makes a tool from a typed function. A panic in it is a tool error, never a crashed API
// (the SDK runs tools in goroutines of its own, with no recover).
func define[In, Out any](t Tool, fn func(context.Context, *Session, In) (Out, error)) Tool {
	safe := func(ctx context.Context, s *Session, in In) (out Out, err error) {
		defer func() {
			if r := recover(); r != nil {
				slog.ErrorContext(ctx, "tool panicked", "tool", t.Name, "panic", fmt.Sprint(r))
				err = errors.New("internal error: the tool failed, try again")
			}
		}()
		return fn(ctx, s, in)
	}
	t.add = func(server *mcp.Server, s *Session) {
		mcp.AddTool(server, &mcp.Tool{
			Name:        t.Name,
			Description: t.Description,
			Annotations: &mcp.ToolAnnotations{ReadOnlyHint: !t.Write, IdempotentHint: !t.Write},
		}, func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, Out, error) {
			out, err := safe(ctx, s, in)
			return nil, out, err
		})
	}
	t.run = func(ctx context.Context, s *Session, raw json.RawMessage) (any, error) {
		var in In
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &in); err != nil {
				return nil, err
			}
		}
		return safe(ctx, s, in)
	}
	return t
}

// All is every tool (tools/list sorts them by name).
func All() []Tool {
	return []Tool{salesTool, dayTool, ordersTool, payTool, findTool, waitingTool, helpTool}
}

// Allowed says whether the person's level in the tool's app is enough: the owner always is.
func (t Tool) Allowed(me contract.MeTenant) bool {
	if me.Owner {
		return true
	}
	var level string
	switch t.Access.App {
	case "backoffice":
		level = me.Access.Backoffice
	case "chat":
		level = me.Access.Chat
	case "seller":
		level = me.Access.Seller
	}
	return level != "" && auth.Level(level).AtLeast(t.Access.Level)
}

// Register adds to server the tools the person may use (item 37: the rest are not even listed).
func Register(server *mcp.Server, s *Session) {
	for _, t := range All() {
		if t.Allowed(s.Me) {
			t.add(server, s)
		}
	}
}

// Run calls one tool by name with JSON input, as /mcp would: for the tests and, later, the Assistant's turn.
func Run(ctx context.Context, s *Session, name string, input string) (any, error) {
	for _, t := range All() {
		if t.Name == name {
			if !t.Allowed(s.Me) {
				return nil, &RouteError{Status: http.StatusForbidden, Code: "not_allowed", Message: "Not allowed"}
			}
			return t.run(ctx, s, json.RawMessage(input))
		}
	}
	return nil, fmt.Errorf("no tool %q", name)
}
