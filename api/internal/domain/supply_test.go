package domain

import (
	"math"
	"testing"
	"time"
)

func TestSupplyUnit(t *testing.T) {
	for said, want := range map[string]string{
		"Karung": "sack", " pak ": "pack", "botol": "bottle", "dus": "box", "buah": "pcs", "kg": "", "gram": "gram", "G": "gram", "cups": "", "": "",
	} {
		if got := SupplyUnit(said); got != want {
			t.Errorf("%q is %q, want %q", said, got, want)
		}
	}
}

func TestSupplyUnitMeant(t *testing.T) {
	for _, c := range []struct {
		said, own string
		want      bool
	}{
		{"pcs", "pack", true}, {"buah", "bottle", true}, {"pak", "bottle", true}, {"botol", "pack", true},
		{"pack", "pack", false}, {"box", "pack", false}, {"karung", "pack", false}, {"pcs", "pcs", false},
		{"pack", "pcs", false}, {"kg", "pack", false}, {"", "pack", false}, {"pcs", "gram", false}, {"gram", "pack", false},
	} {
		if got := SupplyUnitMeant(c.said, c.own); got != c.want {
			t.Errorf("%q of what is counted by the %s: %v", c.said, c.own, got)
		}
	}
}

func TestSupplyDaysLeft(t *testing.T) {
	for name, c := range map[string]struct {
		left, perDay float64
		days         int
		ok           bool
	}{
		"13 and a bit": {1640, 120, 13, true}, "below zero": {-2, 6, 0, true}, "nothing uses it": {5, 0, 0, false},
	} {
		if d, ok := SupplyDaysLeft(c.left, c.perDay); d != c.days || ok != c.ok {
			t.Errorf("%s: %d %v", name, d, ok)
		}
	}
	for v, want := range map[float64]int{20: 20, 19.6: 20, 19.4: 19, 0.4: 0, -0.4: 0, -2: -2} {
		if got := SupplyWhole(v); got != want {
			t.Errorf("%v left shows %d, want %d", v, got, want)
		}
	}
}

func TestSupplyNormalDays(t *testing.T) {
	today := time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	for first, want := range map[time.Time]int{{}: 0, today: 0, today.AddDate(0, 0, -5): 5, today.AddDate(0, -3, 0): 14} {
		if got := SupplyNormalDays(first, today); got != want {
			t.Errorf("since %v: %d, want %d", first, got, want)
		}
	}
}

func TestSupplyAt(t *testing.T) {
	at := func(d, h int) time.Time { return time.Date(2026, 12, d, h, 0, 0, 0, WIB) }
	yes, no := true, false
	now, count := at(24, 15), at(22, 9)
	for name, c := range map[string]struct {
		day, count   time.Time
		inCount      *bool
		at           time.Time
		counted, ask bool
	}{
		"today":                        {at(24, 0), count, nil, now, false, false},
		"never counted":                {at(20, 0), time.Time{}, nil, at(20, 12), false, false},
		"after the count":              {at(23, 0), count, nil, at(23, 12), false, false},
		"before the count":             {at(20, 0), count, nil, at(20, 12), true, false},
		"before, but not on the shelf": {at(20, 0), count, &no, count.Add(time.Millisecond), false, false},
		"the count's day":              {at(22, 0), count, nil, at(22, 12), false, true},
		"the count's day, in it":       {at(22, 0), count, &yes, count.Add(-time.Millisecond), true, true},
		"today, counted this morning":  {at(24, 0), at(24, 8), &yes, at(24, 8).Add(-time.Millisecond), true, true},
		"after, yes changes nothing":   {at(20, 0), count, &yes, at(20, 12), true, false},
	} {
		got := SupplyAt(c.day, now, c.count, c.inCount)
		if !got.At.Equal(c.at) || got.Counted != c.counted || got.Ask != c.ask {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

// The counts are weekly unless said otherwise; 1.000 cups a week at 20 a pack is 50 packs.
func TestSupplyPerCup(t *testing.T) {
	day := func(d, hour int) time.Time { return time.Date(2026, 11, d, hour, 0, 0, 0, WIB) }
	first := SupplyCount{At: day(1, 9), Counted: 100}
	week := func(n int, counted, bought float64) SupplyCount {
		return SupplyCount{At: day(1+7*n, 9), Counted: counted, Bought: bought, Cups: 1000}
	}
	same := func(c SupplyCount) SupplyCount { c.Same = true; return c }
	for name, c := range map[string]struct {
		recipe float64
		counts []SupplyCount
		takes  float64
		apart  bool
	}{
		"nothing known":                  {0, nil, 0, false},
		"only the recipe":                {0.05, []SupplyCount{first}, 0.05, false},
		"the counts put it right":        {0.05, []SupplyCount{first, week(1, 40, 0)}, 0.06, false},
		"far from the recipe":            {0.05, []SupplyCount{first, week(1, 20, 0)}, 0.08, true},
		"too little gone to say":         {0.002, []SupplyCount{first, week(1, 96, 0)}, 0.002, false},
		"bought in between":              {0.05, []SupplyCount{first, week(1, 90, 50)}, 0.06, false},
		"no recipe, two counts":          {0, []SupplyCount{first, week(1, 40, 0)}, 0, false},
		"no recipe, the third":           {0, []SupplyCount{first, week(1, 40, 0), week(2, 100, 100)}, 0.05, false},
		"agreed with the app":            {0.05, []SupplyCount{first, same(week(1, 50, 0)), week(2, 80, 100)}, 0.06, false},
		"only agreed":                    {0.05, []SupplyCount{first, same(week(1, 50, 0))}, 0.05, false},
		"higher than there could be":     {0.05, []SupplyCount{first, week(1, 120, 0)}, 0.05, false},
		"and it starts again from there": {0.05, []SupplyCount{first, week(1, 120, 0), week(2, 60, 0)}, 0.06, false},
		"only the last 4 together":       {0.05, []SupplyCount{first, week(1, 0, 0), week(2, 40, 100), week(3, 80, 100), week(4, 20, 0), week(5, 60, 100)}, 0.06, false},
		"nothing sold":                   {0.05, []SupplyCount{first, {At: day(8, 9), Counted: 50}}, 0.05, false},
	} {
		got := SupplyPerCup(c.recipe, "pack", c.counts)
		if math.Abs(got.Takes-c.takes) > 1e-9 || got.Apart() != c.apart {
			t.Errorf("%s: %+v, want %v", name, got, c.takes)
		}
	}
	// 20 typed for 25 and put right the same day: only the 25 counts, and it takes in what the 20 had.
	typo := []SupplyCount{first, {At: day(8, 9), Counted: 20, Cups: 990}, {At: day(8, 10), Counted: 40, Cups: 10}}
	if got := SupplyPerCup(0.05, "pack", typo).Takes; math.Abs(got-0.06) > 1e-9 {
		t.Errorf("a typo and its fix: %v", got)
	}
	// The same on the very first day.
	if got := SupplyPerCup(0.05, "pack", []SupplyCount{{At: day(1, 8), Counted: 10}, first, week(1, 40, 0)}).Takes; math.Abs(got-0.06) > 1e-9 {
		t.Errorf("the first count put right: %v", got)
	}
}

func TestSupplyCheckDue(t *testing.T) {
	at := func(d, h int) time.Time { return time.Date(2026, 12, d, h, 0, 0, 0, WIB) }
	// 2026-12-21 is a Monday.
	for name, c := range map[string]struct {
		last, now time.Time
		due       bool
	}{
		"never":                     {time.Time{}, at(23, 9), true},
		"last week":                 {at(20, 23), at(21, 0), true},
		"this Monday":               {at(21, 0), at(21, 8), false},
		"on Tuesday, seen Sunday":   {at(22, 9), at(27, 23), false},
		"and the Monday after that": {at(22, 9), at(28, 0), true},
	} {
		if got := SupplyCheckDue(c.last, c.now); got != c.due {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestSupplyMarket(t *testing.T) {
	for name, want := range map[string]string{"Sugar": "sugar", "Gula pasir": "sugar", "Tea": "", "Sugarcane juice": ""} {
		if got := SupplyMarket(name); got != want {
			t.Errorf("%s: %q", name, got)
		}
	}
}

func TestSupplyNeed(t *testing.T) {
	left := func(v float64) *float64 { return &v }
	for name, c := range map[string]struct {
		need      SupplyNeed
		low, more bool
	}{
		"15 is 3 days, before a holiday": {SupplyNeed{Left: left(15), PerDay: 5, LowDays: 3, More: true}, false, true},
		"15 is 3 days, no holiday":       {SupplyNeed{Left: left(15), PerDay: 5, LowDays: 3}, false, false},
		"under 3 days":                   {SupplyNeed{Left: left(14), PerDay: 5, LowDays: 3}, true, false},
		"under 7 days, when that is low": {SupplyNeed{Left: left(34), PerDay: 5, LowDays: 7}, true, false},
		"below nothing":                  {SupplyNeed{Left: left(-4), PerDay: 5, LowDays: 3}, true, false},
		"plenty":                         {SupplyNeed{Left: left(90), PerDay: 5, LowDays: 3, More: true}, false, false},
		"never counted":                  {SupplyNeed{PerDay: 5, LowDays: 3, More: true}, false, false},
		"does not go down by itself":     {SupplyNeed{Left: left(2), LowDays: 3}, false, false},
	} {
		if c.need.Low() != c.low || c.need.LowForMore() != c.more {
			t.Errorf("%s: %v %v", name, c.need.Low(), c.need.LowForMore())
		}
	}
}

func TestSupplyUp(t *testing.T) {
	for _, c := range []struct {
		now, before float64
		want        int
	}{{19650, 19050, 3}, {103, 100, 3}, {102.9, 100, 0}, {90, 100, 0}, {150, 100, 50}, {5, 0, 0}} {
		if got := SupplyUp(c.now, c.before); got != c.want {
			t.Errorf("%v from %v: %d, want %d", c.now, c.before, got, c.want)
		}
	}
}

func TestSupplyName(t *testing.T) {
	for s, want := range map[string]string{"KERIPIK  KENTANG BBQ": "Keripik kentang bbq", " Gula Pasir ": "Gula Pasir", "ÉCLAIR": "Éclair", "": ""} {
		if got := SupplyName(s); got != want {
			t.Errorf("%q: %q, want %q", s, got, want)
		}
	}
}

func TestHolidays(t *testing.T) {
	day := func(s string) time.Time { d, _ := time.ParseInLocation(time.DateOnly, s, WIB); return d }
	for s, want := range map[string]string{"2027-02-27": "", "2027-02-28": "eid_al_fitr", "2027-03-09": "eid_al_fitr", "2027-03-10": "", "2027-12-15": "christmas"} {
		if got, _ := HolidayAhead(day(s)); got.Name != want {
			t.Errorf("%s: %q, want %q", s, got.Name, want)
		}
	}
	for i := 1; i < len(holidays); i++ {
		if holidays[i-1].Day >= holidays[i].Day {
			t.Errorf("out of order: %v", holidays[i])
		}
	}
	if HolidaysRunOut(day("2028-09-01")) || !HolidaysRunOut(day("2028-10-01")) {
		t.Error("the list's end is not seen 90 days before")
	}
}
