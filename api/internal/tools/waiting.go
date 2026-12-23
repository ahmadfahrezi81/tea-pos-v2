package tools

import (
	"context"
	"net/url"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
)

type WaitingInput struct {
	Person string `json:"person,omitempty" jsonschema:"one person's name; empty is everyone"`
	When   string `json:"when,omitempty" jsonschema:"only these days: yesterday, this_week, last_week, this_month, last_month, this_pay_period, last_pay_period, today, a date 2026-12-20, or 2026-12-01..2026-12-20; empty is every day"`
	Limit  int    `json:"limit,omitempty" jsonschema:"how many, newest day first: 20 by default, at most 50"`
}

type WaitingOutput struct {
	Total  int   `json:"total" jsonschema:"everything still to approve in the whole business, every period, whatever the filters: the Pay badge's count"`
	Shown  int   `json:"shown" jsonschema:"how many items are listed"`
	More   bool  `json:"more" jsonschema:"there are more for this filter than listed"`
	Amount int64 `json:"amount" jsonschema:"everything for this filter added up, listed or not, Rupiah"`
	// Counted here, so the model never counts the list itself.
	Commissions       int           `json:"commissions" jsonschema:"how many commissions for this filter, listed or not"`
	Claims            int           `json:"claims" jsonschema:"how many claims for this filter, listed or not"`
	CommissionsAmount int64         `json:"commissionsAmount" jsonschema:"those commissions added up, Rupiah"`
	ClaimsAmount      int64         `json:"claimsAmount" jsonschema:"those claims added up, Rupiah"`
	Zero              int           `json:"zero" jsonschema:"how many for this filter are worth Rp 0"`
	Items             []WaitingItem `json:"items"`
	Card              string        `json:"card,omitempty" jsonschema:"the card that lists everything waiting, whatever the filters"`
}

type WaitingItem struct {
	Kind   string `json:"kind" jsonschema:"commission (per cup sold) or claim"`
	ID     string `json:"id"`
	Date   string `json:"date"`
	Person string `json:"person"`
	Store  string `json:"store,omitempty"`
	Amount int64  `json:"amount"`
	Cups   int    `json:"cups,omitempty"`
	Type   string `json:"type,omitempty" jsonschema:"a claim's type"`
	Notes  string `json:"notes,omitempty"`
}

var waitingTool = define(Tool{
	Name: "waiting",
	Description: "Commissions and claims still to approve, newest day first: at most 50 listed, but every one for the filter counted and added up. " +
		"Filter by one person, a range of days, or both. total is everything waiting in the whole business, every period, " +
		"whatever the filters (the Pay badge's count).",
	Access: backofficeRead,
	Routes: []string{"getUac", "listPayWaiting"},
}, func(ctx context.Context, s *Session, in WaitingInput) (WaitingOutput, error) {
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	limit = min(limit, 50)
	q := url.Values{"limit": {"50"}}
	if in.When != "" {
		from, to, err := s.dates(in.When)
		if err != nil {
			return WaitingOutput{}, err
		}
		q.Set("from", from)
		q.Set("to", to)
	}
	if in.Person != "" {
		var people contract.UacOutput
		if err := s.get(ctx, "/uac", nil, &people.Body); err != nil {
			return WaitingOutput{}, err
		}
		p, err := match(in.Person, people.Body.People, func(x contract.UacPerson) string { return x.Name }, "person")
		if err != nil {
			return WaitingOutput{}, err
		}
		q.Set("userId", p.ID)
	}
	out := WaitingOutput{Items: []WaitingItem{}}
	for {
		var w contract.PayWaitingOutput
		if err := s.get(ctx, "/pay/waiting", q, &w.Body); err != nil {
			return WaitingOutput{}, err
		}
		out.Total = w.Body.Total
		for _, it := range w.Body.Items {
			out.Amount += it.Amount
			if it.Kind == "claim" {
				out.Claims++
				out.ClaimsAmount += it.Amount
			} else {
				out.Commissions++
				out.CommissionsAmount += it.Amount
			}
			if it.Amount == 0 {
				out.Zero++
			}
			if len(out.Items) < limit {
				out.Items = append(out.Items, WaitingItem{it.Kind, it.ID, it.Date, it.Name, it.Store, it.Amount, it.Cups, it.Type, it.Notes})
			}
		}
		if w.Body.Next == "" {
			break
		}
		q.Set("cursor", w.Body.Next)
	}
	if out.Total > 0 {
		out.Card = cardRef(chatevent.LinkWaiting, "all")
	}
	out.Shown = len(out.Items)
	out.More = out.Commissions+out.Claims > out.Shown
	return out, nil
})
