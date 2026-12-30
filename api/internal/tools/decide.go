package tools

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
)

// payAdmin is the Pay tab's writes: a backoffice admin.
var payAdmin = auth.App("backoffice", auth.Admin)

// maxDecisions is the most one preview holds, the lean cap and the route's maxItems.
const maxDecisions = 50

type ApproveInput struct {
	Decision string   `json:"decision" jsonschema:"approve or reject"`
	IDs      []string `json:"ids,omitempty" jsonschema:"commission and claim ids from waiting"`
	Person   string   `json:"person,omitempty" jsonschema:"everything waiting for this person (with when, only those days)"`
	When     string   `json:"when,omitempty" jsonschema:"everything waiting on these days (with person, only theirs): today, yesterday, this_week, last_week, this_month, last_month, this_pay_period, last_pay_period, a date 2026-12-20, or 2026-12-01..2026-12-20"`
	All      bool     `json:"all,omitempty" jsonschema:"everything waiting in the business: only when the person said all or everything"`
	Kind     string   `json:"kind,omitempty" jsonschema:"commission or claim: only that kind of what is chosen, or alone, every one waiting; empty is both"`
	Amount   int64    `json:"amount,omitempty" jsonschema:"of what is chosen, only those of exactly this amount in Rupiah: the 35rb claim is 35000. Always pass it when they name an amount; not with ids"`
	Under    int64    `json:"under,omitempty" jsonschema:"of what is chosen, only those below this amount in Rupiah (under 30rb is 30000): never pick those ids yourself; not with ids"`
	Over     int64    `json:"over,omitempty" jsonschema:"of what is chosen, only those above this amount in Rupiah; not with ids"`
}

// keeps: whether what is chosen has an amount they meant.
func (in ApproveInput) keeps(amount int64) bool {
	return (in.Amount == 0 || amount == in.Amount) && (in.Under == 0 || amount < in.Under) && (in.Over == 0 || amount > in.Over)
}

type ApproveOutput struct {
	Preview  string         `json:"preview" jsonschema:"pass to confirm, unchanged, only after the person says yes"`
	Expires  string         `json:"expires"`
	Decision string         `json:"decision"`
	Count    int            `json:"count"`
	Amount   int64          `json:"amount" jsonschema:"Rupiah, every row added up"`
	People   []PersonChoice `json:"people"`
	Ask      string         `json:"ask"`
}

type PersonChoice struct {
	Name        string `json:"name"`
	Commissions int    `json:"commissions"`
	Claims      int    `json:"claims"`
	Amount      int64  `json:"amount"`
}

var approveTool = define(Tool{
	Name: "approve",
	Description: "Prepares approving or rejecting commissions and claims that are waiting, chosen one way: ids from waiting; " +
		"a person, days (when), or both; or all. kind keeps it to commissions or to claims (all claims: kind claim), amount to those of that amount, under and over to those below or above one. Saves nothing: it returns a preview (who, how many, how much) to show the person; " +
		"only after they say yes, call confirm with the preview. At most 50 at once; more is refused (approve in smaller groups).",
	Access: payAdmin,
	Routes: []string{"getUac", "listPayWaiting"},
	Saves:  "decidePay",
}, func(ctx context.Context, s *Session, in ApproveInput) (ApproveOutput, error) {
	decision := strings.ToLower(strings.TrimSpace(in.Decision))
	status := map[string]string{"approve": "approved", "reject": "rejected"}[decision]
	if status == "" {
		return ApproveOutput{}, errors.New("decision: approve or reject")
	}
	kind := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(in.Kind)), "s")
	if kind != "" && kind != "commission" && kind != "claim" {
		return ApproveOutput{}, errors.New("kind: commission or claim, or empty for both")
	}
	byIDs, byFilter := len(in.IDs) > 0, in.Person != "" || in.When != ""
	byAmount := in.Amount != 0 || in.Under != 0 || in.Over != 0
	switch n := btoi(byIDs) + btoi(byFilter) + btoi(in.All); {
	case n == 0 && kind == "" && !byAmount:
		return ApproveOutput{}, errors.New("say which: ids from waiting, a person and/or when, a kind, or all: true")
	case n > 1:
		return ApproveOutput{}, errors.New("choose one way only: ids from waiting, a person and/or when, or all: true")
	}
	if byIDs && byAmount {
		return ApproveOutput{}, errors.New("an amount goes with a person, days or all, not with ids: pass the ids of only the ones they mean")
	}
	if len(in.IDs) > maxDecisions {
		return ApproveOutput{}, fmt.Errorf("at most %d at once: approve in smaller groups", maxDecisions)
	}
	q := url.Values{"limit": {"100"}}
	if in.When != "" {
		from, to, err := s.dates(in.When)
		if err != nil {
			return ApproveOutput{}, err
		}
		q.Set("from", from)
		q.Set("to", to)
	}
	if in.Person != "" {
		var people contract.UacOutput
		if err := s.get(ctx, "/uac", nil, &people.Body); err != nil {
			return ApproveOutput{}, err
		}
		p, err := matchPerson(s, in.Person, people.Body.People, uacName, uacID, "person")
		if err != nil {
			return ApproveOutput{}, err
		}
		q.Set("userId", p.ID)
	}
	want := map[string]bool{}
	for _, id := range in.IDs {
		want[strings.ToLower(id)] = true
	}
	var rows []contract.PayWaiting
	for range 20 {
		var w contract.PayWaitingOutput
		if err := s.get(ctx, "/pay/waiting", q, &w.Body); err != nil {
			return ApproveOutput{}, err
		}
		for _, it := range w.Body.Items {
			if (!byIDs || want[it.ID]) && (kind == "" || it.Kind == kind) && in.keeps(it.Amount) {
				rows = append(rows, it)
			}
		}
		if len(rows) > maxDecisions {
			return ApproveOutput{}, fmt.Errorf("more than %d waiting for that: approve in smaller groups (a person, or fewer days)", maxDecisions)
		}
		if w.Body.Next == "" || (byIDs && len(rows) == len(want)) {
			break
		}
		q.Set("cursor", w.Body.Next)
	}
	if byIDs && len(rows) != len(want) {
		found := map[string]bool{}
		for _, r := range rows {
			found[r.ID] = true
		}
		var missing []string
		for id := range want {
			if !found[id] {
				missing = append(missing, id)
			}
		}
		slices.Sort(missing)
		return ApproveOutput{}, fmt.Errorf("not waiting (decided already, not an id from waiting, or not that kind): %s", strings.Join(missing, ", "))
	}
	if len(rows) == 0 {
		return ApproveOutput{}, errors.New("nothing waiting for that")
	}
	p := domain.NewDecisionPreview(s.UserID, s.Tenant, time.Now())
	p.Status = status
	seen := make([]domain.DecisionRow, len(rows))
	out := ApproveOutput{Decision: decision, Count: len(rows), People: []PersonChoice{}}
	byPerson := map[string]*PersonChoice{}
	for i, r := range rows {
		seen[i] = domain.DecisionRow{Kind: r.Kind, ID: r.ID, Status: "pending", Amount: r.Amount}
		pc := byPerson[r.UserID]
		if pc == nil {
			out.People = append(out.People, PersonChoice{Name: r.Name})
			pc = &out.People[len(out.People)-1]
			byPerson[r.UserID] = pc
		}
		if r.Kind == "commission" {
			p.Commissions = append(p.Commissions, r.ID)
			pc.Commissions++
		} else {
			p.Claims = append(p.Claims, r.ID)
			pc.Claims++
		}
		pc.Amount += r.Amount
		out.Amount += r.Amount
	}
	slices.Sort(p.Commissions)
	slices.Sort(p.Claims)
	p.Digest = domain.DecisionDigest(seen)
	token, err := p.Sign(s.SigningKey)
	if err != nil {
		return out, err
	}
	out.Preview, out.Expires = token, wibTime(p.Expires)+" WIB"
	out.Ask = "Show the person who, how many and how much, and ask. Call confirm with this preview only after they say yes; it ends at " + out.Expires + "."
	return out, nil
})

// confirmDecision saves a decision preview through the pay route, all or nothing.
func confirmDecision(ctx context.Context, s *Session, token, key string) (ConfirmOutput, error) {
	p, err := domain.ReadDecisionPreview(token, s.SigningKey, time.Now())
	if err != nil {
		return ConfirmOutput{}, err
	}
	if p.User != s.UserID || p.Tenant != s.Tenant {
		return ConfirmOutput{}, errSomeoneElses
	}
	items := make([]contract.PayDecisionItem, 0, len(p.Commissions)+len(p.Claims))
	for _, id := range p.Commissions {
		items = append(items, contract.PayDecisionItem{Kind: "commission", ID: id})
	}
	for _, id := range p.Claims {
		items = append(items, contract.PayDecisionItem{Kind: "claim", ID: id})
	}
	body := map[string]any{"status": p.Status, "items": items, "expect": p.Digest}
	var res contract.ReviewDayOutput
	replayed, err := s.post(ctx, "/pay/decisions", body, key, &res.Body)
	var re *RouteError
	if errors.As(err, &re) && (re.Code == "preview_changed" || re.Code == "payout_settled") {
		return ConfirmOutput{}, ErrPreviewChanged
	}
	if err != nil {
		return ConfirmOutput{}, err
	}
	decision := map[string]string{"approved": "approve", "rejected": "reject"}[p.Status]
	return ConfirmOutput{Saved: !replayed, AlreadySaved: replayed, Decision: decision, Commissions: res.Body.Commissions, Claims: res.Body.Claims}, nil
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}
