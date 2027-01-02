package domain

import (
	"testing"
	"time"
)

func wib(t *testing.T, s string) time.Time {
	t.Helper()
	at, err := time.ParseInLocation("2006-01-02 15:04", s, WIB)
	if err != nil {
		t.Fatal(err)
	}
	return at
}

func TestTiming(t *testing.T) {
	low, _ := FindMessageSchedule(SupplyLowMessage)
	check, _ := FindMessageSchedule(SupplyCheckMessage)
	for _, c := range []struct {
		name            string
		timing          Timing
		now, last, next string
	}{
		{"before its time", DailyAt(23, 30), "2026-10-24 23:29", "2026-10-23 23:30", "2026-10-24 23:30"},
		{"on its time", DailyAt(23, 30), "2026-10-24 23:30", "2026-10-24 23:30", "2026-10-25 23:30"},
		{"every 20 minutes", AllDayEvery(20), "2026-10-24 23:45", "2026-10-24 23:40", "2026-10-25 00:00"},
		{"low, in the morning", low.Normal, "2026-10-24 08:00", "2026-10-23 20:00", "2026-10-24 10:00"},
		{"low, in the day", low.Normal, "2026-10-24 14:30", "2026-10-24 14:00", "2026-10-24 16:00"},
		{"low, its last", low.Normal, "2026-10-24 20:00", "2026-10-24 20:00", "2026-10-25 10:00"},
		// 2026-10-20 is a Tuesday.
		{"stock check, Tuesday", check.Normal, "2026-10-20 09:00", "2026-10-20 08:00", "2026-10-26 08:00"},
		{"stock check, Friday", check.Normal, "2026-10-23 09:00", "", "2026-10-26 08:00"},
	} {
		now := wib(t, c.now)
		last := ""
		if at := c.timing.Last(now); !at.IsZero() {
			last = at.Format("2006-01-02 15:04")
		}
		if next := c.timing.Next(now).Format("2006-01-02 15:04"); last != c.last || next != c.next {
			t.Errorf("%s: last %q next %q, want %q and %q", c.name, last, next, c.last, c.next)
		}
	}
}

func TestTimingDue(t *testing.T) {
	night := DailyAt(23, 30)
	for _, c := range []struct {
		name, now, changed string
		want               bool
	}{
		{"on time", "2026-10-24 23:30", "", true},
		{"the worker was down past midnight", "2026-10-25 01:00", "", true},
		{"too late", "2026-10-25 01:30", "", false},
		{"turned on after its time", "2026-10-24 23:40", "2026-10-24 23:35", false},
		{"changed the day before", "2026-10-24 23:40", "2026-10-23 12:00", true},
	} {
		var changed time.Time
		if c.changed != "" {
			changed = wib(t, c.changed)
		}
		if at, due := night.Due(wib(t, c.now), changed); due != c.want || due && at.Format(time.DateOnly) != "2026-10-24" {
			t.Errorf("%s: %v %v, want %v", c.name, at, due, c.want)
		}
	}
}

func TestMoved(t *testing.T) {
	for _, c := range []struct {
		id                 string
		from, until, every int
		want               bool
	}{
		{DaySummaryMessage, 21 * 60, 0, 0, true},
		{DaySummaryMessage, 12 * 60, 0, 0, false},
		{SupplyLowMessage, 9 * 60, 18 * 60, 180, true},
		{SupplyLowMessage, 18 * 60, 9 * 60, 120, false},
		{SupplyLowMessage, 9 * 60, 18 * 60, 30, false},
		{SupplyLowMessage, 9 * 60, 18 * 60, 0, false},
		{PayTotalMessage, 7*60 + 15, 0, 0, false},
		{SupplyCheckMessage, 7 * 60, 0, 0, true},
	} {
		m, _ := FindMessageSchedule(c.id)
		got, ok := m.Moved(c.from, c.until, c.every)
		if ok != c.want || len(got.Days) != len(m.Normal.Days) || m.Normal.Every == 0 && got.Until != got.From {
			t.Errorf("%s %d-%d every %d: %+v %v, want %v", c.id, c.from, c.until, c.every, got, ok, c.want)
		}
	}
}
