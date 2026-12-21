package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/httpx"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/idem"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/jobs"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

// AssistantFlag turns the Assistant on, by business and role (item 42): off, every route refuses.
const AssistantFlag = "feature-assistant"

// assistantKeepChat: a question within this long of the last carries on the same chat (item 16).
const assistantKeepChat = 30 * time.Minute

var (
	errAssistantOff        = httpx.New(http.StatusForbidden, "assistant_off", "The Assistant is off")
	errAssistantBusy       = httpx.New(http.StatusConflict, "assistant_busy", "The Assistant is still answering: wait for it")
	errAssistantDailyLimit = httpx.New(http.StatusTooManyRequests, "assistant_daily_limit", "The Assistant's limit for today is reached: try again tomorrow")
	errAssistantNotFound   = httpx.New(http.StatusNotFound, "assistant_chat_not_found", "That chat was not found")
)

// The Assistant lives in the backoffice, for its admins (item 7).
var assistantAccess = auth.App("backoffice", auth.Admin)

func registerAssistant(api huma.API, d Deps) {
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: "/tenants/{tenant}/assistant" + path, Summary: summary, Tags: []string{"assistant"}}
	}

	route(api, op("askAssistant", http.MethodPost, "/messages", "Ask the Assistant: saved at once, answered in the background"), assistantAccess.Idempotent(),
		func(ctx context.Context, in *contract.AssistantAskInput) (*contract.AssistantAskOutput, error) {
			caller, err := assistantCaller(ctx, d)
			if err != nil {
				return nil, err
			}
			text := strings.TrimSpace(in.Body.Text)
			if text == "" {
				return nil, errBlankMessage
			}
			q := idem.Queries(ctx, d.Queries)
			now := time.Now().In(domain.WIB)
			midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, domain.WIB)
			spent, err := q.AssistantSpentSince(ctx, store.AssistantSpentSinceParams{
				TenantID: caller.TenantID, CreatedAt: pgtype.Timestamptz{Time: midnight, Valid: true},
			})
			if err != nil {
				return nil, err
			}
			if spent >= d.AssistantDailyCap {
				return nil, errAssistantDailyLimit
			}
			chat, err := assistantChat(ctx, q, caller, in.Body.Chat, in.Body.New)
			if err != nil {
				return nil, err
			}
			turn, err := q.CreateAssistantTurn(ctx, store.CreateAssistantTurnParams{
				ChatID: chat, TenantID: caller.TenantID, UserID: caller.UserID, SessionID: caller.SessionID,
			})
			var pe *pgconn.PgError
			if errors.As(err, &pe) && pe.Code == "23505" {
				return nil, errAssistantBusy
			}
			if err != nil {
				return nil, err
			}
			if err := q.AddAssistantMessage(ctx, store.AddAssistantMessageParams{ChatID: chat, TurnID: turn, Role: "user", Content: text}); err != nil {
				return nil, err
			}
			if tx, ok := idem.Tx(ctx); ok && d.Jobs != nil {
				if err := jobs.Insert(ctx, d.Jobs, tx, jobs.AssistantTurnArgs{TurnID: turn.String()}); err != nil {
					return nil, err
				}
			}
			out := &contract.AssistantAskOutput{}
			out.Body.Chat, out.Body.Turn = chat.String(), turn.String()
			return out, nil
		})

	route(api, op("getAssistantChat", http.MethodGet, "/chats/{id}", "One of the caller's chats with the Assistant"), assistantAccess,
		func(ctx context.Context, in *contract.AssistantChatInput) (*contract.AssistantChatOutput, error) {
			caller, err := assistantCaller(ctx, d)
			if err != nil {
				return nil, err
			}
			chat, err := ownAssistantChat(ctx, d.Queries, caller, in.ID)
			if err != nil {
				return nil, err
			}
			rows, err := d.Queries.ListAssistantMessages(ctx, chat.ID)
			if err != nil {
				return nil, err
			}
			turns, err := d.Queries.ListAssistantChatTurns(ctx, chat.ID)
			if err != nil {
				return nil, err
			}
			out := &contract.AssistantChatOutput{Body: contract.AssistantChat{ID: chat.ID.String(),
				Messages: make([]contract.AssistantMessage, len(rows)), Turns: make([]contract.AssistantTurn, len(turns))}}
			for i, r := range rows {
				role := r.Role
				if r.HasPreview {
					role = "preview"
				}
				out.Body.Messages[i] = contract.AssistantMessage{ID: r.ID.String(), Turn: r.TurnID.String(), Role: role,
					Text: r.Content, Tool: r.ToolName.String, At: tsz(r.CreatedAt)}
			}
			for i, t := range turns {
				out.Body.Turns[i] = contract.AssistantTurn{ID: t.ID.String(), Status: t.Status, Error: t.Error.String}
			}
			return out, nil
		})
}

// assistantCaller is the caller, refused while the Assistant's flag is off for them.
func assistantCaller(ctx context.Context, d Deps) (auth.Caller, error) {
	caller, _ := auth.CallerFrom(ctx)
	if !d.Flags.Enabled(AssistantFlag, caller.UserID.String(), auth.FlagProps(caller)) {
		return caller, errAssistantOff
	}
	return caller, nil
}

// ownAssistantChat is the chat with this id, only when it is the caller's in this business.
func ownAssistantChat(ctx context.Context, q *store.Queries, caller auth.Caller, id string) (store.GetAssistantChatRow, error) {
	var uid pgtype.UUID
	if err := uid.Scan(id); err != nil {
		return store.GetAssistantChatRow{}, errAssistantNotFound
	}
	c, err := q.GetAssistantChat(ctx, store.GetAssistantChatParams{ID: uid, UserID: caller.UserID, TenantID: caller.TenantID})
	if errors.Is(err, pgx.ErrNoRows) {
		return c, errAssistantNotFound
	}
	return c, err
}

// assistantChat is the chat a question goes to: the one named (the caller's own), a new one, or
// the latest when it was used within assistantKeepChat. A chat carried on is marked used now.
func assistantChat(ctx context.Context, q *store.Queries, caller auth.Caller, named string, fresh bool) (pgtype.UUID, error) {
	var id pgtype.UUID
	switch {
	case named != "":
		c, err := ownAssistantChat(ctx, q, caller, named)
		if err != nil {
			return id, err
		}
		id = c.ID
	case !fresh:
		c, err := q.LatestAssistantChat(ctx, store.LatestAssistantChatParams{UserID: caller.UserID, TenantID: caller.TenantID})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return id, err
		}
		if err == nil && time.Since(c.LastAt.Time) < assistantKeepChat {
			id = c.ID
		}
	}
	if !id.Valid {
		return q.CreateAssistantChat(ctx, store.CreateAssistantChatParams{TenantID: caller.TenantID, UserID: caller.UserID})
	}
	return id, q.TouchAssistantChat(ctx, id)
}
