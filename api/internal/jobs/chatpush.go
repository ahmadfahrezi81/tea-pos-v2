package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/push"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

// chatPushRounds: a job sends what is new, then looks again (a message saved while it ran was
// folded into it); a few rounds at most.
const chatPushRounds = 5

// ChatPushArgs pushes a channel's newest message to whoever has not read it (RFC: Chat (v2)).
// Queued with each message and run at once (a scheduled job waits for the worker's minute
// poll). While one waits or runs, another message's job is the same job.
type ChatPushArgs struct {
	ChannelID string `json:"channel_id" river:"unique"`
}

func (ChatPushArgs) Kind() string { return "chat_push" }

func (ChatPushArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		MaxAttempts: 3,
		UniqueOpts: river.UniqueOpts{ByArgs: true, ByState: []rivertype.JobState{
			rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRunning,
			rivertype.JobStateScheduled, rivertype.JobStateRetryable,
		}},
	}
}

type ChatPushWorker struct {
	river.WorkerDefaults[ChatPushArgs]
	Queries *store.Queries
	Push    *push.Sender
}

func (w *ChatPushWorker) Work(ctx context.Context, j *river.Job[ChatPushArgs]) error {
	if w.Push == nil {
		return nil
	}
	var channel pgtype.UUID
	if err := channel.Scan(j.Args.ChannelID); err != nil {
		return river.JobCancel(err)
	}
	for range chatPushRounds {
		sent, err := w.pushNewest(ctx, channel, j.Args.ChannelID)
		if err != nil || !sent {
			return err
		}
	}
	return nil
}

// pushNewest pushes the channel's newest message, unless a job already did; whether it sent.
func (w *ChatPushWorker) pushNewest(ctx context.Context, channel pgtype.UUID, channelID string) (bool, error) {
	m, err := w.Queries.LatestChatMessage(ctx, channel)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	// Two jobs for one burst can run together: only the first to claim the message sends it.
	if _, err := w.Queries.ClaimChatPush(ctx, store.ClaimChatPushParams{MessageID: m.ID, ChannelID: channel}); errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	targets, err := w.Queries.ChatPushTargets(ctx, store.ChatPushTargetsParams{
		ChannelID: channel, AuthorID: m.AuthorID, System: m.AuthorType == "system", At: m.CreatedAt,
	})
	if err != nil {
		return false, err
	}
	badges := map[pgtype.UUID]int{}
	for _, t := range targets {
		badge, ok := badges[t.UserID]
		if !ok {
			n, err := w.Queries.ChatUnreadTotal(ctx, store.ChatUnreadTotalParams{UserID: t.UserID, TenantID: m.TenantID})
			if err != nil {
				return false, err
			}
			badge, badges[t.UserID] = int(n), int(n)
		}
		msg := push.Message{
			Badge: badge,
			Title: pushTitle(m, t.PreferredLanguage),
			Body:  pushBody(m, t.PreferredLanguage),
			Tag:   channelID,
			URL:   "/" + m.Slug + "/chats/" + channelID,
			Icon:  m.AuthorAvatar,
		}
		err := w.Push.Send(ctx, push.Subscription{Endpoint: t.Endpoint, P256dh: t.P256dh, Auth: t.Auth}, msg, channelID)
		switch {
		case errors.Is(err, push.ErrGone):
			if err := w.Queries.DeleteGonePushSubscription(ctx, t.Endpoint); err != nil {
				return false, err
			}
		case err != nil:
			// One phone's push service failing does not stop the others'.
			slog.WarnContext(ctx, "chat push", "err", err)
		}
	}
	return true, nil
}

// ChatThreadPushArgs pushes a thread reply to the thread's people only (task 079): who wrote its
// first message and who replied, never the whole chat.
type ChatThreadPushArgs struct {
	MessageID string `json:"message_id" river:"unique"`
}

func (ChatThreadPushArgs) Kind() string { return "chat_thread_push" }

func (ChatThreadPushArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: 3, UniqueOpts: river.UniqueOpts{ByArgs: true}}
}

type ChatThreadPushWorker struct {
	river.WorkerDefaults[ChatThreadPushArgs]
	Queries *store.Queries
	Push    *push.Sender
}

func (w *ChatThreadPushWorker) Work(ctx context.Context, j *river.Job[ChatThreadPushArgs]) error {
	if w.Push == nil {
		return nil
	}
	var id pgtype.UUID
	if err := id.Scan(j.Args.MessageID); err != nil {
		return river.JobCancel(err)
	}
	m, err := w.Queries.ChatThreadMessage(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // deleted meanwhile
	}
	if err != nil {
		return err
	}
	targets, err := threadTargets(ctx, w.Queries, m)
	if err != nil {
		return err
	}
	row := store.LatestChatMessageRow{
		ID: m.ID, AuthorType: m.AuthorType, AuthorID: m.AuthorID, Body: m.Body, CreatedAt: m.CreatedAt,
		EventType: m.EventType, Metadata: m.Metadata, AuthorName: m.AuthorName, AuthorAvatar: m.AuthorAvatar,
		Photos: m.Photos, Kind: m.Kind, ChannelName: m.ChannelName, Slug: m.Slug, TenantID: m.TenantID,
	}
	channel, root := m.ChannelID.String(), m.ThreadRootID.String()
	badges := map[pgtype.UUID]int{}
	for _, t := range targets {
		badge, ok := badges[t.UserID]
		if !ok {
			n, err := w.Queries.ChatUnreadTotal(ctx, store.ChatUnreadTotalParams{UserID: t.UserID, TenantID: m.TenantID})
			if err != nil {
				return err
			}
			badge, badges[t.UserID] = int(n), int(n)
		}
		msg := push.Message{
			Badge: badge,
			Title: pushTitle(row, t.PreferredLanguage),
			Body:  pushBody(row, t.PreferredLanguage),
			// One line per thread, apart from its chat's.
			Tag:  channel + ":" + root,
			URL:  "/" + m.Slug + "/chats/" + channel + "/thread/" + root,
			Icon: m.AuthorAvatar,
		}
		err := w.Push.Send(ctx, push.Subscription{Endpoint: t.Endpoint, P256dh: t.P256dh, Auth: t.Auth}, msg, root)
		switch {
		case errors.Is(err, push.ErrGone):
			if err := w.Queries.DeleteGonePushSubscription(ctx, t.Endpoint); err != nil {
				return err
			}
		case err != nil:
			slog.WarnContext(ctx, "chat thread push", "err", err)
		}
	}
	return nil
}

// chatTitle is the channel as the reader's app names it; Indonesian unless they chose English.
func chatTitle(kind, name, lang string) string {
	if name != "" {
		return name
	}
	en := lang == "en"
	switch kind {
	case "general":
		if en {
			return "General"
		}
		return "Umum"
	case "admin":
		return "VIP"
	default:
		if en {
			return "Notifications"
		}
		return "Notifikasi"
	}
}

// pushTitle is who wrote it, as WhatsApp and Slack; the app's own messages are titled by their chat.
func pushTitle(m store.LatestChatMessageRow, lang string) string {
	if m.AuthorName != "" {
		return m.AuthorName
	}
	return chatTitle(m.Kind, m.ChannelName, lang)
}

// pushBody is the chat (#General, #a store) on its first line, the message under it, short
// enough for a lock screen. A web notification has only a title and a text.
func pushBody(m store.LatestChatMessageRow, lang string) string {
	text := m.Body
	if m.AuthorType == "system" {
		var d map[string]any
		if json.Unmarshal(m.Metadata, &d) == nil {
			if t := chatevent.Text(m.EventType, d, lang); t != "" {
				text = t
			}
		}
	}
	// A forward with no note of its own says what it forwards (task 089).
	if text == "" {
		var fw struct {
			Forward *struct {
				Event string         `json:"event"`
				Data  map[string]any `json:"data"`
				Body  string         `json:"body"`
			} `json:"forward"`
		}
		if json.Unmarshal(m.Metadata, &fw) == nil && fw.Forward != nil {
			text = fw.Forward.Body
			if fw.Forward.Event != "" {
				text = chatevent.Text(fw.Forward.Event, fw.Forward.Data, lang)
			}
			text = "↪ " + text
		}
	}
	if text == "" && m.Photos > 0 {
		text = "📷 Foto"
		if lang == "en" {
			text = "📷 Photo"
		}
	}
	if utf8.RuneCountInString(text) > 180 {
		text = string([]rune(text)[:180]) + "…"
	}
	if m.AuthorName == "" {
		return text
	}
	return "#" + chatTitle(m.Kind, m.ChannelName, lang) + "\n" + text
}

// threadTargets is who a thread reply goes to: who wrote in the thread, and the chat's people
// it names anywhere in it (@everyone: all of them), as Activity counts it (task 102).
func threadTargets(ctx context.Context, q *store.Queries, m store.ChatThreadMessageRow) ([]store.ChatThreadPushTargetsRow, error) {
	out, err := q.ChatThreadPushTargets(ctx, store.ChatThreadPushTargetsParams{
		ChannelID: m.ChannelID, RootID: m.ThreadRootID, AuthorID: m.AuthorID,
	})
	if err != nil || !strings.Contains(m.ThreadText, "@") {
		return out, err
	}
	members, err := q.ChatPushTargets(ctx, store.ChatPushTargetsParams{
		ChannelID: m.ChannelID, AuthorID: m.AuthorID, System: !m.AuthorID.Valid, At: m.CreatedAt,
	})
	if err != nil {
		return nil, err
	}
	phones := map[string]bool{}
	for _, t := range out {
		phones[t.Endpoint] = true
	}
	everyone := strings.Contains(m.ThreadText, "@everyone")
	for _, r := range members {
		if !phones[r.Endpoint] && (everyone || (r.FullName != "" && strings.Contains(m.ThreadText, "@"+r.FullName))) {
			out = append(out, store.ChatThreadPushTargetsRow(r))
		}
	}
	return out, nil
}
