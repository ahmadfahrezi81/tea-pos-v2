package tools

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/idem"
)

// A change (task 162) is one request to one of our routes. A tool works out the request and what its
// card shows; the route is tried first, so a card never offers what would be refused; and the tap asks
// the tool again: only when it still says the very same is the request sent.

// Action is one change a tool can make.
type Action struct {
	// Op is the route's operation id, Access what the route asks.
	Op     string
	Access auth.Access
}

type change struct {
	Method, Path string
	Body         any
	contract.AssistantChange
	// untried: its route saves outside a transaction, so it can't be tried first.
	untried bool
	// changed: something would be different after it.
	changed bool
	// heard is where a try's answer goes, and then what to add to the card from it.
	heard any
	then  func()
}

type ChangeOutput struct {
	Preview string `json:"preview" jsonschema:"pass to confirm, unchanged, only after the person says yes"`
	Expires string `json:"expires"`
	contract.AssistantChange
	Button string `json:"button"`
	// Replaces: an earlier card still waiting is closed by this one (FinishAssistantTurn).
	Replaces string `json:"replaces,omitempty"`
	Ask      string `json:"ask"`
}

// ChangeIn is in every change tool's input.
type ChangeIn struct {
	Replaces string `json:"replaces,omitempty" jsonschema:"only to put right an untapped card you made earlier, which this closes: one value on that card and on no other, exactly as written, like the task's title or a few words of the message"`
}

func (c ChangeIn) replaces() string { return strings.TrimSpace(c.Replaces) }

type changeInput interface {
	action() string
	replaces() string
}

type changeAction[In any] struct {
	Action
	do func(ctx context.Context, s *Session, in In, c *change) error
}

// changePreview is what a card's signed id holds: the question to the tool, and what it said.
type changePreview struct {
	Input  json.RawMessage `json:"input"`
	Tagged []Tag           `json:"tagged,omitempty"`
	Photos []string        `json:"photos,omitempty"`
	Sum    string          `json:"sum"`
	// Where it was going, to find out later whether it got there; none when its route can't tell.
	App    string `json:"app,omitempty"`
	Method string `json:"method,omitempty"`
	Path   string `json:"path,omitempty"`
	Title  string `json:"title,omitempty"`
}

// changeTools are the tools made by changes, by name.
var changeTools = map[string]Tool{}

// changes makes a tool of one area's changes.
func changes[In changeInput](t Tool, actions map[string]changeAction[In]) Tool {
	t.Actions = map[string]Action{}
	for name, a := range actions {
		t.Actions[name] = a.Action
	}
	t.Description += " One change per call. Saves nothing: it returns a preview to show the person; only after they say yes, call confirm."
	build := func(ctx context.Context, s *Session, in In) (*Session, *change, error) {
		a, ok := actions[in.action()]
		if !ok {
			return nil, nil, fmt.Errorf("action: one of %s", strings.Join(slices.Sorted(maps.Keys(actions)), ", "))
		}
		if !s.may(a.Access) {
			return nil, nil, errNoAccess
		}
		s = s.in(a.Access)
		c := &change{}
		if err := a.do(ctx, s, in, c); err != nil {
			return nil, nil, err
		}
		if !c.changed && !c.Delete {
			return nil, nil, errors.New("nothing would change: it is like that already. Tell them so")
		}
		return s, c, nil
	}
	t.again = func(ctx context.Context, s *Session, raw json.RawMessage) (*Session, *change, error) {
		var in In
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, nil, err
		}
		return build(ctx, s, in)
	}
	changeTools[t.Name] = t
	return define(t, func(ctx context.Context, s *Session, in In) (ChangeOutput, error) {
		as, c, err := build(ctx, s, in)
		if err != nil {
			return ChangeOutput{}, err
		}
		input, err := json.Marshal(in)
		if err != nil {
			return ChangeOutput{}, err
		}
		sum, err := c.sum()
		if err != nil {
			return ChangeOutput{}, err
		}
		if !c.untried {
			if _, err := as.send(idem.Try(ctx), c, "assistant-try", c.heard); err != nil {
				return ChangeOutput{}, err
			}
			if c.then != nil {
				c.then()
			}
		}
		made := changePreview{Input: input, Tagged: s.Tagged, Photos: s.Photos, Sum: sum, Title: c.Title}
		if !c.untried {
			made.App, made.Method, made.Path = as.as, c.Method, c.Path
		}
		body, err := json.Marshal(made)
		if err != nil {
			return ChangeOutput{}, err
		}
		p := domain.NewChangePreview(s.UserID, s.Tenant, time.Now())
		p.Tool, p.Body = t.Name, string(body)
		out := ChangeOutput{AssistantChange: c.AssistantChange, Button: "save", Replaces: in.replaces(), Expires: wibTime(p.Expires) + " WIB"}
		if c.Delete {
			out.Button = "delete"
		}
		if out.Preview, err = p.Sign(s.SigningKey); err != nil {
			return ChangeOutput{}, err
		}
		out.Ask = "Show the person every row and every warning, and ask. Call confirm with this preview only after they say yes; it ends at " + out.Expires + "."
		return out, nil
	})
}

// SameChange: the card now makes the same change to the same thing as the card was, made before it in
// the same answer (put right, or made twice). Each is its answer and its preview; later: made after the
// first one was read, not together with it.
func SameChange(s *Session, wasContent, wasPreview, content, preview string, later bool) bool {
	was, now := cardOnly(wasContent), cardOnly(content)
	if len(was) == 0 || len(now) == 0 {
		return false
	}
	if reflect.DeepEqual(was, now) {
		return true
	}
	if a, err := domain.ReadSupplyPreview(wasPreview, s.SigningKey, time.Now()); err == nil {
		b, err := domain.ReadSupplyPreview(preview, s.SigningKey, time.Now())
		return err == nil && sameSupply(a, b, later)
	}
	a, b := readChange(s, wasPreview), readChange(s, preview)
	if a == nil || b == nil || a.App != b.App || a.Method != b.Method || a.Path != b.Path ||
		// A POST makes one more, and a path without an id is about a whole list.
		a.Method == "" || a.Method == http.MethodPost || !hasID.MatchString(a.Path) {
		return false
	}
	var did, does struct{ Action string }
	var before, after contract.AssistantChange
	if errors.Join(json.Unmarshal(a.Input, &did), json.Unmarshal(b.Input, &does),
		json.Unmarshal([]byte(wasContent), &before), json.Unmarshal([]byte(content), &after)) != nil || did != does {
		return false
	}
	// Everything the first one set, the new one sets too: else both were asked for.
	return !slices.ContainsFunc(before.Rows, func(r contract.AssistantCardRow) bool {
		return !slices.ContainsFunc(after.Rows, func(n contract.AssistantCardRow) bool {
			return n == r || r.Was != "" && n.Label == r.Label && n.Was == r.Was
		})
	})
}

var hasID = regexp.MustCompile(`[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}`)

// cardOnly is a card's answer without what differs each time it is made.
func cardOnly(content string) map[string]any {
	var m map[string]any
	_ = json.Unmarshal([]byte(content), &m)
	for _, k := range []string{"preview", "expires", "replaces"} {
		delete(m, k)
	}
	return m
}

// readChange is a change's preview; nil: another tool's.
func readChange(s *Session, preview string) *changePreview {
	p, err := domain.ReadChangePreview(preview, s.SigningKey, time.Now())
	if err != nil {
		return nil
	}
	var out changePreview
	if json.Unmarshal([]byte(p.Body), &out) != nil {
		return nil
	}
	return &out
}

// missing names the fields the model left out: it leaves out some the person did say.
func missing(fields, question string) error {
	return fmt.Errorf("left out: %s (%s) If their message says it, call again with that and everything else. If not, don't call again: ask them, in one message", fields, question)
}

var errNoAccess = &RouteError{Status: http.StatusForbidden, Code: "not_allowed", Message: "Not allowed: they don't have access to that"}

// sum is what the card showed and what it sends, to notice either changing before the tap.
func (c *change) sum() (string, error) {
	raw, err := json.Marshal([]any{c.Method, c.Path, c.Body, c.AssistantChange})
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:16]), nil
}

func (s *Session) send(ctx context.Context, c *change, key string, out any) (replayed bool, err error) {
	var body []byte
	if c.Body != nil {
		if body, err = json.Marshal(c.Body); err != nil {
			return false, err
		}
	}
	res, err := s.call(ctx, c.Method, c.Path, body, key, out)
	return res != nil && res.Header.Get("Idempotent-Replayed") == "true", err
}

func confirmChange(ctx context.Context, s *Session, token, key string) (ConfirmOutput, error) {
	p, err := domain.ReadChangePreview(token, s.SigningKey, time.Now())
	if err != nil {
		return ConfirmOutput{}, err
	}
	if p.User != s.UserID || p.Tenant != s.Tenant {
		return ConfirmOutput{}, errSomeoneElses
	}
	var was changePreview
	if err := json.Unmarshal([]byte(p.Body), &was); err != nil {
		return ConfirmOutput{}, domain.ErrPreviewBad
	}
	t, ok := changeTools[p.Tool]
	if !ok {
		return ConfirmOutput{}, domain.ErrPreviewBad
	}
	if !s.may(t.Access) {
		return ConfirmOutput{}, errNoAccess
	}
	as := *s
	if was.Method != "" {
		as.as = was.App
		if saved, err := as.send(idem.Saved(ctx), &change{Method: was.Method, Path: was.Path}, key, nil); saved {
			return ConfirmOutput{AlreadySaved: true, Did: was.Title}, err
		}
		as.as = s.as
	}
	as.Tagged, as.Photos = was.Tagged, was.Photos
	now, c, err := t.again(ctx, &as, was.Input)
	var re *RouteError
	if errors.As(err, &re) && (re.Status >= 500 || re.Code == errNoAccess.Code) {
		return ConfirmOutput{}, err
	}
	if err != nil {
		return ConfirmOutput{}, ErrPreviewChanged
	}
	if sum, err := c.sum(); err != nil || sum != was.Sum {
		return ConfirmOutput{}, errors.Join(err, ErrPreviewChanged)
	}
	replayed, err := now.send(ctx, c, key, nil)
	if err != nil {
		return ConfirmOutput{}, err
	}
	return ConfirmOutput{Saved: !replayed, AlreadySaved: replayed, Did: c.Title}, nil
}

// --- what a card's rows say ---

// set is something it sets: before and after, or only its name when it stays the same.
func (c *change) set(label, was, now string) {
	if was != now {
		c.changed = true
		c.Rows = append(c.Rows, contract.AssistantCardRow{Label: label, Was: was, Now: cmp.Or(now, "-")})
	}
}

// name only says which one it is about.
func (c *change) name(label, what string) {
	if what != "" {
		c.Rows = append(c.Rows, contract.AssistantCardRow{Label: label, Now: what})
	}
}

// keep is set for what says which one it is: there also when it stays the same.
func (c *change) keep(label, was, now string) {
	if was == now {
		c.name(label, now)
	} else {
		c.set(label, was, now)
	}
}

func (c *change) warn(what string) { c.Warn = append(c.Warn, what) }

func (c *change) to(method, path string, body any) { c.Method, c.Path, c.Body = method, path, body }

func rp(n int64) string { return chatevent.Money(float64(n)) }

// day is "Tue 29 Dec" in the person's language, with the year when it is not this one.
func (s *Session) day(date string) string {
	t, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return date
	}
	out := chatevent.Day(t, s.Language)
	if t.Year() != now().Year() {
		out += fmt.Sprintf(" %d", t.Year())
	}
	return out
}

// oneDay is a when that is a single day.
func (s *Session) oneDay(when string) (string, error) {
	if folded(when) == "tomorrow" {
		return now().AddDate(0, 0, 1).Format(time.DateOnly), nil
	}
	from, to, err := s.dates(when)
	if err != nil {
		return "", err
	}
	if from != to {
		return "", errors.New("one day only: today, tomorrow, yesterday or a date 2026-12-20")
	}
	return from, nil
}

func (s *Session) onOff(on bool) string {
	if on {
		return s.say("On", "Aktif")
	}
	return s.say("Off", "Mati")
}

// kept is the new value when one was said, else the one there.
func kept[T comparable](said, was T) T {
	var none T
	if said == none {
		return was
	}
	return said
}

// personCalled is anyone in the business, by name.
func (s *Session) personCalled(ctx context.Context, name string) (contract.UacPerson, error) {
	var people contract.UacOutput
	if err := s.get(ctx, "/uac", nil, &people.Body); err != nil {
		return contract.UacPerson{}, err
	}
	return matchPerson(s, name, people.Body.People, uacName, uacID, "person")
}

// personFull is one person as UAC's page reads them.
func (s *Session) personFull(ctx context.Context, name string) (contract.UacPerson, error) {
	p, err := s.personCalled(ctx, name)
	if err != nil {
		return p, err
	}
	var one contract.UacPersonOutput
	err = s.get(ctx, "/uac/people/"+p.ID, nil, &one.Body)
	return one.Body, err
}

// ClearIn empties fields a change would otherwise leave as they are.
type ClearIn struct {
	Clear []string `json:"clear,omitempty" jsonschema:"fields to empty, by their name here; a field simply left out stays as it is"`
}

func (c ClearIn) cleared(field string) bool { return slices.Contains(c.Clear, field) }

// id is an id a tool gave, checked before it goes into a path.
func id(raw, from string) (string, error) {
	raw = strings.ToLower(strings.TrimSpace(raw))
	if !isID.MatchString(raw) {
		return "", errors.New("take its id from " + from)
	}
	return raw, nil
}

var isID = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

// photo is one of the question's photos, by its number; 0: none.
func (s *Session) photo(n int) (string, error) {
	if n == 0 {
		return "", nil
	}
	if n < 0 || n > len(s.Photos) {
		return "", fmt.Errorf("photo: their question has %d photos", len(s.Photos))
	}
	return s.Photos[n-1], nil
}
