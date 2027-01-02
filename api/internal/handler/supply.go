package handler

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/files"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/httpx"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/idem"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/page"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/realtime"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/supply"
)

var (
	errSupplyItem      = httpx.NotFound("supply_item_not_found", "No such item")
	errSupplyEntry     = httpx.NotFound("supply_entry_not_found", "No such purchase")
	errSupplyCheck     = httpx.NotFound("supply_check_not_found", "No such count")
	errSupplyName      = httpx.New(http.StatusConflict, "supply_name_taken", "There is already an item with this name")
	errSupplyBadItem   = httpx.New(http.StatusBadRequest, "supply_bad_item", "An item needs a name and a unit we count in")
	errSupplyUnitFixed = httpx.New(http.StatusUnprocessableEntity, "supply_unit_locked", "This item has purchases or counts, so its unit can't change")
	errSupplyUnit      = httpx.New(http.StatusUnprocessableEntity, "supply_bad_unit", "That is not the unit this item is counted in")
	errSupplyLine      = httpx.New(http.StatusBadRequest, "supply_bad_line", "Each line needs an item (once in a count) and an amount that fits")
	errSupplyDate      = httpx.New(http.StatusUnprocessableEntity, "supply_bad_date", "The day it was bought can't be in the future")
	errSupplyTime      = httpx.New(http.StatusUnprocessableEntity, "supply_check_late", "This count is more than a day old, or the item was counted again since")
	errSupplyNotLatest = httpx.New(http.StatusUnprocessableEntity, "supply_check_not_latest", "Only an item's latest count can be taken back")
	errSupplyHasCost   = httpx.New(http.StatusConflict, "supply_has_cost", "One of these purchases has a price already")
	errSupplyCost      = httpx.New(http.StatusBadRequest, "supply_bad_cost", "A cost needs a total, or a price on each purchase")
	errSupplyType      = httpx.New(http.StatusUnprocessableEntity, "supply_entry_type", "This spending paid for a purchase in Supply, so it stays Supply")
)

// supplyChanged: an item, a purchase or a count changed; Supply refetches. A sale changes what is left too,
// and says so itself (order).
const supplyChanged = "supply"

func registerSupply(api huma.API, d Deps) {
	registerSupplyReading(api, d)
	registerSupplyRecipe(api, d)
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: "/tenants/{tenant}/supply" + path, Summary: summary, Tags: []string{"supply"}}
	}
	read := auth.App("backoffice", auth.Guest).Or("center", auth.Member)
	write := auth.App("backoffice", auth.Member).Or("center", auth.Member)
	money := auth.App("backoffice", auth.Member)

	route(api, op("getSupply", http.MethodGet, "", "Every item: what is left, and for how many days"), read,
		func(ctx context.Context, in *contract.SupplyInput) (*contract.SupplyOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			items, low, err := supplyItems(ctx, d.Queries, caller.TenantID)
			if err != nil {
				return nil, err
			}
			out := &contract.SupplyOutput{}
			out.Body.Items, out.Body.LowDays = items, low
			if len(items) > 0 {
				due, last, err := supply.CheckDue(ctx, d.Queries, caller.TenantID, time.Now())
				if err != nil {
					return nil, err
				}
				out.Body.CheckDue = due
				if last.At.Valid {
					out.Body.LastCheck = &contract.SupplyStockCheck{At: tsz(last.At), By: last.By}
				}
			}
			products, err := d.Queries.ListCatalog(ctx, caller.TenantID)
			if err != nil {
				return nil, err
			}
			out.Body.Products = make([]contract.SupplyProduct, len(products))
			for i, p := range products {
				out.Body.Products[i] = contract.SupplyProduct{ID: p.ID.String(), Name: p.Name, ImageURL: p.ImageUrl, Sold: p.Sold}
			}
			if seesPrices(caller) {
				from, err := d.Queries.SupplyPaidFrom(ctx, caller.TenantID)
				if err != nil && !errors.Is(err, pgx.ErrNoRows) {
					return nil, err
				}
				if from.Valid {
					out.Body.PaidFrom = from.String()
				}
			}
			if !seesRecipe(caller) {
				for i := range items {
					items[i].RecipePerWeek = 0
				}
			}
			return out, nil
		})

	route(api, op("updateSupplyLow", http.MethodPut, "/low", "Say under how many days an item is low"), auth.App("backoffice", auth.Admin).Idempotent(),
		func(ctx context.Context, in *contract.UpdateSupplyLowInput) (*contract.SupplyLowOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			q := idem.Queries(ctx, d.Queries)
			if err := q.SaveSupplyLowDays(ctx, store.SaveSupplyLowDaysParams{TenantID: caller.TenantID, Days: int16(in.Body.Days), UpdatedBy: caller.UserID}); err != nil {
				return nil, err
			}
			if err := supplyDone(ctx, q, caller, "supply_low_changed", caller.TenantID, "supply_settings", map[string]any{"days": in.Body.Days}); err != nil {
				return nil, err
			}
			return &contract.SupplyLowOutput{Body: in.Body}, nil
		})

	route(api, op("createSupplyItem", http.MethodPost, "/items", "Add an item to keep stock of"), write.Idempotent(),
		func(ctx context.Context, in *contract.CreateSupplyItemInput) (*contract.SupplyItemOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			q := idem.Queries(ctx, d.Queries)
			id, err := createSupplyItem(ctx, q, caller, in.Body)
			if err != nil {
				return nil, err
			}
			if err := announceSupply(ctx, q, caller); err != nil {
				return nil, err
			}
			return supplyItem(ctx, q, caller, id)
		})

	route(api, op("updateSupplyItem", http.MethodPut, "/items/{id}", "Change an item"), write.Idempotent(),
		func(ctx context.Context, in *contract.UpdateSupplyItemInput) (*contract.SupplyItemOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			q := idem.Queries(ctx, d.Queries)
			was, err := lockSupply(ctx, q, caller, in.ID)
			if err != nil {
				return nil, err
			}
			f, err := cleanSupplyItem(in.Body)
			if err != nil {
				return nil, err
			}
			taken, err := q.SupplyNameTaken(ctx, store.SupplyNameTakenParams{TenantID: caller.TenantID, Name: f.Name, ExceptID: was.ID})
			if err != nil {
				return nil, err
			}
			if taken {
				return nil, errSupplyName
			}
			if was.Unit != f.Unit {
				used, err := q.SupplyItemUsed(ctx, was.ID)
				if err != nil {
					return nil, err
				}
				if used {
					return nil, errSupplyUnitFixed
				}
			}
			if err := updateSupplyItem(ctx, q, caller, was.ID, f); err != nil {
				return nil, err
			}
			if err := supplyDone(ctx, q, caller, "supply_item_changed", was.ID, "supply_items", map[string]any{"name": f.Name}); err != nil {
				return nil, err
			}
			return supplyItem(ctx, q, caller, was.ID)
		})

	rmItem := op("deleteSupplyItem", http.MethodDelete, "/items/{id}", "Stop keeping stock of an item (soft; its purchases stay)")
	rmItem.DefaultStatus = http.StatusNoContent
	route(api, rmItem, write.Idempotent(),
		func(ctx context.Context, in *contract.SupplyItemInput) (*struct{}, error) {
			caller, _ := auth.CallerFrom(ctx)
			id, err := uuid(in.ID, errSupplyItem)
			if err != nil {
				return nil, err
			}
			q := idem.Queries(ctx, d.Queries)
			n, err := q.DeleteSupplyItem(ctx, store.DeleteSupplyItemParams{ID: id, TenantID: caller.TenantID, UpdatedBy: caller.UserID})
			if err != nil {
				return nil, err
			}
			if n == 0 {
				return nil, errSupplyItem
			}
			return nil, supplyDone(ctx, q, caller, "supply_item_removed", id, "supply_items", map[string]any{})
		})

	route(api, op("listSupplyHistory", http.MethodGet, "/history", "Purchases and counts, newest first: a month's, or the latest; of one item when given"), read,
		func(ctx context.Context, in *contract.SupplyHistoryInput) (*contract.SupplyHistoryOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			ask := store.ListSupplyHistoryParams{TenantID: caller.TenantID}
			if in.ItemID != "" {
				var err error
				if ask.ItemID, err = uuid(in.ItemID, errSupplyItem); err != nil {
					return nil, err
				}
			}
			if in.Month == "" {
				ask.RowLimit = pgtype.Int4{Int32: 60, Valid: true}
			} else {
				first, err := monthStart(in.Month)
				if err != nil {
					return nil, err
				}
				ask.FromDay, ask.ToDay = date(first), date(first.AddDate(0, 1, -1))
			}
			rows, err := d.Queries.ListSupplyHistory(ctx, ask)
			if err != nil {
				return nil, err
			}
			out := &contract.SupplyHistoryOutput{}
			out.Body.Items = make([]contract.SupplyLine, len(rows))
			for i, r := range rows {
				out.Body.Items[i] = supplyLine(caller, r)
			}
			return out, nil
		})

	route(api, op("listSupplyEntries", http.MethodGet, "/entries", "Purchases, newest first"), read,
		func(ctx context.Context, in *contract.SupplyEntriesInput) (*contract.SupplyEntriesOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			if in.NoPrice && !seesPrices(caller) {
				return nil, errNotAllowed
			}
			cursor, err := page.Decode(in.Cursor)
			if err != nil {
				return nil, errBadCursor
			}
			rows, err := d.Queries.ListSupplyEntries(ctx, store.ListSupplyEntriesParams{
				TenantID: caller.TenantID, NoPrice: in.NoPrice, CursorAt: at(cursor.At), CursorID: cursor.ID, RowLimit: int32(in.Limit) + 1,
			})
			if err != nil {
				return nil, err
			}
			counts, err := supplyCounts(ctx, d.Queries, caller)
			if err != nil {
				return nil, err
			}
			p := page.Map(page.Rows(rows, in.Limit, func(r store.ListSupplyEntriesRow) page.Cursor { return page.Cursor{At: r.CreatedAt.Time, ID: r.ID} }),
				func(r store.ListSupplyEntriesRow) contract.SupplyEntry {
					return supplyEntryOf(caller, r, counts[r.ItemID])
				})
			out := &contract.SupplyEntriesOutput{}
			out.Body.Items, out.Body.Next = p.Items, p.Next
			return out, nil
		})

	route(api, op("getSupplyEntry", http.MethodGet, "/entries/{id}", "One purchase, to change"), read,
		func(ctx context.Context, in *contract.SupplyEntryInput) (*contract.SupplyEntryOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			id, err := uuid(in.ID, errSupplyEntry)
			if err != nil {
				return nil, err
			}
			return supplyEntry(ctx, d.Queries, caller, id)
		})

	buy := func(ctx context.Context, q *store.Queries, in *contract.SupplyBuyInput, preview bool) (*contract.SupplyBuyOutput, error) {
		caller, _ := auth.CallerFrom(ctx)
		if in.Body.Cost != nil && !seesPrices(caller) {
			return nil, errNotAllowed
		}
		if err := supplyReceipt(ctx, d, caller, in.Body.Cost, preview); err != nil {
			return nil, err
		}
		return buySupply(ctx, q, caller, in, preview)
	}
	route(api, op("buySupply", http.MethodPost, "/entries", "What was bought: every line, or none"), write.Idempotent(),
		func(ctx context.Context, in *contract.SupplyBuyInput) (*contract.SupplyBuyOutput, error) {
			return buy(ctx, idem.Queries(ctx, d.Queries), in, false)
		})
	route(api, op("previewBuySupply", http.MethodPost, "/entries/preview", "What saving a purchase would do; saves nothing"), write.Repeatable(),
		func(ctx context.Context, in *contract.SupplyBuyInput) (*contract.SupplyBuyOutput, error) {
			return undone(ctx, d, func(q *store.Queries) (*contract.SupplyBuyOutput, error) { return buy(ctx, q, in, true) })
		})

	route(api, op("updateSupplyEntry", http.MethodPut, "/entries/{id}", "Change a purchase, or say whether the last count saw it"), write.Idempotent(),
		func(ctx context.Context, in *contract.UpdateSupplyEntryInput) (*contract.SupplyEntryOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			q := idem.Queries(ctx, d.Queries)
			e, err := lockSupplyEntry(ctx, q, caller, in.ID)
			if err != nil {
				return nil, err
			}
			amount := float64(in.Body.Amount)
			p := store.UpdateSupplyEntryParams{
				ID: e.ID, TenantID: caller.TenantID, Amount: amount, BoughtOn: e.BoughtOn, At: e.At, Note: strings.TrimSpace(in.Body.Note), UpdatedBy: caller.UserID,
			}
			day, now, err := supplyDay(in.Body.Date)
			if err != nil {
				return nil, err
			}
			if in.Body.InCount != nil || day.Format(time.DateOnly) != day0(e.BoughtOn) {
				counts, err := supplyCounts(ctx, q, caller)
				if err != nil {
					return nil, err
				}
				p.BoughtOn, p.At = date(day), at(domain.SupplyAt(day, now, counts[e.ItemID], in.Body.InCount).At)
			}
			if err := q.UpdateSupplyEntry(ctx, p); err != nil {
				return nil, err
			}
			if err := supplyDone(ctx, q, caller, "supply_entry_changed", e.ID, "supply_entries", map[string]any{"item": e.Item, "amount": in.Body.Amount, "before": domain.SupplyWhole(e.Amount)}); err != nil {
				return nil, err
			}
			return supplyEntry(ctx, q, caller, e.ID)
		})

	rmEntry := op("deleteSupplyEntry", http.MethodDelete, "/entries/{id}", "Remove a purchase (soft); its spending stays in Finance")
	rmEntry.DefaultStatus = http.StatusNoContent
	route(api, rmEntry, write.Idempotent(),
		func(ctx context.Context, in *contract.SupplyEntryInput) (*struct{}, error) {
			caller, _ := auth.CallerFrom(ctx)
			q := idem.Queries(ctx, d.Queries)
			e, err := lockSupplyEntry(ctx, q, caller, in.ID)
			if err != nil {
				return nil, err
			}
			if _, err := q.DeleteSupplyEntry(ctx, store.DeleteSupplyEntryParams{ID: e.ID, TenantID: caller.TenantID, UpdatedBy: caller.UserID}); err != nil {
				return nil, err
			}
			return nil, supplyDone(ctx, q, caller, "supply_entry_removed", e.ID, "supply_entries", map[string]any{"item": e.Item, "amount": domain.SupplyWhole(e.Amount)})
		})

	cost := func(ctx context.Context, q *store.Queries, in *contract.SupplyCostInput, preview bool) (*contract.SupplyCostOutput, error) {
		caller, _ := auth.CallerFrom(ctx)
		if err := supplyReceipt(ctx, d, caller, &in.Body.SupplyCost, preview); err != nil {
			return nil, err
		}
		done, seen, err := costSupply(ctx, q, caller, in.Body.SupplyCost, in.Body.Entries, preview)
		if err != nil {
			return nil, err
		}
		out := &contract.SupplyCostOutput{}
		out.Body.SupplyCostDone, out.Body.Seen = *done, seen.sum()
		if err := expected(in.Body.Expect, out.Body.Seen); err != nil {
			return nil, err
		}
		return out, announceSupply(ctx, q, caller)
	}
	route(api, op("costSupply", http.MethodPost, "/costs", "What purchases cost: one spending in Finance"), money.Idempotent(),
		func(ctx context.Context, in *contract.SupplyCostInput) (*contract.SupplyCostOutput, error) {
			return cost(ctx, idem.Queries(ctx, d.Queries), in, false)
		})
	route(api, op("previewCostSupply", http.MethodPost, "/costs/preview", "What saving a cost would do; saves nothing"), money.Repeatable(),
		func(ctx context.Context, in *contract.SupplyCostInput) (*contract.SupplyCostOutput, error) {
			return undone(ctx, d, func(q *store.Queries) (*contract.SupplyCostOutput, error) { return cost(ctx, q, in, true) })
		})

	route(api, op("checkSupply", http.MethodPost, "/checks", "How many are left, of one item or of all (a stock check)"), write.Idempotent(),
		func(ctx context.Context, in *contract.SupplyCheckInput) (*contract.SupplyCheckOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			return countSupply(ctx, idem.Queries(ctx, d.Queries), caller, in, false)
		})
	route(api, op("previewCheckSupply", http.MethodPost, "/checks/preview", "What saving a count would do; saves nothing"), write.Repeatable(),
		func(ctx context.Context, in *contract.SupplyCheckInput) (*contract.SupplyCheckOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			return undone(ctx, d, func(q *store.Queries) (*contract.SupplyCheckOutput, error) {
				return countSupply(ctx, q, caller, in, true)
			})
		})

	rmCheck := op("deleteSupplyCheck", http.MethodDelete, "/checks/{id}", "Take back an item's latest count (soft): the one before counts again")
	rmCheck.DefaultStatus = http.StatusNoContent
	// Saved once per key: again would take the count before it.
	route(api, rmCheck, write.Idempotent(),
		func(ctx context.Context, in *contract.SupplyEntryInput) (*struct{}, error) {
			caller, _ := auth.CallerFrom(ctx)
			id, err := uuid(in.ID, errSupplyCheck)
			if err != nil {
				return nil, err
			}
			q := idem.Queries(ctx, d.Queries)
			k, err := q.GetSupplyCheck(ctx, store.GetSupplyCheckParams{ID: id, TenantID: caller.TenantID})
			if err == nil {
				// Held, then looked at again: a count saved meanwhile is the latest.
				if _, err = q.LockSupplyItems(ctx, store.LockSupplyItemsParams{TenantID: caller.TenantID, Ids: []pgtype.UUID{k.ItemID}}); err != nil {
					return nil, err
				}
				k, err = q.GetSupplyCheck(ctx, store.GetSupplyCheckParams{ID: id, TenantID: caller.TenantID})
			}
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, errSupplyCheck
			}
			if err != nil {
				return nil, err
			}
			if !k.Latest.Bool {
				return nil, errSupplyNotLatest
			}
			if err := q.DeleteSupplyCheck(ctx, store.DeleteSupplyCheckParams{ID: id, TenantID: caller.TenantID, DeletedBy: caller.UserID}); err != nil {
				return nil, err
			}
			return nil, supplyDone(ctx, q, caller, "supply_check_removed", id, "supply_checks", map[string]any{"item": k.Item})
		})
}

// seesPrices: only the Office sees and types what things cost.
func seesPrices(caller auth.Caller) bool { return caller.App == "backoffice" }

// seesRecipe: only an Office admin, and so what a week would use by it.
func seesRecipe(caller auth.Caller) bool {
	return caller.App == "backoffice" && caller.Level.AtLeast(auth.Admin)
}

// undone runs a write and takes it back: a preview answers exactly what saving would.
func undone[T any](ctx context.Context, d Deps, write func(*store.Queries) (T, error)) (T, error) {
	tx, err := d.DB.Begin(ctx)
	if err != nil {
		var none T
		return none, err
	}
	defer tx.Rollback(context.WithoutCancel(ctx)) //nolint:errcheck // nothing was kept
	return write(d.Queries.WithTx(tx))
}

// supplyDone logs a change and tells the phones.
func supplyDone(ctx context.Context, q *store.Queries, caller auth.Caller, kind string, ref pgtype.UUID, table string, meta map[string]any) error {
	if err := logActivity(ctx, q, caller, pgtype.UUID{}, kind, ref, table, meta); err != nil {
		return err
	}
	return announceSupply(ctx, q, caller)
}

func announceSupply(ctx context.Context, q *store.Queries, caller auth.Caller) error {
	return realtime.Announce(ctx, q, realtime.Event{Topic: realtime.TenantTopic(caller.TenantID.String()), Kind: supplyChanged})
}

func at(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

// supplyDay is a purchase's day (midnight WIB; empty: today) and now.
func supplyDay(s string) (day, now time.Time, err error) {
	now = time.Now()
	if s == "" {
		s = now.In(domain.WIB).Format(time.DateOnly)
	}
	day, err = time.ParseInLocation(time.DateOnly, s, domain.WIB)
	if err != nil || day.After(now) || day.Year() < 2020 {
		return day, now, errSupplyDate
	}
	return day, now, nil
}

// supplyItems is the list as Supply shows it, and under how many days one is low.
func supplyItems(ctx context.Context, q *store.Queries, tenant pgtype.UUID) ([]contract.SupplyItem, int, error) {
	states, err := supply.States(ctx, q, tenant, pgtype.UUID{}, supply.Soon())
	if err != nil {
		return nil, 0, err
	}
	low, err := supply.LowDays(ctx, q, tenant)
	if err != nil {
		return nil, 0, err
	}
	out := make([]contract.SupplyItem, len(states))
	for i, s := range states {
		products := make([]string, len(s.Products))
		for n, p := range s.Products {
			products[n] = p.String()
		}
		c := contract.SupplyItem{
			SupplyItemFields: contract.SupplyItemFields{Name: s.Name, Unit: s.Unit, Watched: s.Watched, Icon: s.Icon, Products: products},
			ID:               s.ID.String(), Left: s.Whole(), Bought: domain.SupplyWhole(s.Added), PerWeek: domain.SupplyWeek(s.PerDay()), DaysLeft: s.DaysLeft(),
			CheckedAt: tsz(s.CheckedAt), CheckedBy: s.CheckedBy, CheckedByAvatar: s.CheckedByAvatar,
			Low: domain.SupplyNeed{Left: s.Left, PerDay: s.PerDay(), LowDays: low}.Low(),
		}
		if s.Cup.Apart() {
			c.RecipePerWeek = domain.SupplyWeek(s.Cup.Recipe * s.CupsADay)
		}
		c.LastOpen = s.Left != nil && *c.Left == 0 && *s.Left > 0
		out[i] = c
	}
	// Rows come by name; what runs out first goes on top.
	slices.SortStableFunc(out, func(a, b contract.SupplyItem) int {
		if a.DaysLeft == nil || b.DaysLeft == nil {
			return cmp.Compare(btoi(a.DaysLeft == nil), btoi(b.DaysLeft == nil))
		}
		return cmp.Compare(*a.DaysLeft, *b.DaysLeft)
	})
	return out, low, nil
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func supplyItem(ctx context.Context, q *store.Queries, caller auth.Caller, id pgtype.UUID) (*contract.SupplyItemOutput, error) {
	items, _, err := supplyItems(ctx, q, caller.TenantID)
	if err != nil {
		return nil, err
	}
	for _, c := range items {
		if c.ID == id.String() {
			if !seesRecipe(caller) {
				c.RecipePerWeek = 0
			}
			return &contract.SupplyItemOutput{Body: c}, nil
		}
	}
	return nil, errSupplyItem
}

// supplyCounts is when each item was last counted.
func supplyCounts(ctx context.Context, q *store.Queries, caller auth.Caller) (map[pgtype.UUID]time.Time, error) {
	rows, err := q.ListSupplyItems(ctx, store.ListSupplyItemsParams{TenantID: caller.TenantID, Until: at(time.Now())})
	if err != nil {
		return nil, err
	}
	out := make(map[pgtype.UUID]time.Time, len(rows))
	for _, r := range rows {
		if r.CheckedAt.Valid {
			out[r.ID] = r.CheckedAt.Time
		}
	}
	return out, nil
}

// cleanSupplyItem checks what the contract cannot, and writes the usual units one way.
func cleanSupplyItem(f contract.SupplyItemFields) (contract.SupplyItemFields, error) {
	f.Name = strings.Join(strings.Fields(f.Name), " ")
	f.Unit = domain.SupplyUnit(f.Unit)
	if f.Name == "" || f.Unit == "" {
		return f, errSupplyBadItem
	}
	return f, nil
}

func createSupplyItem(ctx context.Context, q *store.Queries, caller auth.Caller, f contract.SupplyItemFields) (pgtype.UUID, error) {
	f, err := cleanSupplyItem(f)
	if err != nil {
		return pgtype.UUID{}, err
	}
	taken, err := q.SupplyNameTaken(ctx, store.SupplyNameTakenParams{TenantID: caller.TenantID, Name: f.Name})
	if err != nil {
		return pgtype.UUID{}, err
	}
	if taken {
		return pgtype.UUID{}, errSupplyName
	}
	id, err := q.CreateSupplyItem(ctx, store.CreateSupplyItemParams{
		TenantID: caller.TenantID, Name: f.Name, Unit: f.Unit,
		Watched: f.Watched, Market: text(domain.SupplyMarket(f.Name)), Icon: text(f.Icon), CreatedBy: caller.UserID,
	})
	if err != nil {
		return id, supplyNameErr(err)
	}
	if err := linkSupplyItem(ctx, q, caller, id, f.Products); err != nil {
		return id, err
	}
	return id, logActivity(ctx, q, caller, pgtype.UUID{}, "supply_item_added", id, "supply_items", map[string]any{"name": f.Name})
}

func updateSupplyItem(ctx context.Context, q *store.Queries, caller auth.Caller, id pgtype.UUID, f contract.SupplyItemFields) error {
	if err := supplyNameErr(q.UpdateSupplyItem(ctx, store.UpdateSupplyItemParams{
		ID: id, TenantID: caller.TenantID, Name: f.Name, Unit: f.Unit,
		Watched: f.Watched, Market: text(domain.SupplyMarket(f.Name)), Icon: text(f.Icon), UpdatedBy: caller.UserID,
	})); err != nil {
		return err
	}
	return linkSupplyItem(ctx, q, caller, id, f.Products)
}

// linkSupplyItem sets which products an item goes in; nil leaves them.
func linkSupplyItem(ctx context.Context, q *store.Queries, caller auth.Caller, id pgtype.UUID, products []string) error {
	if products == nil {
		return nil
	}
	ids, err := uuids(products, errProductNotFound)
	if err != nil {
		return err
	}
	if n, err := q.CountProducts(ctx, store.CountProductsParams{TenantID: caller.TenantID, Ids: ids}); err != nil {
		return err
	} else if int(n) != len(ids) {
		return errProductNotFound
	}
	if err := q.UnlinkSupplyItem(ctx, store.UnlinkSupplyItemParams{ItemID: id, TenantID: caller.TenantID, Products: ids}); err != nil {
		return err
	}
	return q.LinkSupplyItem(ctx, store.LinkSupplyItemParams{ItemID: id, TenantID: caller.TenantID, Products: ids})
}

// supplyNameErr: two people adding the same name at once.
func supplyNameErr(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return errSupplyName
	}
	return err
}

// lockSupply holds one item for a change of it.
func lockSupply(ctx context.Context, q *store.Queries, caller auth.Caller, id string) (store.LockSupplyItemsRow, error) {
	u, err := uuid(id, errSupplyItem)
	if err != nil {
		return store.LockSupplyItemsRow{}, err
	}
	rows, err := q.LockSupplyItems(ctx, store.LockSupplyItemsParams{TenantID: caller.TenantID, Ids: []pgtype.UUID{u}})
	if err != nil {
		return store.LockSupplyItemsRow{}, err
	}
	if len(rows) == 0 {
		return store.LockSupplyItemsRow{}, errSupplyItem
	}
	return rows[0], nil
}

func lockSupplyEntry(ctx context.Context, q *store.Queries, caller auth.Caller, id string) (store.GetSupplyEntryForUpdateRow, error) {
	u, err := uuid(id, errSupplyEntry)
	if err != nil {
		return store.GetSupplyEntryForUpdateRow{}, err
	}
	e, err := q.GetSupplyEntryForUpdate(ctx, store.GetSupplyEntryForUpdateParams{ID: u, TenantID: caller.TenantID})
	if errors.Is(err, pgx.ErrNoRows) {
		err = errSupplyEntry
	}
	return e, err
}

// supplySeen is what a preview showed that only a person changes, never a cup sold.
type supplySeen struct{ parts []string }

func (s *supplySeen) add(v ...any) { s.parts = append(s.parts, fmt.Sprint(v...)) }

func (s *supplySeen) sum() string {
	sum := sha256.Sum256([]byte(strings.Join(s.parts, "\n")))
	return hex.EncodeToString(sum[:16])
}

func (s *supplySeen) item(st supply.State, made bool) {
	if made {
		s.add("new ", strings.ToLower(st.Name))
		return
	}
	s.add(st.ID, " ", st.Unit, " ", st.CheckedAt.Time.UnixMicro())
}

// expected refuses a save whose preview no longer holds.
func expected(expect, seen string) error {
	if expect != "" && expect != seen {
		return errPreviewChanged
	}
	return nil
}

// supplyReceipt checks a cost's photo, and copies the caller's own photo to the Assistant to the receipts:
// those of the Assistant go after 30 days.
func supplyReceipt(ctx context.Context, d Deps, caller auth.Caller, c *contract.SupplyCost, preview bool) error {
	if c == nil {
		return nil
	}
	if preview {
		ctx = idem.Try(ctx)
	}
	if err := keepPhoto(ctx, d, caller, "reimbursement", c.AssistantPhoto, &c.Photo); err != nil {
		return err
	}
	if c.Photo != "" && !strings.HasPrefix(files.PathIn(files.Purposes["reimbursement"].Bucket, c.Photo), caller.TenantID.String()+"/") {
		return errBadReceipt
	}
	return nil
}

// keepPhoto copies the caller's own photo to the Assistant, or one they sent in a chat, to where a purpose's
// photos are kept, and sets address to it; none given: address stays. Nothing is copied when only trying.
func keepPhoto(ctx context.Context, d Deps, caller auth.Caller, purpose, assistantPhoto string, address *string) error {
	if assistantPhoto == "" {
		return nil
	}
	own := ownAssistantPhoto(caller, assistantPhoto)
	if !own {
		var err error
		if own, err = d.Queries.OwnChatPhoto(ctx, store.OwnChatPhotoParams{Path: assistantPhoto, UserID: caller.UserID, TenantID: caller.TenantID}); err != nil {
			return err
		}
	}
	if !own {
		return errBadReceipt
	}
	bucket := files.Purposes[purpose].Bucket
	to := files.Path(caller.TenantID.String(), caller.UserID.String(), "image/"+strings.TrimPrefix(path.Ext(assistantPhoto), "."))
	*address = d.Files.PublicURL(bucket, to)
	if idem.Trying(ctx) {
		return nil
	}
	return d.Files.Copy(ctx, files.Purposes["assistant_photo"].Bucket, assistantPhoto, bucket, to)
}

// supplyWhat is a line's item, found or just made.
type supplyWhat struct {
	id   pgtype.UUID
	made bool
	// ok false: its amount is said in another unit than the item's own.
	ok bool
}

// supplyLines finds each line's item, makes the new ones, and holds the items until the write is saved.
func supplyLines(ctx context.Context, q *store.Queries, caller auth.Caller, lines []contract.SupplyWhat) ([]supplyWhat, error) {
	rows, err := q.ListSupplyItems(ctx, store.ListSupplyItemsParams{TenantID: caller.TenantID, Until: at(time.Now())})
	if err != nil {
		return nil, err
	}
	byID, byName := map[string]*store.ListSupplyItemsRow{}, map[string]*store.ListSupplyItemsRow{}
	for i := range rows {
		byID[rows[i].ID.String()], byName[strings.ToLower(rows[i].Name)] = &rows[i], &rows[i]
	}
	made := map[pgtype.UUID]bool{}
	out := make([]supplyWhat, len(lines))
	ids := []pgtype.UUID{}
	for i, l := range lines {
		var item *store.ListSupplyItemsRow
		switch {
		case (l.ItemID == "") == (l.New == nil):
			return nil, errSupplyLine
		case l.New == nil:
			if item = byID[strings.ToLower(l.ItemID)]; item == nil {
				return nil, errSupplyItem
			}
		default:
			f, err := cleanSupplyItem(*l.New)
			if err != nil {
				return nil, err
			}
			if item = byName[strings.ToLower(f.Name)]; item == nil {
				id, err := createSupplyItem(ctx, q, caller, f)
				if err != nil {
					return nil, err
				}
				item = &store.ListSupplyItemsRow{
					ID: id, Name: f.Name, Unit: f.Unit, Watched: f.Watched,
				}
				byName[strings.ToLower(f.Name)], byID[id.String()], made[id] = item, item, true
			} else if l.Unit == "" {
				// Said in the new item's unit, which may not be the one we have it in.
				l.Unit = f.Unit
			}
		}
		out[i] = supplyWhat{id: item.ID, made: made[item.ID], ok: l.Unit == "" || domain.SupplyUnit(l.Unit) == item.Unit}
		if !slices.Contains(ids, item.ID) {
			ids = append(ids, item.ID)
		}
	}
	held, err := q.LockSupplyItems(ctx, store.LockSupplyItemsParams{TenantID: caller.TenantID, Ids: ids})
	if err == nil && len(held) < len(ids) {
		err = errSupplyItem
	}
	return out, err
}

func statesByID(states []supply.State) map[pgtype.UUID]supply.State {
	out := make(map[pgtype.UUID]supply.State, len(states))
	for _, s := range states {
		out[s.ID] = s
	}
	return out
}

func buySupply(ctx context.Context, q *store.Queries, caller auth.Caller, in *contract.SupplyBuyInput, preview bool) (*contract.SupplyBuyOutput, error) {
	day, now, err := supplyDay(in.Body.Date)
	if err != nil {
		return nil, err
	}
	what := make([]contract.SupplyWhat, len(in.Body.Lines))
	for i, l := range in.Body.Lines {
		what[i] = l.SupplyWhat
	}
	lines, err := supplyLines(ctx, q, caller, what)
	if err != nil {
		return nil, err
	}
	counts, err := supplyCounts(ctx, q, caller)
	if err != nil {
		return nil, err
	}
	out := &contract.SupplyBuyOutput{}
	out.Body.Lines = make([]contract.SupplyBoughtLine, len(lines))
	prices := []contract.SupplyPrice{}
	seen := &supplySeen{}
	for i, l := range lines {
		o, amount := &out.Body.Lines[i], in.Body.Lines[i].Amount
		o.Amount, o.Price, o.New = amount, in.Body.Lines[i].Price, l.made
		if !l.ok {
			if !preview {
				return nil, errSupplyUnit
			}
			o.Unclear = "unit"
			continue
		}
		if o.Same, err = q.SameSupplyPurchase(ctx, store.SameSupplyPurchaseParams{TenantID: caller.TenantID, ItemID: l.id, BoughtOn: date(day), Amount: float64(amount)}); err != nil {
			return nil, err
		}
		count := counts[l.id]
		when := domain.SupplyAt(day, now, count, in.Body.Lines[i].InCount)
		o.Counted, o.Ask = when.Counted, when.Ask && in.Body.Lines[i].InCount == nil
		if !count.IsZero() {
			o.CountedOn = count.In(domain.WIB).Format(time.DateOnly)
		}
		id, err := q.CreateSupplyEntry(ctx, store.CreateSupplyEntryParams{
			TenantID: caller.TenantID, ItemID: l.id, Amount: float64(amount), BoughtOn: date(day), At: at(when.At),
			Note: strings.TrimSpace(in.Body.Note), CreatedBy: caller.UserID,
		})
		if err != nil {
			return nil, err
		}
		if err := logActivity(ctx, q, caller, pgtype.UUID{}, "supply_bought", id, "supply_entries", map[string]any{"amount": amount}); err != nil {
			return nil, err
		}
		if !preview {
			o.EntryID = id.String()
		}
		prices = append(prices, contract.SupplyPrice{ID: id.String(), Price: in.Body.Lines[i].Price})
	}
	if in.Body.Cost != nil && len(prices) > 0 {
		var paid *supplySeen
		if out.Body.Cost, paid, err = costSupply(ctx, q, caller, *in.Body.Cost, prices, preview); err != nil {
			return nil, err
		}
		// Its purchases are made here, so only the pocket's own check can differ.
		seen.add(paid.parts[0])
	}
	states, err := supply.States(ctx, q, caller.TenantID, pgtype.UUID{}, supply.Soon())
	if err != nil {
		return nil, err
	}
	byID := statesByID(states)
	for i, l := range lines {
		o, s := &out.Body.Lines[i], byID[l.id]
		o.Name, o.Unit, o.Left = s.Name, s.Unit, s.Whole()
		o.DaysLeft = s.DaysLeft()
		if !preview || !l.made {
			o.ItemID = l.id.String()
		}
		seen.item(s, l.made)
		seen.add(o.Same)
	}
	out.Body.Seen = seen.sum()
	if err := expected(in.Body.Expect, out.Body.Seen); err != nil {
		return nil, err
	}
	return out, announceSupply(ctx, q, caller)
}

// costSupply makes one spending in Finance for these purchases, and ties them to it.
func costSupply(ctx context.Context, q *store.Queries, caller auth.Caller, c contract.SupplyCost, entries []contract.SupplyPrice, preview bool) (*contract.SupplyCostDone, *supplySeen, error) {
	entries = slices.Clone(entries)
	// Held by id, so two costs over the same purchases wait for each other instead of locking each other out.
	order := make([]int, len(entries))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return cmp.Compare(entries[a].ID, entries[b].ID) })
	done := &contract.SupplyCostDone{}
	rows := make([]store.GetSupplyEntryForUpdateRow, len(entries))
	var day pgtype.Date
	for n, i := range order {
		if n > 0 && entries[i].ID == entries[order[n-1]].ID {
			return nil, nil, errSupplyLine
		}
		row, err := lockSupplyEntry(ctx, q, caller, entries[i].ID)
		if err != nil {
			return nil, nil, err
		}
		if row.SpendingID.Valid {
			return nil, nil, errSupplyHasCost
		}
		if row.BoughtOn.Time.After(day.Time) {
			day = row.BoughtOn
		}
		rows[i] = row
		done.Prices += entries[i].Price
	}
	done.Total = cmp.Or(c.Total, done.Prices)
	if done.Total <= 0 {
		return nil, nil, errSupplyCost
	}
	if len(entries) == 1 && strings.TrimSpace(c.Also) == "" {
		// All of it is this one's.
		entries[0].Price = done.Total
	}
	p, err := checkEntry(ctx, q, caller.TenantID, contract.FinanceEntryChange{
		Date: day.Time.Format(time.DateOnly), Amount: done.Total, From: c.From, Type: "supply", Photo: c.Photo, Note: supplyNote(rows, c.Also),
	})
	if err != nil {
		return nil, nil, err
	}
	gap, err := q.SupplyPocketGap(ctx, store.SupplyPocketGapParams{PlaceID: p.FromPlace, TenantID: caller.TenantID, OnDate: day, Amount: done.Total})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		if c.CheckID != "" {
			return nil, nil, errTooMuch
		}
	case err != nil:
		return nil, nil, err
	case c.CheckID == "":
		done.Missing = &contract.SupplyMissing{CheckID: gap.ID.String(), At: tsz(gap.At), Amount: gap.Room}
	case !strings.EqualFold(c.CheckID, gap.ID.String()):
		return nil, nil, errTooMuch
	default:
		p.CheckID = gap.ID
	}
	p.CreatedBy = caller.UserID
	id, err := q.CreateFinanceEntry(ctx, p)
	if err != nil {
		return nil, nil, err
	}
	for i, r := range rows {
		if err := q.SetSupplyCost(ctx, store.SetSupplyCostParams{
			ID: r.ID, TenantID: caller.TenantID, EntryID: id, Price: pgtype.Int8{Int64: entries[i].Price, Valid: entries[i].Price > 0}, UpdatedBy: caller.UserID,
		}); err != nil {
			return nil, nil, err
		}
	}
	if err := logActivity(ctx, q, caller, pgtype.UUID{}, "supply_cost", id, "finance_entries", map[string]any{"total": done.Total, "purchases": len(rows)}); err != nil {
		return nil, nil, err
	}
	if !preview {
		done.SpendingID = id.String()
	}
	seen := &supplySeen{}
	// The pocket's own check first: a purchase made with its cost has no other past.
	if done.Missing != nil {
		seen.add(done.Missing.CheckID)
	} else {
		seen.add(c.CheckID)
	}
	for _, r := range rows {
		seen.add(r.ID, " ", r.Amount)
	}
	return done, seen, announceFinance(ctx, q, caller)
}

// supplyNote is what a spending in Finance says it bought: "Sugar 5 pack, Tea 2 box".
func supplyNote(rows []store.GetSupplyEntryForUpdateRow, also string) string {
	parts := make([]string, len(rows))
	for i, r := range rows {
		parts[i] = r.Item + " " + strconv.Itoa(domain.SupplyWhole(r.Amount)) + " " + r.Unit
	}
	if also = strings.TrimSpace(also); also != "" {
		parts = append(parts, also)
	}
	note := []rune(strings.Join(parts, ", "))
	return string(note[:min(len(note), 500)])
}

func countSupply(ctx context.Context, q *store.Queries, caller auth.Caller, in *contract.SupplyCheckInput, preview bool) (*contract.SupplyCheckOutput, error) {
	now := time.Now()
	when := now
	if in.Body.At != "" {
		t, err := time.Parse(time.RFC3339, in.Body.At)
		if err != nil || t.After(now.Add(time.Minute)) || t.Before(now.AddDate(0, 0, -1)) {
			return nil, errSupplyTime
		}
		if t.Before(now) {
			when = t
		}
	}
	// As the table keeps it.
	when = when.Truncate(time.Microsecond)
	what := make([]contract.SupplyWhat, len(in.Body.Lines))
	for i, l := range in.Body.Lines {
		what[i] = l.SupplyWhat
	}
	lines, err := supplyLines(ctx, q, caller, what)
	if err != nil {
		return nil, err
	}
	states, err := supply.States(ctx, q, caller.TenantID, pgtype.UUID{}, when)
	if err != nil {
		return nil, err
	}
	byID := statesByID(states)
	out := &contract.SupplyCheckOutput{}
	out.Body.Lines = make([]contract.SupplyCountedLine, len(lines))
	saw := &supplySeen{}
	var stockCheck pgtype.UUID
	if in.Body.StockCheck {
		if stockCheck, err = q.CreateStockCheck(ctx, store.CreateStockCheckParams{TenantID: caller.TenantID, At: at(when), CreatedBy: caller.UserID}); err != nil {
			return nil, err
		}
	}
	seen := map[pgtype.UUID]bool{}
	for i, l := range lines {
		s, o, counted := byID[l.id], &out.Body.Lines[i], in.Body.Lines[i].Counted
		o.Name, o.Unit, o.Counted, o.New = s.Name, s.Unit, counted, l.made
		saw.item(s, l.made)
		// What came in since the last count; cups sold are not in it.
		saw.add(s.Added)
		if !preview || !l.made {
			o.ItemID = l.id.String()
		}
		if !l.ok {
			if !preview {
				return nil, errSupplyUnit
			}
			o.Unclear = "unit"
			continue
		}
		// Two counts of one item at one moment: neither would be the latest.
		if seen[l.id] {
			return nil, errSupplyLine
		}
		seen[l.id] = true
		if s.CheckedAt.Valid && !when.After(s.CheckedAt.Time) {
			return nil, errSupplyTime
		}
		p := store.CreateSupplyCheckParams{TenantID: caller.TenantID, ItemID: l.id, Counted: float64(counted), StockCheckID: stockCheck, At: at(when), CreatedBy: caller.UserID}
		if s.Left != nil {
			// The table holds a little under a billion either way.
			expected := max(-999_999_999, min(999_999_999, *s.Left))
			whole := domain.SupplyWhole(expected)
			o.Expected, p.Expected = &whole, pgtype.Float8{Float64: expected, Valid: true}
			if whole == counted {
				// The full ones are right, so the one in use stays as far as it was.
				p.Counted = expected
			}
		}
		id, err := q.CreateSupplyCheck(ctx, p)
		if err != nil {
			return nil, err
		}
		if !preview {
			o.CheckID = id.String()
		}
		if err := logActivity(ctx, q, caller, pgtype.UUID{}, "supply_checked", id, "supply_checks", map[string]any{"item": s.Name, "counted": counted}); err != nil {
			return nil, err
		}
	}
	if states, err = supply.States(ctx, q, caller.TenantID, pgtype.UUID{}, supply.Soon()); err != nil {
		return nil, err
	}
	byID = statesByID(states)
	for i, l := range lines {
		if l.ok {
			out.Body.Lines[i].DaysLeft = byID[l.id].DaysLeft()
		}
	}
	out.Body.Seen = saw.sum()
	if err := expected(in.Body.Expect, out.Body.Seen); err != nil {
		return nil, err
	}
	return out, announceSupply(ctx, q, caller)
}

func supplySpending(caller auth.Caller, id pgtype.UUID, price, spending int64, items int32) contract.SupplySpending {
	if !seesPrices(caller) || !id.Valid {
		return contract.SupplySpending{}
	}
	return contract.SupplySpending{Price: price, SpendingID: id.String(), Spending: spending, SpendingItems: int(items)}
}

func supplyLine(caller auth.Caller, r store.ListSupplyHistoryRow) contract.SupplyLine {
	l := contract.SupplyLine{
		SupplySpending: supplySpending(caller, r.SpendingID, r.Price, r.Spending, r.SpendingItems),
		Kind:           r.Kind, ID: r.ID.String(), ItemID: r.ItemID.String(), Item: r.Item, Unit: r.Unit, Date: day0(r.OnDate), At: tsz(r.At), Amount: domain.SupplyWhole(r.Amount), AmountBefore: domain.SupplyWhole(r.AmountBefore),
		Latest: r.Latest && !r.Removed, Note: r.Note, CreatedBy: r.CreatedBy,
	}
	if r.Kind == "check" && !r.First {
		expected := domain.SupplyWhole(r.Expected)
		l.Expected = &expected
	}
	if r.StockCheckID.Valid {
		l.StockCheckID = r.StockCheckID.String()
	}
	return l
}

func supplyEntryOf(caller auth.Caller, r store.ListSupplyEntriesRow, count time.Time) contract.SupplyEntry {
	e := contract.SupplyEntry{
		SupplySpending: supplySpending(caller, r.SpendingID, r.Price, r.Spending, r.SpendingItems),
		ID:             r.ID.String(), ItemID: r.ItemID.String(), Item: r.Item, Unit: r.Unit, Amount: domain.SupplyWhole(r.Amount), AmountBefore: domain.SupplyWhole(r.AmountBefore),
		Date: day0(r.BoughtOn), Note: r.Note,
		CreatedBy: r.CreatedBy, CreatedAt: tsz(r.CreatedAt), ChangedBy: r.UpdatedBy, ChangedAt: tsz(r.UpdatedAt),
	}
	if !count.IsZero() {
		e.Counted, e.CountedOn = !r.At.Time.After(count), count.In(domain.WIB).Format(time.DateOnly)
	}
	return e
}

func supplyEntry(ctx context.Context, q *store.Queries, caller auth.Caller, id pgtype.UUID) (*contract.SupplyEntryOutput, error) {
	rows, err := q.ListSupplyEntries(ctx, store.ListSupplyEntriesParams{
		TenantID: caller.TenantID, Ids: []pgtype.UUID{id}, CursorAt: at(page.Start.At), CursorID: page.Start.ID, RowLimit: 1,
	})
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errSupplyEntry
	}
	counts, err := supplyCounts(ctx, q, caller)
	if err != nil {
		return nil, err
	}
	return &contract.SupplyEntryOutput{Body: supplyEntryOf(caller, rows[0], counts[rows[0].ItemID])}, nil
}
