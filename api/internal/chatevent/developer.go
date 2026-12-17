package chatevent

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

// The owner's Developer channel (task 123): each its own card.
const (
	DevJoin      = "dev_join"       // someone signed in and waits to be let in
	DevBackup    = "dev_backup"     // last night's backup failed or never ran
	DevDayOpen   = "dev_day_open"   // a day still open after its date
	DevTotalsOff = "dev_totals_off" // a closed day's totals differ from its orders (task 122)
	DevSupabase  = "dev_supabase"   // Mondays: the database's and the files' size
)

// A backup older than this, or a failed one, is reported.
const backupLate = 26 * time.Hour

// Developer posts the morning's checks (backup only where there is one, prod); Mondays also the
// Supabase card.
func (p Poster) Developer(ctx context.Context, now time.Time, backups bool) error {
	q := store.New(p.Pool)
	now = now.In(domain.WIB)
	today := date(now)
	key := now.Format(time.DateOnly)

	since := date(now.AddDate(0, 0, -7))
	open, err := q.DaysLeftOpen(ctx, store.DaysLeftOpenParams{Today: today, Since: since})
	if err != nil {
		return err
	}
	for _, d := range open {
		if _, err := p.post(ctx, Event{Tenant: d.TenantID, Where: Developer(), Type: DevDayOpen, Key: "open:" + d.ID.String(), Data: map[string]any{
			"store": d.Store, "date": d.Date.Time.Format(time.DateOnly), "openedBy": d.OpenedBy,
			"link": Link{Kind: LinkDay, ID: d.ID.String()},
		}}); err != nil {
			return fmt.Errorf("day open %s: %w", d.ID, err)
		}
	}

	off, err := q.DayTotalsOff(ctx, since)
	if err != nil {
		return err
	}
	for _, d := range off {
		k := fmt.Sprintf("totals:%s:%d:%d", d.ID, d.Orders, d.Cups)
		if _, err := p.post(ctx, Event{Tenant: d.TenantID, Where: Developer(), Type: DevTotalsOff, Key: k, Data: map[string]any{
			"store": d.Store, "date": d.Date.Time.Format(time.DateOnly),
			"savedOrders": d.SavedOrders, "savedCups": d.SavedCups, "orders": d.Orders, "cups": d.Cups,
			"link": Link{Kind: LinkDay, ID: d.ID.String()},
		}}); err != nil {
			return fmt.Errorf("totals off %s: %w", d.ID, err)
		}
	}

	var cards []Event
	if backups {
		if e, ok, err := backupCard(ctx, q, now); err != nil {
			return err
		} else if ok {
			e.Key = "backup:" + key
			cards = append(cards, e)
		}
	}
	if now.Weekday() == time.Monday {
		u, err := q.SupabaseUsage(ctx)
		if err != nil {
			return err
		}
		cards = append(cards, Event{Type: DevSupabase, Key: "supabase:" + key, Data: map[string]any{"db": u.Db, "files": u.Files}})
	}
	return p.toDevelopers(ctx, q, cards...)
}

// backupCard: the newest backup failed, or none finished within a day.
func backupCard(ctx context.Context, q *store.Queries, now time.Time) (Event, bool, error) {
	last, err := q.LastBackup(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return Event{Type: DevBackup, Data: map[string]any{"step": "never"}}, true, nil
	}
	if err != nil {
		return Event{}, false, err
	}
	if last.Ok && now.Sub(last.At.Time) < backupLate {
		return Event{}, false, nil
	}
	good, err := q.LastGoodBackup(ctx)
	if err != nil {
		return Event{}, false, err
	}
	step := last.Step
	if last.Ok {
		step = "late"
	}
	data := map[string]any{"step": step}
	if good.Time.Year() > 2000 {
		data["lastOk"] = good.Time.In(domain.WIB).Format(time.DateOnly)
	}
	return Event{Type: DevBackup, Data: data}, true, nil
}

// toDevelopers posts each card to every business's Developer (the test tenants have none).
func (p Poster) toDevelopers(ctx context.Context, q *store.Queries, cards ...Event) error {
	if len(cards) == 0 {
		return nil
	}
	tenants, err := q.DeveloperTenants(ctx)
	if err != nil {
		return err
	}
	for _, t := range tenants {
		for _, e := range cards {
			e.Tenant, e.Where = t, Developer()
			if _, err := p.post(ctx, e); err != nil {
				return fmt.Errorf("%s %s: %w", e.Type, t, err)
			}
		}
	}
	return nil
}

// JoinWaiting posts, in tx, that user signed in and waits for a code to be let in.
func JoinWaiting(ctx context.Context, tx pgx.Tx, queue Queue, user pgtype.UUID) error {
	q := store.New(tx)
	u, err := q.UserForDeveloper(ctx, user)
	if err != nil {
		return err
	}
	tenants, err := q.DeveloperTenants(ctx)
	if err != nil {
		return err
	}
	for _, t := range tenants {
		if _, err := Post(ctx, tx, queue, Event{Tenant: t, Where: Developer(), Type: DevJoin,
			Data: map[string]any{"name": u.FullName, "email": u.Email}}); err != nil {
			return err
		}
	}
	return nil
}
