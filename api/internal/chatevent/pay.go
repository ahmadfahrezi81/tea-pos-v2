package chatevent

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

// payKey is a pay period's message in VIP: one per period.
func payKey(start time.Time) string { return "pay:" + start.Format(time.DateOnly) }

// payTotal is a pay period's message in VIP, tagging everyone there, whichever path posts it first.
func payTotal(tenant pgtype.UUID, start time.Time, data map[string]any) Event {
	return Event{Tenant: tenant, Where: VIP(), Type: PayTotal, Key: payKey(start), Data: data, Everyone: true}
}

// periodData is the period's message, as its Pay page adds it up (everyone it pays, paid yet or
// not), and how many are still to pay; nil when it pays nobody.
func periodData(ctx context.Context, q *store.Queries, tenant pgtype.UUID, start, end time.Time) (map[string]any, int, error) {
	rows, err := q.ListPayouts(ctx, store.ListPayoutsParams{TenantID: tenant, FromDate: date(start), ToDate: date(end)})
	if err != nil {
		return nil, 0, err
	}
	var total, people int64
	left := 0
	for _, r := range rows {
		if r.Commissions+r.Claims <= 0 {
			continue
		}
		total += r.Commissions + r.Claims
		people++
		if r.Status == "pending" {
			left++
		}
	}
	if people == 0 {
		return nil, 0, nil
	}
	s := start.Format(time.DateOnly)
	return map[string]any{
		"start": s, "end": end.Format(time.DateOnly), "total": total, "people": people,
		"link": Link{Kind: LinkPayPeriod, ID: s},
	}, left, nil
}

// PaidInVIP puts a paid payout in VIP as a line in its pay period's thread (task 084), with its
// payslip; the period's message comes first when the morning's has not been posted yet. Once
// nobody is left to pay, "Everyone is paid" ends the thread.
func PaidInVIP(ctx context.Context, tx pgx.Tx, queue ThreadQueue, tenant pgtype.UUID, start, end time.Time, paid map[string]any) error {
	q := store.New(tx)
	ch, err := q.EnsureChatChannel(ctx, store.EnsureChatChannelParams{TenantID: tenant, Kind: VIP().Kind})
	if err != nil {
		return err
	}
	period, left, err := periodData(ctx, q, tenant, start, end)
	if err != nil {
		return err
	}
	key := pgtype.Text{String: payKey(start), Valid: true}
	root, err := q.ChatEventByKey(ctx, store.ChatEventByKeyParams{ChannelID: ch, EventKey: key})
	if errors.Is(err, pgx.ErrNoRows) {
		if period == nil {
			return nil
		}
		if _, err := Post(ctx, tx, nil, payTotal(tenant, start, period)); err != nil {
			return err
		}
		root, err = q.ChatEventByKey(ctx, store.ChatEventByKeyParams{ChannelID: ch, EventKey: key})
	}
	if err != nil {
		return err
	}
	if err := Line(ctx, tx, queue, tenant, ch, root.ID, PayoutPaid, paid); err != nil {
		return err
	}
	if period != nil && left == 0 {
		return Line(ctx, tx, queue, tenant, ch, root.ID, PayAllPaid, period)
	}
	return nil
}

// ChangedInVIP puts a paid payout's new amount in its pay period's thread; nothing when the period has no thread.
func ChangedInVIP(ctx context.Context, tx pgx.Tx, queue ThreadQueue, tenant pgtype.UUID, start time.Time, data map[string]any) error {
	q := store.New(tx)
	ch, err := q.EnsureChatChannel(ctx, store.EnsureChatChannelParams{TenantID: tenant, Kind: VIP().Kind})
	if err != nil {
		return err
	}
	root, err := q.ChatEventByKey(ctx, store.ChatEventByKeyParams{ChannelID: ch, EventKey: pgtype.Text{String: payKey(start), Valid: true}})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return Line(ctx, tx, queue, tenant, ch, root.ID, PayoutChanged, data)
}
