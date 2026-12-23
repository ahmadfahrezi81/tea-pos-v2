package tools

import (
	"cmp"
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
)

type FinanceInput struct {
	Month   string `json:"month,omitempty" jsonschema:"this_month (default), last_month, or a month as 2026-12; one month at a time"`
	Details bool   `json:"details,omitempty" jsonschema:"true: also every type of cost by name, when each place was last counted, and what the owner took out. Only when they ask about one of those (transport, equipment, the last count, money we took); without it the small costs come as one line"`
}

type FinanceOutput struct {
	Month      string         `json:"month"`
	Sales      int64          `json:"sales" jsonschema:"the days' sales"`
	Spent      int64          `json:"spent" jsonschema:"every business cost together"`
	SpentOn    []FinanceSpent `json:"spentOn" jsonschema:"spent by type, largest first; together they are spent. The last can be the smaller ones in one line: list it as it is"`
	AfterCosts int64          `json:"afterCosts" jsonschema:"the profit: sales less spent"`
	Ours       int64          `json:"ownerTook,omitempty" jsonschema:"what the owner took out for themselves in that month: gone, not in pockets, and not a business cost, so not in spent"`
	Note       string         `json:"note,omitempty"`
	Pockets    []Pocket       `json:"pockets" jsonschema:"where the money is now, whatever month was asked"`
	TotalNow   int64          `json:"totalNow" jsonschema:"every pocket together, now"`
}

type FinanceSpent struct {
	Type   string `json:"type" jsonschema:"store: the stores' daily expenses; pay: payouts paid that month; not recorded: missing when the money was checked, nobody wrote down why (below 0: more was there)"`
	Amount int64  `json:"amount"`
}

type Pocket struct {
	Kind        string `json:"kind" jsonschema:"cash, bank or savings"`
	Name        string `json:"name,omitempty" jsonschema:"its own name, like BCA"`
	Balance     int64  `json:"balance"`
	LastCounted string `json:"lastCounted,omitempty" jsonschema:"when someone last checked it"`
	NotChecked  bool   `json:"notChecked,omitempty" jsonschema:"nobody has checked it yet, so the balance may be wrong: say so on its line"`
}

var financeTool = define(Tool{
	Name: "finance",
	Description: "The business's money, as the Finance screen shows it: one month's sales, costs by type and what is left after costs (the profit), " +
		"and how much is in cash, in the bank and in savings now. For sales alone use sales.",
	Access: auth.Area("finance", auth.Guest),
	Routes: []string{"getFinance"},
}, func(ctx context.Context, s *Session, in FinanceInput) (FinanceOutput, error) {
	month, err := s.month(in.Month)
	if err != nil {
		return FinanceOutput{}, err
	}
	var f contract.FinanceOutput
	if err := s.get(ctx, "/finance", url.Values{"month": {month}}, &f.Body); err != nil {
		return FinanceOutput{}, err
	}
	m := f.Body.Month
	out := FinanceOutput{Month: m.Month, Sales: m.In, Spent: m.OutTotal + m.NotRecorded, SpentOn: []FinanceSpent{},
		AfterCosts: m.Left, Pockets: []Pocket{}}
	missing := []string{"rent", "supply"}
	for _, o := range m.Out {
		out.SpentOn = append(out.SpentOn, FinanceSpent{o.Type, o.Amount})
		missing = slices.DeleteFunc(missing, func(t string) bool { return t == o.Type && o.Amount != 0 })
	}
	if len(missing) > 0 {
		// Stores' expenses and pay come in by themselves; these only once someone types them.
		out.Note = "No " + strings.Join(missing, " or ") + " was typed into Finance for this month yet, so afterCosts may look too high: say so"
	}
	if m.NotRecorded != 0 {
		out.SpentOn = append(out.SpentOn, FinanceSpent{"not recorded", m.NotRecorded})
	}
	slices.SortStableFunc(out.SpentOn, func(a, b FinanceSpent) int { return cmp.Compare(b.Amount, a.Amount) })
	if n := len(out.SpentOn) - 4; n > 1 && !in.Details {
		rest := FinanceSpent{Type: fmt.Sprintf("%d smaller ones", n)}
		for _, o := range out.SpentOn[4:] {
			rest.Amount += o.Amount
		}
		out.SpentOn = append(out.SpentOn[:4:4], rest)
	}
	if in.Details {
		out.Ours = m.Ours
	}
	for _, p := range f.Body.Places {
		pocket := Pocket{Kind: p.Kind, Name: p.Name, Balance: p.Balance, NotChecked: p.CheckedAt == ""}
		if in.Details {
			pocket.LastCounted = wib(p.CheckedAt)
		}
		out.Pockets = append(out.Pockets, pocket)
		out.TotalNow += p.Balance
	}
	return out, nil
})

// month is a when that stays inside one month, as 2026-12; empty is this month.
func (s *Session) month(when string) (string, error) {
	if when == "" {
		when = "this_month"
	}
	if len(when) == len("2026-12") {
		when += "-01"
	}
	from, to, err := s.dates(when)
	if err != nil || from[:7] != to[:7] {
		return "", fmt.Errorf("month %q: use this_month, last_month, or one month as 2026-12", when)
	}
	return from[:7], nil
}
