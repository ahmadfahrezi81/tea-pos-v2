package contract

import "github.com/ahmadfahrezi81/tea-pos-v2/api/internal/page"

type ChatChannelsOutput struct {
	Body struct {
		Channels []ChatChannel `json:"channels" nullable:"false" doc:"The caller's channels, the newest message first"`
		// Assistant: the caller's own chat with the Assistant; absent where it is off for them.
		Assistant *AssistantRow `json:"assistant,omitempty"`
	}
}

// AssistantRow is the Assistant on the Chats list.
type AssistantRow struct {
	Unread int `json:"unread" doc:"Answers since the caller last read; stops at 100"`
}

type ChatChannel struct {
	ID   string `json:"id" format:"uuid"`
	Kind string `json:"kind" enum:"general,store,group,admin,personal"`
	// A store's name, or a group's; the others show a translated label from the kind.
	Name     string       `json:"name,omitempty"`
	ReadOnly bool         `json:"readOnly" doc:"Nobody posts: Inbox, or a store no longer open"`
	LastAt   string       `json:"lastAt,omitempty" format:"date-time"`
	Last     *ChatPreview `json:"last,omitempty"`
	Unread   int          `json:"unread" doc:"Stops at 100: show 99+"`
	// Mine: the caller is in it, or follows it; a chat admin's other channels are listed too
	// (Other channels), without a badge.
	Mine      bool `json:"mine" doc:"In it or following: its badge and pushes count"`
	Following bool `json:"following,omitempty" doc:"A chat admin following a channel they are not in"`
	Archived  bool `json:"archived,omitempty" doc:"An archived group: read only, its history kept"`
}

// ChatFace is someone who replied in a thread, as a small photo under its message.
type ChatFace struct {
	Name   string `json:"name"`
	Avatar string `json:"avatar,omitempty"`
	// Assistant: its own face.
	Assistant bool `json:"assistant,omitempty"`
}

// ChatPreview is a channel's last message, one line on the list.
type ChatPreview struct {
	Mine    bool           `json:"mine"`
	Author  string         `json:"author,omitempty"`
	Body    string         `json:"body,omitempty"`
	Event   string         `json:"event,omitempty" doc:"A system message's kind, written in the reader's language"`
	Data    map[string]any `json:"data,omitempty" doc:"A system message's numbers"`
	Deleted bool           `json:"deleted,omitempty"`
	Forward bool           `json:"forward,omitempty" doc:"A forwarded message: the line says so when it has no text"`
}

type ChatChannelInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
}

type ChatChannelOutput struct {
	Body struct {
		ChatChannel
		Members  []ChatMember `json:"members" nullable:"false" doc:"Everyone in it, with how far each has read: Seen by"`
		Messages int          `json:"messages" doc:"How many messages it has, for its info"`
		// Cleared by the owner: a phone hides what it saved from before this (task 078).
		ClearedAt string `json:"clearedAt,omitempty" format:"date-time"`
	}
}

// ChatMediaOutput is a chat's info below its members: its photos and what was shared there.
type ChatMediaOutput struct {
	Body struct {
		Photos []ChatPhoto   `json:"photos" nullable:"false" doc:"Newest first"`
		Shared []ChatMessage `json:"shared" nullable:"false" doc:"Messages carrying a screen, newest first"`
	}
}

type ChatMember struct {
	ID     string `json:"id" format:"uuid"`
	Name   string `json:"name"`
	Avatar string `json:"avatar,omitempty"`
	ReadAt string `json:"readAt,omitempty" format:"date-time" doc:"Read everything up to here; absent: never opened"`
	Admin  bool   `json:"admin,omitempty" doc:"A chat admin (the owner, or chat level admin): deletes anyone's message"`
	VIP    bool   `json:"vip,omitempty" doc:"A VIP or an admin: the VIP badge"`
	// Follower: a chat admin following the channel, told of it but not one of its members.
	Follower bool `json:"follower,omitempty"`
}

type ChatMessagesInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	page.Input
}

type ChatMessagesOutput struct {
	// Newest first; with since, only what came after it, oldest first.
	Body page.Output[ChatMessage]
}

type ChatMessage struct {
	ID       string         `json:"id" format:"uuid"`
	AuthorID string         `json:"authorId,omitempty" format:"uuid" doc:"Absent on a system message"`
	Author   string         `json:"author,omitempty"`
	Avatar   string         `json:"avatar,omitempty"`
	Event    string         `json:"event,omitempty" doc:"A system message's kind, written in the reader's language"`
	Data     map[string]any `json:"data,omitempty"`
	Body     string         `json:"body"`
	Mentions []string       `json:"mentions,omitempty" doc:"Who it names (task 102): user ids, and \"everyone\""`
	// The phone's Idempotency-Key, so it swaps its own copy for this one.
	ClientKey string         `json:"clientKey,omitempty"`
	EditedAt  string         `json:"editedAt,omitempty" format:"date-time"`
	Deleted   bool           `json:"deleted,omitempty"`
	At        string         `json:"at" format:"date-time"`
	Photos    []ChatPhoto    `json:"photos,omitempty"`
	ReplyTo   *ChatQuote     `json:"replyTo,omitempty" doc:"The message this one answers, quoted above it"`
	Reactions []ChatReaction `json:"reactions,omitempty" doc:"Each emoji used, in the order first used"`
	Link      *ChatLink      `json:"link,omitempty" doc:"What it points at: a card that opens it, or a plain chip"`
	Thread    *ChatThreadSum `json:"thread,omitempty" doc:"Its thread, when it has replies"`
	Forward   *ChatForward   `json:"forward,omitempty" doc:"A message forwarded here: a copy of it as it was (task 089)"`
	Answer    *ChatAnswer    `json:"answer,omitempty" doc:"Set when the Assistant wrote it, for whoever tagged it (task 152)"`
	Via       string         `json:"via,omitempty" enum:"assistant" doc:"Written for its author by the Assistant: shows via Assistant beside the name (task 134)"`
}

// ChatAnswer is the Assistant's part of its message in a thread: whom it answers, and the cards only
// that person can save.
type ChatAnswer struct {
	To     string     `json:"to" format:"uuid"`
	ToName string     `json:"toName"`
	Cards  []ChatCard `json:"cards,omitempty"`
	Turn   string     `json:"turn,omitempty" format:"uuid" doc:"What a thumb rates; only for whoever asked"`
	Rating string     `json:"rating,omitempty" enum:"good,bad" doc:"What they thought of it"`
}

// ChatCard is one of its cards; what it cost and anyone's pay are left out for someone without the Office.
type ChatCard struct {
	ID string `json:"id" format:"uuid"`
	AssistantCard
}

// ChatForward is the card of a forwarded message: what it said when forwarded, and where it is.
type ChatForward struct {
	ChannelID   string         `json:"channelId" format:"uuid"`
	ChannelKind string         `json:"channelKind" enum:"general,store,group,admin,personal"`
	ChannelName string         `json:"channelName,omitempty"`
	MessageID   string         `json:"messageId" format:"uuid"`
	Root        string         `json:"root,omitempty" format:"uuid" doc:"Its thread's first message, when it was a reply in one"`
	Author      string         `json:"author,omitempty" doc:"Absent on a system message"`
	Avatar      string         `json:"avatar,omitempty"`
	Event       string         `json:"event,omitempty"`
	Data        map[string]any `json:"data,omitempty"`
	Body        string         `json:"body"`
	At          string         `json:"at" format:"date-time"`
	Photo       *ChatPhoto     `json:"photo,omitempty" doc:"Its first photo"`
	Link        *ChatLink      `json:"link,omitempty"`
	Open        bool           `json:"open,omitempty" doc:"The reader is in its chat and may open it there"`
	Linked      bool           `json:"linked,omitempty" doc:"A pasted link to the message (task 108), not a forward"`
}

// ChatThreadSum is what a message shows of its thread (task 079): the repliers, how many, when.
type ChatThreadSum struct {
	Replies int        `json:"replies"`
	Last    string     `json:"last" format:"date-time"`
	Faces   []ChatFace `json:"faces" nullable:"false"`
}

// ChatLink is a shared screen (Step 75). With Open, the reader may open it and the card's
// details are filled; without, the phone shows a plain chip.
type ChatLink struct {
	Kind    string `json:"kind" enum:"day,pay_period,payout,whats_new,waiting,supply,permissions,balance_check"`
	ID      string `json:"id" doc:"A day's or a payout's id, a pay period's first day, a version"`
	Open    bool   `json:"open,omitempty"`
	Store   string `json:"store,omitempty"`
	StoreID string `json:"storeId,omitempty" format:"uuid"`
	Date    string `json:"date,omitempty" format:"date"`
	Cups    *int64 `json:"cups,omitempty"`
	Person  string `json:"person,omitempty"`
	UserID  string `json:"userId,omitempty" format:"uuid"`
	Start   string `json:"start,omitempty" format:"date"`
	End     string `json:"end,omitempty" format:"date"`
	Total   *int64 `json:"total,omitempty"`
	People  *int64 `json:"people,omitempty"`
	// The screen itself, in short (task 078: "a copy of the real screen"): only the kind's own
	// one is set, and only for a reader who may open it.
	Day     *DayPreview     `json:"day,omitempty"`
	Period  *PeriodPreview  `json:"period,omitempty"`
	Payslip *PayslipPreview `json:"payslip,omitempty"`
	Waiting *WaitingPreview `json:"waiting,omitempty"`
	// What's new: that version's lines, per app (each app shows its own).
	Notes []ReleaseNote `json:"notes,omitempty"`
}

// DayPreview is the top of a store's day screen.
type DayPreview struct {
	Date     string          `json:"date" format:"date"`
	Store    string          `json:"store"`
	Closed   bool            `json:"closed"`
	OpenedBy string          `json:"openedBy,omitempty"`
	OpenedAt string          `json:"openedAt,omitempty" format:"date-time"`
	Sales    int64           `json:"sales"`
	Orders   int64           `json:"orders"`
	Cups     int64           `json:"cups"`
	Expenses int64           `json:"expenses"`
	Expected int64           `json:"expected" doc:"Opening + sales - expenses"`
	Counted  *int64          `json:"counted,omitempty" doc:"Closed days only"`
	Sellers  []PreviewPerson `json:"sellers" nullable:"false"`
}

// PreviewPerson is one line of a preview's list: who, and their number.
type PreviewPerson struct {
	UserID string `json:"userId,omitempty" format:"uuid" doc:"On a pay period: opens their payslip"`
	Name   string `json:"name"`
	Avatar string `json:"avatar,omitempty"`
	Value  int64  `json:"value" doc:"Cups on a day, money on a pay period"`
	Status string `json:"status,omitempty" enum:"paid,pending,skipped"`
}

// PeriodPreview is the Pay tab at a period.
type PeriodPreview struct {
	Start    string          `json:"start" format:"date"`
	End      string          `json:"end" format:"date"`
	ToPay    int64           `json:"toPay"`
	Paid     int64           `json:"paid"`
	ToReview int             `json:"toReview"`
	People   []PreviewPerson `json:"people" nullable:"false"`
	More     int             `json:"more,omitempty" doc:"People left out of the list"`
}

// WaitingPreview is what is still to approve, each person with their money.
type WaitingPreview struct {
	Count  int             `json:"count" doc:"Commissions and claims"`
	Amount int64           `json:"amount"`
	People []PreviewPerson `json:"people" nullable:"false"`
	More   int             `json:"more,omitempty" doc:"People left out of the list"`
}

// PayslipPreview is the top of a payslip.
type PayslipPreview struct {
	Person  string `json:"person"`
	Start   string `json:"start" format:"date"`
	End     string `json:"end" format:"date"`
	Status  string `json:"status" enum:"paid,pending,skipped"`
	Orders  int64  `json:"orders"`
	Cups    int64  `json:"cups"`
	Total   int64  `json:"total"`
	PaidAt  string `json:"paidAt,omitempty" format:"date-time"`
	PaidBy  string `json:"paidBy,omitempty"`
	Receipt string `json:"receipt,omitempty" doc:"The transfer screenshot"`
}

// ReleaseNote is one app's lines of a What's new version.
type ReleaseNote struct {
	Apps  []string            `json:"apps" nullable:"false"`
	Lines map[string][]string `json:"lines"`
}

// ChatLinkInput is a screen shared into a chat.
type ChatLinkInput struct {
	Kind string `json:"kind" enum:"day,pay_period,payout"`
	ID   string `json:"id" maxLength:"100"`
}

// ChatReaction is one emoji on a message: who used it, and whether the caller did.
type ChatReaction struct {
	Emoji string   `json:"emoji"`
	Mine  bool     `json:"mine,omitempty"`
	Names []string `json:"names" nullable:"false"`
}

// ChatQuote is the message a reply answers, as its quote shows it.
type ChatQuote struct {
	ID      string `json:"id" format:"uuid"`
	Author  string `json:"author,omitempty"`
	Body    string `json:"body,omitempty"`
	Photo   bool   `json:"photo,omitempty" doc:"It had photos: the quote says Photo when there is no text"`
	Deleted bool   `json:"deleted,omitempty"`
}

// ChatPhoto is one of a message's photos: signed addresses that work for a few hours.
type ChatPhoto struct {
	URL        string `json:"url"`
	PreviewURL string `json:"previewUrl"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
}

// ChatPhotoInput is a photo the phone has uploaded (purpose chat_photo), in both sizes.
type ChatPhotoInput struct {
	Path        string `json:"path" maxLength:"300"`
	PreviewPath string `json:"previewPath" maxLength:"300"`
	Width       int    `json:"width" minimum:"1" maximum:"4096"`
	Height      int    `json:"height" minimum:"1" maximum:"4096"`
}

type PostChatMessageInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Key    string `header:"Idempotency-Key"`
	Body   struct {
		Body    string            `json:"body" maxLength:"4000" doc:"May be empty with photos"`
		Photos  []ChatPhotoInput  `json:"photos,omitempty" maxItems:"4"`
		ReplyTo string            `json:"replyTo,omitempty" format:"uuid" doc:"With thread: the message of that thread it answers, quoted above it (task 166). Alone: old phones' quoted reply in the chat"`
		Thread  string            `json:"thread,omitempty" format:"uuid" doc:"A reply in this message's thread: it stays there, not in the chat (task 079)."`
		Link    *ChatLinkInput    `json:"link,omitempty" doc:"A backoffice screen shared here; the text may then be empty"`
		Forward *ChatForwardInput `json:"forward,omitempty" doc:"A message forwarded here, from a chat the sender reads; the text may then be empty (task 089)"`
		// The sender dropped the pasted link's preview (task 124): the link stays text.
		NoPreview bool `json:"noPreview,omitempty" doc:"A pasted message link stays text, without its card"`
	}
}

// ChatPreviewInput is a pasted message link, for its preview above the message box (task 124).
type ChatPreviewInput struct {
	Tenant string `path:"tenant"`
	Link   string `query:"link" maxLength:"500" doc:"A message's link, as Copy link writes it"`
}

type ChatPreviewOutput struct {
	Body ChatForward
}

// ChatForwardInput is the message to forward and its chat.
type ChatForwardInput struct {
	Channel string `json:"channel" format:"uuid"`
	Message string `json:"message" format:"uuid"`
}

type ChatMessageInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Msg    string `path:"message" format:"uuid"`
}

type ChatActivityInput struct {
	Tenant string `path:"tenant"`
	Filter string `query:"filter" enum:"all,unread,mentions,replies,reactions,system" default:"all" doc:"One kind only, as Slack's chips"`
	page.Input
}

type ChatActivityOutput struct {
	Body struct {
		page.Output[ChatActivity]
		Unread int `json:"unread" doc:"How many are unread, stops at 100: the Activity switch's count"`
	}
}

// ChatActivity is one message from someone else in the caller's channels (Activity).
type ChatActivity struct {
	ChatMessage
	ChannelID   string               `json:"channelId" format:"uuid"`
	ChannelKind string               `json:"channelKind" enum:"general,store,group,admin,personal"`
	ChannelName string               `json:"channelName,omitempty"`
	Unread      bool                 `json:"unread"`
	ToMe        bool                 `json:"toMe,omitempty" doc:"A reply to one of the caller's messages"`
	MentionsMe  bool                 `json:"mentionsMe,omitempty" doc:"@ the caller's name, or @everyone"`
	ThreadRoot  string               `json:"threadRoot,omitempty" format:"uuid" doc:"A reply in a thread: the thread's first message, to open"`
	Reacted     *ChatActivityReacted `json:"reacted,omitempty" doc:"Others reacted to the caller's message: this row is that message, at the latest reaction"`
}

type ChatActivityReacted struct {
	Names  []string `json:"names" nullable:"false"`
	Emojis []string `json:"emojis" nullable:"false"`
}

type ChatSearchInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Q      string `query:"q" minLength:"2" maxLength:"100" doc:"The words, as typed; case does not matter"`
	page.Input
}

// ChatSearchHit is one message a chat's search found.
type ChatSearchHit struct {
	ID           string `json:"id" format:"uuid"`
	AuthorName   string `json:"authorName"`
	AuthorAvatar string `json:"authorAvatar"`
	Body         string `json:"body"`
	At           string `json:"at" format:"date-time"`
}

type ChatSearchOutput struct {
	// Newest first.
	Body page.Output[ChatSearchHit]
}

type ChatThreadInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Msg    string `path:"message" format:"uuid"`
}

type ChatThreadOutput struct {
	Body struct {
		Items []ChatMessage    `json:"items" nullable:"false" doc:"The thread's first message, then its replies, oldest first"`
		Reads []ChatThreadRead `json:"reads" nullable:"false" doc:"How far each person has read the thread's replies, for their Seen by"`
	}
}

type ChatThreadRead struct {
	UserID string `json:"userId" format:"uuid"`
	At     string `json:"at" format:"date-time" doc:"Read the thread's replies up to here"`
}

type ChatSeenOutput struct {
	Body struct {
		Seen []ChatThreadRead `json:"seen" nullable:"false" doc:"When each person first read up to the message (task 109)"`
	}
}

type ChatMessageOutput struct {
	Body ChatMessage
}

type ReadChatInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Body   struct {
		At     string `json:"at" format:"date-time" doc:"Everything up to this message's time is read; only ever moves forward"`
		Thread string `json:"thread,omitempty" format:"uuid" doc:"A thread's first message: marks how far its replies are read, not the chat (task 105)"`
	}
}

type ChatTypingInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
}

type ChatReactionInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Msg    string `path:"message" format:"uuid"`
	// One of the emoji the picker offers (packages/chat/emoji/short.json, task 110).
	Emoji string `path:"emoji" maxLength:"32"`
}

type EditChatMessageInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Msg    string `path:"message" format:"uuid"`
	Body   struct {
		Body string `json:"body" maxLength:"4000"`
	}
}

type ChatGroupBody struct {
	Name    string   `json:"name" minLength:"1" maxLength:"60"`
	Members []string `json:"members" maxItems:"500" doc:"Everyone in it; the tenant's active people only"`
}

type CreateChatGroupInput struct {
	Tenant string `path:"tenant"`
	Body   ChatGroupBody
}

type UpdateChatGroupInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Body   struct {
		Name     *string `json:"name,omitempty" required:"false" minLength:"1" maxLength:"60"`
		Archived *bool   `json:"archived,omitempty" required:"false" doc:"Archived: read only, its history kept"`
	}
}

type SetChatGroupMembersInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Body   struct {
		Members []string `json:"members" maxItems:"500" doc:"Everyone in it, the whole list"`
	}
}

type ChatGroupOutput struct {
	Body struct {
		ID string `json:"id" format:"uuid"`
	}
}

type ChatPeopleOutput struct {
	Body struct {
		People []ChatPerson `json:"people" nullable:"false" doc:"Everyone with a chat level: who a group can be made of"`
	}
}

type ChatPerson struct {
	ID     string `json:"id" format:"uuid"`
	Name   string `json:"name"`
	Avatar string `json:"avatar,omitempty"`
	// In: already in the group asked about (?group=).
	In bool `json:"in,omitempty"`
}

type ChatPeopleInput struct {
	Tenant string `path:"tenant"`
	Group  string `query:"group" required:"false" format:"uuid" doc:"Mark who is in this group"`
}

// UserChatGroups is UAC's Group chats: every group, and whether the person is in it.
type UserChatGroupsOutput struct {
	Body struct {
		Groups []UserChatGroup `json:"groups" nullable:"false"`
	}
}

type UserChatGroup struct {
	ID       string `json:"id" format:"uuid"`
	Name     string `json:"name"`
	Archived bool   `json:"archived,omitempty"`
	Member   bool   `json:"member"`
}

type SetUserChatGroupsInput struct {
	Tenant string `path:"tenant"`
	UserID string `path:"userId" format:"uuid"`
	Body   struct {
		Groups []string `json:"groups" maxItems:"500" doc:"Every group the person is in, the whole list"`
	}
}
