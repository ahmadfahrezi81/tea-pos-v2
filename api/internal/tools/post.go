package tools

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
)

type PostInput struct {
	Channel string    `json:"channel,omitempty" jsonschema:"the chat's name: General, VIP, a store's name or a group's name. Empty when tagged in a thread: that thread"`
	ReplyTo string    `json:"replyTo,omitempty" jsonschema:"to answer one message in its thread, with it quoted: its id from chats, or its link when they pasted one"`
	Outside bool      `json:"outside,omitempty" jsonschema:"only when tagged in a thread and they ask for the chat itself, outside the thread"`
	Message string    `json:"message,omitempty" jsonschema:"the text, as the person would write it, in their language; at most 4000 characters"`
	Tag     []string  `json:"tag,omitempty" jsonschema:"people to tag, by name; each must be in that chat. Never everyone"`
	Card    *PostCard `json:"card,omitempty" jsonschema:"a card that opens a day, a pay period or a payout"`
	ChangeIn
}

type PostCard struct {
	Kind   string `json:"kind" jsonschema:"day, pay_period or payout"`
	Store  string `json:"store,omitempty" jsonschema:"day: the store"`
	Person string `json:"person,omitempty" jsonschema:"payout: whose"`
	When   string `json:"when,omitempty" jsonschema:"day: one date (today by default); pay_period and payout: a date inside the period, or this_pay_period / last_pay_period (this one by default)"`
}

type PostOutput struct {
	Preview string   `json:"preview" jsonschema:"pass to confirm, unchanged, only after the person says yes"`
	Expires string   `json:"expires"`
	Channel string   `json:"channel"`
	Thread  string   `json:"thread,omitempty" jsonschema:"it goes in the thread of this message, not in the chat itself"`
	Text    string   `json:"text" jsonschema:"exactly what will be posted, under the person's own name"`
	Tagged  []string `json:"tagged" jsonschema:"who gets tagged and a push"`
	Card    string   `json:"card,omitempty"`
	Note    string   `json:"note,omitempty"`
	// Replaces: as in ChangeOutput.
	Replaces string `json:"replaces,omitempty"`
	Ask      string `json:"ask"`
}

var postTool = define(Tool{
	Name: "post",
	Description: "Prepares a chat message from the person, under their own name, marked via Assistant: the chat by name, " +
		"the text, people to tag (each must be in that chat) and optionally a card for a day, a pay period or a payout. " +
		"It can answer one message in its thread (replyTo); when you were tagged in a thread, it goes in that thread by itself. " +
		"Saves nothing: it returns a preview (the chat, the exact text, who is tagged) to show the person; " +
		"only after they say yes, call confirm with the preview.",
	Access: auth.App("chat", auth.Member),
	Routes: []string{"listChatChannels", "getChatChannel", "listChatThread"},
	// A card's.
	OfficeRoutes: []string{"listDays", "getPayPeriodAt"},
	Saves:        "postChatMessage",
}, func(ctx context.Context, s *Session, in PostInput) (PostOutput, error) {
	text := strings.TrimSpace(in.Message)
	if text == "" && in.Card == nil {
		return PostOutput{}, errors.New("say what to post: a message, a card, or both")
	}
	if in.Card != nil && !s.Office() {
		return PostOutput{}, errors.New("they have no access to that screen, so it can't be posted: post the words alone")
	}
	ch, root, answers, err := s.postPlace(ctx, in)
	if err != nil {
		return PostOutput{}, err
	}
	var one contract.ChatChannelOutput
	if err := s.get(ctx, "/chat/channels/"+url.PathEscape(ch.ID), nil, &one.Body); err != nil {
		return PostOutput{}, err
	}
	var members []contract.ChatMember
	for _, m := range one.Body.Members {
		if !m.Follower {
			members = append(members, m)
		}
	}
	name := s.channelName(ch)
	// Tags as chat writes them: @Full Name, at the start, unless the text names them already.
	var tags []string
	for _, who := range in.Tag {
		m, err := s.memberCalled(who, members, name)
		if err != nil {
			return PostOutput{}, err
		}
		if tag := "@" + m.Name; !strings.Contains(text, tag) && !slices.Contains(tags, tag) {
			tags = append(tags, tag)
		}
	}
	// Answering someone's message tags them, as Reply in the app does.
	if in.ReplyTo != "" && len(in.Tag) == 0 && answers.By != s.Name && slices.Contains(namesOf(members), answers.By) &&
		!strings.Contains(text, "@"+answers.By) {
		tags = append(tags, "@"+answers.By)
	}
	body := strings.TrimSpace(strings.Join(append(tags, text), " "))
	if len(body) > 4000 {
		return PostOutput{}, fmt.Errorf("the text is %d characters; at most 4000", len(body))
	}
	everyone, idx := domain.Mentions(body, namesOf(members))
	// One by one is still everyone (they themselves aside); in a small chat it is just the people in it.
	if everyone || len(idx) > 3 && len(idx) >= len(members)-1 {
		return PostOutput{}, errors.New("never tag everyone: post it without tags and say so, or tag only people they named")
	}
	out := PostOutput{Channel: name, Text: body, Tagged: []string{}, Replaces: in.replaces()}
	for _, i := range idx {
		out.Tagged = append(out.Tagged, members[i].Name)
	}
	if n := len(out.Tagged) - len(uniq(out.Tagged)); n > 0 {
		out.Note = "Two people in this chat share a name: both are tagged."
	}
	p := domain.NewPostPreview(s.UserID, s.Tenant, time.Now())
	p.Channel, p.Body, p.Thread = ch.ID, body, root
	if root != "" {
		if answers.ID != root {
			p.Quote = answers.ID
		}
		out.Thread = shortened(answers.By+": "+strings.Join(strings.Fields(domain.PlainMarks(answers.Text)), " "), 80)
	}
	if in.Card != nil {
		if p.CardKind, p.CardID, out.Card, err = s.card(ctx, *in.Card); err != nil {
			return PostOutput{}, err
		}
	}
	if out.Preview, err = p.Sign(s.SigningKey); err != nil {
		return PostOutput{}, err
	}
	out.Expires = wibTime(p.Expires) + " WIB"
	out.Ask = "Show the person the chat, the exact text and who is tagged, and ask. Call confirm with this preview only after they say yes; it ends at " + out.Expires + "."
	return out, nil
})

// confirmPost sends a post preview through the chat's own route: push, tags and live updates as any message.
func confirmPost(ctx context.Context, s *Session, token, key string) (ConfirmOutput, error) {
	p, err := domain.ReadPostPreview(token, s.SigningKey, time.Now())
	if err != nil {
		return ConfirmOutput{}, err
	}
	if p.User != s.UserID || p.Tenant != s.Tenant {
		return ConfirmOutput{}, errSomeoneElses
	}
	body := map[string]any{"body": p.Body}
	if p.Thread != "" {
		body["thread"] = p.Thread
	}
	if p.Quote != "" {
		body["replyTo"] = p.Quote
	}
	if p.CardKind != "" {
		body["link"] = map[string]string{"kind": p.CardKind, "id": p.CardID}
	}
	var msg contract.ChatMessage
	replayed, err := s.post(ctx, "/chat/channels/"+url.PathEscape(p.Channel)+"/messages", body, key, &msg)
	if err != nil {
		return ConfirmOutput{}, err
	}
	var ch contract.ChatChannelOutput
	posted := "the chat"
	if s.get(ctx, "/chat/channels/"+url.PathEscape(p.Channel), nil, &ch.Body) == nil {
		posted = s.channelName(ch.Body.ChatChannel)
	}
	return ConfirmOutput{Saved: !replayed, AlreadySaved: replayed, Posted: posted, Tagged: len(msg.Mentions)}, nil
}

// messageLink is a message's address in the apps, as Copy link writes it: its chat and its id.
var messageLink = regexp.MustCompile(`/chats/([0-9a-f-]{36})(?:/thread/[0-9a-f-]{36})?\?m=([0-9a-f-]{36})`)

// postPlace is where a post goes: the chat and, in a thread, its first message and the one it answers.
func (s *Session) postPlace(ctx context.Context, in PostInput) (ch contract.ChatChannel, root string, answers ChatMessage, err error) {
	msg, inChat := in.ReplyTo, ""
	if m := messageLink.FindStringSubmatch(in.ReplyTo); m != nil {
		inChat, msg = m[1], m[2]
	}
	switch {
	case inChat != "":
		ch, err = s.channelByID(ctx, inChat)
	case in.Channel != "":
		ch, err = s.channel(ctx, in.Channel)
	case s.Thread.Root != "":
		ch, err = s.channelByID(ctx, s.Thread.Channel)
	default:
		err = errors.New("say which chat")
	}
	if err != nil {
		return ch, "", answers, err
	}
	if ch.ReadOnly {
		return ch, "", answers, fmt.Errorf("%s is read only: nobody posts there", s.channelName(ch))
	}
	if msg == "" {
		if s.Thread.Root == "" || in.Outside || ch.ID != s.Thread.Channel {
			return ch, "", answers, nil
		}
		msg = s.Thread.Root
	}
	if msg, err = id(msg, "chats, or the message's link"); err != nil {
		return ch, "", answers, err
	}
	var t contract.ChatThreadOutput
	if err := s.get(ctx, "/chat/channels/"+ch.ID+"/threads/"+msg, nil, &t.Body); err != nil {
		return ch, "", answers, err
	}
	i := slices.IndexFunc(t.Body.Items, func(m contract.ChatMessage) bool { return m.ID == msg })
	if i < 0 || t.Body.Items[i].Deleted || t.Body.Items[0].Deleted {
		return ch, "", answers, errors.New("that message was deleted: nobody can answer it")
	}
	return ch, t.Body.Items[0].ID, s.chatMessageOut(t.Body.Items[i]), nil
}

// channelByID is a chat of theirs by its id.
func (s *Session) channelByID(ctx context.Context, id string) (contract.ChatChannel, error) {
	var one contract.ChatChannelOutput
	err := s.get(ctx, "/chat/channels/"+url.PathEscape(id), nil, &one.Body)
	return one.Body.ChatChannel, err
}

// channelNames are the names a chat answers to: its own, or its kind's in both languages.
func (s *Session) channelNames(ch contract.ChatChannel) []string {
	switch ch.Kind {
	case "general":
		return []string{"General", "Umum"}
	case "admin":
		return []string{"VIP"}
	case "personal":
		return []string{"Inbox"}
	}
	return []string{ch.Name}
}

// channelName is how the person sees the chat's name, in their language.
func (s *Session) channelName(ch contract.ChatChannel) string {
	names := s.channelNames(ch)
	if s.Language == "id" && len(names) > 1 {
		return names[1]
	}
	return names[0]
}

// channel is the one chat the person can see that answers to name.
func (s *Session) channel(ctx context.Context, name string) (contract.ChatChannel, error) {
	var list contract.ChatChannelsOutput
	if err := s.get(ctx, "/chat/channels", nil, &list.Body); err != nil {
		return contract.ChatChannel{}, err
	}
	type named struct {
		name string
		ch   contract.ChatChannel
	}
	var all []named
	for _, ch := range list.Body.Channels {
		for _, n := range s.channelNames(ch) {
			all = append(all, named{n, ch})
		}
	}
	found := matches(name, all, func(x named) string { return x.name })
	var chats []contract.ChatChannel
	for _, f := range found {
		if !slices.ContainsFunc(chats, func(c contract.ChatChannel) bool { return c.ID == f.ch.ID }) {
			chats = append(chats, f.ch)
		}
	}
	switch len(chats) {
	case 0:
		var names []string
		for _, ch := range list.Body.Channels {
			if !ch.ReadOnly {
				names = append(names, s.channelName(ch))
			}
		}
		return contract.ChatChannel{}, fmt.Errorf("no chat called %q; there are: %s", name, strings.Join(names, ", "))
	case 1:
	default:
		names := make([]string, len(chats))
		for i, ch := range chats {
			names[i] = s.channelName(ch)
		}
		return contract.ChatChannel{}, fmt.Errorf("%q matches more than one chat: %s. Ask which one", name, strings.Join(names, ", "))
	}
	return chats[0], nil
}

// memberCalled is the member a name means; two with the very same full name are one tag (both get it).
func (s *Session) memberCalled(who string, members []contract.ChatMember, chat string) (contract.ChatMember, error) {
	name := func(m contract.ChatMember) string { return m.Name }
	found := matches(who, members, name)
	if s.tagged(who) == nil && len(found) > 1 && len(uniq(namesOf(found))) == 1 {
		return found[0], nil
	}
	return matchPerson(s, who, members, name, func(m contract.ChatMember) string { return m.ID }, "person in "+chat)
}

// card is what a card opens: its kind, its id as chat links take it, and how the preview says it, in
// the person's language: the phone shows it as it is.
func (s *Session) card(ctx context.Context, c PostCard) (kind, id, label string, err error) {
	switch c.Kind {
	case "day":
		st, err := s.store(c.Store)
		if err != nil {
			return "", "", "", err
		}
		from, to, err := s.dates(c.When)
		if err != nil {
			return "", "", "", err
		}
		if from != to {
			return "", "", "", errors.New("a day's card takes one date")
		}
		id, err := s.dayID(ctx, st.ID, from)
		if err != nil {
			return "", "", "", err
		}
		if id == "" {
			return "", "", "", fmt.Errorf("%s did not open on %s", st.Name, from)
		}
		return "day", id, s.say("the day: ", "hari: ") + st.Name + ", " + from, nil
	case "pay_period", "payout":
		when := c.When
		if when == "" {
			when = "this_pay_period"
		}
		from, _, err := s.dates(when)
		if err != nil {
			return "", "", "", err
		}
		var p contract.PayPeriodAtOutput
		if err := s.get(ctx, "/pay/periods/"+url.PathEscape(from), nil, &p.Body); err != nil {
			return "", "", "", err
		}
		period := p.Body.Start + s.say(" to ", " sampai ") + p.Body.End
		if c.Kind == "pay_period" {
			return "pay_period", p.Body.Start, s.say("the pay period ", "periode gaji ") + period, nil
		}
		one, err := matchPerson(s, c.Person, p.Body.People, payoutName, payoutUser, "person in this period")
		if err != nil {
			return "", "", "", err
		}
		return "payout", one.ID, s.say(one.Name+"'s payout, ", "gaji "+one.Name+", ") + period, nil
	}
	return "", "", "", errors.New("card kind: day, pay_period or payout")
}

// say is en, or id for someone whose app is in Indonesian.
func (s *Session) say(en, id string) string {
	if s.Language == "id" {
		return id
	}
	return en
}

func namesOf(members []contract.ChatMember) []string {
	out := make([]string, len(members))
	for i, m := range members {
		out[i] = m.Name
	}
	return out
}

func uniq(names []string) []string {
	out := slices.Clone(names)
	slices.Sort(out)
	return slices.Compact(out)
}
