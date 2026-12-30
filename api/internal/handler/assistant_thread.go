package handler

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/jobs"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/middleware"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

// Tagging the Assistant in VIP (task 152): it answers in the thread, as itself, with a card only
// whoever tagged it can save.

// asksAssistant: the message tags it, in VIP, with its flag on for the writer; never one it wrote for someone.
func asksAssistant(ctx context.Context, d Deps, caller auth.Caller, kind, body string, members []store.ListChatMembersRow) bool {
	if kind != "admin" || middleware.Via(ctx) != "" {
		return false
	}
	names := make([]string, len(members))
	for i, x := range members {
		names[i] = x.FullName
	}
	return domain.TagsAssistant(body, names) && assistantOn(d, caller)
}

// threadQuestion is a message that tags it.
type threadQuestion struct {
	slug                   string
	channel, root, message pgtype.UUID
	// name is the writer's.
	name, text string
	tagged     []pgtype.UUID
	members    []store.ListChatMembersRow
}

// askInThread saves the question with its message and queues the turn that answers it. Past the
// day's limit it says so instead: the message itself is always posted.
func askInThread(ctx context.Context, d Deps, tx pgx.Tx, caller auth.Caller, t threadQuestion) error {
	q := store.New(tx)
	spent, err := assistantSpent(ctx, d, q, caller)
	if err != nil {
		return err
	}
	if spent {
		u, err := q.GetMe(ctx, caller.UserID)
		if err != nil {
			return err
		}
		_, err = chatevent.PostAnswer(ctx, tx, jobs.ChatThreadPushQueue(d.Jobs), chatevent.Answer{
			Tenant: caller.TenantID, Channel: t.channel, Root: t.root, To: caller.UserID, ToName: t.name,
			Body: chatevent.NoAnswer(chatevent.AnswerLimit, cmp.Or(domain.Language(t.text), u.PreferredLanguage)),
		})
		return err
	}
	chat, err := q.AssistantThreadChat(ctx, store.AssistantThreadChatParams{TenantID: caller.TenantID, UserID: caller.UserID, ThreadID: t.root})
	if err != nil {
		return err
	}
	turn, err := q.CreateAssistantTurn(ctx, store.CreateAssistantTurnParams{
		ChatID: chat, TenantID: caller.TenantID, UserID: caller.UserID, SessionID: caller.SessionID, ThreadID: t.root, MessageID: t.message,
	})
	if err != nil {
		return err
	}
	// Whom it names besides the Assistant, for the tools; only the Office asks about people.
	var tagged []byte
	if len(t.tagged) > 0 {
		in, err := inOffice(ctx, q, caller, t.slug)
		if err != nil {
			return err
		}
		if in {
			var tags []contract.AssistantTag
			for _, m := range t.members {
				for _, id := range t.tagged {
					if m.ID == id {
						tags = append(tags, contract.AssistantTag{ID: id.String(), Name: m.FullName})
					}
				}
			}
			if tagged, err = json.Marshal(tags); err != nil {
				return err
			}
		}
	}
	// Its photos stay the chat's: kept here, the cleanup after 30 days would delete them.
	if err := q.AddAssistantMessage(ctx, store.AddAssistantMessageParams{ChatID: chat, TurnID: turn, Role: "user", Content: t.text, Tagged: tagged}); err != nil {
		return err
	}
	if d.Jobs == nil {
		return nil
	}
	return jobs.Insert(ctx, d.Jobs, tx, jobs.AssistantTurnArgs{TurnID: turn.String()})
}

// answerOf is what a message of the Assistant's holds.
func answerOf(raw []byte) *contract.ChatAnswer {
	var m struct {
		Answer contract.ChatAnswer `json:"answer"`
	}
	_ = json.Unmarshal(raw, &m)
	return &m.Answer
}

// fillAnswers leaves on the Assistant's cards only what this reader may see: prices and pay are the
// Office's, and the question about a price is for whoever saved the card.
// Its thumbs too are theirs alone.
func fillAnswers(ctx context.Context, q *store.Queries, caller auth.Caller, slug string, root pgtype.UUID, items []contract.ChatMessage) error {
	if slices.ContainsFunc(items, func(m contract.ChatMessage) bool { return m.Answer != nil }) {
		rows, err := q.ThreadRatings(ctx, store.ThreadRatingsParams{RootID: root, UserID: caller.UserID, TenantID: caller.TenantID})
		if err != nil {
			return err
		}
		mine := map[string]store.ThreadRatingsRow{}
		for _, r := range rows {
			mine[r.AnswerID.String()] = r
		}
		for _, m := range items {
			if r, ok := mine[m.ID]; ok && m.Answer != nil && !m.Deleted {
				m.Answer.Turn, m.Answer.Rating = r.ID.String(), r.Rating
			}
		}
	}
	var mine, others []*contract.AssistantCard
	for _, m := range items {
		if m.Answer == nil {
			continue
		}
		for i := range m.Answer.Cards {
			c := &m.Answer.Cards[i].AssistantCard
			if m.Answer.To == caller.UserID.String() {
				mine = append(mine, c)
			} else {
				c.NoPrice = nil
				others = append(others, c)
			}
		}
	}
	if len(others) > 0 {
		office, err := inOffice(ctx, q, caller, slug)
		if err != nil {
			return err
		}
		if !office {
			for _, c := range others {
				hideMoney(c)
			}
		}
	}
	return assistantNoPrice(ctx, q, caller, slug, mine)
}

func hideMoney(c *contract.AssistantCard) {
	c.Amount, c.Prices, c.PaidFrom, c.People, c.Rows, c.Warn = 0, 0, "", nil, nil, nil
	for i := range c.Lines {
		c.Lines[i].Price = 0
	}
	for i := range c.Also {
		c.Also[i].Price = 0
	}
}
