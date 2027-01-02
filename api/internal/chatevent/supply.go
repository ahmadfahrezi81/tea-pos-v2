package chatevent

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/supply"
)

// Why VIP is told about an item, as supply_told keeps it; a holiday's and a price's have what they are
// about behind them, so each is told once.
const (
	toldLow     = "low"
	toldHoliday = "holiday:"
	toldMarket  = "market"
	toldPrice   = "price:"
)

// priceNews: our own last price is only worth telling this many days.
const priceNews = 7

// SupplyWarning tells VIP, once per reason, which watched items run out soon (task 151). Never how much to buy.
func (p Poster) SupplyWarning(ctx context.Context, tenant pgtype.UUID, now time.Time) (Said, error) {
	now = now.In(domain.WIB)
	market, err := supply.MarketUp(ctx, store.New(p.Pool), now)
	if err != nil {
		return Said{}, err
	}
	return p.supplyWarnings(ctx, tenant, now, market, false, now)
}

// SupplyGotLow tells VIP through the day what got low since the morning, and nothing else (task 171). The
// morning's news is what lets an item be told again; without it (news off), the next day does.
func (p Poster) SupplyGotLow(ctx context.Context, tenant pgtype.UUID, now time.Time, news bool) (Said, error) {
	now = now.In(domain.WIB)
	var ends time.Time
	if !news {
		ends = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, domain.WIB)
	}
	return p.supplyWarnings(ctx, tenant, now, 0, true, ends)
}

// supplyWarnings: what was told before ends may end, and be told again. Zero: nothing ends, so nothing is
// said twice in one day.
func (p Poster) supplyWarnings(ctx context.Context, tenant pgtype.UUID, now time.Time, market int, lowOnly bool, ends time.Time) (said Said, err error) {
	err = pgx.BeginFunc(ctx, p.Pool, func(tx pgx.Tx) error {
		said, err = p.supplyWarning(ctx, tx, tenant, now, market, lowOnly, ends)
		return err
	})
	if err != nil {
		return Said{}, fmt.Errorf("supply warning: %w", err)
	}
	return said, nil
}

func (p Poster) supplyWarning(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, now time.Time, market int, lowOnly bool, ends time.Time) (said Said, err error) {
	q := store.New(tx)
	states, err := supply.States(ctx, q, tenant, pgtype.UUID{}, now.Add(time.Minute))
	if err != nil {
		return said, err
	}
	states = slices.DeleteFunc(states, func(s supply.State) bool { return !s.Watched })
	if len(states) == 0 {
		return said, nil
	}
	low, err := supply.LowDays(ctx, q, tenant)
	if err != nil {
		return said, err
	}
	prices, err := q.SupplyLastPrices(ctx, tenant)
	if err != nil {
		return said, err
	}
	holiday, near := domain.HolidayAhead(now)
	at := pgtype.Timestamptz{Time: now, Valid: true}

	needs := make([]domain.SupplyNeed, len(states))
	var enough []pgtype.UUID
	for i, s := range states {
		needs[i] = domain.SupplyNeed{Left: s.Left, PerDay: s.PerDay(), LowDays: low, More: near}
		if !needs[i].Low() && !needs[i].LowForMore() {
			enough = append(enough, s.ID)
		}
	}
	if !ends.IsZero() {
		if err := q.EndSupplyTold(ctx, store.EndSupplyToldParams{TenantID: tenant, Enough: enough, Now: at, Before: pgtype.Timestamptz{Time: ends, Valid: true}}); err != nil {
			return said, err
		}
	}
	if market == 0 && !lowOnly {
		if err := q.EndSupplyMarketTold(ctx, store.EndSupplyMarketToldParams{TenantID: tenant, Now: at}); err != nil {
			return said, err
		}
	}

	var items []map[string]any
	var names []string
	holidayTold := false
	for i, s := range states {
		n := needs[i]
		item := map[string]any{"id": s.ID.String(), "name": s.Name, "unit": s.Unit}
		news := false
		tell := func(reason string) (bool, error) {
			rows, err := q.TellSupply(ctx, store.TellSupplyParams{TenantID: tenant, ItemID: s.ID, Reason: reason, Now: at})
			news = news || rows > 0
			return rows > 0, err
		}
		if n.Low() {
			if _, err := tell(toldLow); err != nil {
				return said, err
			}
		}
		if n.LowForMore() && !lowOnly {
			if _, err := tell(toldHoliday + holiday.Day); err != nil {
				return said, err
			}
			item["holiday"] = true
		}
		if s.Market == supply.Sugar && market > 0 {
			if _, err := tell(toldMarket); err != nil {
				return said, err
			}
			item["market"] = market
		}
		if up, id := lastPriceUp(prices, s.ID, now); up > 0 && !lowOnly {
			fresh, err := tell(toldPrice + id)
			if err != nil {
				return said, err
			}
			if fresh {
				item["last"] = up
			}
		}
		if !news {
			continue
		}
		if n.Left != nil {
			left := domain.SupplyWhole(*n.Left)
			item["left"] = left
			if left == 0 && *n.Left > 0 {
				item["open"] = true
			}
			if days, ok := domain.SupplyDaysLeft(*n.Left, n.PerDay); ok {
				item["days"] = days
			}
		}
		holidayTold = holidayTold || item["holiday"] == true
		items = append(items, item)
		names = append(names, s.Name)
	}
	if len(items) == 0 {
		return said, nil
	}
	data := map[string]any{"items": items, "link": Link{Kind: LinkSupply, ID: "all"}}
	if holidayTold {
		data["holiday"] = map[string]any{"name": holiday.Name, "date": holiday.Day}
	}
	posted, err := p.postIn(ctx, tx, Event{Tenant: tenant, Where: VIP(), Type: SupplyLow, Data: data})
	said.add(posted, names...)
	return said, err
}

// lastPriceUp is by how many percent an item's last purchase cost more than the one before, and that
// purchase; only the percentage ever leaves here, since someone in VIP may not see prices.
func lastPriceUp(prices []store.SupplyLastPricesRow, item pgtype.UUID, now time.Time) (int, string) {
	i := slices.IndexFunc(prices, func(r store.SupplyLastPricesRow) bool { return r.ItemID == item })
	if i < 0 || i+1 >= len(prices) || prices[i+1].ItemID != item || prices[i].BoughtOn.Time.Before(date(now.AddDate(0, 0, -priceNews)).Time) {
		return 0, ""
	}
	return domain.SupplyUp(prices[i].UnitPrice, prices[i+1].UnitPrice), prices[i].ID.String()
}

// SupplyReminder tells VIP on Monday that the stock check is today, and on Tuesday once more when nobody did it.
func (p Poster) SupplyReminder(ctx context.Context, tenant pgtype.UUID, now time.Time) (Said, error) {
	var said Said
	now = now.In(domain.WIB)
	if d := now.Weekday(); d != time.Monday && d != time.Tuesday {
		return said, nil
	}
	q := store.New(p.Pool)
	if keeps, err := q.KeepsSupply(ctx, tenant); err != nil || !keeps {
		return said, err
	}
	due, _, err := supply.CheckDue(ctx, q, tenant, now)
	if err != nil || !due {
		return said, err
	}
	ok, err := p.post(ctx, Event{Tenant: tenant, Where: VIP(), Type: SupplyCheck, Key: "supply_check:" + now.Format(time.DateOnly),
		Data: map[string]any{"again": now.Weekday() == time.Tuesday, "link": Link{Kind: LinkSupply, ID: "check"}}})
	said.add(ok)
	return said, err
}

// supplyLow is a line per item: "Sugar: about 15 packs left, 3 days."
func supplyLow(d map[string]any, lang string) string {
	pick := picker(lang)
	var lines []string
	for _, i := range list(d["items"]) {
		var s []string
		if _, counted := i["left"]; counted {
			switch left := num(i["left"]); {
			case left <= 0 && i["open"] != true:
				s = append(s, pick("there should be none left.", "seharusnya sudah habis."))
			default:
				about := fmt.Sprintf(pick("about %s left", "sisa sekitar %s"), supplyAmount(left, str(i["unit"]), lang))
				if left <= 0 {
					about = fmt.Sprintf(pick("under %s left", "sisa kurang dari %s"), supplyAmount(1, str(i["unit"]), lang))
				}
				if _, ok := i["days"]; ok {
					about += ", " + supplyDays(int(num(i["days"])), pick)
				}
				s = append(s, about+".")
			}
		}
		if h, ok := d["holiday"].(map[string]any); ok && i["holiday"] == true {
			name, day := holidayName(str(h["name"]), lang), str(h["date"])
			if at, err := time.Parse(time.DateOnly, day); err == nil {
				day = Day(at, lang)
			}
			s = append(s, fmt.Sprintf(pick("%s is coming, %s.", "Sebentar lagi %s, %s."), name, day))
		}
		if n := num(i["market"]); n > 0 {
			s = append(s, fmt.Sprintf(pick("The market price is up %s%%.", "Harga pasar naik %s%%."), count(n)))
		}
		if n := num(i["last"]); n > 0 {
			s = append(s, fmt.Sprintf(pick("It cost %s%% more than the time before.", "Terakhir beli, harganya naik %s%%."), count(n)))
		}
		lines = append(lines, str(i["name"])+": "+strings.Join(s, " "))
	}
	return strings.Join(lines, "\n")
}

func supplyDays(n int, pick func(e, i string) string) string {
	switch n {
	case 0:
		return pick("less than a day", "kurang dari sehari")
	case 1:
		return pick("1 day", "1 hari")
	}
	return strconv.Itoa(n) + pick(" days", " hari")
}

func holidayName(name, lang string) string {
	words := map[string][2]string{
		"ramadan": {"Ramadan", "Ramadan"}, "eid_al_fitr": {"Eid al-Fitr", "Idulfitri"}, "eid_al_adha": {"Eid al-Adha", "Iduladha"}, "christmas": {"Christmas", "Natal"},
	}[name]
	return picker(lang)(words[0], words[1])
}

// supplyAmount is "4 packs" or "4 pak", in the reader's language.
func supplyAmount(n float64, unit, lang string) string {
	if unit == domain.Gram {
		return count(n) + " g"
	}
	words := map[string][3]string{
		"pack": {"pack", "packs", "pak"}, "bottle": {"bottle", "bottles", "botol"}, "box": {"box", "boxes", "dus"},
		"sack": {"sack", "sacks", "karung"}, "pcs": {"pcs", "pcs", "pcs"},
	}[unit]
	en := words[1]
	if n == 1 {
		en = words[0]
	}
	return count(n) + " " + picker(lang)(en, words[2])
}

// list is the maps in v, as Go made them or as JSON gives them back.
func list(v any) []map[string]any {
	switch x := v.(type) {
	case []map[string]any:
		return x
	case []any:
		out := make([]map[string]any, 0, len(x))
		for _, e := range x {
			if m, ok := e.(map[string]any); ok {
				out = append(out, m)
			}
		}
		return out
	}
	return nil
}
