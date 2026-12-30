package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/files"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/httpx"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/idem"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/jobs"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/middleware"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/page"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/realtime"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

var (
	// A channel the caller is not in answers as one that does not exist: nothing about it leaks.
	errChannelNotFound = httpx.New(http.StatusNotFound, "channel_not_found", "That chat was not found")
	errChannelReadOnly = httpx.New(http.StatusForbidden, "channel_read_only", "Nobody can post in this chat")
	errBlankMessage    = httpx.New(http.StatusUnprocessableEntity, "blank_message", "Write something first")
	errChatTooFast     = httpx.New(http.StatusTooManyRequests, "chat_too_fast", "Too many messages, wait a moment")
	errBadReadTime     = httpx.New(http.StatusBadRequest, "bad_request", "Not a time")
	errMessageNotFound = httpx.New(http.StatusNotFound, "message_not_found", "That message was not found")
	errNotYourMessage  = httpx.New(http.StatusForbidden, "not_your_message", "Only its author or a chat admin can delete it")
	errNotAuthor       = httpx.New(http.StatusForbidden, "not_author", "Only its author can edit it")
	errEditClosed      = httpx.New(http.StatusUnprocessableEntity, "edit_closed", "A message can be edited for 15 minutes")
	errUnknownEmoji    = httpx.New(http.StatusUnprocessableEntity, "unknown_emoji", "That emoji cannot be a reaction")
)

// editWindow: a message can be edited this long after it is sent (RFC: Chat (v2)).
const editWindow = 15 * time.Minute

// chatPhotoTTL: a signed photo address works this long; the phone keeps it with the page it came in.
const chatPhotoTTL = 6 * time.Hour

// typingLimit: a phone says it is typing at most every 3 seconds; more is dropped quietly.
var typingLimit = auth.NewLimiter(30, time.Minute)

// chatAccess: anyone with a chat level, from either app (RFC: Chat (v2)).
var chatAccess = auth.App(auth.Chat, auth.Member)

// inboxAccess: anyone in the business, who without a chat level finds only their own Inbox (task 148).
var inboxAccess = auth.SignedIn.InTenant()

// likeEscaper makes typed words literal in an ILIKE pattern.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func registerChat(api huma.API, d Deps) {
	// About 30 messages a minute per person: a stuck phone cannot flood a channel.
	chatLimit := auth.NewLimiter(30, time.Minute)
	registerChatTyping(api, d)
	registerChatSeen(api, d)
	registerChatGroups(api, d)
	registerChatInfo(api, d)
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: "/tenants/{tenant}/chat" + path, Summary: summary, Tags: []string{"chat"}}
	}

	route(api, op("listChatChannels", http.MethodGet, "/channels", "The caller's channels, made first if missing"), inboxAccess,
		func(ctx context.Context, _ *contract.TenantInput) (*contract.ChatChannelsOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			has, vip, admin := caller.ChatLevel != auth.None, caller.ChatLevel.AtLeast(auth.VIP), caller.ChatLevel == auth.Admin
			// Made on demand, never seeded: nothing to keep in step with v1's stores and people.
			if err := d.Queries.EnsureChatChannels(ctx, store.EnsureChatChannelsParams{
				UserID: caller.UserID, HasChat: has, ChatVip: vip, TenantID: caller.TenantID, ChatAdmin: admin,
			}); err != nil {
				return nil, err
			}
			rows, err := d.Queries.ListChatChannels(ctx, store.ListChatChannelsParams{
				UserID: caller.UserID, TenantID: caller.TenantID, HasChat: has, ChatVip: vip, ChatAdmin: admin,
			})
			if err != nil {
				return nil, err
			}
			out := &contract.ChatChannelsOutput{}
			out.Body.Channels = make([]contract.ChatChannel, len(rows))
			for i, r := range rows {
				c := contract.ChatChannel{
					ID: r.ID.String(), Kind: r.Kind, Name: r.Name, Unread: int(r.Unread),
					ReadOnly: readOnly(r.Kind, r.StoreStatus, r.Archived),
					Mine:     r.Member || r.Following, Following: r.Following && !r.Member, Archived: r.Archived,
				}
				if r.LastMessageAt.Valid {
					c.LastAt = nano(r.LastMessageAt)
					c.Last = &contract.ChatPreview{
						Mine: r.LastMine, Author: r.LastAuthor, Body: r.LastBody, Deleted: r.LastDeleted,
					}
					if r.LastAuthorType == "system" {
						c.Last.Event, c.Last.Data = r.LastEventType, data(r.LastMetadata)
					}
					c.Last.Forward = forwardOf(r.LastMetadata) != nil
					if r.LastDeleted {
						c.Last.Body = ""
					}
				}
				out.Body.Channels[i] = c
			}
			if assistantOn(d, caller) {
				n, err := d.Queries.CountAssistantUnread(ctx, store.CountAssistantUnreadParams{UserID: caller.UserID, TenantID: caller.TenantID})
				if err != nil {
					return nil, err
				}
				out.Body.Assistant = &contract.AssistantRow{Unread: int(n)}
			}
			return out, nil
		})

	route(api, op("getChatChannel", http.MethodGet, "/channels/{id}", "One channel and its members, with how far each has read"), inboxAccess,
		func(ctx context.Context, in *contract.ChatChannelInput) (*contract.ChatChannelOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			ch, err := chatChannel(ctx, d.Queries, caller, in.ID)
			if err != nil {
				return nil, err
			}
			members, err := d.Queries.ListChatMembers(ctx, ch.ID)
			if err != nil {
				return nil, err
			}
			count, err := d.Queries.CountChatMessages(ctx, ch.ID)
			if err != nil {
				return nil, err
			}
			out := &contract.ChatChannelOutput{}
			out.Body.Messages = int(count)
			out.Body.ClearedAt = nano(ch.ClearedAt)
			out.Body.ChatChannel = contract.ChatChannel{
				ID: ch.ID.String(), Kind: ch.Kind, Name: ch.Name, ReadOnly: readOnly(ch.Kind, ch.StoreStatus, ch.Archived),
				Mine: ch.Member || ch.Following, Following: ch.Following && !ch.Member, Archived: ch.Archived,
			}
			out.Body.Members = make([]contract.ChatMember, len(members))
			for i, m := range members {
				out.Body.Members[i] = contract.ChatMember{
					ID: m.ID.String(), Name: m.FullName, Avatar: m.AvatarUrl, ReadAt: readAt(m.LastReadAt),
					Admin: m.ChatAdmin, VIP: m.ChatVip, Follower: m.Follower,
				}
			}
			return out, nil
		})
	route(api, op("listChatMessages", http.MethodGet, "/channels/{id}/messages", "A page of messages, newest first; with since, only what came after"), inboxAccess,
		func(ctx context.Context, in *contract.ChatMessagesInput) (*contract.ChatMessagesOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			ch, err := chatChannel(ctx, d.Queries, caller, in.ID)
			if err != nil {
				return nil, err
			}
			out := &contract.ChatMessagesOutput{}
			if !in.Since.IsZero() {
				rows, err := d.Queries.ListChatMessagesSince(ctx, store.ListChatMessagesSinceParams{
					ChannelID: ch.ID, Since: pgtype.Timestamptz{Time: in.Since, Valid: true},
				})
				if err != nil {
					return nil, err
				}
				out.Body.Items = make([]contract.ChatMessage, len(rows))
				for i, r := range rows {
					out.Body.Items[i] = chatMessage(store.ListChatMessagesRow(r))
				}
				if err := resolveLinks(ctx, d.Files, d.Queries, caller, out.Body.Items); err != nil {
					return nil, err
				}
				return out, attachExtras(ctx, d, out.Body.Items, caller.UserID)
			}
			cursor, err := page.Decode(in.Cursor)
			if err != nil {
				return nil, errBadCursor
			}
			rows, err := d.Queries.ListChatMessages(ctx, store.ListChatMessagesParams{
				ChannelID: ch.ID, CursorAt: pgtype.Timestamptz{Time: cursor.At, Valid: true}, CursorID: cursor.ID,
				Lim: int32(in.Limit + 1),
			})
			if err != nil {
				return nil, err
			}
			out.Body = page.Map(page.Rows(rows, in.Limit, func(r store.ListChatMessagesRow) page.Cursor {
				return page.Cursor{At: r.CreatedAt.Time, ID: r.ID}
			}), chatMessage)
			if err := resolveLinks(ctx, d.Files, d.Queries, caller, out.Body.Items); err != nil {
				return nil, err
			}
			return out, attachExtras(ctx, d, out.Body.Items, caller.UserID)
		})

	// What sending this link would show (task 124): the same card, or not found.
	route(api, op("previewChatLink", http.MethodGet, "/preview", "A pasted message link's card, before it is sent"), chatAccess,
		func(ctx context.Context, in *contract.ChatPreviewInput) (*contract.ChatPreviewOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			_, ref, ok := messageLinkIn(in.Link)
			if !ok {
				return nil, errMessageNotFound
			}
			c, err := forwardFrom(ctx, d.Queries, caller, &ref)
			if err != nil {
				return nil, err
			}
			c.Linked = true
			meta, err := messageMetadata(nil, c, "")
			if err != nil {
				return nil, err
			}
			items := []contract.ChatMessage{{Forward: forwardOf(meta)}}
			if err := fillForwards(ctx, d.Files, d.Queries, caller, items); err != nil {
				return nil, err
			}
			return &contract.ChatPreviewOutput{Body: *items[0].Forward}, nil
		})

	route(api, op("searchChatMessages", http.MethodGet, "/channels/{id}/search", "A chat's messages holding the words, newest first"), chatAccess,
		func(ctx context.Context, in *contract.ChatSearchInput) (*contract.ChatSearchOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			ch, err := chatChannel(ctx, d.Queries, caller, in.ID)
			if err != nil {
				return nil, err
			}
			cursor, err := page.Decode(in.Cursor)
			if err != nil {
				return nil, errBadCursor
			}
			q := strings.TrimSpace(in.Q)
			if len([]rune(q)) < 2 {
				return &contract.ChatSearchOutput{Body: page.Output[contract.ChatSearchHit]{Items: []contract.ChatSearchHit{}}}, nil
			}
			rows, err := d.Queries.SearchChatMessages(ctx, store.SearchChatMessagesParams{
				ChannelID: ch.ID, Pattern: "%" + likeEscaper.Replace(q) + "%",
				CursorAt: pgtype.Timestamptz{Time: cursor.At, Valid: true}, CursorID: cursor.ID, Lim: int32(in.Limit + 1),
			})
			if err != nil {
				return nil, err
			}
			out := &contract.ChatSearchOutput{}
			out.Body = page.Map(page.Rows(rows, in.Limit, func(r store.SearchChatMessagesRow) page.Cursor {
				return page.Cursor{At: r.CreatedAt.Time, ID: r.ID}
			}), func(r store.SearchChatMessagesRow) contract.ChatSearchHit {
				return contract.ChatSearchHit{ID: r.ID.String(), AuthorName: r.AuthorName, AuthorAvatar: r.AuthorAvatar,
					Body: r.Body, At: nano(r.CreatedAt)}
			})
			return out, nil
		})

	route(api, op("listChatThread", http.MethodGet, "/channels/{id}/threads/{message}", "A thread: its first message, then its replies, oldest first"), chatAccess,
		func(ctx context.Context, in *contract.ChatThreadInput) (*contract.ChatThreadOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			ch, err := chatChannel(ctx, d.Queries, caller, in.ID)
			if err != nil {
				return nil, err
			}
			root, err := chatMessageIn(ctx, d.Queries, ch.ID, in.Msg)
			if err != nil {
				return nil, err
			}
			// A reply's id is its thread's.
			if root.InThread {
				root.ID = root.ThreadRootID
			}
			rows, err := d.Queries.ListChatThread(ctx, store.ListChatThreadParams{ChannelID: ch.ID, RootID: root.ID})
			if err != nil {
				return nil, err
			}
			reads, err := d.Queries.ListChatThreadReads(ctx, root.ID)
			if err != nil {
				return nil, err
			}
			out := &contract.ChatThreadOutput{}
			out.Body.Reads = make([]contract.ChatThreadRead, 0, len(reads))
			for _, r := range reads {
				if at := readAt(r.LastReadAt); at != "" {
					out.Body.Reads = append(out.Body.Reads, contract.ChatThreadRead{UserID: r.UserID.String(), At: at})
				}
			}
			out.Body.Items = make([]contract.ChatMessage, len(rows))
			for i, r := range rows {
				out.Body.Items[i] = chatMessage(store.ListChatMessagesRow(r))
			}
			if err := resolveLinks(ctx, d.Files, d.Queries, caller, out.Body.Items); err != nil {
				return nil, err
			}
			if err := fillAnswers(ctx, d.Queries, caller, in.Tenant, root.ID, out.Body.Items); err != nil {
				return nil, err
			}
			return out, attachExtras(ctx, d, out.Body.Items, caller.UserID)
		})

	route(api, huma.Operation{
		OperationID: "postChatMessage", Method: http.MethodPost, Path: "/tenants/{tenant}/chat/channels/{id}/messages",
		Summary: "Post a message; the same Idempotency-Key never posts twice", Tags: []string{"chat"},
	}, chatAccess.Idempotent(),
		func(ctx context.Context, in *contract.PostChatMessageInput) (*contract.ChatMessageOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			if !chatLimit.Allow(caller.UserID.String()) {
				return nil, errChatTooFast
			}
			body := strings.TrimSpace(in.Body.Body)
			if body == "" && len(in.Body.Photos) == 0 && in.Body.Link == nil && in.Body.Forward == nil {
				return nil, errBlankMessage
			}
			// Only photos uploaded into this tenant's own folder.
			for _, p := range in.Body.Photos {
				own := caller.TenantID.String() + "/"
				if !strings.HasPrefix(p.Path, own) || !strings.HasPrefix(p.PreviewPath, own) || strings.Contains(p.Path+p.PreviewPath, "..") {
					return nil, errBadPhoto
				}
			}
			q := idem.Queries(ctx, d.Queries)
			ch, err := chatChannel(ctx, q, caller, in.ID)
			if err != nil {
				return nil, err
			}
			if readOnly(ch.Kind, ch.StoreStatus, ch.Archived) {
				return nil, errChannelReadOnly
			}
			var link *chatevent.Link
			if in.Body.Link != nil {
				l, err := sharedLink(ctx, q, caller, in.Body.Link)
				if err != nil {
					return nil, err
				}
				link = &l
			}
			var fw *forwardCopy
			if in.Body.Forward != nil {
				if fw, err = forwardFrom(ctx, q, caller, in.Body.Forward); err != nil {
					return nil, err
				}
			} else if url, ref, ok := messageLinkIn(body); ok && !in.Body.NoPreview {
				// A pasted link to a message the sender may read becomes its card (task 108); otherwise it stays text.
				c, err := forwardFrom(ctx, q, caller, &ref)
				switch {
				case err == nil:
					c.Linked, fw = true, c
					body = strings.TrimSpace(strings.Replace(body, url, "", 1))
				case !errors.Is(err, errMessageNotFound):
					return nil, err
				}
			}
			meta, err := messageMetadata(link, fw, middleware.Via(ctx))
			if err != nil {
				return nil, err
			}
			// A reply in a thread (task 079): its first message is of this channel and not itself a reply.
			var thread pgtype.UUID
			var quoted store.GetChatMessageRow
			if in.Body.Thread != "" {
				root, err := chatMessageIn(ctx, q, ch.ID, in.Body.Thread)
				if err != nil {
					return nil, err
				}
				if root.InThread || root.DeletedAt.Valid {
					return nil, errMessageNotFound
				}
				thread = root.ID
				if in.Body.ReplyTo != "" {
					// One deleted meanwhile stays quoted, as deleted: the reply is still sent.
					if quoted, err = chatMessageIn(ctx, q, ch.ID, in.Body.ReplyTo); err != nil {
						return nil, err
					}
					if quoted.ID != thread && (!quoted.InThread || quoted.ThreadRootID != thread) {
						return nil, errMessageNotFound
					}
				}
			}
			// A reply answers a message of this same channel, never one elsewhere.
			var replyTo pgtype.UUID
			if in.Body.ReplyTo != "" && !thread.Valid {
				m, err := chatMessageIn(ctx, q, ch.ID, in.Body.ReplyTo)
				if err != nil {
					return nil, err
				}
				replyTo = m.ID
			}
			members, err := q.ListChatMembers(ctx, ch.ID)
			if err != nil {
				return nil, err
			}
			everyone, named := mentionsIn(body, members)
			asks := asksAssistant(ctx, d, caller, ch.Kind, body, members)
			row, err := q.InsertChatMessage(ctx, store.InsertChatMessageParams{
				TenantID: caller.TenantID, ChannelID: ch.ID, AuthorID: caller.UserID, Body: body,
				ClientKey: pgtype.Text{String: in.Key, Valid: in.Key != ""}, ReplyTo: replyOrThread(replyTo, thread), Metadata: meta,
				InThread: thread.Valid, QuoteID: quoted.ID, Mentioned: named, MentionEveryone: everyone,
			})
			if err != nil {
				return nil, err
			}
			for i, p := range in.Body.Photos {
				if err := q.InsertChatPhoto(ctx, store.InsertChatPhotoParams{
					MessageID: row.ID, Position: int16(i), Path: p.Path, PreviewPath: p.PreviewPath,
					Width: int32(p.Width), Height: int32(p.Height),
				}); err != nil {
					return nil, err
				}
			}
			// A thread reply stays in its thread: the chat's last message and its read mark do not move;
			// the first message changes (its reply count), so live updates bring it again.
			if thread.Valid {
				if err := q.TouchChatMessage(ctx, thread); err != nil {
					return nil, err
				}
			} else if err := q.SetChatChannelLast(ctx, store.SetChatChannelLastParams{MessageID: row.ID, At: row.CreatedAt, ID: ch.ID}); err != nil {
				return nil, err
			}
			// A chat admin writing in a channel they are not in follows it, so they hear the answer.
			if !ch.Member && !ch.Following {
				if err := q.SetChatFollow(ctx, store.SetChatFollowParams{UserID: caller.UserID, ChannelID: ch.ID, Follow: true}); err != nil {
					return nil, err
				}
			}
			// The author has read their own message (a thread reply leaves the chat's mark alone).
			if thread.Valid {
				if _, err := q.MarkChatThreadRead(ctx, store.MarkChatThreadReadParams{UserID: caller.UserID, RootID: thread, At: row.CreatedAt}); err != nil {
					return nil, err
				}
			} else if _, err := q.MarkChatRead(ctx, store.MarkChatReadParams{UserID: caller.UserID, ChannelID: ch.ID, At: row.CreatedAt}); err != nil {
				return nil, err
			}
			ids := make([]pgtype.UUID, len(members))
			var name, avatar string
			for i, m := range members {
				ids[i] = m.ID
				if m.ID == caller.UserID {
					name, avatar = m.FullName, m.AvatarUrl
				}
			}
			// On each member's own topic: the hub needs no chat topics, and only members hear of it.
			if err := announceChat(ctx, q, chatChanged, ch.ID, ids); err != nil {
				return nil, err
			}
			// The push, in the same transaction: a message saved is a push that will be tried.
			if tx, ok := idem.Tx(ctx); ok && d.Jobs != nil {
				var args river.JobArgs = jobs.ChatPushArgs{ChannelID: ch.ID.String()}
				if thread.Valid {
					args = jobs.ChatThreadPushArgs{MessageID: row.ID.String()}
				}
				if err := jobs.Insert(ctx, d.Jobs, tx, args); err != nil {
					return nil, err
				}
			}
			if asks {
				root := thread
				if !root.Valid {
					root = row.ID
				}
				tx, ok := idem.Tx(ctx)
				if !ok {
					return nil, errors.New("a question in a thread is saved with its message")
				}
				if err := askInThread(ctx, d, tx, caller, threadQuestion{
					slug: in.Tenant, channel: ch.ID, root: root, message: row.ID, name: name, text: body, tagged: named, members: members,
				}); err != nil {
					return nil, err
				}
			}
			out := &contract.ChatMessageOutput{Body: contract.ChatMessage{
				ID: row.ID.String(), AuthorID: caller.UserID.String(), Author: name, Avatar: avatar,
				Body: body, ClientKey: in.Key, At: nano(row.CreatedAt), Mentions: mentionList(everyone, named), Via: middleware.Via(ctx),
			}}
			if quoted.ID.Valid {
				out.Body.ReplyTo = quoteOf(quoted.ID, quoted.AuthorName, quoted.Body, quoted.Photo, quoted.DeletedAt.Valid)
			}
			if replyTo.Valid && !thread.Valid {
				// The phone fetches the quote with the page; its own copy already shows it.
				out.Body.ReplyTo = &contract.ChatQuote{ID: replyTo.String()}
			}
			if link != nil {
				out.Body.Link = &contract.ChatLink{Kind: link.Kind, ID: link.ID}
			}
			if fw != nil {
				out.Body.Forward = forwardOf(meta)
			}
			items := []contract.ChatMessage{out.Body}
			if err := resolveLinks(ctx, d.Files, q, caller, items); err != nil {
				return nil, err
			}
			if len(in.Body.Photos) > 0 {
				photos := make([]store.ChatMessagePhoto, len(in.Body.Photos))
				for i, p := range in.Body.Photos {
					photos[i] = store.ChatMessagePhoto{MessageID: row.ID, Position: int16(i), Path: p.Path, PreviewPath: p.PreviewPath, Width: int32(p.Width), Height: int32(p.Height)}
				}
				signPhotosInto(ctx, d.Files, items, photos)
			}
			out.Body = items[0]
			return out, nil
		})

	route(api, huma.Operation{
		OperationID: "deleteChatMessage", Method: http.MethodDelete, Path: "/tenants/{tenant}/chat/channels/{id}/messages/{message}",
		Summary: "Delete a message: its author, or a chat admin; a deleted line stays", Tags: []string{"chat"},
		DefaultStatus: http.StatusNoContent,
	}, chatAccess.Repeatable(),
		func(ctx context.Context, in *contract.ChatMessageInput) (*struct{}, error) {
			caller, _ := auth.CallerFrom(ctx)
			ch, err := chatChannel(ctx, d.Queries, caller, in.ID)
			if err != nil {
				return nil, err
			}
			m, err := chatMessageIn(ctx, d.Queries, ch.ID, in.Msg)
			if err != nil {
				return nil, err
			}
			if m.DeletedAt.Valid {
				return nil, nil
			}
			if m.AuthorID != caller.UserID && caller.ChatLevel != auth.Admin {
				return nil, errNotYourMessage
			}
			if err := d.Queries.DeleteChatMessage(ctx, m.ID); err != nil {
				return nil, err
			}
			return nil, announceMembers(ctx, d.Queries, ch.ID)
		})

	route(api, op("listChatActivity", http.MethodGet, "/activity", "Every message from others across the caller's channels, newest first; replies to them marked"), chatAccess,
		func(ctx context.Context, in *contract.ChatActivityInput) (*contract.ChatActivityOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			vip, admin := caller.ChatLevel.AtLeast(auth.VIP), caller.ChatLevel == auth.Admin
			cursor, err := page.Decode(in.Cursor)
			if err != nil {
				return nil, errBadCursor
			}
			rows, err := d.Queries.ListChatActivity(ctx, store.ListChatActivityParams{
				UserID: caller.UserID, TenantID: caller.TenantID, ChatVip: vip, ChatAdmin: admin, Filter: in.Filter,
				CursorAt: pgtype.Timestamptz{Time: cursor.At, Valid: true}, CursorID: cursor.ID, Lim: int32(in.Limit + 1),
			})
			if err != nil {
				return nil, err
			}
			out := &contract.ChatActivityOutput{}
			out.Body.Output = page.Map(page.Rows(rows, in.Limit, func(r store.ListChatActivityRow) page.Cursor {
				return page.Cursor{At: r.CreatedAt.Time, ID: r.ID}
			}), func(r store.ListChatActivityRow) contract.ChatActivity {
				var reacted *contract.ChatActivityReacted
				if r.Reaction {
					reacted = &contract.ChatActivityReacted{Names: r.Reactors, Emojis: r.Emojis}
				}
				return contract.ChatActivity{
					ChatMessage: chatMessage(store.ListChatMessagesRow{
						ID: r.ID, AuthorType: r.AuthorType, AuthorID: r.AuthorID, AuthorName: r.AuthorName,
						AuthorAvatar: r.AuthorAvatar, EventType: r.EventType, Body: r.Body, Metadata: r.Metadata,
						EditedAt: r.EditedAt, CreatedAt: r.CreatedAt,
					}),
					ChannelID: r.ChannelID.String(), ChannelKind: r.ChannelKind, ChannelName: r.ChannelName, Unread: r.Unread, ToMe: r.ToMe,
					ThreadRoot: uuidString(r.ThreadRoot),
					MentionsMe: r.MentionsMe,
					Reacted:    reacted,
				}
			})
			// A photo shows as a small preview on its row, not the word Photo.
			msgs := make([]contract.ChatMessage, len(out.Body.Items))
			for i, x := range out.Body.Items {
				msgs[i] = x.ChatMessage
			}
			if err := attachPhotos(ctx, d, msgs); err != nil {
				return nil, err
			}
			for i := range out.Body.Items {
				out.Body.Items[i].Photos = msgs[i].Photos
				// A card is only in its thread.
				if a := out.Body.Items[i].Answer; a != nil {
					out.Body.Items[i].Body = chatevent.About(out.Body.Items[i].Body, a)
					a.Cards = nil
				}
			}
			if in.Cursor == "" {
				n, err := d.Queries.CountChatActivityUnread(ctx, store.CountChatActivityUnreadParams{
					UserID: caller.UserID, TenantID: caller.TenantID, ChatVip: vip, ChatAdmin: admin,
				})
				if err != nil {
					return nil, err
				}
				out.Body.Unread = int(n)
			}
			return out, nil
		})

	route(api, huma.Operation{
		OperationID: "editChatMessage", Method: http.MethodPatch, Path: "/tenants/{tenant}/chat/channels/{id}/messages/{message}",
		Summary: "Edit one's own message within 15 minutes; never pushes. Tagging the Assistant in it asks it, once", Tags: []string{"chat"},
	}, chatAccess.Repeatable(),
		func(ctx context.Context, in *contract.EditChatMessageInput) (*contract.ChatMessageOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			ch, err := chatChannel(ctx, d.Queries, caller, in.ID)
			if err != nil {
				return nil, err
			}
			if readOnly(ch.Kind, ch.StoreStatus, ch.Archived) {
				return nil, errChannelReadOnly
			}
			m, err := chatMessageIn(ctx, d.Queries, ch.ID, in.Msg)
			if err != nil {
				return nil, err
			}
			if m.DeletedAt.Valid {
				return nil, errMessageNotFound
			}
			if m.AuthorID != caller.UserID {
				return nil, errNotAuthor
			}
			if time.Since(m.CreatedAt.Time) > editWindow {
				return nil, errEditClosed
			}
			body := strings.TrimSpace(in.Body.Body)
			if body == "" {
				return nil, errBlankMessage
			}
			everyone, named := m.MentionEveryone, m.Mentioned
			if body != m.Body {
				members, err := d.Queries.ListChatMembers(ctx, ch.ID)
				if err != nil {
					return nil, err
				}
				everyone, named = mentionsIn(body, members)
				if err := pgx.BeginFunc(ctx, d.DB, func(tx pgx.Tx) error {
					q := store.New(tx)
					if err := q.EditChatMessage(ctx, store.EditChatMessageParams{
						Body: body, ID: m.ID, Mentioned: named, MentionEveryone: everyone,
					}); err != nil {
						return err
					}
					if err := announceChat(ctx, q, chatChanged, ch.ID, memberIDs(members)); err != nil {
						return err
					}
					if !asksAssistant(ctx, d, caller, ch.Kind, body, members) {
						return nil
					}
					root := m.ID
					if m.InThread {
						root = m.ThreadRootID
					}
					// The edit above holds the message, so two edits at once ask once.
					asked, err := q.AskedInThread(ctx, store.AskedInThreadParams{RootID: root, UserID: caller.UserID, MessageID: m.ID})
					if err != nil || asked {
						return err
					}
					var name string
					for _, x := range members {
						if x.ID == caller.UserID {
							name = x.FullName
						}
					}
					return askInThread(ctx, d, tx, caller, threadQuestion{
						slug: in.Tenant, channel: ch.ID, root: root, message: m.ID, name: name, text: body, tagged: named, members: members,
					})
				}); err != nil {
					return nil, err
				}
			}
			return &contract.ChatMessageOutput{Body: contract.ChatMessage{
				ID: m.ID.String(), Body: body, At: nano(m.CreatedAt), EditedAt: time.Now().UTC().Format(time.RFC3339Nano),
				Mentions: mentionList(everyone, named),
			}}, nil
		})

	react := func(add bool) func(context.Context, *contract.ChatReactionInput) (*struct{}, error) {
		return func(ctx context.Context, in *contract.ChatReactionInput) (*struct{}, error) {
			caller, _ := auth.CallerFrom(ctx)
			ch, err := chatChannel(ctx, d.Queries, caller, in.ID)
			if err != nil {
				return nil, err
			}
			m, err := chatMessageIn(ctx, d.Queries, ch.ID, in.Msg)
			if err != nil {
				return nil, err
			}
			if m.DeletedAt.Valid {
				return nil, errMessageNotFound
			}
			// Taking one back needs no check: an old one can always go.
			if add && !reactionEmoji[in.Emoji] {
				return nil, errUnknownEmoji
			}
			p := store.AddChatReactionParams{MessageID: m.ID, UserID: caller.UserID, Emoji: in.Emoji}
			if add {
				err = d.Queries.AddChatReaction(ctx, p)
			} else {
				err = d.Queries.RemoveChatReaction(ctx, store.RemoveChatReactionParams(p))
			}
			if err != nil {
				return nil, err
			}
			if err := d.Queries.TouchChatMessage(ctx, m.ID); err != nil {
				return nil, err
			}
			// Shows live; never pushes, never unread.
			return nil, announceMembers(ctx, d.Queries, ch.ID)
		}
	}
	route(api, huma.Operation{
		OperationID: "addChatReaction", Method: http.MethodPut, Path: "/tenants/{tenant}/chat/channels/{id}/messages/{message}/reactions/{emoji}",
		Summary: "React to a message with one of the picker's emoji; twice is once", Tags: []string{"chat"}, DefaultStatus: http.StatusNoContent,
	}, chatAccess.Repeatable(), react(true))
	route(api, huma.Operation{
		OperationID: "removeChatReaction", Method: http.MethodDelete, Path: "/tenants/{tenant}/chat/channels/{id}/messages/{message}/reactions/{emoji}",
		Summary: "Take one's reaction back", Tags: []string{"chat"}, DefaultStatus: http.StatusNoContent,
	}, chatAccess.Repeatable(), react(false))

	route(api, huma.Operation{
		OperationID: "readChat", Method: http.MethodPost, Path: "/tenants/{tenant}/chat/channels/{id}/read",
		Summary: "Everything up to a time is read; only ever moves forward", Tags: []string{"chat"},
		DefaultStatus: http.StatusNoContent,
	}, inboxAccess.Repeatable(),
		func(ctx context.Context, in *contract.ReadChatInput) (*struct{}, error) {
			caller, _ := auth.CallerFrom(ctx)
			ch, err := chatChannel(ctx, d.Queries, caller, in.ID)
			if err != nil {
				return nil, err
			}
			at, err := time.Parse(time.RFC3339Nano, in.Body.At)
			if err != nil {
				return nil, errBadReadTime
			}
			// Capped at the database's now, not Go's: a message's time comes from the database's clock.
			sent := pgtype.Timestamptz{Time: at, Valid: true}
			if in.Body.Thread != "" {
				return nil, readThread(ctx, d.Queries, caller, ch.ID, in.Body.Thread, sent)
			}
			mark, err := d.Queries.MarkChatRead(ctx, store.MarkChatReadParams{UserID: caller.UserID, ChannelID: ch.ID, At: sent})
			if err != nil {
				return nil, err
			}
			if mark.Was.InfinityModifier == pgtype.Finite && !mark.Until.Time.After(mark.Was.Time) {
				return nil, nil
			}
			// Only the people whose messages were just read: their Seen by changed.
			authors, err := d.Queries.ChatAuthorsBetween(ctx, store.ChatAuthorsBetweenParams{
				ChannelID: ch.ID, ReaderID: caller.UserID, After: mark.Was, Until: mark.Until,
			})
			if err != nil {
				return nil, err
			}
			if err := announceChat(ctx, d.Queries, chatRead, ch.ID, authors); err != nil {
				return nil, err
			}
			// The reader's other phones: their count goes down too.
			return nil, announceChat(ctx, d.Queries, chatChanged, ch.ID, []pgtype.UUID{caller.UserID})
		})
}

// registerChatSeen: when each person first read up to a message, for its Seen by (task 109).
func registerChatSeen(api huma.API, d Deps) {
	route(api, huma.Operation{
		OperationID: "chatMessageSeen", Method: http.MethodGet, Path: "/tenants/{tenant}/chat/channels/{id}/messages/{message}/seen",
		Summary: "When each person first read up to a message; none before the log began", Tags: []string{"chat"},
	}, chatAccess,
		func(ctx context.Context, in *contract.ChatMessageInput) (*contract.ChatSeenOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			ch, err := chatChannel(ctx, d.Queries, caller, in.ID)
			if err != nil {
				return nil, err
			}
			m, err := chatMessageIn(ctx, d.Queries, ch.ID, in.Msg)
			if err != nil {
				return nil, err
			}
			scope := ch.ID
			if m.InThread {
				scope = m.ThreadRootID
			}
			rows, err := d.Queries.ChatMessageSeen(ctx, store.ChatMessageSeenParams{Scope: scope, CreatedAt: m.CreatedAt})
			if err != nil {
				return nil, err
			}
			out := &contract.ChatSeenOutput{}
			out.Body.Seen = make([]contract.ChatThreadRead, len(rows))
			for i, r := range rows {
				out.Body.Seen[i] = contract.ChatThreadRead{UserID: r.UserID.String(), At: nano(r.At)}
			}
			return out, nil
		})
}

// readThread moves the caller's mark in one thread; its repliers' Seen by changes.
func readThread(ctx context.Context, q *store.Queries, caller auth.Caller, channel pgtype.UUID, id string, at pgtype.Timestamptz) error {
	root, err := chatMessageIn(ctx, q, channel, id)
	if err != nil {
		return err
	}
	if root.InThread {
		return errMessageNotFound
	}
	mark, err := q.MarkChatThreadRead(ctx, store.MarkChatThreadReadParams{UserID: caller.UserID, RootID: root.ID, At: at})
	if err != nil {
		return err
	}
	if mark.Was.InfinityModifier == pgtype.Finite && !mark.Until.Time.After(mark.Was.Time) {
		return nil
	}
	authors, err := q.ThreadAuthorsBetween(ctx, store.ThreadAuthorsBetweenParams{
		RootID: root.ID, ReaderID: caller.UserID, After: mark.Was, Until: mark.Until,
	})
	if err != nil {
		return err
	}
	return announceChat(ctx, q, chatRead, channel, authors)
}

// registerChatTyping: "Budi is typing", passed to the channel's other members through the hub,
// never stored; a missed one is already stale.
func registerChatTyping(api huma.API, d Deps) {
	route(api, huma.Operation{
		OperationID: "chatTyping", Method: http.MethodPost, Path: "/tenants/{tenant}/chat/channels/{id}/typing",
		Summary: "The caller is typing in a channel: its other members are told, nothing is saved", Tags: []string{"chat"},
		DefaultStatus: http.StatusNoContent,
	}, chatAccess.Repeatable(),
		func(ctx context.Context, in *contract.ChatTypingInput) (*struct{}, error) {
			caller, _ := auth.CallerFrom(ctx)
			if !typingLimit.Allow(caller.UserID.String()) {
				return nil, nil
			}
			ch, err := chatChannel(ctx, d.Queries, caller, in.ID)
			if err != nil {
				return nil, err
			}
			if readOnly(ch.Kind, ch.StoreStatus, ch.Archived) {
				return nil, errChannelReadOnly
			}
			members, err := d.Queries.ListChatMembers(ctx, ch.ID)
			if err != nil {
				return nil, err
			}
			for _, m := range members {
				if m.ID == caller.UserID {
					continue
				}
				e := realtime.Event{Topic: realtime.UserTopic(m.ID.String()), Kind: chatevent.Typing, ID: ch.ID.String(), By: caller.UserID.String()}
				if err := realtime.Announce(ctx, d.Queries, e); err != nil {
					return nil, err
				}
			}
			return nil, nil
		})
}

// chatChannel is one channel, only if the caller is in it or a chat admin (not someone's Inbox).
func chatChannel(ctx context.Context, q *store.Queries, caller auth.Caller, id string) (store.GetChatChannelRow, error) {
	cid, err := uuid(id, errChannelNotFound)
	if err != nil {
		return store.GetChatChannelRow{}, err
	}
	ch, err := q.GetChatChannel(ctx, store.GetChatChannelParams{
		ID: cid, TenantID: caller.TenantID, HasChat: caller.ChatLevel != auth.None, ChatVip: caller.ChatLevel.AtLeast(auth.VIP), UserID: caller.UserID,
		ChatAdmin: caller.ChatLevel == auth.Admin,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ch, errChannelNotFound
	}
	return ch, err
}

// chatMessageIn is one message, only if it belongs to the channel.
func chatMessageIn(ctx context.Context, q *store.Queries, channel pgtype.UUID, id string) (store.GetChatMessageRow, error) {
	mid, err := uuid(id, errMessageNotFound)
	if err != nil {
		return store.GetChatMessageRow{}, err
	}
	m, err := q.GetChatMessage(ctx, store.GetChatMessageParams{ID: mid, ChannelID: channel})
	if errors.Is(err, pgx.ErrNoRows) {
		return m, errMessageNotFound
	}
	return m, err
}

// readOnly: someone's Inbox, a store no longer open, or an archived group; its history stays readable.
func readOnly(kind, storeStatus string, archived bool) bool {
	return kind == "personal" || (kind == "store" && storeStatus == "inactive") || archived
}

func data(raw []byte) map[string]any {
	var m map[string]any
	if len(raw) == 0 || json.Unmarshal(raw, &m) != nil || len(m) == 0 {
		return nil
	}
	return m
}

// readAt is how far someone has read; "" when they never opened the channel.
// replyOrThread is what thread_root_id holds: the thread's first message, or an old quote.
func replyOrThread(reply, thread pgtype.UUID) pgtype.UUID {
	if thread.Valid {
		return thread
	}
	return reply
}

func uuidString(u pgtype.UUID) string {
	if !u.Valid {
		return ""
	}
	return u.String()
}

func readAt(t pgtype.Timestamptz) string {
	if !t.Valid || t.InfinityModifier != pgtype.Finite {
		return ""
	}
	return nano(t)
}

// nano is a chat time to the microsecond: messages and read marks are compared at that precision.
func nano(t pgtype.Timestamptz) string {
	if !t.Valid {
		return ""
	}
	return t.Time.UTC().Format(time.RFC3339Nano)
}

// Live update kinds: the apps refetch the queries whose meta.live names them.
const (
	chatChanged = "chat"
	chatRead    = "chat_read"
)

// announceMembers tells everyone in a channel it changed.
func announceMembers(ctx context.Context, q *store.Queries, channel pgtype.UUID) error {
	members, err := q.ListChatMembers(ctx, channel)
	if err != nil {
		return err
	}
	return announceChat(ctx, q, chatChanged, channel, memberIDs(members))
}

func announceChat(ctx context.Context, q *store.Queries, kind string, channel pgtype.UUID, users []pgtype.UUID) error {
	for _, u := range users {
		e := realtime.Event{Topic: realtime.UserTopic(u.String()), Kind: kind, ID: channel.String()}
		if err := realtime.Announce(ctx, q, e); err != nil {
			return err
		}
	}
	return nil
}

// mentionsIn reads who body names among the channel's people, once, as it is saved (task 102):
// the box offers only them, and nobody else would see it.
func mentionsIn(body string, members []store.ListChatMembersRow) (bool, []pgtype.UUID) {
	named := []pgtype.UUID{}
	if !strings.Contains(body, "@") {
		return false, named
	}
	names := make([]string, len(members))
	for i, x := range members {
		names[i] = x.FullName
	}
	everyone, idx := domain.Mentions(body, names)
	for _, i := range idx {
		named = append(named, members[i].ID)
	}
	return everyone, named
}

func memberIDs(members []store.ListChatMembersRow) []pgtype.UUID {
	ids := make([]pgtype.UUID, len(members))
	for i, x := range members {
		ids[i] = x.ID
	}
	return ids
}

// mentionList is a message's mentions as the phone reads them: ids, and "everyone".
func mentionList(everyone bool, named []pgtype.UUID) []string {
	var out []string
	if everyone {
		out = append(out, "everyone")
	}
	for _, id := range named {
		out = append(out, id.String())
	}
	return out
}

func chatMessage(r store.ListChatMessagesRow) contract.ChatMessage {
	m := contract.ChatMessage{ID: r.ID.String(), Body: r.Body, At: nano(r.CreatedAt), EditedAt: nano(r.EditedAt),
		Mentions: mentionList(r.MentionEveryone, r.Mentioned)}
	if r.AuthorID.Valid {
		m.AuthorID, m.Author, m.Avatar = r.AuthorID.String(), r.AuthorName, r.AuthorAvatar
	}
	switch r.AuthorType {
	case "system":
		m.Event, m.Data = r.EventType.String, data(r.Metadata)
	case "assistant":
		m.Author, m.Answer = chatevent.Assistant, answerOf(r.Metadata)
	default:
		m.Via = viaOf(r.Metadata)
	}
	m.Link = linkOf(r.Metadata)
	m.Forward = forwardOf(r.Metadata)
	if r.ThreadReplies > 0 {
		m.Thread = &contract.ChatThreadSum{Replies: int(r.ThreadReplies), Last: nano(r.ThreadLast), Faces: []contract.ChatFace{}}
		_ = json.Unmarshal(r.ThreadFaces, &m.Thread.Faces)
	}
	if r.ClientKey.Valid {
		m.ClientKey = r.ClientKey.String
	}
	if r.ReplyID.Valid {
		m.ReplyTo = quoteOf(r.ReplyID, r.ReplyAuthor, r.ReplyBody, r.ReplyPhoto, r.ReplyDeleted)
	}
	if r.DeletedAt.Valid {
		m.Deleted, m.Body, m.ReplyTo, m.Link, m.Forward = true, "", nil, nil, nil
		if m.Answer != nil {
			m.Answer.Cards = nil
		}
	}
	return m
}

// quoteOf is a message as its quote shows it: a deleted one without its words.
func quoteOf(id pgtype.UUID, author, body string, photo, deleted bool) *contract.ChatQuote {
	if deleted {
		return &contract.ChatQuote{ID: id.String(), Author: author, Deleted: true}
	}
	return &contract.ChatQuote{ID: id.String(), Author: author, Body: body, Photo: photo}
}

// attachExtras puts each message's photos and reactions on it.
func attachExtras(ctx context.Context, d Deps, items []contract.ChatMessage, me pgtype.UUID) error {
	if err := attachPhotos(ctx, d, items); err != nil {
		return err
	}
	ids := make([]pgtype.UUID, 0, len(items))
	at := map[string]int{}
	for i, m := range items {
		var id pgtype.UUID
		if !m.Deleted && id.Scan(m.ID) == nil {
			ids = append(ids, id)
			at[m.ID] = i
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := d.Queries.ListChatReactions(ctx, ids)
	if err != nil {
		return err
	}
	for _, r := range rows {
		m := &items[at[r.MessageID.String()]]
		k := slices.IndexFunc(m.Reactions, func(x contract.ChatReaction) bool { return x.Emoji == r.Emoji })
		if k < 0 {
			m.Reactions = append(m.Reactions, contract.ChatReaction{Emoji: r.Emoji, Names: []string{}})
			k = len(m.Reactions) - 1
		}
		m.Reactions[k].Names = append(m.Reactions[k].Names, r.Name)
		if r.UserID == me {
			m.Reactions[k].Mine = true
		}
	}
	return nil
}

// attachPhotos puts each message's photos on it, every address signed in one batch.
func attachPhotos(ctx context.Context, d Deps, items []contract.ChatMessage) error {
	ids := make([]pgtype.UUID, 0, len(items))
	for _, m := range items {
		var id pgtype.UUID
		if !m.Deleted && id.Scan(m.ID) == nil {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	photos, err := d.Queries.ListChatPhotos(ctx, ids)
	if err != nil || len(photos) == 0 {
		return err
	}
	signPhotosInto(ctx, d.Files, items, photos)
	return nil
}

// signPhotosInto signs photos' addresses in one call; one that cannot be signed is left empty.
func signPhotosInto(ctx context.Context, s *files.Storage, items []contract.ChatMessage, photos []store.ChatMessagePhoto) {
	paths := make([]string, 0, 2*len(photos))
	for _, p := range photos {
		paths = append(paths, p.Path, p.PreviewPath)
	}
	signed := map[string]string{}
	if s != nil {
		var err error
		signed, err = s.SignReads(ctx, files.Purposes["chat_photo"].Bucket, paths, chatPhotoTTL)
		// A phone that gave up (context canceled) never sees them: not worth a warning.
		if err != nil && !errors.Is(err, files.ErrNotConfigured) && !errors.Is(err, context.Canceled) {
			slog.WarnContext(ctx, "sign chat photos", "err", err)
		}
	}
	at := map[string]int{}
	for i, m := range items {
		at[m.ID] = i
	}
	for _, p := range photos {
		if i, ok := at[p.MessageID.String()]; ok {
			items[i].Photos = append(items[i].Photos, contract.ChatPhoto{
				URL: signed[p.Path], PreviewURL: signed[p.PreviewPath], Width: int(p.Width), Height: int(p.Height),
			})
		}
	}
}
