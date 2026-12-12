package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/httpx"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/idem"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/jobs"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

// Fixing a day after the fact (task 106): only the backoffice's admins.
var (
	fixRead  = auth.App("backoffice", auth.Admin)
	fixWrite = auth.App("backoffice", auth.Admin).Idempotent()

	errDayTooOld       = httpx.New(http.StatusUnprocessableEntity, "day_too_old", "Only days of the last 3 months can be fixed")
	errDayNotClosed    = httpx.New(http.StatusUnprocessableEntity, "day_not_closed", "Counted cash can be fixed once the day is closed")
	errNoteNeeded      = httpx.New(http.StatusBadRequest, "note_needed", "Say in a few words what happened")
	errOrderNotFound   = httpx.NotFound("order_not_found", "No such order")
	errExpenseNotFound = httpx.NotFound("expense_not_found", "No such expense")
	errProductNotSold  = httpx.New(http.StatusConflict, "product_not_sold", "That product is no longer sold")
)

// fixMonths is how far back a day can be fixed.
const fixMonths = 3

func registerCorrections(api huma.API, d Deps) {
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: "/tenants/{tenant}" + path, Summary: summary, Tags: []string{"store"}}
	}

	route(api, op("fixDay", http.MethodPatch, "/days/{id}", "Fix a day's opening balance or counted cash"), fixWrite,
		func(ctx context.Context, in *contract.FixDayInput) (*contract.FixOutput, error) {
			id, err := dayID(in.ID)
			if err != nil {
				return nil, err
			}
			f, err := startFix(ctx, d, id, in.Body.Fix)
			if err != nil {
				return nil, err
			}
			amount := in.Body.Amount
			if in.Body.Field == "opening" {
				before := f.day.OpeningBalance
				if err := f.q.SetOpeningBalance(ctx, store.SetOpeningBalanceParams{Amount: amount, ID: id, TenantID: f.caller.TenantID}); err != nil {
					return nil, err
				}
				return f.finish("opening_balance_updated", id, "store_daily_summaries",
					map[string]any{"opening_balance": amount, "before": before},
					map[string]any{"kind": "opening", "before": before, "after": amount})
			}
			if !f.day.Closed {
				return nil, errDayNotClosed
			}
			before := f.day.ActualCash.Int32
			if err := f.q.SetActualCash(ctx, store.SetActualCashParams{Amount: pgtype.Int4{Int32: amount, Valid: true}, ID: id, TenantID: f.caller.TenantID}); err != nil {
				return nil, err
			}
			return f.finish("actual_cash_updated", id, "store_daily_summaries",
				map[string]any{"actual_cash": amount, "before": before},
				map[string]any{"kind": "counted", "before": before, "after": amount})
		})

	route(api, op("addDayExpense", http.MethodPost, "/days/{id}/expenses", "Add an expense the seller forgot"), fixWrite,
		func(ctx context.Context, in *contract.FixDayExpenseInput) (*contract.FixOutput, error) {
			id, err := dayID(in.ID)
			if err != nil {
				return nil, err
			}
			f, err := startFix(ctx, d, id, in.Body.Fix)
			if err != nil {
				return nil, err
			}
			expense, err := f.q.CreateExpense(ctx, store.CreateExpenseParams{
				DailySummaryID: id, StoreID: f.day.StoreID, Type: in.Body.Type, Amount: in.Body.Amount,
				TenantID: f.caller.TenantID, UserID: f.caller.UserID,
			})
			if err != nil {
				return nil, err
			}
			return f.finish("expense_created", expense, "store_expenses",
				map[string]any{"amount": in.Body.Amount, "type": in.Body.Type},
				map[string]any{"kind": "expense_added", "type": in.Body.Type, "after": in.Body.Amount})
		})

	route(api, op("fixExpense", http.MethodPatch, "/expenses/{id}", "Fix an expense's type or amount"), fixWrite,
		func(ctx context.Context, in *contract.FixExpenseInput) (*contract.FixOutput, error) {
			f, e, err := startExpenseFix(ctx, d, in.ID, in.Body.Fix)
			if err != nil {
				return nil, err
			}
			if err := f.q.UpdateExpense(ctx, store.UpdateExpenseParams{Type: in.Body.Type, Amount: in.Body.Amount, ID: e.ID, TenantID: f.caller.TenantID}); err != nil {
				return nil, err
			}
			return f.finish("expense_updated", e.ID, "store_expenses",
				map[string]any{"amount": in.Body.Amount, "type": in.Body.Type, "before": map[string]any{"amount": e.Amount, "type": e.Type}},
				map[string]any{"kind": "expense_changed", "type": in.Body.Type, "before": e.Amount, "after": in.Body.Amount})
		})

	route(api, op("removeExpense", http.MethodDelete, "/expenses/{id}", "Take an expense off its day; it is kept, marked deleted"), fixWrite,
		func(ctx context.Context, in *contract.RemoveExpenseInput) (*contract.FixOutput, error) {
			f, e, err := startExpenseFix(ctx, d, in.ID, in.Body)
			if err != nil {
				return nil, err
			}
			if err := f.q.DeleteExpense(ctx, store.DeleteExpenseParams{DeletedBy: f.caller.UserID, ID: e.ID, TenantID: f.caller.TenantID}); err != nil {
				return nil, err
			}
			return f.finish("expense_deleted", e.ID, "store_expenses",
				map[string]any{"amount": e.Amount, "type": e.Type},
				map[string]any{"kind": "expense_removed", "type": e.Type, "before": e.Amount})
		})

	route(api, op("getOrderFix", http.MethodGet, "/orders/{id}", "An order to fix: its items and what can be added"), fixRead,
		func(ctx context.Context, in *contract.OrderFixInput) (*contract.OrderFixOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			o, err := fixOrder(ctx, d.Queries, caller, in.ID)
			if err != nil {
				return nil, err
			}
			lines, err := d.Queries.ListFixOrderItems(ctx, o.ID)
			if err != nil {
				return nil, err
			}
			products, err := d.Queries.ListSellerProducts(ctx, caller.TenantID)
			if err != nil {
				return nil, err
			}
			out := &contract.OrderFixOutput{}
			b := &out.Body
			b.ID, b.DayID, b.At, b.StoreName, b.Total = o.ID.String(), o.DailySummaryID.String(), utc(o.CreatedAt), o.StoreName, int64(o.TotalAmount)
			b.Items = []contract.OrderFixLine{}
			for _, l := range lines {
				if l.ProductID.Valid {
					b.Items = append(b.Items, contract.OrderFixLine{ProductID: l.ProductID.String(), Name: l.Name, Quantity: int64(l.Quantity), UnitPrice: int64(l.UnitPrice)})
				}
			}
			b.Products = make([]contract.OrderFixLine, len(products))
			for i, p := range products {
				b.Products[i] = contract.OrderFixLine{ProductID: p.ID.String(), Name: p.Name, UnitPrice: int64(p.Price)}
			}
			return out, nil
		})

	route(api, op("fixOrder", http.MethodPut, "/orders/{id}", "Fix an order's items: kept ones keep their price, a new one takes today's"), fixWrite,
		func(ctx context.Context, in *contract.FixOrderInput) (*contract.FixOutput, error) {
			f, o, err := startOrderFix(ctx, d, in.ID, in.Body.Fix)
			if err != nil {
				return nil, err
			}
			want := map[pgtype.UUID]int32{}
			var order []pgtype.UUID
			for _, it := range in.Body.Items {
				var p pgtype.UUID
				if p.Scan(it.ProductID) != nil {
					return nil, errProductNotSold
				}
				if _, ok := want[p]; !ok {
					order = append(order, p)
				}
				want[p] += it.Quantity
			}
			lines, err := f.q.ListFixOrderItems(ctx, o.ID)
			if err != nil {
				return nil, err
			}
			before := orderLines(lines)
			kept := map[pgtype.UUID]bool{}
			for _, l := range lines {
				if !l.ProductID.Valid {
					continue
				}
				n, ok := want[l.ProductID]
				switch {
				case ok && !kept[l.ProductID]:
					kept[l.ProductID] = true
					if n != l.Quantity {
						err = f.q.SetOrderItemQuantity(ctx, store.SetOrderItemQuantityParams{Quantity: n, ID: l.ID, OrderID: o.ID})
					}
				default:
					err = f.q.RemoveOrderItem(ctx, store.RemoveOrderItemParams{ID: l.ID, OrderID: o.ID})
				}
				if err != nil {
					return nil, err
				}
			}
			var prices map[pgtype.UUID]int32
			for _, p := range order {
				if kept[p] {
					continue
				}
				if prices == nil {
					products, err := f.q.ListSellerProducts(ctx, f.caller.TenantID)
					if err != nil {
						return nil, err
					}
					prices = make(map[pgtype.UUID]int32, len(products))
					for _, x := range products {
						prices[x.ID] = x.Price
					}
				}
				price, ok := prices[p]
				if !ok {
					return nil, errProductNotSold
				}
				if err := f.q.CreateOrderItem(ctx, store.CreateOrderItemParams{
					OrderID: o.ID, ProductID: p, Quantity: want[p], UnitPrice: price, TotalPrice: price * want[p], TenantID: f.caller.TenantID,
				}); err != nil {
					return nil, err
				}
			}
			total, err := f.q.SetOrderTotal(ctx, store.SetOrderTotalParams{ID: o.ID, TenantID: f.caller.TenantID})
			if err != nil {
				return nil, err
			}
			after, err := f.q.ListFixOrderItems(ctx, o.ID)
			if err != nil {
				return nil, err
			}
			return f.finish("order_updated", o.ID, "store_orders",
				map[string]any{
					"before": map[string]any{"total": o.TotalAmount, "items": before},
					"after":  map[string]any{"total": total, "items": orderLines(after)},
				},
				map[string]any{"kind": "order_changed", "at": utc(o.CreatedAt), "before": o.TotalAmount, "after": total})
		})

	route(api, op("removeOrder", http.MethodDelete, "/orders/{id}", "Take an order off its day; it is kept, marked deleted"), fixWrite,
		func(ctx context.Context, in *contract.RemoveOrderInput) (*contract.FixOutput, error) {
			f, o, err := startOrderFix(ctx, d, in.ID, in.Body)
			if err != nil {
				return nil, err
			}
			lines, err := f.q.ListFixOrderItems(ctx, o.ID)
			if err != nil {
				return nil, err
			}
			if err := f.q.DeleteOrder(ctx, store.DeleteOrderParams{DeletedBy: f.caller.UserID, ID: o.ID, TenantID: f.caller.TenantID}); err != nil {
				return nil, err
			}
			return f.finish("order_deleted", o.ID, "store_orders",
				map[string]any{"total": o.TotalAmount, "items": orderLines(lines)},
				map[string]any{"kind": "order_deleted", "at": utc(o.CreatedAt), "before": o.TotalAmount})
		})
}

// fixing is one fix inside its write's transaction, with its day held.
type fixing struct {
	ctx    context.Context
	d      Deps
	q      *store.Queries
	caller auth.Caller
	day    store.LockFixDayRow
	fix    contract.Fix
}

func startFix(ctx context.Context, d Deps, id pgtype.UUID, fix contract.Fix) (*fixing, error) {
	if fix.Reason == "other" && strings.TrimSpace(fix.Note) == "" {
		return nil, errNoteNeeded
	}
	caller, _ := auth.CallerFrom(ctx)
	q := idem.Queries(ctx, d.Queries)
	day, err := q.LockFixDay(ctx, store.LockFixDayParams{ID: id, TenantID: caller.TenantID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errDayNotFound
	}
	if err != nil {
		return nil, err
	}
	if day.Date.Time.Before(wibToday().AddDate(0, -fixMonths, 0)) {
		return nil, errDayTooOld
	}
	return &fixing{ctx: ctx, d: d, q: q, caller: caller, day: day, fix: fix}, nil
}

func startExpenseFix(ctx context.Context, d Deps, id string, fix contract.Fix) (*fixing, store.GetFixExpenseRow, error) {
	caller, _ := auth.CallerFrom(ctx)
	eid, err := uuid(id, errExpenseNotFound)
	if err != nil {
		return nil, store.GetFixExpenseRow{}, err
	}
	e, err := d.Queries.GetFixExpense(ctx, store.GetFixExpenseParams{ID: eid, TenantID: caller.TenantID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, e, errExpenseNotFound
	}
	if err != nil {
		return nil, e, err
	}
	f, err := startFix(ctx, d, e.DailySummaryID, fix)
	if err != nil {
		return nil, e, err
	}
	// Read again with the day held: a fix a second ago may have taken it off.
	e, err = f.q.GetFixExpense(ctx, store.GetFixExpenseParams{ID: eid, TenantID: caller.TenantID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, e, errExpenseNotFound
	}
	return f, e, err
}

func startOrderFix(ctx context.Context, d Deps, id string, fix contract.Fix) (*fixing, store.GetFixOrderRow, error) {
	caller, _ := auth.CallerFrom(ctx)
	o, err := fixOrder(ctx, d.Queries, caller, id)
	if err != nil {
		return nil, o, err
	}
	f, err := startFix(ctx, d, o.DailySummaryID, fix)
	if err != nil {
		return nil, o, err
	}
	o, err = f.q.GetFixOrder(ctx, store.GetFixOrderParams{ID: o.ID, TenantID: caller.TenantID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, o, errOrderNotFound
	}
	return f, o, err
}

// fixOrder is a live order of the caller's tenant on a day; an old order with no day cannot be fixed.
func fixOrder(ctx context.Context, q *store.Queries, caller auth.Caller, id string) (store.GetFixOrderRow, error) {
	oid, err := uuid(id, errOrderNotFound)
	if err != nil {
		return store.GetFixOrderRow{}, err
	}
	o, err := q.GetFixOrder(ctx, store.GetFixOrderParams{ID: oid, TenantID: caller.TenantID})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !o.DailySummaryID.Valid) {
		return o, errOrderNotFound
	}
	return o, err
}

func orderLines(lines []store.ListFixOrderItemsRow) []map[string]any {
	out := make([]map[string]any, len(lines))
	for i, l := range lines {
		out[i] = map[string]any{"name": l.Name, "quantity": l.Quantity, "unitPrice": l.UnitPrice}
	}
	return out
}

// finish counts the day and its unpaid commission again, logs the fix in the day's activity, says
// it in the store's chat and tells the screens.
func (f *fixing) finish(logType string, ref pgtype.UUID, refTable string, meta, line map[string]any) (*contract.FixOutput, error) {
	ctx, q, tenant, day := f.ctx, f.q, f.caller.TenantID, f.day.ID
	if err := q.RecountDay(ctx, store.RecountDayParams{ID: day, TenantID: tenant}); err != nil {
		return nil, err
	}
	if err := q.RecountDayCommissions(ctx, store.RecountDayCommissionsParams{DayID: day, TenantID: tenant}); err != nil {
		return nil, err
	}
	paySent, err := q.DayPaySent(ctx, store.DayPaySentParams{DayID: day, TenantID: tenant})
	if err != nil {
		return nil, err
	}
	meta["reason"], meta["note"] = f.fix.Reason, f.fix.Note
	if err := logStoreActivity(ctx, q, f.caller, f.day.StoreID, day, logType, ref, refTable, meta); err != nil {
		return nil, err
	}
	if tx, ok := idem.Tx(ctx); ok {
		by, err := q.UserName(ctx, f.caller.UserID)
		if err != nil {
			return nil, err
		}
		line["date"], line["by"], line["reason"], line["note"] = f.day.Date.Time.Format(time.DateOnly), by, f.fix.Reason, f.fix.Note
		line["link"] = chatevent.Link{Kind: chatevent.LinkDay, ID: day.String()}
		if _, err := chatevent.Post(ctx, tx, jobs.ChatPushQueue(f.d.Jobs), chatevent.Event{
			Tenant: tenant, Where: chatevent.Store(f.day.StoreID), Type: chatevent.DayFixed, Data: line,
		}); err != nil {
			return nil, err
		}
	}
	for _, kind := range []string{dayChanged, orderChanged} {
		if err := announceStore(ctx, q, f.caller, f.day.StoreID, kind); err != nil {
			return nil, err
		}
	}
	out := &contract.FixOutput{}
	out.Body.PaySent = paySent
	return out, nil
}
