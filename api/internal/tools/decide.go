package tools

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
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
	All      bool     `json:"all,omitempty" jsonschema:"everything waiting in the business"`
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
		"a person, days (when), or both; or all. Saves nothing: it returns a preview (who, how many, how much) to show the person; " +
		"only after they say yes, call confirm with the preview. At most 50 at once; more is refused (approve in smaller groups).",
	Access: payAdmin,
	Routes: []string{"getUac", "listPayWaiting"},
	Signs:  true,
}, func(ctx context.Context, s *Session, in ApproveInput) (ApproveOutput, error) {
	decision := strings.ToLower(strings.TrimSpace(in.Decision))
	status := map[string]string{"approve": "approved", "reject": "rejected"}[decision]
	if status == "" {
		return ApproveOutput{}, errors.New("decision: approve or reject")
	}
	byIDs, byFilter := len(in.IDs) > 0, in.Person != "" || in.When != ""
	switch n := btoi(byIDs) + btoi(byFilter) + btoi(in.All); {
	case n == 0:
		return ApproveOutput{}, errors.New("say which: ids from waiting, a person and/or when, or all: true")
	case n > 1:
		return ApproveOutput{}, errors.New("choose one way only: ids from waiting, a person and/or when, or all: true")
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
		p, err := match(in.Person, people.Body.People, func(x contract.UacPerson) string { return x.Name }, "person")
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
			if !byIDs || want[it.ID] {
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
		return ApproveOutput{}, fmt.Errorf("not waiting (decided already, or not an id from waiting): %s", strings.Join(missing, ", "))
	}
	if len(rows) == 0 {
		return ApproveOutput{}, errors.New("nothing waiting for that")
	}
	p := domain.DecisionPreview{Status: status, Expires: time.Now().Add(domain.PreviewTTL), User: s.UserID, Tenant: s.Tenant}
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

type ConfirmInput struct {
	Preview string `json:"preview" jsonschema:"the preview from approve, unchanged"`
}

type ConfirmOutput struct {
	Saved        bool   `json:"saved" jsonschema:"saved now; false when alreadySaved"`
	AlreadySaved bool   `json:"alreadySaved,omitempty" jsonschema:"this preview was confirmed before: nothing new was saved; the counts are the first save's"`
	Decision     string `json:"decision"`
	Commissions  int64  `json:"commissions"`
	Claims       int64  `json:"claims"`
}

var confirmTool = define(Tool{
	Name: "confirm",
	Description: "Saves a decision the person said yes to, from approve's preview. All or nothing: if any row changed since the preview " +
		"(someone decided it, or the payout was paid), nothing is saved; call approve again and show the new preview. " +
		"Confirming the same preview twice saves once.",
	Access: payAdmin,
	Routes: []string{"decidePay"},
	Write:  true,
	Signs:  true,
}, func(ctx context.Context, s *Session, in ConfirmInput) (ConfirmOutput, error) {
	token := strings.TrimSpace(in.Preview)
	p, err := domain.ReadDecisionPreview(token, s.SigningKey, time.Now())
	if err != nil {
		return ConfirmOutput{}, err
	}
	if p.User != s.UserID || p.Tenant != s.Tenant {
		return ConfirmOutput{}, errors.New("that preview was made for someone else: call approve again")
	}
	items := make([]contract.PayDecisionItem, 0, len(p.Commissions)+len(p.Claims))
	for _, id := range p.Commissions {
		items = append(items, contract.PayDecisionItem{Kind: "commission", ID: id})
	}
	for _, id := range p.Claims {
		items = append(items, contract.PayDecisionItem{Kind: "claim", ID: id})
	}
	body := map[string]any{"status": p.Status, "items": items, "expect": p.Digest}
	// The key is the preview's own: a second confirm is answered with the first one's result.
	key := sha256.Sum256([]byte(token))
	var res contract.ReviewDayOutput
	replayed, err := s.post(ctx, "/pay/decisions", body, hex.EncodeToString(key[:]), &res.Body)
	var re *RouteError
	if errors.As(err, &re) && re.Code == "preview_changed" {
		return ConfirmOutput{}, errors.New("preview_changed: some of these changed since the preview, so nothing was saved; call approve again and show the new preview")
	}
	if err != nil {
		return ConfirmOutput{}, err
	}
	decision := map[string]string{"approved": "approve", "rejected": "reject"}[p.Status]
	return ConfirmOutput{Saved: !replayed, AlreadySaved: replayed, Decision: decision, Commissions: res.Body.Commissions, Claims: res.Body.Claims}, nil
})

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}
