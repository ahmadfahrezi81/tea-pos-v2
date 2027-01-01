//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

func threadReply(t *testing.T, a *testkit.API, user, app, channel, root, body, key string) contract.ChatMessage {
	t.Helper()
	resp := a.Send(t, http.MethodPost, "/tenants/tenant-a/chat/channels/"+channel+"/messages", app,
		`{"body":`+string(must(json.Marshal(body)))+`,"thread":"`+root+`"}`, []string{"Idempotency-Key: " + key}, testkit.Session(a.SignIn(t, user, app)))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("thread reply: status %d, code %q", resp.StatusCode, code(t, resp))
	}
	var m contract.ChatMessage
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		t.Fatal(err)
	}
	return m
}

// TestChatThreads: a reply in a thread stays in it; the message shows how many and who; the
// chat's unread does not move; Activity and pushes reach only the thread's people (task 079).
func TestChatThreads(t *testing.T) {
	pool := testkit.DB(t)
	giveChat(t, pool, testkit.SellerA, "member")
	giveChat(t, pool, testkit.GuestA, "member")
	giveChat(t, pool, testkit.AdminA, "admin")
	a := testkit.NewAPI(t, pool, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	_, root := post(t, a, testkit.SellerA, "seller", general, "Gula habis", "thread-root-key-0")
	threadReply(t, a, testkit.AdminA, "backoffice", general, root.ID, "Aku beli", "thread-reply-key-1")

	// The chat: only the first message, with its thread under it.
	got := messages(t, a, testkit.GuestA, "backoffice", general, "")
	if len(got) != 1 || got[0].ID != root.ID || got[0].Thread == nil || got[0].Thread.Replies != 1 ||
		len(got[0].Thread.Faces) != 1 || got[0].Thread.Faces[0].Name != "Admin A" {
		t.Fatalf("the chat: %+v", got)
	}
	// The thread: its first message, then the reply.
	resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/channels/"+general+"/threads/"+root.ID, "backoffice", testkit.Session(a.SignIn(t, testkit.GuestA, "backoffice")))
	var th contract.ChatThreadOutput
	if err := json.NewDecoder(resp.Body).Decode(&th.Body); err != nil || len(th.Body.Items) != 2 || th.Body.Items[1].Body != "Aku beli" {
		t.Fatalf("the thread: %v %+v", err, th.Body.Items)
	}
	// A reply cannot start a thread of its own.
	resp = a.Send(t, http.MethodPost, "/tenants/tenant-a/chat/channels/"+general+"/messages", "seller",
		`{"body":"x","thread":"`+th.Body.Items[1].ID+`"}`, []string{"Idempotency-Key: thread-nested-key-2"}, testkit.Session(a.SignIn(t, testkit.SellerA, "seller")))
	if code(t, resp) != "message_not_found" {
		t.Errorf("a thread in a thread: %d", resp.StatusCode)
	}

	// The chat's unread counts the first message only, not the reply.
	for _, c := range chatChannels(t, a, testkit.GuestA, "backoffice") {
		if c.ID == general && c.Unread != 1 {
			t.Errorf("Guest A's unread: %d, want 1", c.Unread)
		}
	}
	// Activity: Seller A (wrote the first message) sees the reply; Guest A (not in it) does not.
	seen := func(user, app string) bool {
		for _, x := range activity(t, a, user, app).Body.Items {
			if x.Body == "Aku beli" {
				return x.ThreadRoot == root.ID
			}
		}
		return false
	}
	if !seen(testkit.SellerA, "seller") {
		t.Error("Seller A does not see the reply in Activity")
	}
	if seen(testkit.GuestA, "backoffice") {
		t.Error("Guest A sees a thread they are not in")
	}
	// Pushes: only the thread's people, never its author.
	execT(t, pool, `INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth, app) VALUES
		($1, 'https://push.test/seller', 'k', 'a', 'seller'), ($2, 'https://push.test/guest', 'k', 'a', 'backoffice'), ($3, 'https://push.test/admin', 'k', 'a', 'backoffice')`,
		testkit.SellerA, testkit.GuestA, testkit.AdminA)
	q := store.New(pool)
	var ch, rid, author pgtype.UUID
	_ = ch.Scan(general)
	_ = rid.Scan(root.ID)
	_ = author.Scan(testkit.AdminA)
	targets, err := q.ChatPushTargets(context.Background(), store.ChatPushTargetsParams{ChannelID: ch, RootID: rid, AuthorID: author})
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) != 1 || targets[0].Endpoint != "https://push.test/seller" {
		t.Errorf("pushed to %+v, want Seller A only", targets)
	}

	// Deleting the reply changes the first message too: live updates bring its count again.
	var before, after time.Time
	if err := pool.QueryRow(context.Background(), `SELECT changed_at FROM chat_messages WHERE id = $1`, root.ID).Scan(&before); err != nil {
		t.Fatal(err)
	}
	resp = a.Request(t, http.MethodDelete, "/tenants/tenant-a/chat/channels/"+general+"/messages/"+th.Body.Items[1].ID, "backoffice", testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice")))
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete the reply: %d", resp.StatusCode)
	}
	if err := pool.QueryRow(context.Background(), `SELECT changed_at FROM chat_messages WHERE id = $1`, root.ID).Scan(&after); err != nil {
		t.Fatal(err)
	}
	got = messages(t, a, testkit.GuestA, "backoffice", general, "")
	if !after.After(before) || len(got) != 1 || got[0].Thread != nil {
		t.Errorf("after the delete: changed %v, %+v", after.After(before), got)
	}

	// In a thread is also named in it: a reply naming Guest A, or any reply under a first message
	// tagged @everyone (System's weather and pay cards), reaches them and counts as unread (task 102).
	_, other := post(t, a, testkit.SellerA, "seller", general, "Es habis", "thread-root-key-4")
	_, all := post(t, a, testkit.SellerA, "seller", general, "@everyone Stok", "thread-root-key-5")
	unread := activityUnread(t, a, testkit.GuestA)
	threadReply(t, a, testkit.AdminA, "backoffice", general, other.ID, "@Guest A cek ya", "thread-reply-key-3")
	threadReply(t, a, testkit.AdminA, "backoffice", general, all.ID, "Sudah dicek", "thread-reply-key-6")
	threadReply(t, a, testkit.AdminA, "backoffice", general, other.ID, "Oke", "thread-reply-key-7")
	reached := map[string]bool{}
	for _, x := range activity(t, a, testkit.GuestA, "backoffice").Body.Items {
		reached[x.Body] = true
	}
	if !reached["@Guest A cek ya"] || !reached["Sudah dicek"] || !reached["Oke"] {
		t.Errorf("Guest A's Activity: %v", reached)
	}
	if n := activityUnread(t, a, testkit.GuestA); n != unread+3 {
		t.Errorf("Guest A's Activity unread: %d, want %d", n, unread+3)
	}
	// Pushes the same: the @everyone thread reaches Guest A and Seller A, not its author.
	_ = rid.Scan(all.ID)
	targets, err = q.ChatPushTargets(context.Background(), store.ChatPushTargetsParams{ChannelID: ch, RootID: rid, AuthorID: author})
	if err != nil {
		t.Fatal(err)
	}
	pushed := map[string]bool{}
	for _, x := range targets {
		pushed[x.Endpoint] = true
	}
	if len(pushed) != 2 || !pushed["https://push.test/guest"] || !pushed["https://push.test/seller"] {
		t.Errorf("the @everyone thread pushed to %v", pushed)
	}
}

// TestChatInfoDeletedThread: once a thread's first message is deleted, its thread cannot be opened,
// so the chat's info no longer shows its replies' photos or shares (2026-12-07).
func TestChatInfoDeletedThread(t *testing.T) {
	pool := testkit.DB(t)
	giveChat(t, pool, testkit.SellerA, "member")
	giveChat(t, pool, testkit.AdminA, "admin")
	a := testkit.NewAPI(t, pool, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	_, root := post(t, a, testkit.SellerA, "seller", general, "Jeruk", "info-thread-root-0")
	reply := threadReply(t, a, testkit.AdminA, "backoffice", general, root.ID, "Foto", "info-thread-reply-1")
	execT(t, pool, `INSERT INTO chat_message_photos (message_id, position, path, preview_path, width, height)
		VALUES ($1, 0, 'p.webp', 'p-s.webp', 10, 10)`, reply.ID)
	execT(t, pool, `UPDATE chat_messages SET metadata = '{"link":{"kind":"day"}}' WHERE id = $1`, reply.ID)

	q := store.New(pool)
	var ch pgtype.UUID
	_ = ch.Scan(general)
	shown := func() (int, int) {
		photos, err := q.ListChannelPhotos(context.Background(), store.ListChannelPhotosParams{ChannelID: ch, Lim: 60})
		if err != nil {
			t.Fatal(err)
		}
		shared, err := q.ListChannelShared(context.Background(), store.ListChannelSharedParams{ChannelID: ch, Lim: 50})
		if err != nil {
			t.Fatal(err)
		}
		return len(photos), len(shared)
	}
	if p, sh := shown(); p != 1 || sh != 1 {
		t.Fatalf("before the delete: %d photos, %d shared, want 1 and 1", p, sh)
	}
	resp := a.Request(t, http.MethodDelete, "/tenants/tenant-a/chat/channels/"+general+"/messages/"+root.ID, "seller", testkit.Session(a.SignIn(t, testkit.SellerA, "seller")))
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete the first message: %d", resp.StatusCode)
	}
	if p, sh := shown(); p != 0 || sh != 0 {
		t.Errorf("after the delete: %d photos, %d shared, want none", p, sh)
	}
}

// TestChatThreadReads: a thread has its own read marks, for a reply's Seen by (task 105): the
// author has read their own reply, opening the thread moves the reader's mark, the chat's stays.
func TestChatThreadReads(t *testing.T) {
	pool := testkit.DB(t)
	giveChat(t, pool, testkit.SellerA, "member")
	giveChat(t, pool, testkit.GuestA, "member")
	giveChat(t, pool, testkit.AdminA, "admin")
	a := testkit.NewAPI(t, pool, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	_, root := post(t, a, testkit.SellerA, "seller", general, "Gula habis", "thread-read-root-0")
	reply := threadReply(t, a, testkit.AdminA, "backoffice", general, root.ID, "Aku beli", "thread-read-reply-1")

	reads := func() map[string]string {
		t.Helper()
		resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/channels/"+general+"/threads/"+root.ID, "backoffice", testkit.Session(a.SignIn(t, testkit.GuestA, "backoffice")))
		var th contract.ChatThreadOutput
		if err := json.NewDecoder(resp.Body).Decode(&th.Body); err != nil {
			t.Fatal(err)
		}
		out := map[string]string{}
		for _, r := range th.Body.Reads {
			out[r.UserID] = r.At
		}
		return out
	}
	read := func(user, app, thread, at string) int {
		t.Helper()
		body := `{"at":"` + at + `","thread":"` + thread + `"}`
		resp := a.Send(t, http.MethodPost, "/tenants/tenant-a/chat/channels/"+general+"/read", app, body, nil, testkit.Session(a.SignIn(t, user, app)))
		return resp.StatusCode
	}

	// Only the author has read the reply.
	if got := reads(); len(got) != 1 || got[testkit.AdminA] != reply.At {
		t.Fatalf("before anyone opened it: %v", got)
	}
	// Guest A opens the thread: their mark reaches the reply; the chat's unread does not move.
	if s := read(testkit.GuestA, "backoffice", root.ID, reply.At); s != http.StatusNoContent {
		t.Fatalf("read the thread: %d", s)
	}
	if got := reads(); got[testkit.GuestA] != reply.At {
		t.Errorf("Guest A's thread mark: %v", got)
	}
	for _, c := range chatChannels(t, a, testkit.GuestA, "backoffice") {
		if c.ID == general && c.Unread != 1 {
			t.Errorf("Guest A's chat unread: %d, want 1", c.Unread)
		}
	}
	// A mark only moves forward.
	if read(testkit.GuestA, "backoffice", root.ID, root.At); reads()[testkit.GuestA] != reply.At {
		t.Error("an older time moved the mark back")
	}
	// A reply is not a thread of its own.
	if s := read(testkit.GuestA, "backoffice", reply.ID, reply.At); s != http.StatusNotFound {
		t.Errorf("a reply as a thread: %d", s)
	}
}

// Seen by's time is when a mark first reached a message, not where it is now (task 109).
func TestChatSeenFirstTime(t *testing.T) {
	pool := testkit.DB(t)
	giveChat(t, pool, testkit.SellerA, "member")
	giveChat(t, pool, testkit.GuestA, "member")
	a := testkit.NewAPI(t, pool, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	_, first := post(t, a, testkit.SellerA, "seller", general, "Pagi", "seen-first-0")
	_, second := post(t, a, testkit.SellerA, "seller", general, "Siang", "seen-second-1")
	guest := testkit.Session(a.SignIn(t, testkit.GuestA, "backoffice"))

	seen := func(msg string) map[string]string {
		t.Helper()
		var out contract.ChatSeenOutput
		decode(t, a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/channels/"+general+"/messages/"+msg+"/seen", "backoffice", guest), &out.Body)
		m := map[string]string{}
		for _, s := range out.Body.Seen {
			m[s.UserID] = s.At
		}
		return m
	}
	read := func(at string) {
		t.Helper()
		resp := a.Send(t, http.MethodPost, "/tenants/tenant-a/chat/channels/"+general+"/read", "backoffice", `{"at":"`+at+`"}`, nil, guest)
		if resp.StatusCode != http.StatusNoContent {
			t.Fatalf("read: %d", resp.StatusCode)
		}
	}

	if got := seen(first.ID); got[testkit.GuestA] != "" || got[testkit.SellerA] == "" {
		t.Fatalf("before reading: only the author has a time: %v", got)
	}
	read(first.At)
	once := seen(first.ID)[testkit.GuestA]
	if once == "" {
		t.Fatal("no time after reading")
	}
	if got := seen(second.ID); got[testkit.GuestA] != "" {
		t.Errorf("the second message seen too early: %v", got)
	}
	read(second.At)
	if got := seen(first.ID)[testkit.GuestA]; got != once {
		t.Errorf("first message's time moved: %s, was %s", got, once)
	}
	if got := seen(second.ID)[testkit.GuestA]; got == "" {
		t.Error("second message not seen after reading it")
	}
}

// A read time ahead of the database's clock is capped at its now: a later message stays unread (task 112).
func TestChatReadFutureCapped(t *testing.T) {
	pool := testkit.DB(t)
	giveChat(t, pool, testkit.SellerA, "member")
	giveChat(t, pool, testkit.GuestA, "member")
	a := testkit.NewAPI(t, pool, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	post(t, a, testkit.SellerA, "seller", general, "Pagi", "future-cap-0")
	resp := a.Send(t, http.MethodPost, "/tenants/tenant-a/chat/channels/"+general+"/read", "backoffice", `{"at":"2099-01-01T00:00:00Z"}`, nil, testkit.Session(a.SignIn(t, testkit.GuestA, "backoffice")))
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("read: %d", resp.StatusCode)
	}
	post(t, a, testkit.SellerA, "seller", general, "Siang", "future-cap-1")
	for _, c := range chatChannels(t, a, testkit.GuestA, "backoffice") {
		if c.ID == general && c.Unread != 1 {
			t.Errorf("Guest A's unread after a future read: %d, want 1", c.Unread)
		}
	}
}

func replyQuoting(t *testing.T, a *testkit.API, user, app, channel, root, quoted, body string) (m contract.ChatMessage, status int) {
	t.Helper()
	in, _ := json.Marshal(map[string]string{"body": body, "thread": root, "replyTo": quoted})
	resp := a.Send(t, http.MethodPost, "/tenants/tenant-a/chat/channels/"+channel+"/messages", app,
		string(in), []string{"Idempotency-Key: " + randomKey()}, testkit.Session(a.SignIn(t, user, app)))
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
			t.Fatal(err)
		}
	}
	return m, resp.StatusCode
}

// TestChatThreadQuote: a reply in a thread shows the message it answers, only one of the same
// thread, and one deleted since without its words (task 166).
func TestChatThreadQuote(t *testing.T) {
	pool := testkit.DB(t)
	giveChat(t, pool, testkit.SellerA, "member")
	giveChat(t, pool, testkit.AdminA, "admin")
	a := testkit.NewAPI(t, pool, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	_, root := post(t, a, testkit.SellerA, "seller", general, "was it busy?", randomKey())
	_, other := post(t, a, testkit.SellerA, "seller", general, "something else", randomKey())
	first := threadReply(t, a, testkit.SellerA, "seller", general, root.ID, "at noon I mean", randomKey())

	sent, status := replyQuoting(t, a, testkit.AdminA, "backoffice", general, root.ID, first.ID, "yes, very")
	if q := sent.ReplyTo; status != http.StatusOK || q == nil || q.ID != first.ID || q.Author != "Seller A" || q.Body != "at noon I mean" {
		t.Fatalf("sent: %d %+v", status, sent.ReplyTo)
	}
	if _, status := replyQuoting(t, a, testkit.AdminA, "backoffice", general, root.ID, root.ID, "the first one"); status != http.StatusOK {
		t.Errorf("quoting the first message: %d", status)
	}
	if _, status := replyQuoting(t, a, testkit.AdminA, "backoffice", general, root.ID, other.ID, "no"); status != http.StatusNotFound {
		t.Errorf("quoting a message outside the thread: %d", status)
	}
	quote := func() *contract.ChatQuote {
		t.Helper()
		// A reply's id opens its thread too.
		resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/channels/"+general+"/threads/"+first.ID, "seller", testkit.Session(a.SignIn(t, testkit.SellerA, "seller")))
		defer resp.Body.Close()
		var thread struct{ Items []contract.ChatMessage }
		if err := json.NewDecoder(resp.Body).Decode(&thread); err != nil {
			t.Fatal(err)
		}
		for _, m := range thread.Items {
			if m.ID == sent.ID {
				return m.ReplyTo
			}
		}
		t.Fatal("the reply is not in its thread")
		return nil
	}
	if q := quote(); q == nil || q.Body != "at noon I mean" || q.Deleted {
		t.Errorf("in the thread: %+v", q)
	}
	if _, err := pool.Exec(t.Context(), `UPDATE chat_messages SET deleted_at = now() WHERE id = $1`, first.ID); err != nil {
		t.Fatal(err)
	}
	if q := quote(); q == nil || q.Body != "" || !q.Deleted {
		t.Errorf("deleted since: %+v", q)
	}
}
