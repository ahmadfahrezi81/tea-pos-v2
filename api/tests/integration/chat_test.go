//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"sort"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/handler"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

func giveChat(t *testing.T, db *pgxpool.Pool, user, level string) {
	t.Helper()
	if _, err := db.Exec(context.Background(),
		`INSERT INTO user_app_access (tenant_id, user_id, app, access) VALUES ($1, $2, 'chat', $3)`,
		tenantA, user, level); err != nil {
		t.Fatal(err)
	}
}

func chatChannels(t *testing.T, a *testkit.API, user, app string) []contract.ChatChannel {
	t.Helper()
	resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/channels", app, testkit.Session(a.SignIn(t, user, app)))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d, code %q", resp.StatusCode, code(t, resp))
	}
	var out contract.ChatChannelsOutput
	if err := json.NewDecoder(resp.Body).Decode(&out.Body); err != nil {
		t.Fatal(err)
	}
	return out.Body.Channels
}

// kinds lists a channel list as "kind" or "kind:name", sorted.
func getInto(t *testing.T, a *testkit.API, path, app string, c *http.Cookie, out any) {
	t.Helper()
	resp := a.Request(t, http.MethodGet, path, app, c)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%s: %d", path, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		t.Fatal(err)
	}
}

func kinds(cs []contract.ChatChannel) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.Kind
		if c.Name != "" {
			out[i] += ":" + c.Name
		}
	}
	sort.Strings(out)
	return out
}

// TestChatWithoutALevel: only the Assistant and one's own Inbox, which is live, pushed and counted
// like anyone's; nothing else of chat (task 148).
func TestChatWithoutALevel(t *testing.T) {
	db := testkit.DB(t)
	giveChat(t, db, testkit.AdminA, "admin")
	a := testkit.NewAPIWith(t, db, testkit.Options{Flags: testkit.Flags{handler.AssistantFlag: true}})
	general := channelOf(t, a, testkit.AdminA, "backoffice", "general", "")
	me := testkit.Session(a.SignIn(t, testkit.SellerA, "seller"))

	var list contract.ChatChannelsOutput
	getInto(t, a, "/tenants/tenant-a/chat/channels", "seller", me, &list.Body)
	if len(list.Body.Channels) != 1 || list.Body.Channels[0].Kind != "personal" || list.Body.Assistant == nil {
		t.Fatalf("channels: %+v", list.Body)
	}
	inbox := list.Body.Channels[0].ID
	execT(t, db, `INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth, user_agent, app) VALUES ($1, 'https://push.test/1', 'k', 'a', 'phone', 'seller')`, testkit.SellerA)
	execT(t, db, `WITH m AS (INSERT INTO chat_messages (tenant_id, channel_id, author_type, event_type, body, metadata) VALUES ($2, $1, 'system', 'payout_paid', 'Paid', '{}') RETURNING id, created_at)
		UPDATE chat_channels c SET last_message_id = m.id, last_message_at = m.created_at FROM m WHERE c.id = $1`, inbox, tenantA)
	q := store.New(db)
	ctx := context.Background()
	if members, err := q.ListChatMembers(ctx, uuid(t, inbox)); err != nil || len(members) != 1 {
		t.Errorf("told live: %+v %v", members, err)
	}
	targets, err := q.ChatPushTargets(ctx, store.ChatPushTargetsParams{ChannelID: uuid(t, inbox), System: true, At: pgtype.Timestamptz{Time: time.Now(), Valid: true}})
	if err != nil || len(targets) != 1 {
		t.Errorf("pushed: %+v %v", targets, err)
	}
	count := func() int32 {
		n, err := q.ChatUnreadTotal(ctx, store.ChatUnreadTotalParams{UserID: uuid(t, testkit.SellerA), TenantID: uuid(t, tenantA)})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	// General's message is not theirs to be told of.
	if resp, _ := post(t, a, testkit.AdminA, "backoffice", general, "hello", "general-000001"); resp.StatusCode != http.StatusOK {
		t.Fatalf("post: %d", resp.StatusCode)
	}
	if n := count(); n != 1 {
		t.Errorf("the app's number: %d, want the Inbox's 1", n)
	}
	if got := messages(t, a, testkit.SellerA, "seller", inbox, ""); len(got) != 1 {
		t.Errorf("the Inbox: %+v", got)
	}
	resp := a.Send(t, http.MethodPost, "/tenants/tenant-a/chat/channels/"+inbox+"/read", "seller", `{"at":"2099-01-01T00:00:00Z"}`, nil, me)
	if resp.StatusCode != http.StatusNoContent || count() != 0 {
		t.Errorf("read: %d, %d left", resp.StatusCode, count())
	}

	for _, path := range []string{"/channels/" + general, "/channels/" + general + "/messages"} {
		if resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/chat"+path, "seller", me); resp.StatusCode != http.StatusNotFound {
			t.Errorf("General at %s: %d", path, resp.StatusCode)
		}
	}
	for _, path := range []string{"/activity", "/channels/" + inbox + "/search?q=paid"} {
		if resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/chat"+path, "seller", me); resp.StatusCode != http.StatusForbidden {
			t.Errorf("%s: %d", path, resp.StatusCode)
		}
	}
	if resp, _ := post(t, a, testkit.SellerA, "seller", general, "hi", "general-000002"); resp.StatusCode != http.StatusForbidden {
		t.Errorf("posting: %d", resp.StatusCode)
	}
}

func TestChatChannelsMadeOnceAndFollowStores(t *testing.T) {
	db := testkit.DB(t)
	giveChat(t, db, testkit.SellerA, "member")
	a := testkit.NewAPI(t, db, "")

	first := chatChannels(t, a, testkit.SellerA, "seller")
	want := []string{"general", "personal", "store:A Central", "store:A North"}
	if got := kinds(first); len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] || got[3] != want[3] {
		t.Fatalf("channels %v, want %v", got, want)
	}
	again := chatChannels(t, a, testkit.SellerA, "seller")
	var n int
	if err := db.QueryRow(context.Background(), `SELECT count(*) FROM chat_channels`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if len(again) != 4 || n != 4 {
		t.Fatalf("made twice: listed %d, stored %d", len(again), n)
	}
	for _, c := range first {
		if c.Kind == "personal" && !c.ReadOnly {
			t.Fatal("Inbox must be read only")
		}
	}
}

func TestChatLevelChangesNoOtherApp(t *testing.T) {
	db := testkit.DB(t)
	// Seller A has no level rows: users.role decides seller. A chat row must not change that.
	giveChat(t, db, testkit.SellerA, "member")
	a := testkit.NewAPI(t, db, "")
	me := getMe(t, a, testkit.SellerA, "seller")
	if acc := me.Tenants[0].Access; acc.Seller != "member" || acc.Chat != "member" {
		t.Fatalf("access %+v", acc)
	}
}

func TestChatAdminChannelOnlyForAdmins(t *testing.T) {
	db := testkit.DB(t)
	giveChat(t, db, testkit.SellerA, "member")
	giveChat(t, db, testkit.AdminA, "admin")
	a := testkit.NewAPI(t, db, "")

	admin := chatChannels(t, a, testkit.AdminA, "backoffice")
	var adminID string
	for _, c := range admin {
		if c.Kind == "admin" {
			adminID = c.ID
		}
	}
	if adminID == "" {
		t.Fatalf("no admin channel: %v", kinds(admin))
	}
	if got := kinds(chatChannels(t, a, testkit.SellerA, "seller")); len(got) != 4 {
		t.Fatalf("seller sees %v", got)
	}
	// Not theirs: answers as if it did not exist.
	resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/channels/"+adminID, "seller", testkit.Session(a.SignIn(t, testkit.SellerA, "seller")))
	if resp.StatusCode != http.StatusNotFound || code(t, resp) != "channel_not_found" {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestChatOwnerIsAlwaysAdmin(t *testing.T) {
	db := testkit.DB(t)
	if _, err := db.Exec(context.Background(), `UPDATE tenants SET owner_id = $1 WHERE id = $2`, testkit.AdminA, tenantA); err != nil {
		t.Fatal(err)
	}
	a := testkit.NewAPI(t, db, "")
	// Every store is listed for a chat admin; theirs are the ones they work.
	var mine []contract.ChatChannel
	for _, c := range chatChannels(t, a, testkit.AdminA, "backoffice") {
		if c.Mine {
			mine = append(mine, c)
		}
	}
	got := kinds(mine)
	want := []string{"admin", "general", "personal", "store:A North"}
	if !slices.Equal(got, want) {
		t.Fatalf("owner sees %v", got)
	}
}

// The old Developer channel (task 138) moves into the owner's Inbox, once, and is shown
// to nobody after.
func TestChatDeveloperMoves(t *testing.T) {
	db := testkit.DB(t)
	ctx := context.Background()
	execT(t, db, `UPDATE tenants SET owner_id = $1 WHERE id = $2`, testkit.AdminA, tenantA)
	giveChat(t, db, testkit.SellerA, "admin")
	const dev = "00000000-0000-0000-0c13-000000000001"
	execT(t, db, `INSERT INTO chat_channels (id, tenant_id, kind) VALUES ($1, $2, 'owner')`, dev, tenantA)
	card := func(channel, key, body, at string) {
		execT(t, db, `INSERT INTO chat_messages (tenant_id, channel_id, author_type, event_type, body, event_key, created_at)
			VALUES ($1, $2, 'system', 'dev_day_open', $3, nullif($4, ''), $5)`, tenantA, channel, body, key, at)
	}
	card(dev, "open:1", "one, read", "2026-10-01 08:00+07")
	card(dev, "open:2", "two", "2026-10-02 08:00+07")
	card(dev, "", "three", "2026-10-03 08:00+07")
	execT(t, db, `INSERT INTO chat_reads (user_id, channel_id, last_read_at) VALUES ($1, $2, '2026-10-01 09:00+07')`, testkit.AdminA, dev)

	p := chatevent.Poster{Pool: db}
	move := func() {
		if err := p.MoveDeveloper(ctx); err != nil {
			t.Fatal(err)
		}
	}
	move()
	a := testkit.NewAPI(t, db, "")
	inbox := channelOf(t, a, testkit.AdminA, "backoffice", "personal", "")
	bodies := func() []string {
		var out []string
		for _, m := range messages(t, a, testkit.AdminA, "backoffice", inbox, "") {
			out = append(out, m.Body)
		}
		return out
	}
	if got := bodies(); !slices.Equal(got, []string{"three", "two", "one, read"}) {
		t.Fatalf("moved: %v", got)
	}
	for _, c := range chatChannels(t, a, testkit.AdminA, "backoffice") {
		if c.ID == inbox && (c.Unread != 2 || c.Last == nil || c.Last.Body != "three") {
			t.Errorf("Inbox: %d unread, last %+v; want 2 and three", c.Unread, c.Last)
		}
	}

	// An older API posts there during the deploy: a new card, and one Inbox already has.
	card(dev, "open:2", "two", "2026-10-04 08:00+07")
	card(dev, "open:4", "four", "2026-10-05 08:00+07")
	move()
	move()
	if got := bodies(); !slices.Equal(got, []string{"four", "three", "two", "one, read"}) {
		t.Fatalf("moved again: %v", got)
	}
	if n := count(t, db, `SELECT count(*) FROM chat_messages WHERE channel_id = $1 AND deleted_at IS NULL`, dev); n != 0 {
		t.Errorf("%d messages left in Developer", n)
	}
	for user, app := range map[string]string{testkit.AdminA: "backoffice", testkit.SellerA: "seller"} {
		for _, c := range chatChannels(t, a, user, app) {
			if c.ID == dev {
				t.Errorf("%s still lists Developer", user)
			}
		}
		if resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/channels/"+dev, app, testkit.Session(a.SignIn(t, user, app))); resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s opens Developer: %d", user, resp.StatusCode)
		}
	}
	if resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/channels/"+inbox, "seller", testkit.Session(a.SignIn(t, testkit.SellerA, "seller"))); resp.StatusCode != http.StatusNotFound {
		t.Errorf("a chat admin opens the owner's Inbox: %d", resp.StatusCode)
	}
}

func TestChatMembers(t *testing.T) {
	db := testkit.DB(t)
	giveChat(t, db, testkit.SellerA, "member")
	giveChat(t, db, testkit.AdminA, "admin")
	a := testkit.NewAPI(t, db, "")
	var central string
	for _, c := range chatChannels(t, a, testkit.SellerA, "seller") {
		if c.Name == "A Central" {
			central = c.ID
		}
	}
	resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/channels/"+central, "seller", testkit.Session(a.SignIn(t, testkit.SellerA, "seller")))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var out contract.ChatChannelOutput
	if err := json.NewDecoder(resp.Body).Decode(&out.Body); err != nil {
		t.Fatal(err)
	}
	// Admin A has chat but does not work Central: a store's chat is whoever works it.
	if len(out.Body.Members) != 1 || out.Body.Members[0].Name != "Seller A" || out.Body.Members[0].Admin {
		t.Fatalf("members %+v", out.Body.Members)
	}
	// In General, the chat admin wears the badge and the member does not.
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	resp = a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/channels/"+general, "seller", testkit.Session(a.SignIn(t, testkit.SellerA, "seller")))
	out = contract.ChatChannelOutput{}
	if err := json.NewDecoder(resp.Body).Decode(&out.Body); err != nil {
		t.Fatal(err)
	}
	admins := map[string]bool{}
	for _, m := range out.Body.Members {
		admins[m.ID] = m.Admin
	}
	if !admins[testkit.AdminA] || admins[testkit.SellerA] {
		t.Fatalf("admins %+v", admins)
	}
}

// channelOf is one of user's channels by kind (and name, for a store's).
func channelOf(t *testing.T, a *testkit.API, user, app, kind, name string) string {
	t.Helper()
	for _, c := range chatChannels(t, a, user, app) {
		if c.Kind == kind && c.Name == name {
			return c.ID
		}
	}
	t.Fatalf("no %s %q", kind, name)
	return ""
}

func post(t *testing.T, a *testkit.API, user, app, channel, body, key string) (*http.Response, contract.ChatMessage) {
	t.Helper()
	resp := a.Send(t, http.MethodPost, "/tenants/tenant-a/chat/channels/"+channel+"/messages", app,
		`{"body":`+string(must(json.Marshal(body)))+`}`, []string{"Idempotency-Key: " + key}, testkit.Session(a.SignIn(t, user, app)))
	var m contract.ChatMessage
	if resp.StatusCode == http.StatusOK {
		if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
			t.Fatal(err)
		}
	}
	return resp, m
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}

func messages(t *testing.T, a *testkit.API, user, app, channel, query string) []contract.ChatMessage {
	t.Helper()
	resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/channels/"+channel+"/messages"+query, app, testkit.Session(a.SignIn(t, user, app)))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d, code %q", resp.StatusCode, code(t, resp))
	}
	var out contract.ChatMessagesOutput
	if err := json.NewDecoder(resp.Body).Decode(&out.Body); err != nil {
		t.Fatal(err)
	}
	return out.Body.Items
}

func TestChatPostAndRead(t *testing.T) {
	db := testkit.DB(t)
	giveChat(t, db, testkit.SellerA, "member")
	giveChat(t, db, testkit.GuestA, "member")
	a := testkit.NewAPI(t, db, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")

	resp, first := post(t, a, testkit.SellerA, "seller", general, "  Gelas habis  ", "key-00000001")
	if resp.StatusCode != http.StatusOK || first.Body != "Gelas habis" || first.ClientKey != "key-00000001" || first.Author != "Seller A" {
		t.Fatalf("status %d, %+v", resp.StatusCode, first)
	}
	// The same key never posts twice.
	if resp, again := post(t, a, testkit.SellerA, "seller", general, "  Gelas habis  ", "key-00000001"); resp.StatusCode != http.StatusOK || again.ID != first.ID {
		t.Fatalf("again: %d %s", resp.StatusCode, again.ID)
	}
	_, second := post(t, a, testkit.SellerA, "seller", general, "Dikirim jam 9", "key-00000002")

	got := messages(t, a, testkit.GuestA, "seller", general, "")
	if len(got) != 2 || got[0].ID != second.ID || got[1].ID != first.ID {
		t.Fatalf("page: %+v", got)
	}
	since := messages(t, a, testkit.GuestA, "seller", general, "?since="+first.At)
	if len(since) != 1 || since[0].ID != second.ID {
		t.Fatalf("since: %+v", since)
	}

	// Guest A has two unread; reading moves them to none, and Seen by counts them.
	var unread int
	for _, c := range chatChannels(t, a, testkit.GuestA, "seller") {
		if c.ID == general {
			unread = c.Unread
		}
	}
	if unread != 2 {
		t.Fatalf("unread %d", unread)
	}
	read := a.Send(t, http.MethodPost, "/tenants/tenant-a/chat/channels/"+general+"/read", "seller",
		`{"at":"`+second.At+`"}`, nil, testkit.Session(a.SignIn(t, testkit.GuestA, "seller")))
	if read.StatusCode != http.StatusNoContent {
		t.Fatalf("read %d", read.StatusCode)
	}
	for _, c := range chatChannels(t, a, testkit.GuestA, "seller") {
		if c.ID == general && c.Unread != 0 {
			t.Fatalf("still unread %d", c.Unread)
		}
	}
	resp = a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/channels/"+general, "seller", testkit.Session(a.SignIn(t, testkit.SellerA, "seller")))
	var ch contract.ChatChannelOutput
	if err := json.NewDecoder(resp.Body).Decode(&ch.Body); err != nil {
		t.Fatal(err)
	}
	for _, m := range ch.Body.Members {
		if m.Name == "Guest A" && m.ReadAt < second.At {
			t.Fatalf("guest read %q, want %q", m.ReadAt, second.At)
		}
	}
}

func TestChatReadOnlyAndNotMine(t *testing.T) {
	db := testkit.DB(t)
	giveChat(t, db, testkit.SellerA, "member")
	giveChat(t, db, testkit.AdminA, "admin")
	a := testkit.NewAPI(t, db, "")
	inbox := channelOf(t, a, testkit.SellerA, "seller", "personal", "")
	if resp, _ := post(t, a, testkit.SellerA, "seller", inbox, "hi", "key-00000001"); resp.StatusCode != http.StatusForbidden || code(t, resp) != "channel_read_only" {
		t.Fatalf("inbox: %d", resp.StatusCode)
	}
	admin := channelOf(t, a, testkit.AdminA, "backoffice", "admin", "")
	if resp, _ := post(t, a, testkit.SellerA, "seller", admin, "hi", "key-00000002"); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("admin channel: %d", resp.StatusCode)
	}
	// Someone else's inbox is not theirs either.
	adminInbox := channelOf(t, a, testkit.AdminA, "backoffice", "personal", "")
	resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/channels/"+adminInbox+"/messages", "seller", testkit.Session(a.SignIn(t, testkit.SellerA, "seller")))
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("their inbox: %d", resp.StatusCode)
	}
}

func TestChatPhotos(t *testing.T) {
	db := testkit.DB(t)
	giveChat(t, db, testkit.SellerA, "member")
	a := testkit.NewAPI(t, db, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	send := func(key, photos string) *http.Response {
		return a.Send(t, http.MethodPost, "/tenants/tenant-a/chat/channels/"+general+"/messages", "seller",
			`{"body":"","photos":`+photos+`}`, []string{"Idempotency-Key: " + key}, testkit.Session(a.SignIn(t, testkit.SellerA, "seller")))
	}
	own := tenantA + "/x/"
	if resp := send("key-00000001", `[{"path":"`+own+`a.webp","previewPath":"`+own+`a-s.webp","width":1080,"height":810},{"path":"`+own+`b.webp","previewPath":"`+own+`b-s.webp","width":810,"height":1080}]`); resp.StatusCode != http.StatusOK {
		t.Fatalf("photos: %d %s", resp.StatusCode, code(t, resp))
	}
	// Someone else's folder is refused.
	if resp := send("key-00000002", `[{"path":"00000000-0000-0000-0000-00000000000b/a.webp","previewPath":"`+own+`a-s.webp","width":1,"height":1}]`); resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("other tenant's photo: %d", resp.StatusCode)
	}
	got := messages(t, a, testkit.SellerA, "seller", general, "")
	if len(got) != 1 || len(got[0].Photos) != 2 || got[0].Photos[0].Width != 1080 || got[0].Photos[1].Height != 1080 {
		t.Fatalf("messages: %+v", got)
	}
}

func TestChatPushQueuedOncePerBurst(t *testing.T) {
	db := testkit.DB(t)
	giveChat(t, db, testkit.SellerA, "member")
	a := testkit.NewAPI(t, db, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	post(t, a, testkit.SellerA, "seller", general, "one", "key-00000001")
	post(t, a, testkit.SellerA, "seller", general, "two", "key-00000002")
	var n int
	if err := db.QueryRow(context.Background(),
		`SELECT count(*) FROM river.river_job WHERE kind = 'chat_push' AND args->>'channel_id' = $1`, general).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("%d push jobs, want 1", n)
	}
	// Once it has run, the next message gets a job of its own at once.
	if _, err := db.Exec(context.Background(),
		`UPDATE river.river_job SET state = 'completed', finalized_at = now() WHERE kind = 'chat_push'`); err != nil {
		t.Fatal(err)
	}
	post(t, a, testkit.SellerA, "seller", general, "three", "key-00000003")
	// River stamps the job with Go's clock: a second's grace for a database clock a little behind.
	var available int
	if err := db.QueryRow(context.Background(),
		`SELECT count(*) FROM river.river_job WHERE kind = 'chat_push' AND state = 'available' AND scheduled_at <= now() + interval '1 second'`).Scan(&available); err != nil {
		t.Fatal(err)
	}
	if available != 1 {
		t.Fatalf("%d push jobs ready after the first ran, want 1", available)
	}
}

// Two push jobs for one burst (River's 10 s rule is a time bucket, so messages either side of
// its edge get one each): only the first to claim the newest message sends it.
func TestChatPushClaimedOnce(t *testing.T) {
	db := testkit.DB(t)
	giveChat(t, db, testkit.SellerA, "member")
	a := testkit.NewAPI(t, db, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	_, m := post(t, a, testkit.SellerA, "seller", general, "hi", "key-00000001")
	q := store.New(db)
	var ch, msg pgtype.UUID
	_ = ch.Scan(general)
	_ = msg.Scan(m.ID)
	ctx := context.Background()
	if _, err := q.ClaimChatPush(ctx, store.ClaimChatPushParams{MessageID: msg, ChannelID: ch}); err != nil {
		t.Fatalf("first claim: %v", err)
	}
	if _, err := q.ClaimChatPush(ctx, store.ClaimChatPushParams{MessageID: msg, ChannelID: ch}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("second claim: %v, want no rows", err)
	}
}

func TestPushSubscription(t *testing.T) {
	db := testkit.DB(t)
	a := testkit.NewAPI(t, db, "")
	seller := testkit.Session(a.SignIn(t, testkit.SellerA, "seller"))
	sub := `{"endpoint":"https://push.example/abc","p256dh":"key","auth":"secret"}`
	for range 2 {
		if resp := a.Send(t, http.MethodPut, "/push/subscription", "seller", sub, nil, seller); resp.StatusCode != http.StatusNoContent {
			t.Fatalf("subscribe %d", resp.StatusCode)
		}
	}
	if n := count(t, db, `SELECT count(*) FROM push_subscriptions`); n != 1 {
		t.Fatalf("%d rows", n)
	}
	if resp := a.Send(t, http.MethodPost, "/push/subscription/off", "seller", `{"endpoint":"https://push.example/abc"}`, nil, seller); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("off %d", resp.StatusCode)
	}
	if n := count(t, db, `SELECT count(*) FROM push_subscriptions`); n != 0 {
		t.Fatalf("%d rows after off", n)
	}
}

func TestChatTyping(t *testing.T) {
	db := testkit.DB(t)
	giveChat(t, db, testkit.SellerA, "member")
	giveChat(t, db, testkit.AdminA, "admin")
	url := testkit.NewRealtime(t, db)
	a := testkit.NewAPI(t, db, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	channelOf(t, a, testkit.AdminA, "backoffice", "general", "")

	adminToken := a.SignIn(t, testkit.AdminA, "backoffice")
	admin, _, err := dial(t, url, "backoffice", adminToken)
	if err != nil {
		t.Fatal(err)
	}
	subscribe(t, admin, "user:"+testkit.AdminA)
	sellerToken := a.SignIn(t, testkit.SellerA, "seller")
	seller, _, err := dial(t, url, "seller", sellerToken)
	if err != nil {
		t.Fatal(err)
	}
	subscribe(t, seller, "user:"+testkit.SellerA)

	typing := func(app, token, channel string) *http.Response {
		return a.Request(t, http.MethodPost, "/tenants/tenant-a/chat/channels/"+channel+"/typing", app, testkit.Session(token))
	}
	if resp := typing("seller", sellerToken, general); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("typing: %d", resp.StatusCode)
	}
	if m := next(t, admin, 2*time.Second); m["kind"] != "chat_typing" || m["id"] != general || m["by"] != testkit.SellerA {
		t.Fatalf("the other member: %v", m)
	}
	if m := next(t, seller, 300*time.Millisecond); m != nil {
		t.Fatalf("the typer heard themselves: %v", m)
	}
	inbox := channelOf(t, a, testkit.SellerA, "seller", "personal", "")
	if resp := typing("seller", sellerToken, inbox); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("inbox: %d", resp.StatusCode)
	}
}

// TestChatDemoStore: a demo store has no channel: none made, an old one shown and counted nowhere,
// nothing posted; it is there once the store is a real one (task 155).
func TestChatDemoStore(t *testing.T) {
	db := testkit.DB(t)
	giveChat(t, db, testkit.AdminA, "admin")
	giveChat(t, db, testkit.SellerA, "member")
	a := testkit.NewAPIWith(t, db, testkit.Options{})
	q := store.New(db)
	ctx := context.Background()
	stores := func() (out []contract.ChatChannel) {
		for _, u := range [][2]string{{testkit.AdminA, "backoffice"}, {testkit.SellerA, "seller"}} {
			for _, c := range chatChannels(t, a, u[0], u[1]) {
				if c.Kind == "store" {
					out = append(out, c)
				}
			}
		}
		return out
	}
	unread := func() int32 {
		n, err := q.ChatUnreadTotal(ctx, store.ChatUnreadTotalParams{UserID: uuid(t, testkit.SellerA), TenantID: uuid(t, tenantA)})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	execT(t, db, `UPDATE stores SET status = 'fake' WHERE tenant_id = $1`, tenantA)
	if got := stores(); len(got) != 0 {
		t.Fatalf("a demo store's channel: %+v", got)
	}
	var made int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM chat_channels WHERE kind = 'store'`).Scan(&made); err != nil || made != 0 {
		t.Errorf("made: %d %v", made, err)
	}

	execT(t, db, `UPDATE stores SET status = 'active' WHERE tenant_id = $1`, tenantA)
	mine := chatChannels(t, a, testkit.SellerA, "seller")
	var ch string
	for _, c := range mine {
		if c.Kind == "store" {
			ch = c.ID
		}
	}
	if resp, _ := post(t, a, testkit.AdminA, "backoffice", ch, "hello", "demo-store-0001"); resp.StatusCode != http.StatusOK {
		t.Fatalf("post: %d", resp.StatusCode)
	}
	if n := unread(); n != 1 {
		t.Errorf("a real store's count: %d", n)
	}
	seen := len(activity(t, a, testkit.SellerA, "seller").Body.Items)

	execT(t, db, `UPDATE stores SET status = 'fake' WHERE tenant_id = $1`, tenantA)
	if got := stores(); len(got) != 0 {
		t.Errorf("still listed: %+v", got)
	}
	if n, act := unread(), activity(t, a, testkit.SellerA, "seller").Body; n != 0 || act.Unread != 0 || len(act.Items) != seen-1 {
		t.Errorf("still counted: %d, activity %d unread, %d rows of %d", n, act.Unread, len(act.Items), seen)
	}
	resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/channels/"+ch, "seller", testkit.Session(a.SignIn(t, testkit.SellerA, "seller")))
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("by its address: %d", resp.StatusCode)
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var id string
	if err := db.QueryRow(ctx, `SELECT store_id::text FROM chat_channels WHERE id = $1`, ch).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if posted, err := chatevent.Post(ctx, tx, nil, chatevent.Event{Tenant: uuid(t, tenantA), Where: chatevent.Store(uuid(t, id)), Type: chatevent.DayFixed}); err != nil || posted {
		t.Errorf("posted: %v %v", posted, err)
	}
}
