package handler

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/files"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

// forwardCopy is what a forwarded message keeps of the original (task 089), in its metadata: a
// copy, so a later edit or delete of the original does not change it.
type forwardCopy struct {
	Channel string          `json:"channel"`
	Kind    string          `json:"kind"`
	Name    string          `json:"name,omitempty"`
	Message string          `json:"message"`
	Root    string          `json:"root,omitempty"`
	Author  string          `json:"author,omitempty"`
	Avatar  string          `json:"avatar,omitempty"`
	Event   string          `json:"event,omitempty"`
	Data    map[string]any  `json:"data,omitempty"`
	Body    string          `json:"body"`
	At      string          `json:"at"`
	Photo   string          `json:"photo,omitempty"`
	Width   int             `json:"width,omitempty"`
	Height  int             `json:"height,omitempty"`
	Link    *chatevent.Link `json:"link,omitempty"`
	Linked  bool            `json:"linked,omitempty"` // a pasted link, not a forward
}

// forwardFrom copies a message the caller may read, from a chat they may read; never a deleted one.
func forwardFrom(ctx context.Context, q *store.Queries, caller auth.Caller, in *contract.ChatForwardInput) (*forwardCopy, error) {
	ch, err := chatChannel(ctx, q, caller, in.Channel)
	if err != nil {
		return nil, errMessageNotFound
	}
	id, err := uuid(in.Message, errMessageNotFound)
	if err != nil {
		return nil, err
	}
	r, err := q.ForwardSource(ctx, store.ForwardSourceParams{ID: id, ChannelID: ch.ID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errMessageNotFound
	}
	if err != nil {
		return nil, err
	}
	c := &forwardCopy{
		Channel: ch.ID.String(), Kind: ch.Kind, Name: ch.Name, Message: r.ID.String(),
		Body: r.Body, At: nano(r.CreatedAt), Photo: r.Photo, Width: int(r.PhotoWidth), Height: int(r.PhotoHeight),
	}
	if r.InThread && r.ThreadRootID.Valid {
		c.Root = r.ThreadRootID.String()
	}
	if r.AuthorType == "system" {
		c.Event, c.Data = r.EventType, data(r.Metadata)
		delete(c.Data, "link")
	} else {
		c.Author, c.Avatar = r.AuthorName, r.AuthorAvatar
	}
	if r.AuthorType == "assistant" {
		c.Author = chatevent.Assistant
	}
	var meta struct {
		Link *chatevent.Link `json:"link"`
	}
	if json.Unmarshal(r.Metadata, &meta) == nil && meta.Link != nil && meta.Link.Kind != "" {
		c.Link = meta.Link
	}
	return c, nil
}

// messageMetadata is a person's message's metadata: a shared screen, a forwarded message, and who
// wrote it for them (via: "assistant", only from Go's own context mark, never from the phone).
func messageMetadata(link *chatevent.Link, fw *forwardCopy, via string) ([]byte, error) {
	m := map[string]any{}
	if via != "" {
		m["via"] = via
	}
	if link != nil {
		m["link"] = link
	}
	if fw != nil {
		m["forward"] = fw
	}
	return json.Marshal(m)
}

// viaOf is who wrote a message for its author, as saved.
func viaOf(raw []byte) string {
	var m struct {
		Via string `json:"via"`
	}
	if len(raw) == 0 || json.Unmarshal(raw, &m) != nil {
		return ""
	}
	return m.Via
}

// forwardOf is a message's forward as saved; its photo still a path, its link unresolved.
func forwardOf(raw []byte) *contract.ChatForward {
	var m struct {
		Forward *forwardCopy `json:"forward"`
	}
	if len(raw) == 0 || json.Unmarshal(raw, &m) != nil || m.Forward == nil {
		return nil
	}
	c := m.Forward
	// The old Developer channel, now Inbox (task 138).
	if c.Kind == "owner" {
		c.Kind = "personal"
	}
	f := &contract.ChatForward{
		ChannelID: c.Channel, ChannelKind: c.Kind, ChannelName: c.Name, MessageID: c.Message, Root: c.Root,
		Author: c.Author, Avatar: c.Avatar, Event: c.Event, Data: c.Data, Body: c.Body, At: c.At, Linked: c.Linked,
	}
	if c.Photo != "" {
		f.Photo = &contract.ChatPhoto{URL: c.Photo, PreviewURL: c.Photo, Width: c.Width, Height: c.Height}
	}
	if c.Link != nil {
		f.Link = &contract.ChatLink{Kind: c.Link.Kind, ID: c.Link.ID}
	}
	return f
}

// fillForwards finishes each forward for this reader: its photo signed, its screen resolved for who
// may see it, and open only for someone in its chat.
func fillForwards(ctx context.Context, fs *files.Storage, q *store.Queries, caller auth.Caller, items []contract.ChatMessage) error {
	var fws []*contract.ChatForward
	for _, m := range items {
		if m.Forward != nil {
			fws = append(fws, m.Forward)
		}
	}
	if len(fws) == 0 {
		return nil
	}
	open := map[string]bool{}
	var paths []string
	links := make([]contract.ChatMessage, len(fws))
	for i, f := range fws {
		if _, seen := open[f.ChannelID]; !seen {
			_, err := chatChannel(ctx, q, caller, f.ChannelID)
			open[f.ChannelID] = err == nil
		}
		if f.Photo != nil {
			paths = append(paths, f.Photo.PreviewURL)
		}
		links[i].Link = f.Link
	}
	signed := map[string]string{}
	if fs != nil && len(paths) > 0 {
		if s, err := fs.SignReads(ctx, files.Purposes["chat_photo"].Bucket, paths, chatPhotoTTL); err == nil {
			signed = s
		}
	}
	if err := resolveLinks(ctx, fs, q, caller, links); err != nil {
		return err
	}
	for i, f := range fws {
		f.Open = open[f.ChannelID]
		if f.Photo != nil {
			url := signed[f.Photo.PreviewURL]
			f.Photo.URL, f.Photo.PreviewURL = url, url
		}
		f.Link = links[i].Link
	}
	return nil
}

// messageLink is a message's own address in any of the apps: /<tenant>/chats/<chat>[/thread/<root>]?m=<message>.
var messageLink = regexp.MustCompile(`https?://[^\s/]+/[a-z0-9-]+/chats/([0-9a-f-]{36})(?:/thread/[0-9a-f-]{36})?\?m=([0-9a-f-]{36})`)

// messageLinkIn finds the first message link in a text: the link as written and the message it names.
func messageLinkIn(body string) (string, contract.ChatForwardInput, bool) {
	if !strings.Contains(body, "?m=") {
		return "", contract.ChatForwardInput{}, false
	}
	m := messageLink.FindStringSubmatch(body)
	if m == nil {
		return "", contract.ChatForwardInput{}, false
	}
	return m[0], contract.ChatForwardInput{Channel: m[1], Message: m[2]}, true
}
