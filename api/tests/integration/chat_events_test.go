//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/weather"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

func events(ms []contract.ChatMessage, kind string) []contract.ChatMessage {
	var out []contract.ChatMessage
	for _, m := range ms {
		if m.Event == kind {
			out = append(out, m)
		}
	}
	return out
}

func execT(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

// TestChatDaySummary: each store's day lands in its chat once, against the day before.
func TestChatDaySummary(t *testing.T) {
	pool := testkit.DB(t)
	oneDay(t, pool) // Central's 1 Oct: 4 cups, Rp 34.000
	execT(t, pool, `INSERT INTO public.store_daily_summaries (id, store_id, tenant_id, opened_by, date, closed_at)
		VALUES ('00000000-0000-0000-0d09-00000000000a', $1, $2, $3, '2026-09-30', '2026-09-30 15:00')`,
		storeACentral, tenantA, testkit.SellerA)
	execT(t, pool, `WITH o AS (INSERT INTO public.store_orders (store_id, user_id, total_amount, tenant_id, daily_summary_id)
		VALUES ($1, $2, 16000, $3, '00000000-0000-0000-0d09-00000000000a') RETURNING id)
		INSERT INTO public.store_order_items (order_id, product_id, quantity, unit_price, total_price, tenant_id)
		SELECT id, $4, 2, 8000, 16000, $3 FROM o`, storeACentral, testkit.SellerA, tenantA, teaA)
	giveChat(t, pool, testkit.SellerA, "member")

	p := chatevent.Poster{Pool: pool}
	day := time.Date(2026, 10, 1, 23, 30, 0, 0, domain.WIB)
	for range 2 {
		if _, err := p.DaySummaries(context.Background(), uuid(t, tenantA), day); err != nil {
			t.Fatal(err)
		}
	}
	a := testkit.NewAPI(t, pool, "")
	got := events(messages(t, a, testkit.SellerA, "seller", channelOf(t, a, testkit.SellerA, "seller", "store", "A Central"), ""), chatevent.DaySummary)
	if len(got) != 1 {
		t.Fatalf("Central's summaries: %d, want 1", len(got))
	}
	want := "Day recap, Thu 1 Oct: 4 cups · Rp 34.000 · +2 cups on yesterday · 100% above the 7-day average"
	if got[0].Body != want || got[0].Data["cups"] != float64(4) || got[0].Link == nil || got[0].Link.Kind != chatevent.LinkDay {
		t.Errorf("Central: %q %+v", got[0].Body, got[0])
	}
	if n := count(t, pool, `SELECT count(*) FROM chat_messages m JOIN chat_channels c ON c.id = m.channel_id
		WHERE m.event_type = 'day_summary' AND c.tenant_id = $1`, tenantA); n != 2 {
		t.Errorf("Tenant A's summaries: %d, want 2 (Central and North)", n)
	}
}

// TestChatPayoutPaid: paying someone tells them in their Inbox and VIP (in the pay
// period's thread), nobody else.
func TestChatPayoutPaid(t *testing.T) {
	pool := testkit.DB(t)
	execT(t, pool, `INSERT INTO payroll_payouts (id, tenant_id, user_id, start_date, end_date) VALUES
		('00000000-0000-0000-9b01-00000000000a', $1, $2, '2026-09-28', '2026-10-11')`, tenantA, testkit.SellerA)
	execT(t, pool, `INSERT INTO payroll_claims (tenant_id, user_id, amount, date, status, payout_id) VALUES
		($1, $2, 15000, '2026-10-01', 'approved', '00000000-0000-0000-9b01-00000000000a')`, tenantA, testkit.SellerA)
	giveChat(t, pool, testkit.SellerA, "member")
	giveChat(t, pool, testkit.GuestA, "member")
	giveChat(t, pool, testkit.AdminA, "admin")
	a := testkit.NewAPI(t, pool, "")
	resp := send(t, a, testkit.AdminA, "backoffice", http.MethodPost, "/tenants/tenant-a/pay/payouts/00000000-0000-0000-9b01-00000000000a/settle",
		`{"status":"paid","paymentProofUrl":"https://supabase.test/storage/v1/object/public/payroll-proofs/`+tenantA+`/1-abc.webp"}`)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("settle: %d %q", resp.StatusCode, code(t, resp))
	}

	mine := events(messages(t, a, testkit.SellerA, "seller", channelOf(t, a, testkit.SellerA, "seller", "personal", ""), ""), chatevent.PayoutPaid)
	if len(mine) != 1 || mine[0].Body != "Your pay for 28 Sep–11 Oct was paid: Rp 15.000" {
		t.Fatalf("Seller A's Inbox: %+v", mine)
	}
	// The payslip opens in the seller app for its own person only (task 138).
	if l := mine[0].Link; l == nil || !l.Open || l.Payslip == nil || l.Payslip.Total != 15000 {
		t.Errorf("Seller A's payslip: %+v", mine[0].Link)
	}
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	execT(t, pool, `INSERT INTO chat_messages (tenant_id, channel_id, author_type, author_id, body, metadata)
		VALUES ($1, $2, 'user', $3, 'look', '{"link": {"kind": "payout", "id": "00000000-0000-0000-9b01-00000000000a"}}')`, tenantA, general, testkit.AdminA)
	for _, m := range messages(t, a, testkit.AdminA, "seller", general, "") {
		if m.Link != nil && (m.Link.Open || m.Link.Payslip != nil) {
			t.Errorf("the seller app shows someone else's payslip: %+v", m.Link)
		}
	}
	// VIP: the period's message once (posted now, the morning's had not come), the payout and
	// "Everyone is paid" in its thread, not in the chat (task 084).
	admin := channelOf(t, a, testkit.AdminA, "backoffice", "admin", "")
	all := messages(t, a, testkit.AdminA, "backoffice", admin, "")
	if n := len(events(all, chatevent.PayoutPaid)); n != 0 {
		t.Errorf("payouts in VIP's chat: %d, want 0 (in the thread)", n)
	}
	period := events(all, chatevent.PayTotal)
	if len(period) != 1 || period[0].Body != "Pay for 28 Sep–11 Oct: Rp 15.000 for 1 person" || !reflect.DeepEqual(period[0].Mentions, []string{"everyone"}) {
		t.Fatalf("VIP's period: %+v", period)
	}
	resp = a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/channels/"+admin+"/threads/"+period[0].ID, "backoffice", testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice")))
	var th contract.ChatThreadOutput
	if err := json.NewDecoder(resp.Body).Decode(&th.Body); err != nil || len(th.Body.Items) != 3 {
		t.Fatalf("the period's thread: %v %+v", err, th.Body.Items)
	}
	if l := th.Body.Items[1]; l.Event != chatevent.PayoutPaid || l.Body != "Admin A paid Seller A Rp 15.000 for 28 Sep–11 Oct" || l.Link == nil || l.Link.Kind != chatevent.LinkPayout {
		t.Errorf("the payout's line: %+v", l)
	}
	if l := th.Body.Items[2]; l.Event != chatevent.PayAllPaid || l.Body != "Everyone is paid for 28 Sep–11 Oct: Rp 15.000 🎉\nThank you all for this week, see you next week!" {
		t.Errorf("the last line: %+v", l)
	}
	for _, c := range chatChannels(t, a, testkit.GuestA, "backoffice") {
		if c.Last != nil && c.Last.Event == chatevent.PayoutPaid {
			t.Errorf("Guest A sees the payout in %s", c.Kind)
		}
	}
}

// TestChatPayTotal: the morning after a period ends, its total goes to VIP once; a member
// does not see it.
func TestChatPayTotal(t *testing.T) {
	pool := testkit.DB(t)
	execT(t, pool, `INSERT INTO payroll_payouts (id, tenant_id, user_id, start_date, end_date) VALUES
		('00000000-0000-0000-9b01-00000000000a', $1, $2, '2026-09-28', '2026-10-11'),
		('00000000-0000-0000-9b02-00000000000a', $1, $3, '2026-09-28', '2026-10-11')`, tenantA, testkit.SellerA, testkit.DriverA)
	execT(t, pool, `INSERT INTO payroll_claims (tenant_id, user_id, amount, date, status, payout_id) VALUES
		($1, $2, 15000, '2026-10-01', 'approved', '00000000-0000-0000-9b01-00000000000a'),
		($1, $3, 5000, '2026-10-01', 'approved', '00000000-0000-0000-9b02-00000000000a')`, tenantA, testkit.SellerA, testkit.DriverA)
	giveChat(t, pool, testkit.SellerA, "member")
	giveChat(t, pool, testkit.AdminA, "vip")

	p := chatevent.Poster{Pool: pool}
	ctx := context.Background()
	for _, at := range []time.Time{
		time.Date(2026, 10, 11, 8, 0, 0, 0, domain.WIB), // the period's last day: not yet
		time.Date(2026, 10, 12, 8, 0, 0, 0, domain.WIB),
		time.Date(2026, 10, 12, 8, 0, 0, 0, domain.WIB), // run twice
	} {
		if _, err := p.PayTotal(ctx, uuid(t, tenantA), at); err != nil {
			t.Fatal(err)
		}
	}
	a := testkit.NewAPI(t, pool, "")
	got := events(messages(t, a, testkit.AdminA, "backoffice", channelOf(t, a, testkit.AdminA, "backoffice", "admin", ""), ""), chatevent.PayTotal)
	if len(got) != 1 || got[0].Body != "Pay for 28 Sep–11 Oct: Rp 20.000 for 2 people" {
		t.Fatalf("VIP: %+v", got)
	}
	if got[0].Link == nil || got[0].Link.Kind != chatevent.LinkPayPeriod || got[0].Link.ID != "2026-09-28" {
		t.Errorf("link: %+v", got[0].Link)
	}
	for _, c := range chatChannels(t, a, testkit.SellerA, "seller") {
		if c.Kind == "admin" {
			t.Error("a member sees VIP")
		}
	}
}

// TestChatWeather: one card per store a day from 06:00, changed in place; rain coming, its end
// moving and its stop said once each in its thread, a wobble around 90% never flipping it.
func TestChatWeather(t *testing.T) {
	pool := testkit.DB(t)
	ctx := context.Background()
	forecast := func(from, to, chance int) {
		t.Helper()
		execT(t, pool, `INSERT INTO weather_hours (cell, date, hour, temperature, precipitation_probability, weather_code)
			SELECT $1, '2026-10-01', h, 27, $4, 1000 FROM generate_series($2::int, $3::int) h
			ON CONFLICT (cell, date, hour) DO UPDATE SET precipitation_probability = EXCLUDED.precipitation_probability`,
			weather.V1Cell(), from, to, chance)
	}
	p := chatevent.Poster{Pool: pool}
	run := func(hour, minute int) {
		t.Helper()
		if err := p.Weather(ctx, time.Date(2026, 10, 1, hour, minute, 0, 0, domain.WIB)); err != nil {
			t.Fatal(err)
		}
	}
	said := func() (cards int, lines []string) {
		t.Helper()
		rows, err := pool.Query(ctx, `SELECT m.event_type, m.body FROM chat_messages m JOIN chat_channels c ON c.id = m.channel_id
			WHERE c.store_id = $1 ORDER BY m.created_at`, storeACentral)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var e, body string
			if err := rows.Scan(&e, &body); err != nil {
				t.Fatal(err)
			}
			if e == chatevent.WeatherDay {
				cards++
			} else {
				lines = append(lines, body)
			}
		}
		return cards, lines
	}

	forecast(0, 23, 10)
	run(5, 40) // before 06:00: nothing
	if n, _ := said(); n != 0 {
		t.Fatalf("a card before 06:00: %d", n)
	}
	run(6, 0)
	run(6, 20)
	if n, lines := said(); n != 1 || len(lines) != 0 {
		t.Fatalf("06:00: %d cards, lines %v", n, lines)
	}
	if n := count(t, pool, `SELECT count(*) FROM chat_messages m JOIN chat_channels c ON c.id = m.channel_id WHERE c.store_id = $1`, storeANorth); n != 1 {
		t.Errorf("North (active, not open): %d cards, want 1", n)
	}

	// Rain seen coming once, then gone: a forecast's wobble, nothing said.
	forecast(8, 8, 95)
	run(7, 0)
	forecast(8, 8, 10)
	run(7, 20)
	forecast(10, 13, 95)
	run(9, 0)  // rain within two hours, once
	run(9, 20) // and again: said
	forecast(10, 13, 85)
	run(9, 40) // a wobble: still the same spell
	forecast(12, 13, 50)
	run(10, 0) // raining; it ends two hours sooner
	run(11, 0) // the next hour under 70%: stopping
	run(12, 0) // over
	// Rain said coming, then gone on two runs in a row before it began: no rain after all.
	forecast(15, 16, 95)
	run(14, 0)
	run(14, 20)
	forecast(15, 16, 10)
	run(14, 40)
	run(15, 0)
	n, lines := said()
	want := []string{"Weather update: rain from 10:00, about 4 hours (95%)", "Weather update: rain now until about 12:00",
		"Weather update: rain stopping around 12:00", "Weather update: rain from 15:00, about 2 hours (95%)", "Weather update: no rain expected after all"}
	if n != 1 || !reflect.DeepEqual(lines, want) {
		t.Errorf("the day: %d cards, lines %q, want %q", n, lines, want)
	}
	var inThread int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM chat_messages m JOIN chat_channels c ON c.id = m.channel_id
		WHERE c.store_id = $1 AND m.event_type = 'weather_line' AND m.in_thread AND m.thread_root_id IS NOT NULL`, storeACentral).Scan(&inThread); err != nil || inThread != 5 {
		t.Errorf("lines in the thread: %d %v", inThread, err)
	}
	// The card itself changed in place: its hours are now's.
	var meta []byte
	if err := pool.QueryRow(ctx, `SELECT m.metadata FROM chat_messages m JOIN chat_channels c ON c.id = m.channel_id
		WHERE c.store_id = $1 AND m.event_type = 'weather_day'`, storeACentral).Scan(&meta); err != nil {
		t.Fatal(err)
	}
	var card struct {
		Hours  []struct{ Hour int } `json:"hours"`
		Now    int                  `json:"now"`
		Rained [][2]int             `json:"rained"`
	}
	// Seven hours: the one just gone, now and five ahead; it rained 10:00-12:00 (95%, then 85%);
	// 8:00 was forecast once, never rain.
	if err := json.Unmarshal(meta, &card); err != nil || len(card.Hours) != 7 || card.Hours[0].Hour != 14 || card.Now != 15 ||
		!reflect.DeepEqual(card.Rained, [][2]int{{10, 12}}) {
		t.Errorf("the card's hours: %s", meta)
	}
	// The card is tagged @everyone, kept through its changes, so its lines reach the chat's people (task 102).
	if n := count(t, pool, `SELECT count(*) FROM chat_messages WHERE event_type = 'weather_day' AND NOT mention_everyone`); n != 0 {
		t.Errorf("cards without the tag: %d", n)
	}
}

// TestChatRelease: the newest version is linked in General once, only where chat is used.
func TestChatRelease(t *testing.T) {
	pool := testkit.DB(t)
	giveChat(t, pool, testkit.SellerA, "member")
	a := testkit.NewAPI(t, pool, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	p := chatevent.Poster{Pool: pool, WhatsNew: []byte(`[{"version":"2026.11.3","apps":["backoffice"]},{"version":"2026.11.2","apps":["seller"]}]`)}
	for range 2 {
		if err := p.Releases(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	got := events(messages(t, a, testkit.SellerA, "seller", general, ""), chatevent.Release)
	if len(got) != 1 || got[0].Body != "What's new in 2026.11.3" || got[0].Link == nil || got[0].Link.ID != "2026.11.3" {
		t.Fatalf("General: %+v", got)
	}
	if n := count(t, pool, `SELECT count(*) FROM chat_channels WHERE tenant_id <> $1`, tenantA); n != 0 {
		t.Errorf("channels made in tenants without chat: %d", n)
	}
}

// TestChatShareLink: a backoffice screen shared into a chat opens there; a screen of another
// tenant is refused; the seller app gets a plain chip.
func TestChatShareLink(t *testing.T) {
	pool := testkit.DB(t)
	oneDay(t, pool)
	giveChat(t, pool, testkit.SellerA, "member")
	giveChat(t, pool, testkit.AdminA, "admin")
	a := testkit.NewAPI(t, pool, "")
	general := channelOf(t, a, testkit.AdminA, "backoffice", "general", "")
	share := func(user, app, kind, id string) *http.Response {
		return send(t, a, user, app, http.MethodPost, "/tenants/tenant-a/chat/channels/"+general+"/messages",
			`{"body":"","link":{"kind":"`+kind+`","id":"`+id+`"}}`)
	}
	if resp := share(testkit.AdminA, "backoffice", "day", dayB); code(t, resp) != "link_not_found" {
		t.Errorf("another tenant's day: %d", resp.StatusCode)
	}
	if resp := share(testkit.SellerA, "seller", "day", dayCentral); code(t, resp) != "link_not_found" {
		t.Errorf("shared from the seller app: %d", resp.StatusCode)
	}
	if resp := share(testkit.AdminA, "backoffice", "day", dayCentral); resp.StatusCode != http.StatusOK {
		t.Fatalf("share: %d %q", resp.StatusCode, code(t, resp))
	}
	if resp := share(testkit.AdminA, "backoffice", "pay_period", "2026-10-05"); resp.StatusCode != http.StatusOK {
		t.Fatalf("share a period: %d %q", resp.StatusCode, code(t, resp))
	}
	got := messages(t, a, testkit.AdminA, "backoffice", general, "")
	if len(got) != 2 || got[1].Link == nil || !got[1].Link.Open || got[1].Link.Store != "A Central" || got[1].Link.Cups == nil || *got[1].Link.Cups != 4 {
		t.Fatalf("in the backoffice: %+v", got)
	}
	if d := got[1].Link.Day; d == nil || !d.Closed || d.Sales != 34000 || d.Orders != 3 || len(d.Sellers) != 2 || d.Counted == nil || d.OpenedBy != "Seller A" {
		t.Errorf("day screen: %+v", got[1].Link.Day)
	}
	if p := got[0].Link.Period; p == nil || p.Start != "2026-09-28" {
		t.Errorf("period screen: %+v", got[0].Link.Period)
	}
	// A period by any of its days is stored by its first.
	if got[0].Link == nil || got[0].Link.ID != "2026-09-28" || got[0].Link.End != "2026-10-11" {
		t.Errorf("period: %+v", got[0].Link)
	}
	seller := messages(t, a, testkit.SellerA, "seller", general, "")
	if len(seller) != 2 || seller[1].Link == nil || seller[1].Link.Open || seller[1].Link.Store != "" || seller[1].Link.Day != nil {
		t.Errorf("in the seller app: %+v", seller[1].Link)
	}
}

// TestChatCounts: a chat's info counts its messages.
func TestChatCounts(t *testing.T) {
	pool := testkit.DB(t)
	giveChat(t, pool, testkit.SellerA, "member")
	giveChat(t, pool, testkit.AdminA, "admin")
	a := testkit.NewAPI(t, pool, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	for i, who := range []string{testkit.SellerA, testkit.AdminA, testkit.SellerA} {
		app := "seller"
		if who == testkit.AdminA {
			app = "backoffice"
		}
		if resp, _ := post(t, a, who, app, general, "hi", "count-key-"+string(rune('a'+i))+"-0000"); resp.StatusCode != http.StatusOK {
			t.Fatalf("post %d: %d", i, resp.StatusCode)
		}
	}
	resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/channels/"+general, "seller", testkit.Session(a.SignIn(t, testkit.SellerA, "seller")))
	var out contract.ChatChannelOutput
	if err := json.NewDecoder(resp.Body).Decode(&out.Body); err != nil {
		t.Fatal(err)
	}
	if out.Body.Messages != 3 {
		t.Errorf("messages: %d, want 3", out.Body.Messages)
	}
}

// TestChatClear: only the owner clears a chat, for everyone; what came after stays.
func TestChatClear(t *testing.T) {
	pool := testkit.DB(t)
	execT(t, pool, `UPDATE tenants SET owner_id = $1 WHERE id = $2`, testkit.AdminA, tenantA)
	giveChat(t, pool, testkit.SellerA, "member")
	a := testkit.NewAPI(t, pool, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	if resp, _ := post(t, a, testkit.SellerA, "seller", general, "before", "clear-key-before-0"); resp.StatusCode != http.StatusOK {
		t.Fatal(resp.StatusCode)
	}
	clear := func(user, app string) *http.Response {
		return send(t, a, user, app, http.MethodPost, "/tenants/tenant-a/chat/channels/"+general+"/clear", "")
	}
	if resp := clear(testkit.SellerA, "seller"); code(t, resp) != "owner_only" {
		t.Errorf("a member cleared it: %d", resp.StatusCode)
	}
	if resp := clear(testkit.AdminA, "backoffice"); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("owner: %d %q", resp.StatusCode, code(t, resp))
	}
	if got := messages(t, a, testkit.SellerA, "seller", general, ""); len(got) != 0 {
		t.Fatalf("after clearing: %d messages", len(got))
	}
	// Phones hide what they saved from before it: the channel says when.
	resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/channels/"+general, "seller", testkit.Session(a.SignIn(t, testkit.SellerA, "seller")))
	var ch contract.ChatChannelOutput
	if err := json.NewDecoder(resp.Body).Decode(&ch.Body); err != nil || ch.Body.ClearedAt == "" {
		t.Errorf("clearedAt: %q %v", ch.Body.ClearedAt, err)
	}
	if resp, _ := post(t, a, testkit.SellerA, "seller", general, "after", "clear-key-after-00"); resp.StatusCode != http.StatusOK {
		t.Fatal(resp.StatusCode)
	}
	if got := messages(t, a, testkit.SellerA, "seller", general, ""); len(got) != 1 || got[0].Body != "after" {
		t.Errorf("after a new message: %+v", got)
	}
	if n := count(t, pool, `SELECT count(*) FROM chat_messages WHERE channel_id = $1`, general); n != 2 {
		t.Errorf("rows kept: %d, want 2 (nothing deleted)", n)
	}
}

// TestChatUnreadTotal: the app badge's number in a push counts what is unread across the
// person's chats, not their own messages, and nothing after they read (task 079).
func TestChatUnreadTotal(t *testing.T) {
	pool := testkit.DB(t)
	giveChat(t, pool, testkit.SellerA, "member")
	giveChat(t, pool, testkit.AdminA, "admin")
	a := testkit.NewAPI(t, pool, "")
	general := channelOf(t, a, testkit.SellerA, "seller", "general", "")
	for i := range 2 {
		if resp, _ := post(t, a, testkit.SellerA, "seller", general, "hi", "badge-key-"+string(rune('a'+i))+"-00"); resp.StatusCode != http.StatusOK {
			t.Fatal(resp.StatusCode)
		}
	}
	q := store.New(pool)
	total := func(user string) int32 {
		t.Helper()
		var u, tenant pgtype.UUID
		_ = u.Scan(user)
		_ = tenant.Scan(tenantA)
		n, err := q.ChatUnreadTotal(context.Background(), store.ChatUnreadTotalParams{UserID: u, TenantID: tenant})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := total(testkit.AdminA); n != 2 {
		t.Errorf("Admin A: %d unread, want 2", n)
	}
	if n := total(testkit.SellerA); n != 0 {
		t.Errorf("Seller A (the author): %d unread, want 0", n)
	}
	// An archived group is not in Chats, so not in its number either (task 181).
	execT(t, pool, `WITH c AS (INSERT INTO chat_channels (tenant_id, kind, name, archived_at) VALUES ($1, 'group', 'Lama', now()) RETURNING id),
		g AS (INSERT INTO chat_channel_members (channel_id, user_id) SELECT id, $2 FROM c)
		INSERT INTO chat_messages (tenant_id, channel_id, author_type, author_id, body) SELECT $1, id, 'user', $3, 'hi' FROM c`,
		tenantA, testkit.AdminA, testkit.SellerA)
	if n := total(testkit.AdminA); n != 2 {
		t.Errorf("Admin A with an archived group: %d unread, want 2", n)
	}
	execT(t, pool, `INSERT INTO chat_reads (user_id, channel_id, last_read_at) VALUES ($1, $2, now())
		ON CONFLICT (user_id, channel_id) DO UPDATE SET last_read_at = now()`, testkit.AdminA, general)
	if n := total(testkit.AdminA); n != 0 {
		t.Errorf("Admin A after reading: %d, want 0", n)
	}
}

// TestChatDeveloper: the morning's checks land in the owner's Inbox once each (task 123).
func TestChatDeveloper(t *testing.T) {
	pool := testkit.DB(t)
	execT(t, pool, `UPDATE tenants SET owner_id = $1 WHERE id = $2`, testkit.AdminA, tenantA)
	execT(t, pool, `INSERT INTO public.tenant_products (id, tenant_id, name, price) VALUES ($1, $2, 'Tea', 8000)`, teaA, tenantA)
	// Sunday still open; Saturday closed with 5 orders saved and 1 found.
	execT(t, pool, `INSERT INTO public.store_daily_summaries (store_id, tenant_id, opened_by, date)
		VALUES ($1, $2, $3, '2026-10-04')`, storeACentral, tenantA, testkit.SellerA)
	execT(t, pool, `INSERT INTO public.store_daily_summaries (id, store_id, tenant_id, opened_by, date, closed_at, total_orders, total_cups)
		VALUES ('00000000-0000-0000-0d03-00000000000a', $1, $2, $3, '2026-10-03', '2026-10-03 15:00', 5, 9)`,
		storeACentral, tenantA, testkit.SellerA)
	execT(t, pool, `WITH o AS (INSERT INTO public.store_orders (store_id, user_id, total_amount, tenant_id, daily_summary_id)
		VALUES ($1, $2, 16000, $3, '00000000-0000-0000-0d03-00000000000a') RETURNING id)
		INSERT INTO public.store_order_items (order_id, product_id, quantity, unit_price, total_price, tenant_id)
		SELECT id, $4, 2, 8000, 16000, $3 FROM o`, storeACentral, testkit.SellerA, tenantA, teaA)

	p := chatevent.Poster{Pool: pool}
	monday := time.Date(2026, 10, 5, 8, 0, 0, 0, domain.WIB)
	for range 2 {
		if err := p.Developer(context.Background(), monday, true); err != nil {
			t.Fatal(err)
		}
	}
	for _, kind := range []string{chatevent.DevDayOpen, chatevent.DevTotalsOff, chatevent.DevBackup, chatevent.DevSupabase} {
		if n := count(t, pool, `SELECT count(*) FROM chat_messages m JOIN chat_channels c ON c.id = m.channel_id
			WHERE m.event_type = $1 AND c.kind = 'personal' AND c.user_id = $2 AND c.tenant_id = $3`, kind, testkit.AdminA, tenantA); n != 1 {
			t.Errorf("%s: %d, want 1", kind, n)
		}
	}
	if n := count(t, pool, `SELECT count(*) FROM chat_messages WHERE event_type LIKE 'dev_%' AND channel_id NOT IN (
		SELECT id FROM chat_channels WHERE kind = 'personal' AND user_id = $1)`, testkit.AdminA); n != 0 {
		t.Errorf("%d Developer cards outside the owner's Inbox", n)
	}
}
