package jobs

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/push"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/telemetry"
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

// Pushes sends a message to the phones of whoever should hear of it, and writes down who got it
// (push_sends).
type Pushes struct {
	Queries   *store.Queries
	Push      *push.Sender
	Telemetry *telemetry.Client
}

type ChatPushWorker struct {
	river.WorkerDefaults[ChatPushArgs]
	Pushes
	// Again queues the phones that failed, apart: the chat's next message does not wait for them.
	Again func(context.Context, ChatPushRetryArgs) error
}

func (w *ChatPushWorker) Work(ctx context.Context, j *river.Job[ChatPushArgs]) error {
	if w.Push == nil {
		return nil
	}
	var channel pgtype.UUID
	if err := channel.Scan(j.Args.ChannelID); err != nil {
		return river.JobCancel(err)
	}
	for round := range chatPushRounds {
		// This job's own second try may have marked the message and sent it to only some.
		sent, err := w.pushNewest(ctx, channel, j.Attempt > 1 && round == 0)
		if err != nil || !sent {
			return err
		}
	}
	return nil
}

// pushNewest pushes the channel's newest message, unless a job already did; whether it sent.
func (w *ChatPushWorker) pushNewest(ctx context.Context, channel pgtype.UUID, again bool) (bool, error) {
	m, err := w.Queries.LatestChatMessage(ctx, channel)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	// Two jobs for one burst can run together: only the first to claim the message sends it.
	_, err = w.Queries.ClaimChatPush(ctx, store.ClaimChatPushParams{MessageID: m.ID, ChannelID: channel})
	if errors.Is(err, pgx.ErrNoRows) && !again {
		return false, nil
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return false, err
	}
	failed, err := w.send(ctx, m, channel, pgtype.UUID{}, linkKind(m.Metadata))
	if err == nil && failed > 0 {
		err = w.Again(ctx, ChatPushRetryArgs{ChannelID: channel.String(), MessageID: m.ID.String()})
	}
	return err == nil, err
}

// ChatPushRetryArgs sends a channel's message again to the phones it failed for.
type ChatPushRetryArgs struct {
	ChannelID string `json:"channel_id"`
	MessageID string `json:"message_id" river:"unique"`
}

func (ChatPushRetryArgs) Kind() string { return "chat_push_retry" }

func (ChatPushRetryArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: pushAttempts, UniqueOpts: river.UniqueOpts{ByArgs: true}}
}

// pushAttempts: River waits 1, 16, 81 and 256 seconds between them, about 6 minutes in all.
const pushAttempts = 5

type ChatPushRetryWorker struct {
	river.WorkerDefaults[ChatPushRetryArgs]
	Pushes
}

func (w *ChatPushRetryWorker) Work(ctx context.Context, j *river.Job[ChatPushRetryArgs]) error {
	if w.Push == nil {
		return nil
	}
	var channel pgtype.UUID
	if err := channel.Scan(j.Args.ChannelID); err != nil {
		return river.JobCancel(err)
	}
	m, err := w.Queries.LatestChatMessage(ctx, channel)
	// A newer one has its own push, and the older must not replace it on the screen.
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && m.ID.String() != j.Args.MessageID) {
		return nil
	}
	if err != nil {
		return err
	}
	failed, err := w.send(ctx, m, channel, pgtype.UUID{}, linkKind(m.Metadata))
	return tryAgain(ctx, j.JobRow, m.ID, failed, err)
}

// tryAgain is a job's answer when phones failed: an error, so River runs it again; the last time it
// is logged, which reaches PostHog.
func tryAgain(ctx context.Context, j *rivertype.JobRow, message pgtype.UUID, failed int, err error) error {
	if err != nil || failed == 0 {
		return err
	}
	if j.Attempt >= j.MaxAttempts {
		slog.ErrorContext(ctx, "push not delivered", "message", message.String(), "phones", failed, "tries", j.Attempt)
	}
	return fmt.Errorf("%d phones failed", failed)
}

// ChatThreadPushArgs pushes a thread reply to whoever is in the thread: wrote in it, or is named
// in it, @everyone being the whole chat (task 102).
type ChatThreadPushArgs struct {
	MessageID string `json:"message_id" river:"unique"`
}

func (ChatThreadPushArgs) Kind() string { return "chat_thread_push" }

func (ChatThreadPushArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: pushAttempts, UniqueOpts: river.UniqueOpts{ByArgs: true}}
}

type ChatThreadPushWorker struct {
	river.WorkerDefaults[ChatThreadPushArgs]
	Pushes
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
	if j.Attempt > 1 && m.Newer {
		return nil // as ChatPushRetryWorker
	}
	failed, err := w.send(ctx, store.LatestChatMessageRow{
		ID: m.ID, AuthorType: m.AuthorType, AuthorID: m.AuthorID, Body: m.Body, CreatedAt: m.CreatedAt,
		EventType: m.EventType, Metadata: m.Metadata, AuthorName: m.AuthorName, AuthorAvatar: m.AuthorAvatar,
		Photos: m.Photos, Kind: m.Kind, ChannelName: m.ChannelName, Slug: m.Slug, TenantID: m.TenantID,
	}, m.ChannelID, m.ThreadRootID, cmp.Or(linkKind(m.Metadata), m.RootLink))
	return tryAgain(ctx, j.JobRow, m.ID, failed, err)
}

// send pushes m to each phone that has not got it yet, root being its thread, if it is in one; how
// many failed but may work later. about is the kind of screen it links to: an app that has it rings.
func (p Pushes) send(ctx context.Context, m store.LatestChatMessageRow, channel, root pgtype.UUID, about string) (int, error) {
	system := m.AuthorType == "system"
	targets, err := p.Queries.ChatPushTargets(ctx, store.ChatPushTargetsParams{
		ChannelID: channel, AuthorID: m.AuthorID, System: system, At: m.CreatedAt, RootID: root,
		OpensIn: chatevent.LinkApps(about),
	})
	if err != nil {
		return 0, err
	}
	id := channel.String()
	tag, link, topic := id, "/"+m.Slug+"/chats/"+id, id
	if root.Valid {
		// One line per thread, apart from its chat's.
		topic = root.String()
		tag, link = id+":"+topic, link+"/thread/"+topic
	}
	badges := map[pgtype.UUID]int{}
	results := map[string]int{}
	for _, t := range targets {
		badge, ok := badges[t.UserID]
		if !ok {
			n, err := p.Queries.ChatUnreadTotal(ctx, store.ChatUnreadTotalParams{UserID: t.UserID, TenantID: m.TenantID})
			if err != nil {
				return 0, err
			}
			badge, badges[t.UserID] = int(n), int(n)
		}
		row, err := p.Queries.ClaimPushSend(ctx, store.ClaimPushSendParams{
			TenantID: m.TenantID, MessageID: m.ID, UserID: t.UserID, SubscriptionID: t.ID, App: pgtype.Text{String: t.App, Valid: true},
		})
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return 0, err
		}
		err = p.Push.Send(ctx, push.Subscription{Endpoint: t.Endpoint, P256dh: t.P256dh, Auth: t.Auth}, push.Message{
			Badge: badge, Title: pushTitle(m, t.PreferredLanguage), Body: pushBody(m, t.PreferredLanguage),
			Tag: tag, URL: link, Icon: m.AuthorAvatar, Renotify: !system,
		}, topic)
		result, detail := "sent", ""
		switch {
		case errors.Is(err, push.ErrGone):
			result = "gone"
			if err := p.Queries.DeleteGonePushSubscription(ctx, t.Endpoint); err != nil {
				return 0, err
			}
		case err != nil:
			// One phone's push service failing does not stop the others'.
			result, detail = "failed", sendError(err)
			if errors.Is(err, push.ErrRefused) {
				result = "refused"
				slog.ErrorContext(ctx, "push refused", "err", detail)
			}
		}
		results[result]++
		// Written down even as the worker stops, or the next try would wait for it.
		if err := p.Queries.FinishPushSend(context.WithoutCancel(ctx), store.FinishPushSendParams{ID: row, Result: result, Detail: detail}); err != nil {
			return 0, err
		}
	}
	skipped, err := p.saveSkips(ctx, m, channel, root)
	if err != nil {
		// The log only: the message is out.
		slog.WarnContext(ctx, "push skips not written", "err", err)
	}
	if len(results) > 0 || skipped > 0 {
		p.Telemetry.Capture("worker", "push_sent", map[string]any{
			"$process_person_profile": false, "tenantId": m.TenantID.String(), "thread": root.Valid, "author": m.AuthorType,
			"sent": results["sent"], "failed": results["failed"], "refused": results["refused"], "gone": results["gone"], "skipped": skipped,
		}, time.Now())
	}
	return results["failed"], nil
}

// linkKind is what a message links to, empty for none.
func linkKind(metadata []byte) string {
	var d struct {
		Link chatevent.Link `json:"link"`
	}
	_ = json.Unmarshal(metadata, &d)
	return d.Link.Kind
}

func (p Pushes) saveSkips(ctx context.Context, m store.LatestChatMessageRow, channel, root pgtype.UUID) (int64, error) {
	members, err := p.Queries.ListChatMembers(ctx, channel)
	if err != nil {
		return 0, err
	}
	ids := make([]pgtype.UUID, len(members))
	for i, x := range members {
		ids[i] = x.ID
	}
	return p.Queries.SavePushSkips(ctx, store.SavePushSkipsParams{
		MessageID: m.ID, ChannelID: channel, AuthorID: m.AuthorID, System: m.AuthorType == "system", At: m.CreatedAt, RootID: root, Members: ids,
	})
}

// sendError is err without the address it was for: whoever has that can write to the phone.
func sendError(err error) string {
	var u *url.Error
	if errors.As(err, &u) {
		return u.Err.Error()
	}
	return err.Error()
}

// chatTitle is the channel as the reader's app names it; Indonesian unless they chose English.
func chatTitle(kind, name, lang string) string {
	if name != "" {
		return name
	}
	switch kind {
	case "general":
		if lang == "en" {
			return "General"
		}
		return "Umum"
	case "admin":
		return "VIP"
	default:
		return "Inbox"
	}
}

// pushTitle is who wrote it, as WhatsApp and Slack; the app's own messages are titled by their chat.
func pushTitle(m store.LatestChatMessageRow, lang string) string {
	if m.AuthorType == "assistant" {
		return chatevent.Assistant
	}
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
	if m.AuthorType == "assistant" {
		var d struct {
			Answer *contract.ChatAnswer `json:"answer"`
		}
		if json.Unmarshal(m.Metadata, &d) == nil {
			text = chatevent.About(text, d.Answer)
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
	text = domain.PlainMarks(text)
	if utf8.RuneCountInString(text) > 180 {
		text = string([]rune(text)[:180]) + "…"
	}
	if m.AuthorType == "system" {
		return text
	}
	return "#" + chatTitle(m.Kind, m.ChannelName, lang) + "\n" + text
}
