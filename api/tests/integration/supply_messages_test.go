//go:build integration

package integration

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/jobs"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/supply"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

const supplyTenantB = "00000000-0000-0000-0000-00000000000b"

func clockAt(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", s, domain.WIB)
	if err != nil {
		panic(err)
	}
	return t
}

// stock is an item written straight into the tables, so the test's days are its own.
func (k supplyKit) stock(tenant, name, created string, watched bool) string {
	k.t.Helper()
	var id string
	if err := k.pool.QueryRow(k.t.Context(), `INSERT INTO supply_items (tenant_id, name, unit, created_by, created_at, watched) VALUES ($1, $2, 'pack', $3, $4, $5) RETURNING id::text`,
		tenant, name, testkit.AdminA, clockAt(created), watched).Scan(&id); err != nil {
		k.t.Fatal(err)
	}
	return id
}

func (k supplyKit) counted(tenant, item, when string, amount float64) {
	k.t.Helper()
	k.exec(`INSERT INTO supply_checks (tenant_id, item_id, counted, at, created_by) VALUES ($1, $2, $3, $4, $5)`, tenant, item, amount, clockAt(when), testkit.AdminA)
}

func (k supplyKit) bought(tenant, item, when string, amount float64) {
	k.t.Helper()
	at := clockAt(when)
	k.exec(`INSERT INTO supply_entries (tenant_id, item_id, amount, bought_on, at, created_by, created_at) VALUES ($1, $2, $3, $4, $5, $6, $5)`,
		tenant, item, amount, at.Format(time.DateOnly), at, testkit.AdminA)
}

// hundredADay closes a store with 100 cups on every day from first to last.
func (k supplyKit) hundredADay(tenant, storeID, by, first, last string) {
	k.t.Helper()
	k.exec(`WITH d AS (INSERT INTO store_daily_summaries (store_id, tenant_id, opened_by, date, closed_at, total_cups)
			SELECT $1, $2, $3, d::date, d + interval '15 hours', 100 FROM generate_series($4::timestamp, $5::timestamp, interval '1 day') d RETURNING *),
		o AS (INSERT INTO store_orders (store_id, tenant_id, user_id, daily_summary_id, total_amount, created_at)
			SELECT store_id, tenant_id, opened_by, id, 500000, date + interval '7 hours' FROM d RETURNING *)
		INSERT INTO store_order_items (order_id, tenant_id, quantity, unit_price, total_price, product_id) SELECT id, tenant_id, 100, 5000, 500000, $6 FROM o`,
		storeID, tenant, by, first, last, k.drink(tenant))
}

// vip is what VIP was told by Supply, the oldest first.
func (k supplyKit) vip(app, event string) []contract.ChatMessage {
	k.t.Helper()
	got := events(messages(k.t, k.a, testkit.AdminA, app, channelOf(k.t, k.a, testkit.AdminA, app, "admin", ""), ""), event)
	slices.Reverse(got)
	return got
}

// TestSupplyWarning: low is said once, again after buying too little, never for "that is right"; and the
// other business has its own.
func TestSupplyWarning(t *testing.T) {
	k := newSupply(t)
	giveChat(t, k.pool, testkit.AdminA, "admin")
	k.hundredADay(tenantA, storeACentral, testkit.SellerA, "2026-09-20", "2026-11-20")
	k.hundredADay(supplyTenantB, storeBCentral, testkit.SellerB, "2026-09-20", "2026-11-20")
	item := func(tenant, name string, watched bool, counted float64) string {
		id := k.stock(tenant, name, "2026-10-01 08:00", watched)
		k.enough(tenant, id, 20)
		k.counted(tenant, id, "2026-10-10 20:00", counted)
		return id
	}
	sugar := item(tenantA, "Sugar", true, 40)
	item(tenantA, "Milk, nobody watches", false, 1)
	k.stock(tenantA, "Tea, never counted", "2026-10-01 08:00", true)
	item(supplyTenantB, "Sugar", true, 500)

	p := chatevent.Poster{Pool: k.pool}
	morning := func(day, want string) {
		t.Helper()
		before := len(k.vip("backoffice", chatevent.SupplyLow))
		if _, err := p.SupplyWarning(context.Background(), uuid(t, tenantA), clockAt(day+" 08:00")); err != nil {
			t.Fatal(err)
		}
		got := k.vip("backoffice", chatevent.SupplyLow)[before:]
		if want == "" && len(got) == 0 || len(got) == 1 && got[0].Body == want {
			return
		}
		t.Errorf("%s: %+v, want %q", day, got, want)
	}
	morning("2026-10-14", "")
	morning("2026-10-17", "Sugar: about 10 packs left, 2 days.")
	morning("2026-10-17", "")
	k.counted(tenantA, sugar, "2026-10-18 20:00", 5) // so a cup takes a little less than the recipe says
	morning("2026-10-19", "")
	k.bought(tenantA, sugar, "2026-10-19 10:00", 5)
	morning("2026-10-20", "Sugar: about 6 packs left, 1 day.")
	k.counted(tenantA, sugar, "2026-10-20 20:00", 100)
	morning("2026-10-21", "")
	morning("2026-11-10", "Sugar: about 13 packs left, 2 days.")
	morning("2026-11-12", "")

	if n := count(t, k.pool, `SELECT count(*) FROM chat_messages m JOIN chat_channels c ON c.id = m.channel_id WHERE c.tenant_id = $1 AND m.event_type = 'supply_low'`, supplyTenantB); n != 0 {
		t.Errorf("tenant B has plenty and was told %d times", n)
	}
	// Its card opens Supply where Supply is.
	if l := k.vip("backoffice", chatevent.SupplyLow)[0].Link; l == nil || l.Kind != chatevent.LinkSupply || !l.Open {
		t.Errorf("in the Office: %+v", l)
	}
	if m := k.vip("seller", chatevent.SupplyLow)[0]; m.Link != nil || m.Body == "" {
		t.Errorf("in the seller app: %+v", m)
	}
}

// TestSupplyGotLow: what gets low in the day is told that day, once; a second time only in the morning.
func TestSupplyGotLow(t *testing.T) {
	k := newSupply(t)
	giveChat(t, k.pool, testkit.AdminA, "admin")
	k.hundredADay(tenantA, storeACentral, testkit.SellerA, "2026-09-20", "2026-11-20") // at 14:00
	sugar := k.stock(tenantA, "Sugar", "2026-10-01 08:00", true)
	k.enough(tenantA, sugar, 20)
	k.counted(tenantA, sugar, "2026-10-10 20:00", 40)

	p := chatevent.Poster{Pool: k.pool}
	morning := func(ctx context.Context, tenant pgtype.UUID, now time.Time) (chatevent.Said, error) {
		return p.SupplyWarning(ctx, tenant, now)
	}
	day := func(news bool) func(context.Context, pgtype.UUID, time.Time) (chatevent.Said, error) {
		return func(ctx context.Context, tenant pgtype.UUID, now time.Time) (chatevent.Said, error) {
			return p.SupplyGotLow(ctx, tenant, now, news)
		}
	}
	told := func(say func(context.Context, pgtype.UUID, time.Time) (chatevent.Said, error), when, want string) {
		t.Helper()
		before := len(k.vip("backoffice", chatevent.SupplyLow))
		said, err := say(t.Context(), uuid(t, tenantA), clockAt(when))
		if err != nil {
			t.Fatal(err)
		}
		if said.Sent != min(len(want), 1) || want != "" && !slices.Equal(said.Names, []string{"Sugar"}) {
			t.Errorf("%s: its run says %+v, want %q", when, said, want)
		}
		got := k.vip("backoffice", chatevent.SupplyLow)[before:]
		if want == "" && len(got) == 0 || len(got) == 1 && got[0].Body == want {
			return
		}
		t.Errorf("%s: %+v, want %q", when, got, want)
	}
	told(morning, "2026-10-16 08:00", "")
	told(day(true), "2026-10-16 13:00", "")
	told(day(true), "2026-10-16 15:00", "Sugar: about 10 packs left, 2 days.")
	told(day(true), "2026-10-16 16:00", "")
	told(morning, "2026-10-17 08:00", "")
	k.bought(tenantA, sugar, "2026-10-17 10:00", 2)
	told(day(true), "2026-10-17 11:00", "")
	told(morning, "2026-10-18 08:00", "Sugar: about 7 packs left, 1 day.")
	// The morning's news turned off: a day later the day's own message says it again, once.
	k.bought(tenantA, sugar, "2026-10-18 09:00", 1)
	told(day(false), "2026-10-18 10:00", "")
	told(day(false), "2026-10-19 10:00", "Sugar: about 3 packs left, less than a day.")
	told(day(false), "2026-10-19 12:00", "")
}

// TestSupplyLowDays: one number for every item, an Office admin's; the list and VIP's message both go by it.
func TestSupplyLowDays(t *testing.T) {
	k := newSupply(t)
	giveChat(t, k.pool, testkit.AdminA, "admin")
	now := time.Now().In(domain.WIB)
	day := func(n int) string { return now.AddDate(0, 0, n).Format(time.DateOnly) }
	k.hundredADay(tenantA, storeACentral, testkit.SellerA, day(-40), day(-1))
	sugar := k.stock(tenantA, "Sugar", day(-39)+" 08:00", true)
	k.enough(tenantA, sugar, 20)
	k.counted(tenantA, sugar, day(-1)+" 23:30", 27) // 5 a day: 5 days
	see := func(days int, low bool) {
		t.Helper()
		var out contract.SupplyOutput
		k.as(testkit.AdminA, "backoffice").must(http.MethodGet, "/supply", "", &out.Body)
		if len(out.Body.Items) != 1 || out.Body.LowDays != days || out.Body.Items[0].Low != low {
			t.Errorf("want %d and low %v: %+v", days, low, out.Body)
		}
	}
	told := func(want int) {
		t.Helper()
		if _, err := (chatevent.Poster{Pool: k.pool}).SupplyWarning(t.Context(), uuid(t, tenantA), now); err != nil {
			t.Fatal(err)
		}
		if got := k.vip("backoffice", chatevent.SupplyLow); len(got) != want {
			t.Errorf("VIP was told %d times, want %d", len(got), want)
		}
	}
	see(3, false)
	if _, near := domain.HolidayAhead(now); !near {
		told(0)
	}
	k.as(testkit.GuestA, "backoffice").refused("not_allowed", http.MethodPut, "/supply/low", `{"days":7}`)
	k.as(testkit.SellerA, "center").refused("not_allowed", http.MethodPut, "/supply/low", `{"days":7}`)
	k.as(testkit.AdminA, "backoffice").refused("bad_request", http.MethodPut, "/supply/low", `{"days":0}`)
	k.as(testkit.AdminA, "backoffice").must(http.MethodPut, "/supply/low", `{"days":7}`, nil)
	see(7, true)
	told(1)
	told(1)
	k.must(http.MethodPut, "/supply/low", `{"days":2}`, nil)
	see(2, false)
}

// TestSupplyHoliday: from 10 days before one, a week of stock is wanted.
func TestSupplyHoliday(t *testing.T) {
	k := newSupply(t)
	giveChat(t, k.pool, testkit.AdminA, "admin")
	k.hundredADay(tenantA, storeACentral, testkit.SellerA, "2027-02-01", "2027-03-20")
	sugar := k.stock(tenantA, "Sugar", "2027-02-01 08:00", true)
	k.enough(tenantA, sugar, 20)
	k.counted(tenantA, sugar, "2027-02-20 20:00", 65)
	p := chatevent.Poster{Pool: k.pool}
	for _, day := range []string{"2027-02-27", "2027-02-28", "2027-03-01"} {
		if _, err := p.SupplyWarning(context.Background(), uuid(t, tenantA), clockAt(day+" 08:00")); err != nil {
			t.Fatal(err)
		}
	}
	got := k.vip("backoffice", chatevent.SupplyLow)
	want := "Sugar: about 30 packs left, 6 days. Eid al-Fitr is coming, Wed 10 Mar."
	if len(got) != 1 || got[0].Body != want {
		t.Errorf("%+v, want once %q", got, want)
	}
	if id := chatevent.Text(chatevent.SupplyLow, got[0].Data, "id"); id != "Sugar: sisa sekitar 30 pak, 6 hari. Sebentar lagi Idulfitri, Rab 10 Mar." {
		t.Errorf("in Indonesian: %q", id)
	}
}

// TestSupplyMarket: Bank Indonesia's price is read once a week, by the order of its columns, and told once.
// It not answering stops nothing else.
func TestSupplyMarket(t *testing.T) {
	k := newSupply(t)
	giveChat(t, k.pool, testkit.AdminA, "admin")
	asked, answer := 0, ""
	bi := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		if q := r.URL.Query(); q.Get("comcat_id") != "com_21" || q.Get("start_date") != "2026-08-17" || q.Get("end_date") != "2026-10-18" {
			t.Errorf("asked %s", r.URL.RawQuery)
		}
		if answer == "" {
			http.Error(w, "busy", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, answer)
	}))
	defer bi.Close()
	m := supply.Market{Queries: store.New(k.pool), Endpoint: bi.URL}
	p := chatevent.Poster{Pool: k.pool}
	run := func(when string) {
		t.Helper()
		jobs.ReadMarket(context.Background(), m, clockAt(when))
		if _, err := p.SupplyWarning(context.Background(), uuid(t, tenantA), clockAt(when)); err != nil {
			t.Fatal(err)
		}
	}
	item := k.stock(tenantA, "Gula", "2026-10-01 08:00", true)
	run("2026-10-19 08:00")
	if asked != 0 {
		t.Error("asked, and nobody watches the market")
	}
	k.exec(`UPDATE supply_items SET market = 'sugar' WHERE id = $1`, item)
	run("2026-10-19 08:00")
	answer = `{"data":[{"no":"I","name":"Semua Provinsi","Aug 2026 (III)":"1"},{"no":"II","name":"Jawa Barat","level":1,
		"Aug 2026 (III)":"19,000","Aug 2026 (IV)":"-","Sep 2026 (V)":"18,800","Sep 2026 (I)":"18,900","Sep 2026 (II)":"18,900","Sep 2026 (III)":"19,000",
		"Sep 2026 (IV)":"19,000","Oct 2026 (I)":"19,200","Oct 2026 (II)":"19,650"}]}`
	run("2026-10-20 08:00")
	run("2026-10-20 09:00")
	if asked != 2 {
		t.Errorf("asked %d times, want 2: Monday failed, Tuesday did not", asked)
	}
	if n := count(t, k.pool, `SELECT count(*) FROM supply_prices WHERE week = '2026-10-12' AND price = 19650 OR week = '2026-08-31' AND price = 18800`); n != 2 {
		t.Errorf("the weeks are in the wrong place: %d", n)
	}
	got := k.vip("backoffice", chatevent.SupplyLow)
	if len(got) != 1 || got[0].Body != "Gula: The market price is up 5%." {
		t.Errorf("%+v", got)
	}
}

// TestSupplyPriceUp: our own last price says only by how much it went up, once per purchase.
func TestSupplyPriceUp(t *testing.T) {
	k := newSupply(t)
	giveChat(t, k.pool, testkit.AdminA, "admin")
	var f contract.FinanceOutput
	k.must(http.MethodGet, "/finance", "", &f.Body)
	straws := k.add(`{"name":"Straws","unit":"pcs","watched":true}`)
	buy := func(daysAgo, total int) {
		k.buy(fmt.Sprintf(`{"date":%q,"lines":[{"itemId":%q,"amount":100}],"cost":{"from":%q,"total":%d}}`, wibDay(daysAgo), straws, f.Body.Places[1].ID, total))
	}
	p := chatevent.Poster{Pool: k.pool}
	run := func(want int) {
		t.Helper()
		if _, err := p.SupplyWarning(context.Background(), uuid(t, tenantA), time.Now()); err != nil {
			t.Fatal(err)
		}
		got := k.vip("backoffice", chatevent.SupplyLow)
		if len(got) != want || want > 0 && got[0].Body != "Straws: It cost 10% more than the time before." {
			t.Errorf("%+v, want %d", got, want)
		}
	}
	buy(5, 10000)
	run(0)
	buy(2, 11000)
	run(1)
	run(1)
	buy(1, 11100) // under 3%
	run(1)
	// Soap on the same receipt is not what the straws cost.
	for _, price := range []string{`,"price":11200`, ``} {
		b := k.buy(fmt.Sprintf(`{"lines":[{"itemId":%q,"amount":100%s}],"cost":{"from":%q,"total":30000,"also":"Soap"}}`, straws, price, f.Body.Places[1].ID))
		var e contract.SupplyEntryOutput
		k.must(http.MethodGet, "/supply/entries/"+b.Body.Lines[0].EntryID, "", &e.Body)
		if e.Body.Spending != 30000 || price == "" && e.Body.Price != 0 || price != "" && e.Body.Price != 11200 {
			t.Errorf("with soap%s: %+v", price, e.Body)
		}
		run(1)
	}
}

// TestSupplyReminder: Monday, Tuesday once more, then quiet; a stock check ends it, one item does not.
func TestSupplyReminder(t *testing.T) {
	k := newSupply(t)
	giveChat(t, k.pool, testkit.AdminA, "admin")
	p := chatevent.Poster{Pool: k.pool}
	// 2026-10-05 is a Monday.
	week := func(monday string) (said []string) {
		t.Helper()
		before := len(k.vip("backoffice", chatevent.SupplyCheck))
		for d := range 7 {
			for range 2 {
				if _, err := p.SupplyReminder(context.Background(), uuid(t, tenantA), clockAt(monday+" 08:00").AddDate(0, 0, d)); err != nil {
					t.Fatal(err)
				}
			}
		}
		for _, m := range k.vip("backoffice", chatevent.SupplyCheck)[before:] {
			said = append(said, m.Body)
			if m.Link == nil || m.Link.Kind != chatevent.LinkSupply || m.Link.ID != "check" {
				t.Errorf("does not open the stock check: %+v", m.Link)
			}
		}
		return said
	}
	first, again := "Stock check today: how many are left?", "The stock check is not done yet. How many are left?"
	if got := week("2026-10-05"); got != nil {
		t.Errorf("nothing on the list: %q", got)
	}
	sugar := k.stock(tenantA, "Sugar", "2026-10-01 08:00", false)
	k.counted(tenantA, sugar, "2026-10-12 07:00", 5)
	if got := week("2026-10-12"); !slices.Equal(got, []string{first, again}) {
		t.Errorf("nobody did it: %q", got)
	}
	k.exec(`WITH s AS (INSERT INTO supply_stock_checks (tenant_id, at, created_by) VALUES ($1, $3, $4) RETURNING id)
		INSERT INTO supply_checks (tenant_id, item_id, counted, at, created_by, stock_check_id) SELECT $1, $2, 4, $3, $4, id FROM s`, tenantA, sugar, clockAt("2026-10-19 07:00"), testkit.AdminA)
	if got := week("2026-10-19"); got != nil {
		t.Errorf("done before 8: %q", got)
	}
	if got := week("2026-10-26"); !slices.Equal(got, []string{first, again}) {
		t.Errorf("the week after: %q", got)
	}
}
