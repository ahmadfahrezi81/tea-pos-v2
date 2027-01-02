package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/httpx"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/idem"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/supply"
)

var errRecipeChanged = httpx.New(http.StatusConflict, "supply_recipe_changed", "Someone else just changed the recipe: look at it again")

// registerSupplyRecipe is what goes in a cup, in people's own lines (task 159). Only an Office admin's (task 182).
func registerSupplyRecipe(api huma.API, d Deps) {
	op := func(id, method, summary string) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: "/tenants/{tenant}/supply/recipe", Summary: summary, Tags: []string{"supply"}}
	}

	route(api, op("getSupplyRecipe", http.MethodGet, "What goes in a cup, and how many cups one of each item is enough for by it"), auth.App("backoffice", auth.Admin),
		func(ctx context.Context, in *contract.SupplyInput) (*contract.SupplyRecipeOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			return supplyRecipe(ctx, d.Queries, caller)
		})

	route(api, op("updateSupplyRecipe", http.MethodPut, "Change the recipe, all of it at once"), auth.App("backoffice", auth.Admin).Idempotent(),
		func(ctx context.Context, in *contract.UpdateSupplyRecipeInput) (*contract.SupplyRecipeOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			q := idem.Queries(ctx, d.Queries)
			for i, g := range in.Body.Groups {
				g.Title = strings.TrimSpace(g.Title)
				for j, l := range g.Lines {
					g.Lines[j] = contract.SupplyRecipeLineFields{
						What: strings.TrimSpace(l.What), Amount: strings.TrimSpace(l.Amount), Holds: strings.TrimSpace(l.Holds), Items: l.Items,
					}
				}
				g.Lines = slices.DeleteFunc(g.Lines, func(l contract.SupplyRecipeLineFields) bool { return l.What == "" })
				in.Body.Groups[i] = g
			}
			raw, err := json.Marshal(in.Body.Groups)
			if err != nil {
				return nil, err
			}
			var seen pgtype.Timestamptz
			if t, err := time.Parse(time.RFC3339, in.Body.Seen); err == nil {
				seen = at(t)
			}
			n, err := q.SaveSupplyRecipe(ctx, store.SaveSupplyRecipeParams{TenantID: caller.TenantID, Groups: raw, UpdatedBy: caller.UserID, Seen: seen})
			if err != nil {
				return nil, err
			}
			if n == 0 {
				return nil, errRecipeChanged
			}
			if err := supplyDone(ctx, q, caller, "supply_recipe_changed", caller.TenantID, "supply_recipes", map[string]any{}); err != nil {
				return nil, err
			}
			return supplyRecipe(ctx, q, caller)
		})
}

func supplyRecipe(ctx context.Context, q *store.Queries, caller auth.Caller) (*contract.SupplyRecipeOutput, error) {
	out := &contract.SupplyRecipeOutput{Body: contract.SupplyRecipe{Groups: []contract.SupplyRecipeGroup{}}}
	r, err := q.GetSupplyRecipe(ctx, caller.TenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	items, err := q.ListSupplyItems(ctx, store.ListSupplyItemsParams{TenantID: caller.TenantID, Until: at(supply.Soon())})
	if err != nil {
		return nil, err
	}
	out.Body.UpdatedAt, out.Body.UpdatedBy = tsz(r.UpdatedAt), r.UpdatedBy
	units := make(map[string]string, len(items))
	for _, i := range items {
		units[i.ID.String()] = i.Unit
	}
	out.Body.Groups, _, err = supply.ReadRecipe(r.Groups, func(id string) string { return units[id] })
	return out, err
}
