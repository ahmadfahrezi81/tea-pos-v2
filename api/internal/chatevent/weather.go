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
	// cardHours: the card shows now and the next few hours, as the weather sheet does.
	cardHours = 5
)

// spell is a rain spell the card's thread has told of: its hours [From, To), and whether its
// stop was said. Kept in the card, so each run knows what was said.
type spell struct {
	From int  `json:"from"`
	To   int  `json:"to"`
	Stop bool `json:"stop,omitempty"`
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
	var st *spell
	if found && json.Unmarshal(card.Metadata, &old) == nil {
		if raw, err := json.Marshal(old["spell"]); err == nil && string(raw) != "null" {
			st = &spell{}
			if json.Unmarshal(raw, st) != nil {
				st = nil
			}
		}
	}
	chance := map[int]float64{}
	for _, r := range rows {
		chance[int(r.Hour)] = r.Chance
	}
	st, lines := nextSpell(st, chance, now.Hour())
	data := cardData(rows, chance, now, st)

	if !found {
		// Quiet: the morning card pushes nobody; its thread's lines do.
		if _, err := Post(ctx, tx, nil, Event{Tenant: tenant, Where: Store(storeID), Type: WeatherDay, Data: data, Key: key}); err != nil {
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

// nextSpell is the spell after this run and the lines it says: rain coming (an hour of the next
// two at RainStart%), its end moving, its stop (the next hour under RainKeep%), or no rain after
// all before it began.
func nextSpell(st *spell, chance map[int]float64, now int) (*spell, []map[string]any) {
	if st != nil && now >= st.To {
		st = nil
	}
	if st == nil {
		for h := now; h <= now+2 && h <= 23; h++ {
			if chance[h] >= RainStart {
				to := extend(chance, h)
				return &spell{From: h, To: to}, []map[string]any{{"kind": LineComing, "from": h, "to": to, "chance": peak(chance, h, to)}}
			}
		}
		return nil, nil
	}
	raining := now >= st.From
	to := extend(chance, max(now, st.From))
	switch {
	case !raining && to == st.From:
		return nil, []map[string]any{{"kind": LineOff}}
	case raining && to <= now:
		if st.Stop {
			return nil, nil
		}
		return nil, []map[string]any{{"kind": LineStopping, "to": now}}
	}
	var lines []map[string]any
	if raining && !st.Stop && to-now <= 1 {
		st.Stop = true
		lines = append(lines, map[string]any{"kind": LineStopping, "to": to})
	} else if to != st.To {
		lines = append(lines, map[string]any{"kind": LineUntil, "from": st.From, "to": to, "raining": raining})
	}
	st.To = to
	return st, lines
}

// cardData is the card's numbers: the coming hours as the weather sheet draws them, and the
// day's rain from now (the spell told of, else the next one forecast).
func cardData(rows []store.RainHoursRow, chance map[int]float64, now time.Time, st *spell) map[string]any {
	var hours []map[string]any
	for _, r := range rows {
		if h := int(r.Hour); h >= now.Hour() && h < now.Hour()+cardHours {
			hours = append(hours, map[string]any{"hour": r.Hour, "code": r.WeatherCode, "chance": r.Chance, "temp": r.Temperature})
		}
	}
	data := map[string]any{"date": now.Format(time.DateOnly), "hours": hours}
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
	return data
}
