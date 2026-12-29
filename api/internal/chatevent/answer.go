package chatevent

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/realtime"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

// Assistant is its name in chat, what tags it, and how the phones know it is the one typing (task 152).
const Assistant = "Assistant"

// Typing is the hub's kind for someone typing: shown for a few seconds, never refetched.
const Typing = "chat_typing"

// Answer is the Assistant's message in a thread.
type Answer struct {
	Tenant, Channel, Root pgtype.UUID
	Body                  string
	// To is who asked; Cards wait for their tap alone.
	To     pgtype.UUID
	ToName string
	Cards  []contract.ChatCard
	Link   *Link
}

// PostAnswer writes a in its thread, tells the chat's people and queues its push, inside tx.
func PostAnswer(ctx context.Context, tx pgx.Tx, queue ThreadQueue, a Answer) (pgtype.UUID, error) {
	meta := map[string]any{"answer": contract.ChatAnswer{To: a.To.String(), ToName: a.ToName, Cards: a.Cards}}
	if a.Link != nil {
		meta["link"] = a.Link
	}
	raw, err := json.Marshal(meta)
	if err != nil {
		return pgtype.UUID{}, err
	}
	// A chat message's own limit.
	if r := []rune(a.Body); len(r) > 4000 {
		a.Body = string(r[:3999]) + "…"
	}
	q := store.New(tx)
	id, err := q.InsertAssistantAnswer(ctx, store.InsertAssistantAnswerParams{
		TenantID: a.Tenant, ChannelID: a.Channel, Body: a.Body, Metadata: raw, RootID: a.Root,
	})
	if err != nil {
		return id, err
	}
	if err := announce(ctx, q, a.Channel); err != nil {
		return id, err
	}
	if queue != nil {
		return id, queue(ctx, tx, id.String())
	}
	return id, nil
}

// About is an answer's words where its cards don't show, Activity and the push: "Tap Save if it's
// right." alone would not say what for.
func About(body string, a *contract.ChatAnswer) string {
	if body == "" || a == nil {
		return body
	}
	var what []string
	for _, c := range a.Cards {
		for _, l := range c.Lines {
			what = append(what, l.Name)
		}
		if c.Text != "" {
			what = append(what, c.Text)
		}
	}
	if len(what) == 0 {
		return body
	}
	return strings.Join(what, ", ") + " · " + body
}

// SayTyping shows "Assistant is typing" to people: in the thread, and in the chat when it was tagged there.
func SayTyping(ctx context.Context, q *store.Queries, people []pgtype.UUID, places ...pgtype.UUID) error {
	for _, u := range people {
		for _, p := range places {
			if err := realtime.Announce(ctx, q, realtime.Event{Topic: realtime.UserTopic(u.String()), Kind: Typing, ID: p.String(), By: Assistant}); err != nil {
				return err
			}
		}
	}
	return nil
}

// Why the Assistant could not answer in a thread, in words: nobody there sees its own screen.
const (
	AnswerLimit     = "limit"
	AnswerSignedOut = "signed_out"
	AnswerTooMuch   = "too_much"
	AnswerFailed    = "failed"
)

// NoAnswer is what it says then, in the language of who asked.
func NoAnswer(why, lang string) string {
	words := map[string][2]string{
		AnswerLimit:     {"That's all for today, back tomorrow.", "Untuk hari ini sudah cukup, besok bisa lagi."},
		AnswerSignedOut: {"You were signed out before I could answer. Sign in and tag me again.", "Kamu keluar sebelum aku sempat menjawab. Masuk lagi, lalu tag aku lagi."},
		AnswerTooMuch:   {"That was too much for one question. Tag me again with a smaller part of it.", "Itu terlalu banyak untuk satu pertanyaan. Tag aku lagi dengan bagian yang lebih kecil."},
		AnswerFailed:    {"I can't answer just now. Tag me again in a moment.", "Aku belum bisa menjawab sekarang. Tag aku lagi sebentar lagi."},
	}[why]
	if lang == "en" {
		return words[0]
	}
	return words[1]
}
