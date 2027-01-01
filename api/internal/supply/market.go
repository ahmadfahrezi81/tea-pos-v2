package supply

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

// Sugar is the one commodity watched so far: Bank Indonesia's local sugar, the kind sold loose.
const Sugar = "sugar"

const (
	biTable    = "https://www.bi.go.id/hargapangan/WebSite/TabelHarga/GetGridDataKomoditas"
	biSugar    = "com_21"
	province   = "Jawa Barat"
	weeksKept  = 9 // the last one and the 8 before it
	weeksStale = 3
)

// Market reads the weekly prices Bank Indonesia publishes.
type Market struct {
	Queries  *store.Queries
	Endpoint string // Bank Indonesia's; tests point it elsewhere
}

func monday(t time.Time) time.Time {
	t = t.In(domain.WIB)
	return t.AddDate(0, 0, -(int(t.Weekday())+6)%7)
}

// Read fetches the last weeks when it is time: on a Monday, on Tuesday when that failed, and any day while
// there is nothing yet. Nobody watching the market: nothing is asked.
func (m Market) Read(ctx context.Context, now time.Time) error {
	watched, err := m.Queries.SupplyMarketWatched(ctx, Sugar)
	if err != nil || !watched {
		return err
	}
	rows, err := m.Queries.ListSupplyPrices(ctx, store.ListSupplyPricesParams{
		Commodity: Sugar, Province: province, FromWeek: date(monday(now).AddDate(0, 0, -7*weeksKept)),
	})
	if err != nil {
		return err
	}
	if len(rows) > 0 {
		// The newest week is saved by the newest read.
		read := monday(rows[0].FetchedAt.Time).Format(time.DateOnly) == monday(now).Format(time.DateOnly)
		if d := now.In(domain.WIB).Weekday(); read || d != time.Monday && d != time.Tuesday {
			return nil
		}
	}
	// Whole weeks only, so the last column is never half a week.
	from := monday(now).AddDate(0, 0, -7*weeksKept)
	prices, err := m.fetch(ctx, from, monday(now).AddDate(0, 0, -1))
	if err != nil {
		return err
	}
	for i, p := range prices {
		if p == 0 {
			continue
		}
		if err := m.Queries.SaveSupplyPrice(ctx, store.SaveSupplyPriceParams{
			Commodity: Sugar, Province: province, Week: date(from.AddDate(0, 0, 7*i)), Price: p, Now: at(now),
		}); err != nil {
			return err
		}
	}
	return nil
}

// fetch is the province's price of each week, in order; 0: none that week.
func (m Market) fetch(ctx context.Context, from, to time.Time) ([]int64, error) {
	endpoint := m.Endpoint
	if endpoint == "" {
		endpoint = biTable
	}
	q := url.Values{
		"price_type_id": {"1"}, "comcat_id": {biSugar}, "province_id": {""}, "regency_id": {""}, "showKota": {"false"}, "showPasar": {"false"},
		"tipe_laporan": {"2"}, "start_date": {from.Format(time.DateOnly)}, "end_date": {to.Format(time.DateOnly)},
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("market price: status %d", resp.StatusCode)
	}
	var table struct{ Data []json.RawMessage }
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&table); err != nil {
		return nil, fmt.Errorf("market price: %w", err)
	}
	for _, row := range table.Data {
		name, prices, err := weeks(row)
		if err != nil {
			return nil, fmt.Errorf("market price: %w", err)
		}
		if name != province {
			continue
		}
		if len(prices) != weeksKept {
			return nil, fmt.Errorf("market price: %d weeks, want %d", len(prices), weeksKept)
		}
		return prices, nil
	}
	return nil, errors.New("market price: our province is not in the table")
}

// weeks reads a row's name and its weeks by their order: the table calls some by the wrong month, "Nov 2026 (V)"
// for the week before "Nov 2026 (I)".
func weeks(row json.RawMessage) (string, []int64, error) {
	d := json.NewDecoder(bytes.NewReader(row))
	if _, err := d.Token(); err != nil {
		return "", nil, err
	}
	var name string
	var prices []int64
	for d.More() {
		key, err := d.Token()
		if err != nil {
			return "", nil, err
		}
		var v any
		if err := d.Decode(&v); err != nil {
			return "", nil, err
		}
		s, _ := v.(string)
		switch k, _ := key.(string); {
		case k == "name":
			name = strings.TrimSpace(s)
		case strings.HasSuffix(k, ")"):
			p, _ := strconv.ParseInt(strings.NewReplacer(",", "", ".", "").Replace(s), 10, 64)
			prices = append(prices, max(0, p))
		}
	}
	return name, prices, nil
}

// MarketUp is by how many percent the market's price is above its lowest of the 8 weeks before; 0: it is not,
// or nothing recent is known.
func MarketUp(ctx context.Context, q *store.Queries, now time.Time) (int, error) {
	rows, err := q.ListSupplyPrices(ctx, store.ListSupplyPricesParams{
		Commodity: Sugar, Province: province, FromWeek: date(monday(now).AddDate(0, 0, -7*(weeksKept+weeksStale))),
	})
	if err != nil || len(rows) < 2 || rows[0].Week.Time.Before(date(monday(now).AddDate(0, 0, -7*weeksStale)).Time) {
		return 0, err
	}
	low := rows[1].Price
	for _, r := range rows[1:min(len(rows), weeksKept)] {
		low = min(low, r.Price)
	}
	return domain.SupplyUp(float64(rows[0].Price), float64(low)), nil
}
