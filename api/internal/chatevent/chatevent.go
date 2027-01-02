// Package chatevent is what chat says by itself (Step 74): one way to post the app's own
// message, inside the transaction of the change it is about, and the events the worker posts.
// A message keeps the event's numbers, never finished text: each phone writes it in its
// reader's language; body is English, for a build that does not know the event yet.
package chatevent

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/realtime"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

// The events. A new one is a constant here, its line in Text, and its line on the phone.
const (
	DaySummary  = "day_summary"
	RainStarted = "rain_started"
	RainStopped = "rain_stopped"
	PayoutPaid  = "payout_paid"
	PayTotal    = "pay_total"
	// The last line of a pay period's thread: everyone it pays is paid (task 084).
	PayAllPaid = "pay_all_paid"
	// A paid payout's amount set right (task 108), in its pay period's thread.
	PayoutChanged = "payout_changed"
	Release       = "release"
	// Today's weather card, one per store per day, changed in place (task 081).
	WeatherDay = "weather_day"
	// A line in the weather card's thread: rain coming, its end moving, stopping.
	WeatherLine = "weather_line"
	// A fix to a store's day from the backoffice (task 106), in the store's chat.
	DayFixed = "day_fixed"
	// Supply in VIP (task 151): what to buy in the morning, what to check in the evening.
	SupplyLow   = "supply_low"
	SupplyCheck = "supply_check"
	// In the Inbox of the Office's members and admins, once a week (task 178).
	BalanceCheck = "balance_check"
	// In the Inbox of who has notifications on nowhere (task 176).
	PushReminder = "push_reminder"
)

// Triggered are the messages something that happens sends, as the Office's Automations page lists
// them (task 173); those sent at a time are domain.MessageSchedules.
var Triggered = []string{PayoutPaid, DayFixed, WeatherLine, DevJoin}

// What a weather line says (its data's "kind").
const (
	LineComing   = "coming"
	LineUntil    = "until"
	LineStopping = "stopping"
	LineOff      = "off"
)

// Queue queues the channel's push inside tx (jobs.ChatPushQueue); nil sends none.
type Queue func(ctx context.Context, tx pgx.Tx, channelID string) error

// ThreadQueue queues a thread line's push inside tx (jobs.ChatThreadPushQueue); nil sends none.
type ThreadQueue func(ctx context.Context, tx pgx.Tx, messageID string) error

// Where is the channel an event goes to.
type Where struct {
	Kind        string
	Store, User pgtype.UUID
}

func General() Where             { return Where{Kind: "general"} }
func VIP() Where                 { return Where{Kind: "admin"} }
func Store(id pgtype.UUID) Where { return Where{Kind: "store", Store: id} }
func Inbox(u pgtype.UUID) Where  { return Where{Kind: "personal", User: u} }

// Event is one message of the app's own.
type Event struct {
	Tenant pgtype.UUID
	Where  Where
	Type   string
	Data   map[string]any
	// Key: posted once per channel (a day, a payout); "" posts every time.
	Key string
	// Everyone tags it @everyone: everyone in the chat is then in its thread (task 102).
	Everyone bool
}

// changed is the hub's kind for a channel with something new (handler's chatChanged).
const changed = "chat"

// Post writes e inside tx and tells the channel's people, then queues its push; false when
// its key was posted already, or its store is a demo one: those have no channel.
func Post(ctx context.Context, tx pgx.Tx, queue Queue, e Event) (bool, error) {
	q := store.New(tx)
	ch, err := q.EnsureChatChannel(ctx, store.EnsureChatChannelParams{
		TenantID: e.Tenant, Kind: e.Where.Kind, StoreID: e.Where.Store, UserID: e.Where.User,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	meta, err := json.Marshal(e.Data)
	if err != nil {
		return false, err
	}
	row, err := q.InsertChatEvent(ctx, store.InsertChatEventParams{
		TenantID: e.Tenant, ChannelID: ch, EventType: pgtype.Text{String: e.Type, Valid: true},
		Body: Text(e.Type, e.Data, "en"), Metadata: meta, EventKey: pgtype.Text{String: e.Key, Valid: e.Key != ""},
		MentionEveryone: e.Everyone,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := q.SetChatChannelLast(ctx, store.SetChatChannelLastParams{MessageID: row.ID, At: row.CreatedAt, ID: ch}); err != nil {
		return false, err
	}
	members, err := q.ListChatMembers(ctx, ch)
	if err != nil {
		return false, err
	}
	for _, m := range members {
		if err := realtime.Announce(ctx, q, realtime.Event{Topic: realtime.UserTopic(m.ID.String()), Kind: changed, ID: ch.String()}); err != nil {
			return false, err
		}
	}
	if queue != nil {
		if err := queue(ctx, tx, ch.String()); err != nil {
			return false, err
		}
	}
	return true, nil
}

// announce tells a channel's people it changed.
func announce(ctx context.Context, q *store.Queries, ch pgtype.UUID) error {
	members, err := q.ListChatMembers(ctx, ch)
	if err != nil {
		return err
	}
	for _, m := range members {
		if err := realtime.Announce(ctx, q, realtime.Event{Topic: realtime.UserTopic(m.ID.String()), Kind: changed, ID: ch.String()}); err != nil {
			return err
		}
	}
	return nil
}

// Update changes one of the app's messages in place (task 081): its numbers and English text.
func Update(ctx context.Context, tx pgx.Tx, ch, id pgtype.UUID, event string, data map[string]any) error {
	q := store.New(tx)
	meta, err := json.Marshal(data)
	if err != nil {
		return err
	}
	if err := q.UpdateChatEvent(ctx, store.UpdateChatEventParams{ID: id, Metadata: meta, Body: Text(event, data, "en")}); err != nil {
		return err
	}
	return announce(ctx, q, ch)
}

// Line posts one of the app's lines in the thread of its message root (task 081); it reaches
// whoever is in that thread (the root's @everyone: the chat's people).
func Line(ctx context.Context, tx pgx.Tx, queue ThreadQueue, tenant, ch, root pgtype.UUID, event string, data map[string]any) error {
	q := store.New(tx)
	meta, err := json.Marshal(data)
	if err != nil {
		return err
	}
	id, err := q.InsertChatThreadEvent(ctx, store.InsertChatThreadEventParams{
		TenantID: tenant, ChannelID: ch, EventType: pgtype.Text{String: event, Valid: true},
		Body: Text(event, data, "en"), Metadata: meta, RootID: root,
	})
	if err != nil {
		return err
	}
	if err := announce(ctx, q, ch); err != nil {
		return err
	}
	if queue != nil {
		return queue(ctx, tx, id.String())
	}
	return nil
}
