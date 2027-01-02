// Package supply works out what is left of each item (tasks 149, 158), for the routes and for the messages
// the worker posts, and reads the market's price.
package supply

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

func at(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func utc(t time.Time) pgtype.Timestamp { return pgtype.Timestamp{Time: t.UTC(), Valid: true} }

func date(t time.Time) pgtype.Date {
	return pgtype.Date{Time: time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), Valid: true}
}

// State is an item with what is left of it at a moment.
type State struct {
	store.ListSupplyItemsRow
	// Products are what it goes in: only their cups take from it.
	Products []pgtype.UUID
	Cup      domain.SupplyCup
	// CupsADay is a normal day's cups of its products.
	CupsADay float64
	// Left is nil until the first count.
	Left *float64
}

// PerDay is what a normal day takes; 0: nothing takes from it by itself.
func (s State) PerDay() float64 { return s.Cup.Takes * s.CupsADay }

// Whole is what is left as people count it; nil until the first count.
func (s State) Whole() *int {
	if s.Left == nil {
		return nil
	}
	n := domain.SupplyWhole(*s.Left)
	return &n
}

// DaysLeft is how long what is left lasts on normal days.
func (s State) DaysLeft() *int {
	if s.Left == nil {
		return nil
	}
	if n, ok := domain.SupplyDaysLeft(*s.Left, s.PerDay()); ok {
		return &n
	}
	return nil
}

// LowDays is under how many days an item is low, the same for every item.
func LowDays(ctx context.Context, q *store.Queries, tenant pgtype.UUID) (int, error) {
	n, err := q.SupplyLowDays(ctx, tenant)
	if err != nil || n > 0 {
		return int(n), err
	}
	return domain.SupplyLowDays, nil
}

// countsKept is how many of an item's last counts are looked at, for the few that teach something, and
// countsFor how old one may be: people change how they make the tea, and a year of orders is slow to add up.
const (
	countsKept = 12
	countsFor  = 120
)

// States works out what is left of every item (or of one, when id is given) at until.
func States(ctx context.Context, q *store.Queries, tenant, id pgtype.UUID, until time.Time) ([]State, error) {
	rows, err := q.ListSupplyItems(ctx, store.ListSupplyItemsParams{TenantID: tenant, ID: id, Until: at(until)})
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	links, err := q.ListSupplyLinks(ctx, tenant)
	if err != nil {
		return nil, err
	}
	checks, err := q.ListSupplyCounts(ctx, store.ListSupplyCountsParams{TenantID: tenant, ID: id, Since: at(until.AddDate(0, 0, -countsFor)), RowLimit: countsKept})
	if err != nil {
		return nil, err
	}
	units := make(map[string]string, len(rows))
	for _, r := range rows {
		units[r.ID.String()] = r.Unit
	}
	recipe := map[string]float64{}
	switch r, err := q.GetSupplyRecipe(ctx, tenant); {
	case errors.Is(err, pgx.ErrNoRows):
	case err != nil:
		return nil, err
	default:
		if _, recipe, err = ReadRecipe(r.Groups, func(id string) string { return units[id] }); err != nil {
			return nil, err
		}
	}

	out := make([]State, len(rows))
	index := make(map[pgtype.UUID]*State, len(rows))
	for i, r := range rows {
		out[i] = State{ListSupplyItemsRow: r}
		index[r.ID] = &out[i]
	}
	for _, l := range links {
		if s := index[l.ItemID]; s != nil {
			s.Products = append(s.Products, l.ProductID)
		}
	}

	now := until.In(domain.WIB)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, domain.WIB)
	first, err := q.SupplyFirstDay(ctx, tenant)
	if err != nil {
		return nil, err
	}
	days := domain.SupplyNormalDays(first.Time, date(today).Time)
	from := today.AddDate(0, 0, -days)
	sold, err := soldSince(ctx, q, tenant, out, checks, []time.Time{from, today}, until)
	if err != nil {
		return nil, err
	}

	counts := map[pgtype.UUID][]domain.SupplyCount{}
	for i, k := range checks {
		c := domain.SupplyCount{
			At: k.At.Time, Counted: k.Counted, Bought: k.Bought,
			Same: !k.First && max(0, domain.SupplyWhole(k.Expected)) == domain.SupplyWhole(k.Counted),
		}
		if i > 0 && checks[i-1].ItemID == k.ItemID {
			c.Cups = sold.between(index[k.ItemID].Products, checks[i-1].At.Time, k.At.Time)
		}
		counts[k.ItemID] = append(counts[k.ItemID], c)
	}
	for i := range out {
		s := &out[i]
		if len(s.Products) > 0 {
			s.Cup = domain.SupplyPerCup(recipe[s.ID.String()], s.Unit, counts[s.ID])
			if days > 0 {
				s.CupsADay = float64(sold.between(s.Products, from, today)) / float64(days)
			}
		}
		if s.CheckedAt.Valid {
			left := domain.Round3(s.Counted + s.Added - s.Cup.Takes*float64(sold.between(s.Products, s.CheckedAt.Time, until)))
			s.Left = &left
		}
	}
	return out, nil
}

// cupsSold are the cups sold up to each moment, by product.
type cupsSold struct {
	ats     []time.Time
	through map[pgtype.UUID][]int64
}

// between is how many cups of these products were sold from one of the moments asked for to another; an end
// that is not one of them is now.
func (c cupsSold) between(products []pgtype.UUID, from, to time.Time) (n int64) {
	at := func(t time.Time) int {
		i, ok := slices.BinarySearchFunc(c.ats, t, time.Time.Compare)
		if !ok {
			return len(c.ats)
		}
		return i
	}
	i, j := at(from), at(to)
	for _, p := range products {
		if t := c.through[p]; t != nil {
			n += t[j] - t[i]
		}
	}
	return n
}

// soldSince reads every order once, however many items there are.
func soldSince(ctx context.Context, q *store.Queries, tenant pgtype.UUID, states []State, checks []store.ListSupplyCountsRow, ats []time.Time, until time.Time) (cupsSold, error) {
	products := []pgtype.UUID{}
	for _, s := range states {
		for _, p := range s.Products {
			if !slices.Contains(products, p) {
				products = append(products, p)
			}
		}
		if s.CheckedAt.Valid {
			ats = append(ats, s.CheckedAt.Time)
		}
	}
	for _, k := range checks {
		ats = append(ats, k.At.Time)
	}
	slices.SortFunc(ats, time.Time.Compare)
	ats = slices.CompactFunc(ats, time.Time.Equal)
	out := cupsSold{ats: ats, through: map[pgtype.UUID][]int64{}}
	if len(products) == 0 {
		return out, nil
	}
	moments := make([]pgtype.Timestamp, len(ats))
	for i, t := range ats {
		moments[i] = utc(t)
	}
	rows, err := q.SupplyCups(ctx, store.SupplyCupsParams{TenantID: tenant, Ats: moments, FromUtc: moments[0], UntilUtc: utc(until), Products: products})
	if err != nil {
		return out, err
	}
	// passed counts the moments behind an order: 1 is after the first of them.
	for _, r := range rows {
		if out.through[r.ProductID] == nil {
			out.through[r.ProductID] = make([]int64, len(ats)+1)
		}
		out.through[r.ProductID][r.Passed] += r.Cups
	}
	for _, t := range out.through {
		for i := 1; i < len(t); i++ {
			t[i] += t[i-1]
		}
	}
	return out, nil
}

// Soon is now for reading: a little ahead, so a line saved by a clock just before ours is in it.
func Soon() time.Time { return time.Now().Add(time.Minute) }

// CheckDue is whether this week's stock check is still to be done.
func CheckDue(ctx context.Context, q *store.Queries, tenant pgtype.UUID, now time.Time) (due bool, last store.LastStockCheckRow, err error) {
	last, err = q.LastStockCheck(ctx, tenant)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return false, last, err
	}
	return domain.SupplyCheckDue(last.At.Time, now), last, nil
}
