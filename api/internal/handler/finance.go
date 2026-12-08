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
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/files"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/httpx"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/idem"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/realtime"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

var (
	errPlaceNotFound = httpx.NotFound("place_not_found", "No such place")
	errEntryNotFound = httpx.NotFound("entry_not_found", "No such spending or move")
	errBadEntry      = httpx.New(http.StatusBadRequest, "bad_entry", "Spending needs a type and a place; a move needs two different places and no type")
	errBadMonth      = httpx.New(http.StatusBadRequest, "bad_month", "A month is YYYY-MM")
	errReasonNeeded  = httpx.New(http.StatusBadRequest, "reason_needed", "Say why it changed")
)

// financeChanged: a place, an entry or a check changed; Finance refetches.
const financeChanged = "finance"

func registerFinance(api huma.API, d Deps) {
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: "/tenants/{tenant}/finance" + path, Summary: summary, Tags: []string{"finance"}}
	}
	// The company's money: backoffice admins only, reading too (RFC Finance, item 11).
	admin := auth.App("backoffice", auth.Admin)

	route(api, op("getFinance", http.MethodGet, "", "The places with their balance, a month's money and the month before"), admin,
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
			if out.Body.Month, err = financeMonth(ctx, d.Queries, caller.TenantID, first); err != nil {
				return nil, err
			}
			if out.Body.LastMonth, err = financeMonth(ctx, d.Queries, caller.TenantID, first.AddDate(0, -1, 0)); err != nil {
				return nil, err
			}
			return out, nil
		})

	route(api, op("listFinanceLines", http.MethodGet, "/lines", "A month's lines, newest first"), admin,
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
					Amount: r.Amount, Type: r.Type, Label: r.Label, Note: r.Note, RefID: uuidString(r.RefID),
				}
				if r.RefDate.Valid {
					out.Body.Lines[i].RefDate = r.RefDate.Time.Format(time.DateOnly)
				}
			}
			return out, nil
		})

	route(api, op("createFinancePlace", http.MethodPost, "/places", "Add a place money sits"), admin.Idempotent(),
		func(ctx context.Context, in *contract.CreateFinancePlaceInput) (*contract.FinancePlacesOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			name := strings.TrimSpace(in.Body.Name)
			if name == "" {
				return nil, errBadEntry
			}
			q := idem.Queries(ctx, d.Queries)
			id, err := q.CreateFinancePlace(ctx, store.CreateFinancePlaceParams{
				TenantID: caller.TenantID, Name: name, Kind: in.Body.Kind,
			})
			if err != nil {
				return nil, err
			}
			return placeChanged(ctx, q, caller, id, name, in.Body)
		})

	route(api, op("updateFinancePlace", http.MethodPut, "/places/{id}", "Rename a place, or give it the days or the payouts"), admin.Idempotent(),
		func(ctx context.Context, in *contract.UpdateFinancePlaceInput) (*contract.FinancePlacesOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			id, err := uuid(in.ID, errPlaceNotFound)
			if err != nil {
				return nil, err
			}
			name := strings.TrimSpace(in.Body.Name)
			if name == "" {
				return nil, errBadEntry
			}
			return placeChanged(ctx, idem.Queries(ctx, d.Queries), caller, id, name, in.Body)
		})

	route(api, op("checkFinance", http.MethodPost, "/checks", "A balance check: what is really in each place, and what explains a gap"), admin.Idempotent(),
		func(ctx context.Context, in *contract.FinanceCheckInput) (*contract.FinancePlacesOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			q := idem.Queries(ctx, d.Queries)
			day := date(today())
			for _, c := range in.Body.Places {
				id, err := uuid(c.PlaceID, errPlaceNotFound)
				if err != nil {
					return nil, err
				}
				p, err := q.FinancePlaceExpected(ctx, store.FinancePlaceExpectedParams{ID: id, TenantID: caller.TenantID})
				if errors.Is(err, pgx.ErrNoRows) {
					return nil, errPlaceNotFound
				}
				if err != nil {
					return nil, err
				}
				expected := p.Expected
				if !p.CheckedAt.Valid {
					// A place's first count is where it starts: no gap.
					expected = c.Counted
				}
				check, err := q.CreateFinanceCheck(ctx, store.CreateFinanceCheckParams{
					TenantID: caller.TenantID, PlaceID: id, Counted: c.Counted, Expected: expected, CreatedBy: caller.UserID,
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

	route(api, op("getFinanceEntry", http.MethodGet, "/entries/{id}", "One spending or move, to change"), admin,
		func(ctx context.Context, in *contract.FinanceEntryInput) (*contract.FinanceEntryOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			id, err := uuid(in.ID, errEntryNotFound)
			if err != nil {
				return nil, err
			}
			return financeEntry(ctx, d, d.Queries, caller, id)
		})

	route(api, op("createFinanceEntry", http.MethodPost, "/entries", "Spending, or money moved between places"), admin.Idempotent(),
		func(ctx context.Context, in *contract.CreateFinanceEntryInput) (*contract.FinanceEntryOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			q := idem.Queries(ctx, d.Queries)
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

	route(api, op("updateFinanceEntry", http.MethodPut, "/entries/{id}", "Change a spending or move, with the reason"), admin.Idempotent(),
		func(ctx context.Context, in *contract.UpdateFinanceEntryInput) (*contract.FinanceEntryOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			id, err := uuid(in.ID, errEntryNotFound)
			if err != nil {
				return nil, err
			}
			reason := strings.TrimSpace(in.Body.Reason)
			if reason == "" {
				return nil, errReasonNeeded
			}
			q := idem.Queries(ctx, d.Queries)
			p, err := checkEntry(ctx, q, caller.TenantID, in.Body)
			if err != nil {
				return nil, err
			}
			n, err := q.UpdateFinanceEntry(ctx, store.UpdateFinanceEntryParams{
				ID: id, TenantID: caller.TenantID, OnDate: p.OnDate, Amount: p.Amount, FromPlace: p.FromPlace, ToPlace: p.ToPlace,
				Type: p.Type, StoreID: p.StoreID, Note: p.Note, PhotoPath: p.PhotoPath, UpdatedBy: caller.UserID, ChangeReason: reason,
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

	route(api, huma.Operation{
		OperationID: "deleteFinanceEntry", Method: http.MethodDelete, Path: "/tenants/{tenant}/finance/entries/{id}",
		Summary: "Remove a spending or move, with the reason (soft)", Tags: []string{"finance"}, DefaultStatus: http.StatusNoContent,
	}, admin.Repeatable(),
		func(ctx context.Context, in *contract.DeleteFinanceEntryInput) (*struct{}, error) {
			caller, _ := auth.CallerFrom(ctx)
			id, err := uuid(in.ID, errEntryNotFound)
			if err != nil {
				return nil, err
			}
			reason := strings.TrimSpace(in.Body.Reason)
			if reason == "" {
				return nil, errReasonNeeded
			}
			n, err := d.Queries.DeleteFinanceEntry(ctx, store.DeleteFinanceEntryParams{
				ID: id, TenantID: caller.TenantID, DeletedReason: reason, UpdatedBy: caller.UserID,
			})
			if err != nil {
				return nil, err
			}
			if n == 0 {
				return nil, errEntryNotFound
			}
			return nil, announceFinance(ctx, d.Queries, caller)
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
		out[i] = contract.FinancePlace{ID: r.ID.String(), Name: r.Name, Kind: r.Kind, GetsDays: r.GetsDays, PaysPayouts: r.PaysPayouts}
		if r.CheckedAt.Valid {
			b := r.Balance
			out[i].CheckedAt, out[i].Balance = r.CheckedAt.Time.Format(time.RFC3339), &b
		}
	}
	return out, nil
}

func financeMonth(ctx context.Context, q *store.Queries, tenant pgtype.UUID, first time.Time) (contract.FinanceMonth, error) {
	from, to := date(first), date(first.AddDate(0, 1, -1))
	m := contract.FinanceMonth{Month: first.Format("2006-01"), Out: []contract.FinanceOut{}}
	t, err := q.FinanceMonthTotals(ctx, store.FinanceMonthTotalsParams{TenantID: tenant, FromDay: from, ToDay: to})
	if err != nil {
		return m, err
	}
	rows, err := q.FinanceMonthOut(ctx, store.FinanceMonthOutParams{TenantID: tenant, FromDay: from, ToDay: to})
	if err != nil {
		return m, err
	}
	out := int64(0)
	for _, r := range rows {
		if r.Amount > 0 {
			m.Out = append(m.Out, contract.FinanceOut{Type: r.Type, Amount: r.Amount})
			out += r.Amount
		}
	}
	slices.SortFunc(m.Out, func(a, b contract.FinanceOut) int { return int(b.Amount - a.Amount) })
	m.In, m.NotRecorded = t.Sales, t.NotRecorded
	m.Left = m.In - out - m.NotRecorded
	return m, nil
}

// placeChanged saves a place's name and its days and payouts (taking them from any other place).
func placeChanged(ctx context.Context, q *store.Queries, caller auth.Caller, id pgtype.UUID, name string, c contract.FinancePlaceChange) (*contract.FinancePlacesOutput, error) {
	if err := q.ClearFinancePlaceRoles(ctx, store.ClearFinancePlaceRolesParams{
		TenantID: caller.TenantID, ID: id, GetsDays: c.GetsDays, PaysPayouts: c.PaysPayouts,
	}); err != nil {
		return nil, err
	}
	n, err := q.UpdateFinancePlace(ctx, store.UpdateFinancePlaceParams{
		ID: id, TenantID: caller.TenantID, Name: name, GetsDays: c.GetsDays, PaysPayouts: c.PaysPayouts,
	})
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, errPlaceNotFound
	}
	if err := announceFinance(ctx, q, caller); err != nil {
		return nil, err
	}
	out := &contract.FinancePlacesOutput{}
	out.Body.Places, err = financePlaces(ctx, q, caller.TenantID)
	return out, err
}

// checkEntry checks what the contract cannot: spending or a move, the places and store the tenant's.
func checkEntry(ctx context.Context, q *store.Queries, tenant pgtype.UUID, c contract.FinanceEntryChange) (store.CreateFinanceEntryParams, error) {
	p := store.CreateFinanceEntryParams{TenantID: tenant, Amount: c.Amount, Note: strings.TrimSpace(c.Note), Type: text(c.Type), PhotoPath: text(c.Photo)}
	day, err := time.Parse(time.DateOnly, c.Date)
	if err != nil {
		return p, errBadEntry
	}
	p.OnDate = date(day)
	if p.FromPlace, err = uuid(c.From, errBadEntry); err != nil {
		return p, err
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
	// Spending: a type and no place to go to. A move: a different place, and no type.
	if p.ToPlace.Valid == p.Type.Valid || p.ToPlace == p.FromPlace {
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
			Date: r.OnDate.Time.Format(time.DateOnly), Amount: r.Amount, From: r.FromPlace.String(), To: uuidString(r.ToPlace),
			Type: r.Type.String, StoreID: uuidString(r.StoreID), Note: r.Note, Photo: r.PhotoPath.String,
		},
		ID: r.ID.String(), FromCheck: r.CheckID.Valid, CreatedBy: r.CreatedByName, CreatedAt: r.CreatedAt.Time.Format(time.RFC3339),
		ChangedBy: r.UpdatedByName, ChangeReason: r.ChangeReason,
	}
	if r.UpdatedAt.Valid {
		e.ChangedAt = r.UpdatedAt.Time.Format(time.RFC3339)
	}
	if r.PhotoPath.Valid {
		bucket := files.Purposes["reimbursement"].Bucket
		if path := files.PathIn(bucket, r.PhotoPath.String); path != "" {
			if signed, err := d.Files.SignReads(ctx, bucket, []string{path}, photoTTL); err == nil {
				e.PhotoURL = signed[path]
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
