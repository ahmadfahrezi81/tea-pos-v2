package handler

import (
	"context"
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
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/files"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/httpx"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/idem"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/realtime"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

var (
	errPlaceNotFound = httpx.NotFound("place_not_found", "No such place")
	errEntryNotFound = httpx.NotFound("entry_not_found", "No such spending or move")
	errCheckNotFound = httpx.NotFound("check_not_found", "No such balance check")
	errCheckNotLast  = httpx.New(http.StatusUnprocessableEntity, "check_not_latest", "Only a pocket's latest balance check can be removed")
	errBadEntry      = httpx.New(http.StatusBadRequest, "bad_entry", "Spending needs a type and a place; a move needs two different places and no type; money in needs a place and owner or other")
	errBadMonth      = httpx.New(http.StatusBadRequest, "bad_month", "A month is YYYY-MM")
	errTooMuch       = httpx.New(http.StatusBadRequest, "too_much_explained", "The explanations add up to more than the gap")
)

// financeChanged: a place, an entry or a check changed; Finance refetches.
const financeChanged = "finance"

func registerFinance(api huma.API, d Deps) {
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: "/tenants/{tenant}/finance" + path, Summary: summary, Tags: []string{"finance"}}
	}
	read, write := auth.App("backoffice", auth.Guest), auth.App("backoffice", auth.Member)

	route(api, op("getFinance", http.MethodGet, "", "The places with their balance, and a month's money"), read,
		func(ctx context.Context, in *contract.FinanceInput) (*contract.FinanceOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			first, err := monthStart(in.Month)
			if err != nil {
				return nil, err
			}
			out := &contract.FinanceOutput{}
			if out.Body.Places, err = financePlaces(ctx, d.Queries, caller.TenantID); err != nil {
				return nil, err
			}
			if len(out.Body.Places) < 3 {
				if err := d.Queries.EnsureFinancePlaces(ctx, caller.TenantID); err != nil {
					return nil, err
				}
				if out.Body.Places, err = financePlaces(ctx, d.Queries, caller.TenantID); err != nil {
					return nil, err
				}
			}
			months, err := financeMonths(ctx, d.Queries, caller.TenantID, first, first)
			if err != nil {
				return nil, err
			}
			out.Body.Month = months[0]
			out.Body.Totals, err = financeTotals(ctx, d.Queries, caller.TenantID)
			return out, err
		})

	route(api, op("listFinanceMonths", http.MethodGet, "/months", "A year of months up to the asked one, for the chart"), read,
		func(ctx context.Context, in *contract.FinanceInput) (*contract.FinanceMonthsOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			last, err := monthStart(in.Month)
			if err != nil {
				return nil, err
			}
			out := &contract.FinanceMonthsOutput{}
			out.Body.Months, err = financeMonths(ctx, d.Queries, caller.TenantID, last.AddDate(0, -11, 0), last)
			return out, err
		})

	route(api, op("listFinanceLines", http.MethodGet, "/lines", "A month's lines, newest first"), read,
		func(ctx context.Context, in *contract.FinanceInput) (*contract.FinanceLinesOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			first, err := monthStart(in.Month)
			if err != nil {
				return nil, err
			}
			rows, err := d.Queries.ListFinanceLines(ctx, store.ListFinanceLinesParams{
				TenantID: caller.TenantID, FromDay: date(first), ToDay: date(first.AddDate(0, 1, -1)),
			})
			if err != nil {
				return nil, err
			}
			out := &contract.FinanceLinesOutput{}
			out.Body.Lines = make([]contract.FinanceLine, len(rows))
			for i, r := range rows {
				out.Body.Lines[i] = contract.FinanceLine{
					Kind: r.Kind, ID: r.ID.String(), Date: r.OnDate.Time.Format(time.DateOnly), At: r.At.Time.Format(time.RFC3339),
					Amount: r.Amount, Type: r.Type, Title: r.Title, Label: r.Label, Note: r.Note, RefID: uuidString(r.RefID), ToID: uuidString(r.ToID), Was: r.Was, Edited: r.Edited,
				}
				if r.RefDate.Valid {
					out.Body.Lines[i].RefDate = r.RefDate.Time.Format(time.DateOnly)
				}
			}
			return out, nil
		})

	route(api, op("renameFinancePlace", http.MethodPut, "/places/{id}", "Rename a pocket"), write.Repeatable(),
		func(ctx context.Context, in *contract.RenameFinancePlaceInput) (*contract.FinancePlacesOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			id, err := uuid(in.ID, errPlaceNotFound)
			if err != nil {
				return nil, err
			}
			n, err := d.Queries.RenameFinancePlace(ctx, store.RenameFinancePlaceParams{
				ID: id, TenantID: caller.TenantID, Name: strings.TrimSpace(in.Body.Name),
			})
			if err != nil {
				return nil, err
			}
			if n == 0 {
				return nil, errPlaceNotFound
			}
			if err := announceFinance(ctx, d.Queries, caller); err != nil {
				return nil, err
			}
			out := &contract.FinancePlacesOutput{}
			out.Body.Places, err = financePlaces(ctx, d.Queries, caller.TenantID)
			return out, err
		})

	route(api, op("checkFinance", http.MethodPost, "/checks", "A balance check: what is really in each place, and what explains a gap"), write.Idempotent(),
		func(ctx context.Context, in *contract.FinanceCheckInput) (*contract.FinancePlacesOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			q := idem.Queries(ctx, d.Queries)
			day := date(today())
			seen := map[string]bool{}
			for _, c := range in.Body.Places {
				id, err := uuid(c.PlaceID, errPlaceNotFound)
				if err != nil {
					return nil, err
				}
				// Two counts of one place in one request would share a time, and neither would be the latest.
				if seen[c.PlaceID] {
					return nil, errBadEntry
				}
				seen[c.PlaceID] = true
				p, err := q.FinancePlaceExpected(ctx, store.FinancePlaceExpectedParams{ID: id, TenantID: caller.TenantID})
				if errors.Is(err, pgx.ErrNoRows) {
					return nil, errPlaceNotFound
				}
				if err != nil {
					return nil, err
				}
				explained := int64(0)
				for _, x := range c.Explained {
					explained += x.Amount
				}
				// A pocket's first count sets where it starts: its gap is not missing money, nothing to explain.
				if explained > max(0, p.Expected-c.Counted) || (!p.CheckedAt.Valid && explained > 0) {
					return nil, errTooMuch
				}
				check, err := q.CreateFinanceCheck(ctx, store.CreateFinanceCheckParams{
					TenantID: caller.TenantID, PlaceID: id, Counted: c.Counted, Expected: p.Expected, CreatedBy: caller.UserID,
				})
				if err != nil {
					return nil, err
				}
				for _, x := range c.Explained {
					if _, err := q.CreateFinanceEntry(ctx, store.CreateFinanceEntryParams{
						TenantID: caller.TenantID, OnDate: day, Amount: x.Amount, FromPlace: id,
						Type: text(x.Type), CheckID: check, Note: strings.TrimSpace(x.Note), CreatedBy: caller.UserID,
					}); err != nil {
						return nil, err
					}
				}
			}
			if err := announceFinance(ctx, q, caller); err != nil {
				return nil, err
			}
			out := &contract.FinancePlacesOutput{}
			var err error
			out.Body.Places, err = financePlaces(ctx, q, caller.TenantID)
			return out, err
		})

	route(api, op("getFinanceEntry", http.MethodGet, "/entries/{id}", "One spending or move, to change"), read,
		func(ctx context.Context, in *contract.FinanceEntryInput) (*contract.FinanceEntryOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			id, err := uuid(in.ID, errEntryNotFound)
			if err != nil {
				return nil, err
			}
			return financeEntry(ctx, d, d.Queries, caller, id)
		})

	route(api, op("createFinanceEntry", http.MethodPost, "/entries", "Spending, or money moved between places"), write.Idempotent(),
		func(ctx context.Context, in *contract.CreateFinanceEntryInput) (*contract.FinanceEntryOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			q := idem.Queries(ctx, d.Queries)
			if err := keepPhoto(ctx, d, caller, "reimbursement", in.Body.AssistantPhoto, &in.Body.Photo); err != nil {
				return nil, err
			}
			p, err := checkEntry(ctx, q, caller.TenantID, in.Body)
			if err != nil {
				return nil, err
			}
			p.CreatedBy = caller.UserID
			id, err := q.CreateFinanceEntry(ctx, p)
			if err != nil {
				return nil, err
			}
			if err := announceFinance(ctx, q, caller); err != nil {
				return nil, err
			}
			return financeEntry(ctx, d, q, caller, id)
		})

	route(api, op("updateFinanceEntry", http.MethodPut, "/entries/{id}", "Change a spending or move"), write.Idempotent(),
		func(ctx context.Context, in *contract.UpdateFinanceEntryInput) (*contract.FinanceEntryOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			id, err := uuid(in.ID, errEntryNotFound)
			if err != nil {
				return nil, err
			}
			q := idem.Queries(ctx, d.Queries)
			if err := keepPhoto(ctx, d, caller, "reimbursement", in.Body.AssistantPhoto, &in.Body.Photo); err != nil {
				return nil, err
			}
			p, err := checkEntry(ctx, q, caller.TenantID, in.Body)
			if err != nil {
				return nil, err
			}
			// What a purchase in Supply cost stays that.
			if p.Type.String != "supply" || p.ToPlace.Valid {
				linked, err := q.SupplySpendingLinked(ctx, store.SupplySpendingLinkedParams{EntryID: id, TenantID: caller.TenantID})
				if err != nil {
					return nil, err
				}
				if linked {
					return nil, errSupplyType
				}
			}
			// What explains a check stays spending from its pocket, within the check's gap.
			x, err := q.FinanceExplainRoom(ctx, store.FinanceExplainRoomParams{ID: id, TenantID: caller.TenantID})
			switch {
			case errors.Is(err, pgx.ErrNoRows):
			case err != nil:
				return nil, err
			case p.ToPlace.Valid || p.FromPlace != x.FromPlace:
				return nil, errBadEntry
			case p.Amount > x.Room:
				return nil, errTooMuch
			}
			if err := q.FollowSupplySpending(ctx, store.FollowSupplySpendingParams{EntryID: id, TenantID: caller.TenantID, Amount: p.Amount}); err != nil {
				return nil, err
			}
			n, err := q.UpdateFinanceEntry(ctx, store.UpdateFinanceEntryParams{
				ID: id, TenantID: caller.TenantID, OnDate: p.OnDate, Amount: p.Amount, FromPlace: p.FromPlace, ToPlace: p.ToPlace,
				Type: p.Type, Title: p.Title, StoreID: p.StoreID, Note: p.Note, PhotoPath: p.PhotoPath, UpdatedBy: caller.UserID,
			})
			if err != nil {
				return nil, err
			}
			if n == 0 {
				return nil, errEntryNotFound
			}
			if err := announceFinance(ctx, q, caller); err != nil {
				return nil, err
			}
			return financeEntry(ctx, d, q, caller, id)
		})

	del := op("deleteFinanceEntry", http.MethodDelete, "/entries/{id}", "Remove a spending or move (soft)")
	del.DefaultStatus = http.StatusNoContent
	route(api, del, write.Repeatable(),
		func(ctx context.Context, in *contract.DeleteFinanceEntryInput) (*struct{}, error) {
			caller, _ := auth.CallerFrom(ctx)
			id, err := uuid(in.ID, errEntryNotFound)
			if err != nil {
				return nil, err
			}
			n, err := d.Queries.DeleteFinanceEntry(ctx, store.DeleteFinanceEntryParams{
				ID: id, TenantID: caller.TenantID, UpdatedBy: caller.UserID,
			})
			if err != nil {
				return nil, err
			}
			if n == 0 {
				return nil, errEntryNotFound
			}
			return nil, announceFinance(ctx, d.Queries, caller)
		})

	route(api, op("getFinanceCheck", http.MethodGet, "/checks/{id}", "One balance check: what was counted, expected and explained"), read,
		func(ctx context.Context, in *contract.FinanceCheckGetInput) (*contract.FinanceCheckOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			id, err := uuid(in.ID, errCheckNotFound)
			if err != nil {
				return nil, err
			}
			r, err := d.Queries.GetFinanceCheck(ctx, store.GetFinanceCheckParams{ID: id, TenantID: caller.TenantID})
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, errCheckNotFound
			}
			if err != nil {
				return nil, err
			}
			return &contract.FinanceCheckOutput{Body: contract.FinanceCheck{
				ID: r.ID.String(), PlaceID: r.PlaceID.String(), PlaceKind: r.PlaceKind, PlaceName: r.PlaceName,
				At: r.At.Time.Format(time.RFC3339), Counted: r.Counted, Expected: r.Expected, Explained: r.Explained,
				First: r.First.Bool, Latest: r.Latest.Bool, CreatedBy: r.CreatedByName,
			}}, nil
		})

	rm := op("deleteFinanceCheck", http.MethodDelete, "/checks/{id}", "Remove a pocket's latest balance check and what explained it (soft)")
	rm.DefaultStatus = http.StatusNoContent
	// Saved once per key: removing again would take the check before it.
	route(api, rm, write.Idempotent(),
		func(ctx context.Context, in *contract.FinanceCheckGetInput) (*struct{}, error) {
			caller, _ := auth.CallerFrom(ctx)
			id, err := uuid(in.ID, errCheckNotFound)
			if err != nil {
				return nil, err
			}
			q := idem.Queries(ctx, d.Queries)
			n, err := q.DeleteFinanceCheck(ctx, store.DeleteFinanceCheckParams{ID: id, TenantID: caller.TenantID, DeletedBy: caller.UserID})
			if err != nil {
				return nil, err
			}
			if n == 0 {
				if _, err := q.GetFinanceCheck(ctx, store.GetFinanceCheckParams{ID: id, TenantID: caller.TenantID}); errors.Is(err, pgx.ErrNoRows) {
					return nil, errCheckNotFound
				}
				return nil, errCheckNotLast
			}
			if err := q.KeepSupplySpending(ctx, store.KeepSupplySpendingParams{CheckID: id, TenantID: caller.TenantID}); err != nil {
				return nil, err
			}
			if err := q.DeleteFinanceCheckEntries(ctx, store.DeleteFinanceCheckEntriesParams{CheckID: id, TenantID: caller.TenantID, UpdatedBy: caller.UserID}); err != nil {
				return nil, err
			}
			if err := logActivity(ctx, q, caller, pgtype.UUID{}, "finance_check_removed", id, "finance_checks", map[string]any{}); err != nil {
				return nil, err
			}
			return nil, announceFinance(ctx, q, caller)
		})
}

// monthStart is the first day of month (YYYY-MM), or of this month in WIB.
func monthStart(month string) (time.Time, error) {
	if month == "" {
		t := today()
		return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), nil
	}
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return t, errBadMonth
	}
	return t, nil
}

func financePlaces(ctx context.Context, q *store.Queries, tenant pgtype.UUID) ([]contract.FinancePlace, error) {
	rows, err := q.ListFinancePlaces(ctx, tenant)
	if err != nil {
		return nil, err
	}
	out := make([]contract.FinancePlace, len(rows))
	for i, r := range rows {
		out[i] = contract.FinancePlace{ID: r.ID.String(), Name: r.Name, Kind: r.Kind, Balance: r.Balance}
		if r.CheckedAt.Valid {
			out[i].CheckedAt = r.CheckedAt.Time.Format(time.RFC3339)
		}
	}
	return out, nil
}

// financeTotals is the money at the end of each of the last 30 days (WIB), then now.
func financeTotals(ctx context.Context, q *store.Queries, tenant pgtype.UUID) ([]contract.FinanceTotal, error) {
	now := time.Now().In(domain.WIB)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, domain.WIB)
	ats := make([]pgtype.Timestamptz, 31)
	for i := range ats {
		ats[i] = pgtype.Timestamptz{Time: today.AddDate(0, 0, i-29), Valid: true}
	}
	// Now: a day ahead, so a line the database stamped a moment after Go's clock is still in it.
	ats[30].Time = now.AddDate(0, 0, 1)
	rows, err := q.FinanceTotalsAt(ctx, store.FinanceTotalsAtParams{TenantID: tenant, Ats: ats, Since: ats[0]})
	if err != nil {
		return nil, err
	}
	out := []contract.FinanceTotal{}
	for i, r := range rows {
		if r.Ok {
			// A day's end is the next day's first moment.
			day := r.At.Time.In(domain.WIB).Add(-time.Nanosecond).Format(time.DateOnly)
			if i == len(rows)-1 {
				day = today.Format(time.DateOnly)
			}
			out = append(out, contract.FinanceTotal{Date: day, Total: r.Total})
		}
	}
	return out, nil
}

// financeMonths is each month from first to last (first days), oldest first.
func financeMonths(ctx context.Context, q *store.Queries, tenant pgtype.UUID, first, last time.Time) ([]contract.FinanceMonth, error) {
	from, to := date(first), date(last.AddDate(0, 1, -1))
	totals, err := q.FinanceMonthTotals(ctx, store.FinanceMonthTotalsParams{TenantID: tenant, FromDay: from, ToDay: to})
	if err != nil {
		return nil, err
	}
	outs, err := q.FinanceMonthOut(ctx, store.FinanceMonthOutParams{TenantID: tenant, FromDay: from, ToDay: to})
	if err != nil {
		return nil, err
	}
	months := make([]contract.FinanceMonth, len(totals))
	at := make(map[string]*contract.FinanceMonth, len(totals))
	for i, t := range totals {
		months[i] = contract.FinanceMonth{Month: t.Month.Time.Format("2006-01"), Out: []contract.FinanceOut{}, In: t.Sales, NotRecorded: t.NotRecorded}
		at[months[i].Month] = &months[i]
	}
	for _, r := range outs {
		m := at[r.Month.Time.Format("2006-01")]
		switch {
		case m == nil || r.Amount <= 0:
		case r.Type == "owner":
			m.Ours += r.Amount
		default:
			m.Out = append(m.Out, contract.FinanceOut{Type: r.Type, Amount: r.Amount})
			m.OutTotal += r.Amount
		}
	}
	for i := range months {
		m := &months[i]
		slices.SortFunc(m.Out, func(a, b contract.FinanceOut) int { return int(b.Amount - a.Amount) })
		m.Left = m.In - m.OutTotal - m.NotRecorded
	}
	return months, nil
}

// checkEntry checks what the contract cannot: spending, a move or money in; the places and store the tenant's.
func checkEntry(ctx context.Context, q *store.Queries, tenant pgtype.UUID, c contract.FinanceEntryChange) (store.CreateFinanceEntryParams, error) {
	p := store.CreateFinanceEntryParams{TenantID: tenant, Amount: c.Amount, Note: strings.TrimSpace(c.Note), Type: text(c.Type), PhotoPath: text(c.Photo)}
	// Only spending of type other has its own name.
	if c.Type == "other" && c.From != "" && c.To == "" {
		p.Title = text(strings.TrimSpace(c.Title))
	}
	day, err := time.Parse(time.DateOnly, c.Date)
	if err != nil {
		return p, errBadEntry
	}
	p.OnDate = date(day)
	if c.From != "" {
		if p.FromPlace, err = uuid(c.From, errBadEntry); err != nil {
			return p, err
		}
	}
	if c.To != "" {
		if p.ToPlace, err = uuid(c.To, errBadEntry); err != nil {
			return p, err
		}
	}
	if c.StoreID != "" {
		if p.StoreID, err = uuid(c.StoreID, errBadEntry); err != nil {
			return p, err
		}
	}
	spending := p.FromPlace.Valid && !p.ToPlace.Valid && p.Type.Valid
	move := p.FromPlace.Valid && p.ToPlace.Valid && !p.Type.Valid && p.ToPlace != p.FromPlace
	in := !p.FromPlace.Valid && p.ToPlace.Valid && (c.Type == "owner" || c.Type == "other")
	if !spending && !move && !in {
		return p, errBadEntry
	}
	ok, err := q.FinanceTargetsOK(ctx, store.FinanceTargetsOKParams{TenantID: tenant, FromPlace: p.FromPlace, ToPlace: p.ToPlace, StoreID: p.StoreID})
	if err != nil {
		return p, err
	}
	if !ok {
		return p, errBadEntry
	}
	return p, nil
}

func financeEntry(ctx context.Context, d Deps, q *store.Queries, caller auth.Caller, id pgtype.UUID) (*contract.FinanceEntryOutput, error) {
	r, err := q.GetFinanceEntry(ctx, store.GetFinanceEntryParams{ID: id, TenantID: caller.TenantID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errEntryNotFound
	}
	if err != nil {
		return nil, err
	}
	e := contract.FinanceEntry{
		FinanceEntryChange: contract.FinanceEntryChange{
			Date: r.OnDate.Time.Format(time.DateOnly), Amount: r.Amount, From: uuidString(r.FromPlace), To: uuidString(r.ToPlace),
			Type: r.Type.String, Title: r.Title, StoreID: uuidString(r.StoreID), Note: r.Note, Photo: r.PhotoPath.String,
		},
		ID: r.ID.String(), FromCheck: r.CheckID.Valid, CreatedBy: r.CreatedByName, CreatedAt: r.CreatedAt.Time.Format(time.RFC3339),
		ChangedBy: r.UpdatedByName, ChangeReason: r.ChangeReason, AmountBefore: r.AmountBefore,
	}
	if r.UpdatedAt.Valid {
		e.ChangedAt = r.UpdatedAt.Time.Format(time.RFC3339)
	}
	if r.PhotoPath.Valid {
		bucket := files.Purposes["reimbursement"].Bucket
		if path := files.PathIn(bucket, r.PhotoPath.String); path != "" {
			if signed, err := d.Files.SignRead(ctx, bucket, path, photoTTL); err == nil {
				e.PhotoURL = signed
			}
		}
	}
	return &contract.FinanceEntryOutput{Body: e}, nil
}

func text(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: s != ""}
}

func announceFinance(ctx context.Context, q *store.Queries, caller auth.Caller) error {
	return realtime.Announce(ctx, q, realtime.Event{Topic: realtime.TenantTopic(caller.TenantID.String()), Kind: financeChanged})
}
