package domain

import (
	"slices"
	"time"
)

// Timing is when something runs each day, in minutes from midnight (WIB): at From, then every Every
// minutes until Until. Every 0 is once a day.
type Timing struct {
	From, Until, Every int
	// Days it runs on; none is every day.
	Days []time.Weekday
}

// DailyAt is once a day at h:m.
func DailyAt(h, m int) Timing { return Timing{From: h*60 + m, Until: h*60 + m} }

// AllDayEvery is every n minutes of the whole day.
func AllDayEvery(n int) Timing { return Timing{Until: 24*60 - 1, Every: n} }

// on is its times on now's day, in order.
func (t Timing) on(now time.Time) []time.Time {
	if len(t.Days) > 0 && !slices.Contains(t.Days, now.Weekday()) {
		return nil
	}
	var out []time.Time
	for m := t.From; m <= t.Until; m += t.Every {
		out = append(out, time.Date(now.Year(), now.Month(), now.Day(), 0, m, 0, 0, WIB))
		if t.Every <= 0 {
			break
		}
	}
	return out
}

// Next is its first time after now; River reads the system's schedules by it.
func (t Timing) Next(now time.Time) time.Time {
	now = now.In(WIB)
	for d := range 8 {
		for _, at := range t.on(now.AddDate(0, 0, d)) {
			if at.After(now) {
				return at
			}
		}
	}
	return time.Time{}
}

// Last is its newest time up to now, today's or yesterday's; zero when there was none.
func (t Timing) Last(now time.Time) time.Time {
	now = now.In(WIB)
	for d := range 2 {
		for _, at := range slices.Backward(t.on(now.AddDate(0, 0, -d))) {
			if !at.After(now) {
				return at
			}
		}
	}
	return time.Time{}
}

// The messages chat says by itself at a time (task 173).
const (
	DaySummaryMessage   = "day_summary"
	PayTotalMessage     = "pay_total"
	SupplyNewsMessage   = "supply_warning"
	SupplyLowMessage    = "supply_low"
	SupplyCheckMessage  = "supply_reminder"
	BalanceCheckMessage = "balance_reminder"
	PushReminderMessage = "push_reminder"
)

// MessageSchedule is a message's normal times, and the hours a business may move it within.
type MessageSchedule struct {
	ID               string
	Normal           Timing
	Earliest, Latest int
}

// MessageSchedules, in the order they are sent and shown.
var MessageSchedules = []MessageSchedule{
	// In the evening only: earlier, it would sum up half a day.
	{DaySummaryMessage, DailyAt(23, 30), 18 * 60, 23*60 + 30},
	{PayTotalMessage, DailyAt(8, 0), 5 * 60, 21 * 60},
	{SupplyNewsMessage, DailyAt(8, 0), 5 * 60, 21 * 60},
	{SupplyLowMessage, Timing{From: 10 * 60, Until: 20 * 60, Every: 2 * 60}, 5 * 60, 21 * 60},
	// Tuesday: once more when nobody did it.
	{SupplyCheckMessage, Timing{From: 8 * 60, Until: 8 * 60, Days: []time.Weekday{time.Monday, time.Tuesday}}, 5 * 60, 21 * 60},
	{BalanceCheckMessage, Timing{From: 9 * 60, Until: 9 * 60, Days: []time.Weekday{time.Monday}}, 5 * 60, 21 * 60},
	{PushReminderMessage, Timing{From: 10 * 60, Until: 10 * 60, Days: []time.Weekday{time.Monday}}, 5 * 60, 21 * 60},
}

// FindMessageSchedule is the message called id.
func FindMessageSchedule(id string) (MessageSchedule, bool) {
	i := slices.IndexFunc(MessageSchedules, func(m MessageSchedule) bool { return m.ID == id })
	if i < 0 {
		return MessageSchedule{}, false
	}
	return MessageSchedules[i], true
}

// Moved is its timing with a business's own times; false when they are outside what it allows. The days,
// and whether it is once a day, stay.
func (m MessageSchedule) Moved(from, until, every int) (Timing, bool) {
	t := m.Normal
	if t.Every == 0 {
		until, every = from, 0
	} else if every < 60 || every%60 != 0 {
		return t, false
	}
	t.From, t.Until, t.Every = from, until, every
	return t, from >= m.Earliest && until <= m.Latest && until >= from && from%30 == 0 && until%30 == 0
}

// messageCatchUp: a time missed while the worker was down is still sent this much later.
const messageCatchUp = 2 * time.Hour

// Due is the time it should have run by now, if any. changed is when its times were last changed (zero:
// never): one from before then is not sent, so turning it on sends nothing until its next time.
func (t Timing) Due(now, changed time.Time) (time.Time, bool) {
	at := t.Last(now)
	return at, !at.IsZero() && now.Sub(at) < messageCatchUp && at.After(changed)
}
