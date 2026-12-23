package tools

import (
	"context"
	"fmt"
	"net/url"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
)

type FinanceInput struct {
	Month string `json:"month,omitempty" jsonschema:"this_month (default), last_month, or a month as 2026-12; one month at a time"`
}

type FinanceOutput struct {
	Month       string         `json:"month"`
	Sales       int64          `json:"sales" jsonschema:"the days' sales"`
	Spent       int64          `json:"spent" jsonschema:"every business cost together, notRecorded included"`
	SpentOn     []FinanceSpent `json:"spentOn" jsonschema:"spent by type, largest first"`
	NotRecorded int64          `json:"notRecorded" jsonschema:"missing in balance checks and not explained; below 0, more was there"`
	AfterCosts  int64          `json:"afterCosts" jsonschema:"the profit: sales less spent"`
	Ours        int64          `json:"forOurselves" jsonschema:"what the owner took; not a business cost, so not in spent"`
	Note        string         `json:"note"`
	Pockets     []Pocket       `json:"pockets" jsonschema:"where the money is now, whatever month was asked"`
	TotalNow    int64          `json:"totalNow" jsonschema:"every pocket together, now"`
}

type FinanceSpent struct {
	Type   string `json:"type" jsonschema:"store: the stores' daily expenses; pay: payouts paid that month"`
	Amount int64  `json:"amount"`
}

type Pocket struct {
	Kind        string `json:"kind" jsonschema:"cash, bank or savings"`
	Name        string `json:"name,omitempty" jsonschema:"its own name, like BCA"`
	Balance     int64  `json:"balance"`
	LastCounted string `json:"lastCounted,omitempty" jsonschema:"when someone last checked it; none: never"`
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
	out := FinanceOutput{Month: m.Month, Sales: m.In, Spent: m.OutTotal + m.NotRecorded, SpentOn: []FinanceSpent{}, NotRecorded: m.NotRecorded,
		AfterCosts: m.Left, Ours: m.Ours, Pockets: []Pocket{},
		Note: "Only as complete as the costs typed into Finance: one nobody typed is not in spent, and makes afterCosts look higher"}
	if month == now().Format("2006-01") {
		out.Note += ". This month is not over yet"
	}
	for _, o := range m.Out {
		out.SpentOn = append(out.SpentOn, FinanceSpent{o.Type, o.Amount})
	}
	for _, p := range f.Body.Places {
		out.Pockets = append(out.Pockets, Pocket{p.Kind, p.Name, p.Balance, wib(p.CheckedAt)})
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
