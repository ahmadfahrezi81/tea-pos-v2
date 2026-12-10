package chatevent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/weather"
)

// A rain spell starts when an hour in the next two reaches RainStart% and lasts while its hours
// stay at RainKeep% or more (task 081): a forecast wobbling around one number never flips it.
const (
	RainStart = 90
	RainKeep  = 70
	// CardFrom: today's weather card is posted at the first run from this hour (WIB).
	CardFrom = 6
	// The card shows seven hours: the one just gone, now, and five ahead; late in the day,
	// earlier ones fill the rows the day has left (owner, 2026-12-10).
	cardHours = 7
)

// spell is a rain spell the card's thread has told of: its hours [From, To), the end it last
// said, whether it was seen raining and its stop said, and a doubt (its rain gone on one run).
// Kept in the card, so each run knows what was said.
type spell struct {
	From   int  `json:"from"`
	To     int  `json:"to"`
	Said   int  `json:"said"`
	Rained bool `json:"rained,omitempty"`
	Stop   bool `json:"stop,omitempty"`
	Doubt  bool `json:"doubt,omitempty"`
}

// state is what the card keeps between runs: the spell told of, or rain seen coming on one run
// only (said once a second run agrees: the hourly forecast changes often, task 082).
type state struct {
	Spell   *spell `json:"spell,omitempty"`
	Pending bool   `json:"pending,omitempty"`
}

// Weather keeps each active store's weather card for today (task 081): posted once from 06:00,
// then changed in place as the forecast changes, rain coming, its end and its stop said in its
// thread. Run after each fetch.
func (p Poster) Weather(ctx context.Context, now time.Time) error {
	now = now.In(domain.WIB)
	if now.Hour() < CardFrom {
		return nil
	}
	q := store.New(p.Pool)
	stores, err := q.ActiveStoresForWeather(ctx)
	if err != nil {
		return err
	}
	day := make([]int16, 24)
	for h := range day {
		day[h] = int16(h)
	}
	for _, s := range stores {
		cell := weather.V1Cell()
		if s.Placed {
			cell = domain.Cell(s.Lat, s.Lng)
		}
		rows, err := q.RainHours(ctx, store.RainHoursParams{Cell: cell, Date: date(now), Hours: day})
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			continue // no forecast for today yet
		}
		err = pgx.BeginFunc(ctx, p.Pool, func(tx pgx.Tx) error {
			var queue ThreadQueue
			if p.ThreadQueue != nil {
				queue = p.ThreadQueue(ctx)
			}
			return weatherCard(ctx, tx, queue, s.TenantID, s.ID, now, rows)
		})
		if err != nil {
			return fmt.Errorf("weather %s: %w", s.ID, err)
		}
	}
	return nil
}

func weatherCard(ctx context.Context, tx pgx.Tx, queue ThreadQueue, tenant, storeID pgtype.UUID, now time.Time, rows []store.RainHoursRow) error {
	q := store.New(tx)
	ch, err := q.EnsureChatChannel(ctx, store.EnsureChatChannelParams{TenantID: tenant, Kind: "store", StoreID: storeID})
	if err != nil {
		return err
	}
	key := WeatherDay + ":" + now.Format(time.DateOnly)
	card, err := q.ChatEventByKey(ctx, store.ChatEventByKeyParams{ChannelID: ch, EventKey: pgtype.Text{String: key, Valid: true}})
	found := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	var old map[string]any
	var st state
	if found {
		_ = json.Unmarshal(card.Metadata, &old)
		_ = json.Unmarshal(card.Metadata, &st)
	}
	chance := map[int]float64{}
	for _, r := range rows {
		chance[int(r.Hour)] = r.Chance
	}
	st, lines := next(st, chance, now.Hour())
	data := cardData(rows, chance, now, st)

	if !found {
		// Quiet: the morning card pushes nobody; its thread's lines do.
		if _, err := Post(ctx, tx, nil, Event{Tenant: tenant, Where: Store(storeID), Type: WeatherDay, Data: data, Key: key, Everyone: true}); err != nil {
			return err
		}
		if card, err = q.ChatEventByKey(ctx, store.ChatEventByKeyParams{ChannelID: ch, EventKey: pgtype.Text{String: key, Valid: true}}); err != nil {
			return err
		}
	} else if !same(old, data) {
		if err := Update(ctx, tx, ch, card.ID, WeatherDay, data); err != nil {
			return err
		}
	}
	for _, line := range lines {
		if err := Line(ctx, tx, queue, tenant, ch, card.ID, WeatherLine, line); err != nil {
			return err
		}
	}
	return nil
}

// same: the card's numbers have not changed (each as JSON gives them back).
func same(old, data map[string]any) bool {
	raw, err := json.Marshal(data)
	if err != nil {
		return false
	}
	var now map[string]any
	return json.Unmarshal(raw, &now) == nil && reflect.DeepEqual(old, now)
}

// extend is where rain from hour h ends: the first hour after it under RainKeep%, or one with no
// forecast.
func extend(chance map[int]float64, h int) int {
	for h <= 23 {
		c, ok := chance[h]
		if !ok || c < RainKeep {
			break
		}
		h++
	}
	return h
}

func peak(chance map[int]float64, from, to int) float64 {
	most := 0.0
	for h := from; h < to; h++ {
		most = max(most, chance[h])
	}
	return most
}

// next is the state after this run and the lines it says (task 082: fewer, and only when two
// runs agree):
//   - coming: an hour of the next two at RainStart%, on two runs in a row;
//   - until: the end moves two hours or more from the one last said;
//   - stopping: once, while it rains (this hour at RainKeep%) and the next hour is under it;
//   - off: its rain gone on two runs in a row, before it was seen raining.
func next(s state, chance map[int]float64, now int) (state, []map[string]any) {
	st := s.Spell
	if st != nil && now >= st.To {
		st = nil
	}
	if st != nil && st.Said == 0 {
		st.Said = st.To // a card from before task 082
	}
	if st == nil {
		start := -1
		for h := now; h <= now+2 && h <= 23; h++ {
			if chance[h] >= RainStart {
				start = h
				break
			}
		}
		if start < 0 {
			return state{}, nil
		}
		if !s.Pending {
			return state{Pending: true}, nil
		}
		to := extend(chance, start)
		return state{Spell: &spell{From: start, To: to, Said: to}},
			[]map[string]any{{"kind": LineComing, "from": start, "to": to, "chance": peak(chance, start, to)}}
	}
	from := max(now, st.From)
	to := extend(chance, from)
	if to <= from {
		// No rain from here: said only when the next run agrees.
		if !st.Doubt {
			st.Doubt = true
			return state{Spell: st}, nil
		}
		switch {
		case !st.Rained:
			return state{}, []map[string]any{{"kind": LineOff}}
		case !st.Stop:
			return state{}, []map[string]any{{"kind": LineStopping, "to": now}}
		}
		return state{}, nil
	}
	st.Doubt = false
	if now >= st.From && chance[now] >= RainKeep {
		st.Rained = true
	}
	var lines []map[string]any
	switch {
	case st.Rained && !st.Stop && to-now <= 1:
		st.Stop, st.Said = true, to
		lines = append(lines, map[string]any{"kind": LineStopping, "to": to})
	case to-st.Said >= 2 || st.Said-to >= 2:
		st.Said = to
		// Longer again after its stop was said: its new stop is said in turn.
		st.Stop = st.Stop && to-now <= 1
		lines = append(lines, map[string]any{"kind": LineUntil, "from": st.From, "to": to, "raining": st.Rained})
	}
	st.To = to
	return state{Spell: st}, lines
}

// cardData is the card's numbers: the coming hours as the weather sheet draws them, and the
// day's rain from now (the spell told of, else the next one forecast).
func cardData(rows []store.RainHoursRow, chance map[int]float64, now time.Time, s state) map[string]any {
	st := s.Spell
	from := 0
	for from < len(rows) && int(rows[from].Hour) < max(now.Hour()-1, CardFrom) {
		from++
	}
	from = max(0, min(from, len(rows)-cardHours))
	var hours []map[string]any
	for _, r := range rows[from:min(from+cardHours, len(rows))] {
		hours = append(hours, map[string]any{"hour": r.Hour, "code": r.WeatherCode, "chance": r.Chance, "temp": r.Temperature})
	}
	data := map[string]any{"date": now.Format(time.DateOnly), "hours": hours, "now": now.Hour()}
	// The hours it rained so far (task 083): the card's recap once the day is over.
	rained := [][2]int{} // [] when it has not rained: kept either way
	for h := CardFrom; h < now.Hour(); h++ {
		if chance[h] < RainKeep {
			continue
		}
		if n := len(rained); n > 0 && rained[n-1][1] == h {
			rained[n-1][1] = h + 1
		} else {
			rained = append(rained, [2]int{h, h + 1})
		}
	}
	data["rained"] = rained
	from, to := -1, -1
	if st != nil {
		from, to = st.From, st.To
	} else {
		for h := now.Hour(); h <= 23; h++ {
			if chance[h] >= RainStart {
				from, to = h, extend(chance, h)
				break
			}
		}
	}
	if from >= 0 {
		data["from"], data["to"], data["peakChance"] = from, to, peak(chance, from, to)
	}
	if st != nil {
		data["spell"] = st
	}
	if s.Pending {
		data["pending"] = true
	}
	return data
}
