//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

func react(t *testing.T, a *testkit.API, method, user, channel, message, emoji string) *http.Response {
	t.Helper()
	return a.Send(t, method, "/tenants/tenant-a/chat/channels/"+channel+"/messages/"+message+"/reactions/"+url.PathEscape(emoji),
		"seller", "", nil, testkit.Session(a.SignIn(t, user, "seller")))
}

func TestChatReactions(t *testing.T) {
	db := testkit.DB(t)
	giveChat(t, db, testkit.SellerA, "member")
	giveChat(t, db, testkit.GuestA, "member")
	a := testkit.NewAPI(t, db, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	_, m := post(t, a, testkit.SellerA, "seller", general, "Gelas habis", "key-00000001")

	for range 2 {
		if resp := react(t, a, http.MethodPut, testkit.GuestA, general, m.ID, "❤️"); resp.StatusCode != http.StatusNoContent {
			t.Fatalf("react: %d", resp.StatusCode)
		}
	}
	react(t, a, http.MethodPut, testkit.SellerA, general, m.ID, "❤️")
	got := messages(t, a, testkit.SellerA, "seller", general, "")
	if r := got[0].Reactions; len(r) != 1 || r[0].Emoji != "❤️" || len(r[0].Names) != 2 || !r[0].Mine {
		t.Fatalf("reactions: %+v", r)
	}
	// A reaction brings the message back to a phone catching up.
	if since := messages(t, a, testkit.GuestA, "seller", general, "?since="+m.At); len(since) != 1 {
		t.Fatalf("since: %+v", since)
	}
	react(t, a, http.MethodDelete, testkit.GuestA, general, m.ID, "❤️")
	if r := messages(t, a, testkit.GuestA, "seller", general, "")[0].Reactions; len(r) != 1 || len(r[0].Names) != 1 || r[0].Mine {
		t.Fatalf("after taking back: %+v", r)
	}
	// Any of the picker's emoji (task 110), not only the old six; one it does not offer is refused.
	if resp := react(t, a, http.MethodPut, testkit.GuestA, general, m.ID, "🔥"); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("one of the picker's: %d", resp.StatusCode)
	}
	if resp := react(t, a, http.MethodPut, testkit.GuestA, general, m.ID, "🚗"); resp.StatusCode != http.StatusUnprocessableEntity || code(t, resp) != "unknown_emoji" {
		t.Fatalf("not one of the picker's: %d", resp.StatusCode)
	}
	// Not in the channel: as if it did not exist.
	admin := channelOf(t, a, testkit.SellerA, "seller", "personal", "")
	if resp := react(t, a, http.MethodPut, testkit.GuestA, admin, m.ID, "👍"); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("someone else's inbox: %d", resp.StatusCode)
	}
}

func TestChatEdit(t *testing.T) {
	db := testkit.DB(t)
	giveChat(t, db, testkit.SellerA, "member")
	giveChat(t, db, testkit.GuestA, "member")
	a := testkit.NewAPI(t, db, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	_, m := post(t, a, testkit.SellerA, "seller", general, "Gelas habis", "key-00000001")
	edit := func(user, body string) *http.Response {
		return a.Send(t, http.MethodPatch, "/tenants/tenant-a/chat/channels/"+general+"/messages/"+m.ID, "seller",
			`{"body":"`+body+`"}`, nil, testkit.Session(a.SignIn(t, user, "seller")))
	}
	if resp := edit(testkit.GuestA, "mine now"); resp.StatusCode != http.StatusForbidden || code(t, resp) != "not_author" {
		t.Fatalf("someone else's: %d", resp.StatusCode)
	}
	if resp := edit(testkit.SellerA, "Gelas habis, 2 dus"); resp.StatusCode != http.StatusOK {
		t.Fatalf("edit: %d", resp.StatusCode)
	}
	got := messages(t, a, testkit.GuestA, "seller", general, "")[0]
	if got.Body != "Gelas habis, 2 dus" || got.EditedAt == "" {
		t.Fatalf("edited: %+v", got)
	}
	if _, err := db.Exec(context.Background(), `UPDATE chat_messages SET created_at = now() - interval '16 minutes' WHERE id = $1`, m.ID); err != nil {
		t.Fatal(err)
	}
	if resp := edit(testkit.SellerA, "too late"); resp.StatusCode != http.StatusUnprocessableEntity || code(t, resp) != "edit_closed" {
		t.Fatalf("after 15 minutes: %d", resp.StatusCode)
	}
}

func TestChatMentionInActivity(t *testing.T) {
	db := testkit.DB(t)
	giveChat(t, db, testkit.SellerA, "member")
	giveChat(t, db, testkit.GuestA, "member")
	a := testkit.NewAPI(t, db, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	post(t, a, testkit.SellerA, "seller", general, "@Guest A tolong kirim", "key-00000001")
	post(t, a, testkit.SellerA, "seller", general, "tanpa nama", "key-00000002")
	items := activity(t, a, testkit.GuestA, "seller").Body.Items
	if len(items) != 2 || items[0].MentionsMe || !items[1].MentionsMe {
		t.Fatalf("activity: %+v", items)
	}
}

// One app per phone: Tea-POS and Tea-Office both subscribed on one phone, the push goes only to
// the one used last.
func TestChatPushOneAppPerPhone(t *testing.T) {
	db := testkit.DB(t)
	giveChat(t, db, testkit.SellerA, "member")
	giveChat(t, db, testkit.AdminA, "member")
	a := testkit.NewAPI(t, db, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	a.SignIn(t, testkit.AdminA, "seller")
	a.SignIn(t, testkit.AdminA, "backoffice")
	ctx := context.Background()
	for _, s := range [][2]string{{"seller", "https://push.example/pos"}, {"backoffice", "https://push.example/office"}} {
		if _, err := db.Exec(ctx, `INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth, user_agent, app) VALUES ($1, $2, 'k', 'a', 'iPhone', $3)`,
			testkit.AdminA, s[1], s[0]); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(ctx, `UPDATE sessions SET last_seen_at = now() - interval '1 hour' WHERE user_id = $1 AND app = 'seller'`, testkit.AdminA); err != nil {
		t.Fatal(err)
	}
	_, m := post(t, a, testkit.SellerA, "seller", general, "hi", "key-00000001")
	var ch, author pgtype.UUID
	_ = ch.Scan(general)
	_ = author.Scan(testkit.SellerA)
	var at pgtype.Timestamptz
	if err := db.QueryRow(ctx, `SELECT created_at FROM chat_messages WHERE id = $1`, m.ID).Scan(&at); err != nil {
		t.Fatal(err)
	}
	targets, err := store.New(db).ChatPushTargets(ctx, store.ChatPushTargetsParams{ChannelID: ch, AuthorID: author, At: at})
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) != 1 || targets[0].Endpoint != "https://push.example/office" {
		t.Fatalf("targets: %+v", targets)
	}
}

// A phone rings only while its person may use its app and is signed in to it (task 139); an admin
// sees which on the person's page.
func TestChatPushFollowsAccess(t *testing.T) {
	db := testkit.DB(t)
	giveChat(t, db, testkit.SellerA, "member")
	giveChat(t, db, testkit.AdminA, "admin")
	giveChat(t, db, testkit.GuestA, "member")
	a := testkit.NewAPI(t, db, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	q, ctx := store.New(db), context.Background()
	var ch pgtype.UUID
	_ = ch.Scan(general)
	rings := func(endpoint string) bool {
		t.Helper()
		targets, err := q.ChatPushTargets(ctx, store.ChatPushTargetsParams{ChannelID: ch, At: pgtype.Timestamptz{Time: time.Now(), Valid: true}})
		if err != nil {
			t.Fatal(err)
		}
		return slices.ContainsFunc(targets, func(x store.ChatPushTargetsRow) bool { return x.Endpoint == endpoint })
	}
	want := func(what, endpoint string, on bool) {
		t.Helper()
		if rings(endpoint) != on {
			t.Errorf("%s: rings %v, want %v", what, !on, on)
		}
	}
	phone := func(user, app, endpoint string) *http.Cookie {
		t.Helper()
		c := testkit.Session(a.SignIn(t, user, app))
		if resp := a.Send(t, http.MethodPut, "/push/subscription", app, `{"endpoint":"`+endpoint+`","p256dh":"k","auth":"a"}`, nil, c); resp.StatusCode != http.StatusNoContent {
			t.Fatalf("subscribe: %d %s", resp.StatusCode, code(t, resp))
		}
		return c
	}
	const pos, office, guests = "https://push.example/pos", "https://push.example/office", "https://push.example/guest"
	admin := phone(testkit.AdminA, "backoffice", office)
	person := func(user string) []contract.UacPush {
		t.Helper()
		resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/uac/people/"+user, "backoffice", admin)
		var out contract.UacPerson
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		return out.Push
	}
	if p := person(testkit.SellerA); len(p) != 1 || p[0].App != "seller" || p[0].On {
		t.Errorf("before turning them on: %+v", p)
	}
	phone(testkit.SellerA, "seller", pos)
	phone(testkit.GuestA, "backoffice", guests)
	want("signed in", pos, true)
	want("a guest", guests, true)
	if p := person(testkit.SellerA); len(p) != 1 || !p[0].On || p[0].SeenAt == nil {
		t.Errorf("turned on: %+v", p)
	}

	// Turned off by an admin (task 144): quiet, still after signing in again, until turned on; the
	// other person's phone rings on.
	key := 0
	turn := func(by *http.Cookie, user string, off bool) *http.Response {
		t.Helper()
		key++
		return a.Send(t, http.MethodPut, "/tenants/tenant-a/uac/people/"+user+"/push/seller", "backoffice",
			fmt.Sprintf(`{"off":%v}`, off), []string{fmt.Sprintf("Idempotency-Key: push-off-%d", key)}, by)
	}
	told := func(c *http.Cookie) bool {
		t.Helper()
		var me contract.Me
		if err := json.NewDecoder(a.Request(t, http.MethodGet, "/me", "seller", c).Body).Decode(&me); err != nil {
			t.Fatal(err)
		}
		return me.Tenants[0].PushOff
	}
	for range 2 {
		if resp := turn(admin, testkit.SellerA, true); resp.StatusCode != http.StatusNoContent {
			t.Fatalf("turn off: %d %s", resp.StatusCode, code(t, resp))
		}
	}
	want("turned off", pos, false)
	want("turned off for someone else", guests, true)
	again := phone(testkit.SellerA, "seller", pos)
	want("turned off, signed in again", pos, false)
	if p := person(testkit.SellerA); !p[0].On || !p[0].Off || !told(again) {
		t.Errorf("turned off, as they and the admin see it: %+v, %v", p, told(again))
	}
	if resp := turn(testkit.Session(a.SignIn(t, testkit.GuestA, "backoffice")), testkit.SellerA, false); resp.StatusCode != http.StatusForbidden {
		t.Errorf("a guest turns it on: %d", resp.StatusCode)
	}
	turn(admin, testkit.SellerA, false)
	want("turned on again", pos, true)
	if told(again) {
		t.Error("turned on again, but they are told it is off")
	}

	// Backoffice access removed, chat kept: quiet; given back: rings again.
	execT(t, db, `UPDATE user_tenant_assignments SET levels_set = true WHERE user_id = $1`, testkit.GuestA)
	execT(t, db, `DELETE FROM user_app_access WHERE user_id = $1 AND app <> 'chat'`, testkit.GuestA)
	want("every app taken away", guests, false)
	execT(t, db, `INSERT INTO user_app_access (tenant_id, user_id, app, access) VALUES ($1, $2, 'backoffice', 'guest')`, tenantA, testkit.GuestA)
	want("given back", guests, true)

	// Nobody's levels set: users.role speaks, as signing in does.
	execT(t, db, `UPDATE user_tenant_assignments SET levels_set = false WHERE user_id = $1`, testkit.SellerA)
	execT(t, db, `DELETE FROM user_app_access WHERE user_id = $1 AND app <> 'chat'`, testkit.SellerA)
	want("only users.role", pos, true)

	// The owner needs no level row.
	execT(t, db, `DELETE FROM user_app_access WHERE user_id = $1`, testkit.AdminA)
	execT(t, db, `UPDATE user_tenant_assignments SET levels_set = true WHERE user_id = $1`, testkit.AdminA)
	want("an admin with nothing", office, false)
	execT(t, db, `UPDATE tenants SET owner_id = $1 WHERE id = $2`, testkit.AdminA, tenantA)
	want("the owner", office, true)

	// A session that ran out, though its row is still there.
	execT(t, db, `UPDATE sessions SET expires_at = now() - interval '1 minute' WHERE user_id = $1`, testkit.SellerA)
	want("session ran out", pos, false)
	if p := person(testkit.SellerA); len(p) != 1 || p[0].On {
		t.Errorf("session ran out, on their page: %+v", p)
	}
	execT(t, db, `UPDATE sessions SET expires_at = now() + interval '1 day' WHERE user_id = $1`, testkit.SellerA)

	// Saved by an older build, no session known: any live one of theirs in that app will do.
	execT(t, db, `UPDATE push_subscriptions SET session_id = NULL WHERE endpoint = $1`, pos)
	want("no session known", pos, true)

	// Signed out: the subscription goes with its session, though another phone stays signed in.
	seller := phone(testkit.SellerA, "seller", pos)
	if resp := a.Send(t, http.MethodPost, "/auth/logout", "seller", "", nil, seller); resp.StatusCode >= 300 {
		t.Fatalf("sign out: %d", resp.StatusCode)
	}
	want("signed out", pos, false)
	if n := count(t, db, `SELECT count(*) FROM push_subscriptions WHERE endpoint = $1`, pos); n != 0 {
		t.Errorf("%d subscriptions left after signing out", n)
	}

	// Signed out by an admin.
	phone(testkit.SellerA, "seller", pos)
	want("signed in again", pos, true)
	if resp := a.Send(t, http.MethodPost, "/tenants/tenant-a/uac/people/"+testkit.SellerA+"/logout", "backoffice", "", []string{"Idempotency-Key: push-logout-1"}, admin); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("logout by an admin: %d", resp.StatusCode)
	}
	want("signed out by an admin", pos, false)
}

// TestChatSearch: a chat's search finds its own messages holding the words, newest first, with %
// taken literally; deleted ones and other chats stay out; too short a search is refused.
func TestChatSearch(t *testing.T) {
	db := testkit.DB(t)
	giveChat(t, db, testkit.SellerA, "member")
	a := testkit.NewAPI(t, db, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	_, first := post(t, a, testkit.SellerA, "seller", general, "Es batu habis", "search-00000001")
	post(t, a, testkit.SellerA, "seller", general, "Gelas habis", "search-00000002")
	_, third := post(t, a, testkit.SellerA, "seller", general, "beli ES BATU 2 kantong, diskon 10%", "search-00000003")
	_, gone := post(t, a, testkit.SellerA, "seller", general, "es batu lagi", "search-00000004")
	if _, err := db.Exec(t.Context(), `UPDATE chat_messages SET deleted_at = now() WHERE id = $1`, gone.ID); err != nil {
		t.Fatal(err)
	}
	seller := testkit.Session(a.SignIn(t, testkit.SellerA, "seller"))
	search := func(q string) (int, []contract.ChatSearchHit) {
		resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/channels/"+general+"/search?q="+q, "seller", seller)
		defer resp.Body.Close()
		var out contract.ChatSearchOutput
		if resp.StatusCode == http.StatusOK {
			if err := json.NewDecoder(resp.Body).Decode(&out.Body); err != nil {
				t.Fatal(err)
			}
		}
		return resp.StatusCode, out.Body.Items
	}
	if s, hits := search("es%20batu"); s != 200 || len(hits) != 2 || hits[0].ID != third.ID || hits[1].ID != first.ID || hits[0].AuthorName != "Seller A" {
		t.Errorf("es batu: %d %+v", s, hits)
	}
	if s, hits := search("10%25"); s != 200 || len(hits) != 1 || hits[0].ID != third.ID {
		t.Errorf("10%%: %d %+v", s, hits)
	}
	if s, hits := search("%25%25"); s != 200 || len(hits) != 0 {
		t.Errorf("%%%% matched: %d %+v", s, hits)
	}
	if s, _ := search("e"); s != 400 {
		t.Errorf("one letter: %d", s)
	}
	if s, hits := search("%20e%20"); s != 200 || len(hits) != 0 {
		t.Errorf("one letter in spaces: %d %+v", s, hits)
	}
}

func TestChatActivityFilters(t *testing.T) {
	db := testkit.DB(t)
	giveChat(t, db, testkit.SellerA, "member")
	giveChat(t, db, testkit.GuestA, "member")
	giveChat(t, db, testkit.AdminA, "admin")
	a := testkit.NewAPI(t, db, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	_, msg := post(t, a, testkit.SellerA, "seller", general, "Gelas habis", "filter-00000001")
	root := msg.ID
	_, answer := reply(t, a, testkit.GuestA, "seller", general, "Dikirim jam 9", root, "filter-00000002")
	_, mention := post(t, a, testkit.GuestA, "seller", general, "@Seller A cek stok", "filter-00000003")
	if _, err := db.Exec(t.Context(), `INSERT INTO chat_messages (tenant_id, channel_id, author_type, event_type)
		SELECT tenant_id, id, 'system', 'day_opened' FROM chat_channels WHERE id = $1`, general); err != nil {
		t.Fatal(err)
	}
	reactAs := func(user, app, method, emoji string) {
		resp := a.Send(t, method, "/tenants/tenant-a/chat/channels/"+general+"/messages/"+root+"/reactions/"+url.PathEscape(emoji), app, "", nil, testkit.Session(a.SignIn(t, user, app)))
		if resp.StatusCode != http.StatusNoContent {
			t.Fatalf("react %s: %d", emoji, resp.StatusCode)
		}
	}
	reactAs(testkit.GuestA, "seller", http.MethodPut, "👍")
	reactAs(testkit.AdminA, "backoffice", http.MethodPut, "❤️")
	reactAs(testkit.SellerA, "seller", http.MethodPut, "✅")

	seller := testkit.Session(a.SignIn(t, testkit.SellerA, "seller"))
	list := func(filter string) []contract.ChatActivity {
		resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/activity?filter="+filter, "seller", seller)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: %d", filter, resp.StatusCode)
		}
		var out contract.ChatActivityOutput
		if err := json.NewDecoder(resp.Body).Decode(&out.Body); err != nil {
			t.Fatal(err)
		}
		return out.Body.Items
	}
	if got := list("all"); len(got) != 4 || got[0].Reacted == nil || got[0].ID != root {
		t.Fatalf("all: %+v", got)
	}
	// One row per message of mine, others' reactions only, never unread.
	if got := list("reactions"); len(got) != 1 || got[0].Unread || len(got[0].Reacted.Names) != 2 || len(got[0].Reacted.Emojis) != 2 {
		t.Errorf("reactions: %+v", got)
	}
	if got := list("mentions"); len(got) != 1 || got[0].ID != mention.ID {
		t.Errorf("mentions: %+v", got)
	}
	if got := list("replies"); len(got) != 1 || got[0].ID != answer.ID {
		t.Errorf("replies: %+v", got)
	}
	if got := list("system"); len(got) != 1 || got[0].AuthorID != "" {
		t.Errorf("system: %+v", got)
	}
	if got := list("unread"); len(got) != 3 {
		t.Errorf("unread: %d", len(got))
	}
	// Taken back, the row goes.
	reactAs(testkit.GuestA, "seller", http.MethodDelete, "👍")
	reactAs(testkit.AdminA, "backoffice", http.MethodDelete, "❤️")
	if got := list("reactions"); len(got) != 0 {
		t.Errorf("after taking back: %+v", got)
	}
	if resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/activity?filter=nope", "seller", seller); resp.StatusCode != 400 {
		t.Errorf("bad filter: %d", resp.StatusCode)
	}
}
