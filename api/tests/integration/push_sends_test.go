//go:build integration

package integration

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/jobs"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/push"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// pushKit is a push service that answers each phone (its path) as told, and the worker's push jobs.
type pushKit struct {
	t      *testing.T
	db     *pgxpool.Pool
	api    *testkit.API
	url    string
	mu     sync.Mutex
	answer map[string]int
	got    map[string]int
	again  []jobs.ChatPushRetryArgs
	pushes jobs.Pushes
}

func newPushKit(t *testing.T) *pushKit {
	t.Helper()
	db := testkit.DB(t)
	k := &pushKit{t: t, db: db, api: testkit.NewAPI(t, db, ""), answer: map[string]int{}, got: map[string]int{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		k.mu.Lock()
		defer k.mu.Unlock()
		k.got[r.URL.Path]++
		if code := k.answer[r.URL.Path]; code != 0 {
			w.WriteHeader(code)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}))
	t.Cleanup(srv.Close)
	k.url = srv.URL
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	k.pushes = jobs.Pushes{Queries: store.New(db), Push: push.New(public, private, "mailto:test@example.com")}
	return k
}

// phone signs user in to app and turns notifications on there, at path.
func (k *pushKit) phone(user, app, path string) *http.Cookie {
	k.t.Helper()
	c := testkit.Session(k.api.SignIn(k.t, user, app))
	k.subscribe(c, app, path)
	return c
}

func (k *pushKit) subscribe(c *http.Cookie, app, path string) {
	k.t.Helper()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		k.t.Fatal(err)
	}
	secret := make([]byte, 16)
	_, _ = rand.Read(secret)
	body := `{"endpoint":"` + k.url + path + `","p256dh":"` + base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()) +
		`","auth":"` + base64.RawURLEncoding.EncodeToString(secret) + `"}`
	if resp := k.api.Send(k.t, http.MethodPut, "/push/subscription", app, body, nil, c); resp.StatusCode != http.StatusNoContent {
		k.t.Fatalf("subscribe: %d %s", resp.StatusCode, code(k.t, resp))
	}
}

func try(n int) *rivertype.JobRow { return &rivertype.JobRow{Attempt: n, MaxAttempts: 5} }

func (k *pushKit) channel(id string) error {
	w := &jobs.ChatPushWorker{Pushes: k.pushes, Again: func(_ context.Context, a jobs.ChatPushRetryArgs) error {
		k.again = append(k.again, a)
		return nil
	}}
	return w.Work(context.Background(), &river.Job[jobs.ChatPushArgs]{JobRow: try(1), Args: jobs.ChatPushArgs{ChannelID: id}})
}

func (k *pushKit) retry(a jobs.ChatPushRetryArgs, n int) error {
	w := &jobs.ChatPushRetryWorker{Pushes: k.pushes}
	return w.Work(context.Background(), &river.Job[jobs.ChatPushRetryArgs]{JobRow: try(n), Args: a})
}

func (k *pushKit) thread(message string, n int) error {
	w := &jobs.ChatThreadPushWorker{Pushes: k.pushes}
	return w.Work(context.Background(), &river.Job[jobs.ChatThreadPushArgs]{JobRow: try(n), Args: jobs.ChatThreadPushArgs{MessageID: message}})
}

func (k *pushKit) want(what, path string, n int) {
	k.t.Helper()
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.got[path] != n {
		k.t.Errorf("%s: %s was sent %d times, want %d", what, path, k.got[path], n)
	}
}

// logged is a person's line for a message: its result, why, and how many tries.
func (k *pushKit) logged(message, user, result, detail string, tries int) {
	k.t.Helper()
	var r, d string
	var n int
	if err := k.db.QueryRow(context.Background(), `SELECT result, detail, tries FROM push_sends WHERE message_id = $1 AND user_id = $2`, message, user).Scan(&r, &d, &n); err != nil {
		k.t.Errorf("%s's line: %v", user, err)
		return
	}
	if r != result || d != detail || n != tries {
		k.t.Errorf("%s's line: %s %q after %d tries, want %s %q after %d", user, r, d, n, result, detail, tries)
	}
}

// A push service that fails for a moment: that phone gets the message on the next try, once, the
// others never twice, and the log says who got what and who nothing (task 176).
func TestPushSentAgain(t *testing.T) {
	k := newPushKit(t)
	for _, u := range []string{testkit.SellerA, testkit.AdminA, testkit.GuestA, testkit.DriverA} {
		giveChat(t, k.db, u, "member")
	}
	general := channelOf(t, k.api, testkit.SellerA, "seller", "general", "")
	k.phone(testkit.AdminA, "backoffice", "/admin")
	k.phone(testkit.GuestA, "backoffice", "/guest")
	k.answer["/guest"] = http.StatusServiceUnavailable
	_, m := post(t, k.api, testkit.SellerA, "seller", general, "hi", "push-again-key-1")

	if err := k.channel(general); err != nil {
		t.Fatal(err)
	}
	k.want("first", "/admin", 1)
	k.want("first", "/guest", 1)
	k.logged(m.ID, testkit.AdminA, "sent", "", 1)
	k.logged(m.ID, testkit.GuestA, "failed", "push service: 503 Service Unavailable", 1)
	k.logged(m.ID, testkit.DriverA, "skipped", "never_on", 1)
	if n := count(t, k.db, `SELECT count(*) FROM push_sends WHERE user_id = $1`, testkit.SellerA); n != 0 {
		t.Errorf("the author has %d lines", n)
	}
	if len(k.again) != 1 || k.again[0].MessageID != m.ID {
		t.Fatalf("queued again: %+v", k.again)
	}

	if err := k.retry(k.again[0], 1); err == nil {
		t.Error("still failing, but the job would not run again")
	}
	k.answer["/guest"] = 0
	for range 2 {
		if err := k.retry(k.again[0], 2); err != nil {
			t.Fatal(err)
		}
	}
	k.want("again", "/guest", 3)
	k.want("again", "/admin", 1)
	k.logged(m.ID, testkit.GuestA, "sent", "", 3)

	// A newer message has its own push: the older one never lands over it.
	k.answer["/guest"] = http.StatusServiceUnavailable
	post(t, k.api, testkit.SellerA, "seller", general, "two", "push-again-key-2")
	if err := k.channel(general); err != nil {
		t.Fatal(err)
	}
	k.answer["/guest"] = 0
	post(t, k.api, testkit.SellerA, "seller", general, "three", "push-again-key-3")
	if err := k.retry(k.again[1], 1); err != nil {
		t.Fatal(err)
	}
	k.want("an older one", "/guest", 4)
}

// A push service that refuses for good is not asked again, and a phone that is gone is forgotten.
func TestPushRefusedAndGone(t *testing.T) {
	k := newPushKit(t)
	for _, u := range []string{testkit.SellerA, testkit.AdminA, testkit.GuestA} {
		giveChat(t, k.db, u, "member")
	}
	general := channelOf(t, k.api, testkit.SellerA, "seller", "general", "")
	k.phone(testkit.AdminA, "backoffice", "/admin")
	k.phone(testkit.GuestA, "backoffice", "/guest")
	k.answer["/admin"], k.answer["/guest"] = http.StatusForbidden, http.StatusGone
	_, m := post(t, k.api, testkit.SellerA, "seller", general, "hi", "push-refused-key-1")
	if err := k.channel(general); err != nil {
		t.Fatal(err)
	}
	k.logged(m.ID, testkit.AdminA, "refused", "push refused: 403 Forbidden", 1)
	k.logged(m.ID, testkit.GuestA, "gone", "", 1)
	if len(k.again) != 0 {
		t.Errorf("queued again: %+v", k.again)
	}
	if n := count(t, k.db, `SELECT count(*) FROM push_subscriptions WHERE user_id = $1`, testkit.GuestA); n != 0 {
		t.Errorf("%d sign-ups left of a phone that is gone", n)
	}

	// Why each got nothing: turned off in the Office, signed out, muted.
	execT(t, k.db, `INSERT INTO push_off (tenant_id, user_id, app) VALUES ($1, $2, 'backoffice')`, tenantA, testkit.AdminA)
	k.phone(testkit.GuestA, "backoffice", "/guest-2")
	execT(t, k.db, `UPDATE sessions SET expires_at = now() - interval '1 minute' WHERE user_id = $1`, testkit.GuestA)
	_, m = post(t, k.api, testkit.SellerA, "seller", general, "two", "push-refused-key-2")
	if err := k.channel(general); err != nil {
		t.Fatal(err)
	}
	k.logged(m.ID, testkit.AdminA, "skipped", "off_in_office", 1)
	k.logged(m.ID, testkit.GuestA, "skipped", "signed_out", 1)
	execT(t, k.db, `INSERT INTO chat_reads (user_id, channel_id, last_read_at, notify_level) VALUES ($1, $2, now() - interval '1 hour', 'none')
		ON CONFLICT (user_id, channel_id) DO UPDATE SET notify_level = 'none'`, testkit.GuestA, general)
	_, m = post(t, k.api, testkit.SellerA, "seller", general, "three", "push-refused-key-3")
	if err := k.channel(general); err != nil {
		t.Fatal(err)
	}
	k.logged(m.ID, testkit.GuestA, "skipped", "muted", 1)

	// The log is kept 30 days.
	execT(t, k.db, `UPDATE push_sends SET created_at = now() - interval '31 days' WHERE message_id <> $1`, m.ID)
	if err := (&jobs.CleanupWorker{Queries: store.New(k.db)}).Work(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if old, kept := count(t, k.db, `SELECT count(*) FROM push_sends WHERE message_id <> $1`, m.ID), count(t, k.db, `SELECT count(*) FROM push_sends`); old != 0 || kept == 0 {
		t.Errorf("after the cleanup: %d old lines, %d in all", old, kept)
	}
}

// A thread's reply: sent again only to the phone that failed, and only those in the thread are in the log.
func TestPushThreadSentAgain(t *testing.T) {
	k := newPushKit(t)
	for _, u := range []string{testkit.SellerA, testkit.AdminA, testkit.GuestA} {
		giveChat(t, k.db, u, "member")
	}
	general := channelOf(t, k.api, testkit.SellerA, "seller", "general", "")
	k.phone(testkit.SellerA, "seller", "/seller")
	k.phone(testkit.GuestA, "backoffice", "/guest")
	_, root := post(t, k.api, testkit.SellerA, "seller", general, "Es habis", "push-thread-key-1")
	reply := threadReply(t, k.api, testkit.AdminA, "backoffice", general, root.ID, "Oke", "push-thread-key-2")
	k.answer["/seller"] = http.StatusTooManyRequests
	if err := k.thread(reply.ID, 1); err == nil {
		t.Error("it failed, but the job would not run again")
	}
	k.logged(reply.ID, testkit.SellerA, "failed", "push service: 429 Too Many Requests", 1)
	if n := count(t, k.db, `SELECT count(*) FROM push_sends WHERE user_id = $1`, testkit.GuestA); n != 0 {
		t.Errorf("someone outside the thread has %d lines", n)
	}
	k.answer["/seller"] = 0
	if err := k.thread(reply.ID, 2); err != nil {
		t.Fatal(err)
	}
	k.logged(reply.ID, testkit.SellerA, "sent", "", 2)

	k.answer["/seller"] = http.StatusBadGateway
	older := threadReply(t, k.api, testkit.AdminA, "backoffice", general, root.ID, "Sebentar", "push-thread-key-3")
	_ = k.thread(older.ID, 1)
	k.answer["/seller"] = 0
	threadReply(t, k.api, testkit.AdminA, "backoffice", general, root.ID, "Sudah", "push-thread-key-4")
	if err := k.thread(older.ID, 2); err != nil {
		t.Fatal(err)
	}
	k.want("an older reply", "/seller", 3)
}

// One phone with Tea-POS and Tea-Office: what opens only in the Office rings there, in its thread too,
// though Tea-POS was used last; anything else rings in the last one, and a phone without the Office still rings.
func TestPushRingsWhereItOpens(t *testing.T) {
	k := newPushKit(t)
	for _, u := range []string{testkit.SellerA, testkit.AdminA} {
		giveChat(t, k.db, u, "member")
	}
	general := channelOf(t, k.api, testkit.SellerA, "seller", "general", "")
	k.phone(testkit.SellerA, "seller", "/only-pos")
	k.phone(testkit.AdminA, "backoffice", "/office")
	k.phone(testkit.AdminA, "seller", "/pos")
	execT(t, k.db, `UPDATE sessions SET last_seen_at = now() - interval '1 hour' WHERE user_id = $1 AND app = 'backoffice'`, testkit.AdminA)

	var low string
	if err := k.db.QueryRow(t.Context(), `INSERT INTO chat_messages (tenant_id, channel_id, author_type, event_type, body, metadata)
		VALUES ($1, $2, 'system', 'supply_low', 'Low', '{"link": {"kind": "supply", "id": "all"}}') RETURNING id::text`, tenantA, general).Scan(&low); err != nil {
		t.Fatal(err)
	}
	if err := k.channel(general); err != nil {
		t.Fatal(err)
	}
	k.want("low stock", "/office", 1)
	k.want("low stock", "/pos", 0)
	k.want("low stock, no Office", "/only-pos", 1)

	reply := threadReply(t, k.api, testkit.SellerA, "seller", general, low, "@Admin A lihat ini", "push-opens-key-1")
	if err := k.thread(reply.ID, 1); err != nil {
		t.Fatal(err)
	}
	k.want("a reply under it", "/office", 2)
	k.want("a reply under it", "/pos", 0)

	post(t, k.api, testkit.SellerA, "seller", general, "Halo", "push-opens-key-2")
	if err := k.channel(general); err != nil {
		t.Fatal(err)
	}
	k.want("a plain message", "/office", 2)
	k.want("a plain message", "/pos", 1)
}

// A phone that signs up again replaces its old sign-up; another phone of theirs keeps its own, and one
// from before sessions were kept goes only once unused for a week.
func TestPushOldSignUpsGo(t *testing.T) {
	k := newPushKit(t)
	c := k.phone(testkit.SellerA, "seller", "/old")
	k.phone(testkit.SellerA, "seller", "/other-phone")
	for path, days := range map[string]int{"/unused": 8, "/recent": 2} {
		execT(t, k.db, `INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth, app, last_seen_at)
			VALUES ($1, $2, 'k', 'a', 'seller', now() - make_interval(days => $3))`, testkit.SellerA, k.url+path, days)
	}
	k.subscribe(c, "seller", "/new")
	for path, want := range map[string]int{"/old": 0, "/unused": 0, "/new": 1, "/other-phone": 1, "/recent": 1} {
		if n := count(t, k.db, `SELECT count(*) FROM push_subscriptions WHERE endpoint = $1`, k.url+path); n != want {
			t.Errorf("%s: %d, want %d", path, n, want)
		}
	}
}

// TestBalanceReminder: in the Inbox of the Office's members and admins, once a day at most; its card opens the balance check.
func TestBalanceReminder(t *testing.T) {
	k := newPushKit(t)
	tenant, p := uuid(t, tenantA), chatevent.Poster{Pool: k.db}
	remind := func(day string) []string {
		t.Helper()
		said, err := p.BalanceReminders(t.Context(), tenant, clockAt(day+" 09:00"))
		if err != nil || said.Sent != len(said.Names) {
			t.Fatalf("%+v %v", said, err)
		}
		return said.Names
	}
	first := remind("2026-10-05")
	if !slices.Contains(first, "Admin A") || slices.Contains(first, "Seller A") || slices.Contains(first, "Guest A") {
		t.Fatalf("asked %v: admins, never sellers or guests", first)
	}
	if got := remind("2026-10-05"); len(got) != 0 {
		t.Errorf("twice the same day: %v", got)
	}
	execT(t, k.db, `INSERT INTO user_app_access (tenant_id, user_id, app, access) VALUES ($1, $2, 'seller', 'member'), ($1, $2, 'backoffice', 'member')
		ON CONFLICT (tenant_id, user_id, app) DO UPDATE SET access = excluded.access`, tenantA, testkit.SellerA)
	if got := remind("2026-10-12"); !slices.Contains(got, "Seller A") {
		t.Errorf("an Office member was left out: %v", got)
	}
	// In the Office it opens; in the seller app, which has no Finance, it does not.
	for app, open := range map[string]bool{"backoffice": true, "seller": false} {
		inbox := channelOf(t, k.api, testkit.SellerA, app, "personal", "")
		got := events(messages(t, k.api, testkit.SellerA, app, inbox, ""), chatevent.BalanceCheck)
		if len(got) != 1 || got[0].Link == nil || got[0].Link.Kind != chatevent.LinkBalance || got[0].Link.Open != open {
			t.Errorf("%s: %+v", app, got)
		}
	}
	execT(t, k.db, `UPDATE user_tenant_assignments SET status = 'inactive' WHERE user_id = $1`, testkit.SellerA)
	if got := remind("2026-10-19"); slices.Contains(got, "Seller A") {
		t.Errorf("turned off, still asked: %v", got)
	}
}

// TestPushReminder: in the Inbox of who has notifications on nowhere, once a day at most, its card opens Permissions.
func TestPushReminder(t *testing.T) {
	k := newPushKit(t)
	tenant, p := uuid(t, tenantA), chatevent.Poster{Pool: k.db}
	remind := func(day string) []string {
		t.Helper()
		said, err := p.PushReminders(t.Context(), tenant, clockAt(day+" 10:00"))
		if err != nil || said.Sent != len(said.Names) {
			t.Fatalf("%+v %v", said, err)
		}
		return said.Names
	}
	seller := testkit.Session(k.api.SignIn(t, testkit.SellerA, "seller"))
	k.phone(testkit.AdminA, "backoffice", "/admin")
	// The others of A never signed in; B's seller is another business's.
	testkit.Session(k.api.SignIn(t, testkit.SellerB, "seller"))

	if got := remind("2026-10-05"); !slices.Equal(got, []string{"Seller A"}) {
		t.Fatalf("reminded %v, want only Seller A", got)
	}
	inbox := channelOf(t, k.api, testkit.SellerA, "seller", "personal", "")
	got := events(messages(t, k.api, testkit.SellerA, "seller", inbox, ""), chatevent.PushReminder)
	if len(got) != 1 || got[0].Link == nil || got[0].Link.Kind != chatevent.LinkPermissions || !got[0].Link.Open {
		t.Fatalf("their Inbox: %+v", got)
	}
	if got := remind("2026-10-05"); len(got) != 0 {
		t.Errorf("twice the same day: %v", got)
	}
	if got := remind("2026-10-12"); !slices.Equal(got, []string{"Seller A"}) {
		t.Errorf("still off: %v", got)
	}
	execT(t, k.db, `INSERT INTO push_off (tenant_id, user_id, app, off_by) VALUES ($1, $2, 'seller', $3)`, tenantA, testkit.SellerA, testkit.AdminA)
	if got := remind("2026-10-19"); len(got) != 0 {
		t.Errorf("an admin turned them off: %v", got)
	}
	execT(t, k.db, `DELETE FROM push_off`)
	k.subscribe(seller, "seller", "/seller")
	if got := remind("2026-10-26"); len(got) != 0 {
		t.Errorf("they are on: %v", got)
	}
	execT(t, k.db, `UPDATE sessions SET expires_at = now() - interval '1 minute' WHERE user_id = $1`, testkit.SellerA)
	if got := remind("2026-11-02"); len(got) != 0 {
		t.Errorf("signed out: %v", got)
	}
}
