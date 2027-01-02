// Package tools is the Assistant's and /mcp's one set of tools (RFC: Assistant and MCP, task 131).
// Each tool calls our own routes in memory as the person, so access, errors and limits are the
// apps' own, and answers with a small type of its own: only what a model needs.
package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/middleware"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/model"
)

// callTimeout is one route call's limit, as the apps' requests have.
const callTimeout = 10 * time.Second

// Session is one person in one business, calling our routes in memory.
type Session struct {
	// Handler is the API's own router (handler.NewAPI's mux): Huma's auth and save-once run, the outer chain does not.
	Handler http.Handler
	// Cookie is the person's (/mcp); SessionID instead signs in by the session's id (the Assistant's turn).
	Cookie    *http.Cookie
	SessionID pgtype.UUID
	// App is the app the person is in; empty is the Office (/mcp).
	App string
	// as is the app our routes hear (SignIn).
	as string
	// Tenant is the business's slug.
	Tenant string
	// Me is the person's /me in this business, read by SignIn.
	Me contract.MeTenant
	// Language is the person's, en or id: help prefers it on a tie.
	Language string
	// Asked is the language of their question, en or id, empty when its words don't tell.
	Asked string
	// UserID is the person's, read by SignIn: a preview is theirs alone.
	UserID string
	// Name is the person's full name, read by SignIn.
	Name string
	// Tagged are the people and stores picked in the question: their names mean them and nobody else.
	Tagged []Tag
	// AskedAt is when the question was asked: a count is of that moment. Zero is now (/mcp).
	AskedAt time.Time
	// Photos are where the question's photos are kept, or the last ones of the chat: a receipt can go to Finance.
	Photos []string
	// Thread is the chat thread they asked in, tagged in VIP: a post stays there. Zero in one's own chat.
	Thread Thread
	// SigningKey signs previews (ASSISTANT_SIGNING_KEY); without it the write tools are not offered.
	SigningKey []byte
}

// Thread is a chat's thread: the chat, and its first message.
type Thread struct{ Channel, Root string }

// Tag is a person or a store picked in a question, as its row keeps them.
type Tag struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Kind is TagStore, or empty for a person.
	Kind string `json:"kind,omitempty"`
}

const TagStore = "store"

const office = "backoffice"

// RouteError is a route's refusal, as {status, code, message}.
type RouteError struct {
	Status  int    `json:"status"`
	Code    string `json:"code"`
	Message string `json:"message"`
	// Details say what is wrong with which field.
	Details []string `json:"details,omitempty"`
}

func (e *RouteError) Error() string { return e.Code + ": " + e.Message }

// SignIn reads the person's /me and keeps this business's part. A refusal comes back as the route
// gave it (not signed in, shut out), or not_in_tenant when they are not in the business.
// Someone with an Office level speaks as the Office wherever they are, so their answers are the same
// in every app (the seller app's /me has only one's own stores); anyone else, as the app they are in.
func (s *Session) SignIn(ctx context.Context) error {
	if s.App == "" {
		s.App = office
	}
	s.as = s.App
	if err := s.readMe(ctx); err != nil || s.as == office || !s.Office() {
		return err
	}
	s.as = office
	return s.readMe(ctx)
}

// Office: the person has a level in the Office.
func (s *Session) Office() bool { return s.Me.Owner || s.Me.Access.Backoffice != "" }

func (s *Session) readMe(ctx context.Context) error {
	var me contract.Me
	if err := s.get(ctx, "/me", nil, &me); err != nil {
		return err
	}
	if me.Shut != "" {
		return &RouteError{Status: http.StatusForbidden, Code: "not_allowed", Message: "Not allowed"}
	}
	for _, t := range me.Tenants {
		if t.Slug == s.Tenant {
			s.Me, s.Language, s.UserID, s.Name = t, me.User.Language, me.User.ID, me.User.FullName
			return nil
		}
	}
	return &RouteError{Status: http.StatusForbidden, Code: "not_in_tenant", Message: "Not allowed in this tenant"}
}

// get calls GET path (under /tenants/{tenant} unless it starts with /me) and decodes the answer into out.
func (s *Session) get(ctx context.Context, path string, query url.Values, out any) error {
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	_, err := s.call(ctx, http.MethodGet, path, nil, "", out)
	return err
}

// post calls POST path with a JSON body, saved once per key; replayed says it had already been saved.
func (s *Session) post(ctx context.Context, path string, body any, key string, out any) (replayed bool, err error) {
	b, err := json.Marshal(body)
	if err != nil {
		return false, err
	}
	res, err := s.call(ctx, http.MethodPost, path, b, key, out)
	return res != nil && res.Header.Get("Idempotent-Replayed") == "true", err
}

// call is one request to our own router, as the person, marked as the Assistant's.
func (s *Session) call(ctx context.Context, method, path string, body []byte, key string, out any) (*http.Response, error) {
	if path != "/me" {
		path = "/tenants/" + url.PathEscape(s.Tenant) + path
	}
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	ctx = middleware.WithVia(middleware.WithApp(ctx, s.as), "assistant")
	if s.Cookie == nil {
		ctx = auth.WithSessionID(ctx, s.SessionID)
	}
	req, err := http.NewRequestWithContext(ctx, method, path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if s.Cookie != nil {
		req.AddCookie(s.Cookie)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	rec := httptest.NewRecorder()
	middleware.Recover(s.Handler).ServeHTTP(rec, req)
	res := rec.Result()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 300 {
		e := &RouteError{Status: res.StatusCode, Code: "error", Message: http.StatusText(res.StatusCode)}
		_ = json.Unmarshal(raw, e)
		// Which field, and its limit; not all of what was typed.
		for i, d := range e.Details {
			e.Details[i] = shortened(d, 100)
		}
		if len(e.Details) > 0 {
			e.Message += ": " + strings.Join(e.Details, "; ")
		}
		return res, e
	}
	if out == nil || len(raw) == 0 {
		return res, nil
	}
	return res, json.Unmarshal(raw, out)
}

// Tool is one entry of the registry.
type Tool struct {
	Name        string
	Description string
	// Access is what the person needs, as a route declares it; a tool's level is at least every route's it calls.
	Access auth.Access
	// Routes are the operation ids it calls, for the permission test.
	Routes []string
	// OfficeRoutes are called only for someone with an Office level (post's cards): the tool checks.
	OfficeRoutes []string
	// AdminRoutes are called only for an Office admin: the tool checks.
	AdminRoutes []string
	// Write saves a change; only confirm does, from a preview another tool signed.
	Write bool
	// Saves is the route confirm calls with this tool's preview (approve, post).
	Saves string
	// Actions are a change tool's, by the word the model gives; again asks one of them anew (confirmChange).
	Actions map[string]Action
	again   func(context.Context, *Session, json.RawMessage) (*Session, *change, error)
	// Confirms: offered to whoever may use a tool that makes previews (confirm).
	Confirms bool
	add      mcpAdd
	run      func(context.Context, *Session, json.RawMessage) (any, error)
	schema   func() (json.RawMessage, error)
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
	t.add = forMCP(t, safe)
	t.schema = sync.OnceValues(func() (json.RawMessage, error) {
		js, err := jsonschema.For[In](nil)
		if err != nil {
			return nil, err
		}
		return json.Marshal(js)
	})
	t.run = func(ctx context.Context, s *Session, raw json.RawMessage) (any, error) {
		var in In
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &in); err != nil {
				return nil, err
			}
			if err := wholeLines(t, raw); err != nil {
				return nil, err
			}
		}
		return safe(ctx, s, in)
	}
	return t
}

// wholeLines refuses a list's line without a number it must have: a forgotten count would be a 0.
func wholeLines(t Tool, raw json.RawMessage) error {
	js, err := t.schema()
	if err != nil {
		return err
	}
	var schema struct {
		Properties map[string]struct {
			Items struct {
				Required   []string
				Properties map[string]struct{ Type any }
			}
		}
	}
	var said map[string]json.RawMessage
	if err := errors.Join(json.Unmarshal(js, &schema), json.Unmarshal(raw, &said)); err != nil {
		return err
	}
	for name, p := range schema.Properties {
		var lines []map[string]json.RawMessage
		if len(p.Items.Required) == 0 || json.Unmarshal(said[name], &lines) != nil {
			continue
		}
		for i, line := range lines {
			for _, field := range p.Items.Required {
				if v := line[field]; p.Items.Properties[field].Type == "integer" && (len(v) == 0 || string(v) == "null") {
					return missing(fmt.Sprintf("%s in line %d of %s", field, i+1, name), "what is it?")
				}
			}
		}
	}
	return nil
}

// All is every tool (tools/list sorts them by name).
func All() []Tool {
	return []Tool{salesTool, dayTool, ordersTool, payTool, financeTool, findTool, waitingTool, helpTool, supplyTool, approveTool, postTool, buyTool, checkTool, costTool, confirmTool,
		tasksTool, mineTool, chatsTool, productsTool, paySettingsTool, weatherTool,
		changeTasksTool, claimTool, changeDayTool, changeMoneyTool, changeStockTool, changeRecipeTool, changeChatTool,
		changePayTool, changeProductTool, changeStoreTool, changePersonTool}
}

// previews: it saves nothing itself, only prepares a card.
func (t Tool) previews() bool { return t.Saves != "" || t.Actions != nil }

// Allowed says whether the person may use the tool: their level in its app is enough (the owner
// always is), and a tool that previews or saves a change needs the signing key.
func (t Tool) Allowed(s *Session) bool {
	if (t.previews() || t.Confirms) && len(s.SigningKey) == 0 {
		return false
	}
	if t.Confirms {
		for _, other := range All() {
			if other.previews() && other.Allowed(s) {
				return true
			}
		}
		return false
	}
	return s.may(t.Access)
}

// may: the person's level is enough for a. No app: anyone in the business (help).
func (s *Session) may(a auth.Access) bool {
	// A cookie (/mcp) is good in its own app only.
	if s.Cookie != nil && a.App != "" && a.App != auth.Chat && a.App != s.App && a.AltApp != s.App {
		return false
	}
	return s.Me.Owner || a.App == "" || s.has(a.App, a.Level) || s.has(a.AltApp, a.AltLevel)
}

// has: the person's level in app reaches level.
func (s *Session) has(app string, level auth.Level) bool {
	a := s.Me.Access
	mine := map[string]string{office: a.Backoffice, "chat": a.Chat, "seller": a.Seller, auth.Center: a.Center}[app]
	return mine != "" && auth.Level(mine).AtLeast(level)
}

// Run calls one tool by name with JSON input, as /mcp would (the tests).
func Run(ctx context.Context, s *Session, name string, input string) (any, error) {
	t, err := find(s, name)
	if err != nil {
		return nil, err
	}
	return t.run(ctx, s, json.RawMessage(input))
}

func find(s *Session, name string) (Tool, error) {
	for _, t := range All() {
		if t.Name == name {
			if !t.Allowed(s) {
				return t, &RouteError{Status: http.StatusForbidden, Code: "not_allowed", Message: "Not allowed"}
			}
			return t, nil
		}
	}
	return Tool{}, fmt.Errorf("no tool %q", name)
}

// Buttons are a card's button words, English then Indonesian, as packages/i18n/areas/chat has them.
var Buttons = map[string][2]string{"approve": {"Approve", "Setujui"}, "reject": {"Reject", "Tolak"}, "post": {"Post", "Kirim"}, "save": {"Save", "Simpan"}, "delete": {"Delete", "Hapus"}}

// previewShown stands in for a preview's signed id in what the model reads: the card's button, in
// the language of the person's apps.
func previewShown(s *Session, tool string, m map[string]any) string {
	action := tool
	if _, own := Buttons[tool]; !own {
		action = "save"
	}
	if d, ok := m["decision"].(string); ok {
		action = d
	}
	if b, ok := m["button"].(string); ok {
		action = b
	}
	word := s.say(Buttons[action][0], Buttons[action][1])
	return "shown to the person as a card: nothing is saved until they tap " + word + " on it"
}

// ForModel is what the Assistant's model may call: the person's tools but confirm (in chat the
// person taps the card's button; the model never holds a preview's id, item 25), sorted by name.
func ForModel(s *Session) ([]model.Tool, error) {
	var out []model.Tool
	for _, t := range All() {
		if t.Confirms || !t.Allowed(s) {
			continue
		}
		schema, err := t.schema()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", t.Name, err)
		}
		out = append(out, model.NewTool(t.Name, t.Description, schema))
	}
	slices.SortFunc(out, func(a, b model.Tool) int { return strings.Compare(a.Function.Name, b.Function.Name) })
	return out, nil
}

// RunForModel calls a tool as the Assistant's model does: its answer as JSON, with a preview's
// signed id taken out (preview), kept for the person's card (item 25). Confirm is never
// the model's, even if it names it.
func RunForModel(ctx context.Context, s *Session, name, input string) (content, preview string, err error) {
	t, err := find(s, name)
	if err == nil && t.Confirms {
		err = fmt.Errorf("no tool %q", name)
	}
	if err != nil {
		return "", "", err
	}
	out, err := t.run(ctx, s, json.RawMessage(input))
	if err != nil {
		return "", "", err
	}
	raw, err := json.Marshal(out)
	// The screens its cards open are the Office's: in another app the answer says it in words.
	if s.App != office {
		raw = cardField.ReplaceAll(raw, nil)
	}
	if err != nil || !t.previews() {
		return string(raw), "", err
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return "", "", err
	}
	if preview, _ = m["preview"].(string); preview != "" {
		m["preview"] = previewShown(s, name, m)
		// It asks for confirm, which the Assistant does not have.
		delete(m, "ask")
		raw, err = json.Marshal(m)
	}
	return string(raw), preview, err
}
