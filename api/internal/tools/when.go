package tools

import (
	"fmt"
	"strings"
	"time"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
)

// rangeWords is what a tool's "when" takes; the tool works the dates out, never the model (item 35).
const rangeWords = "today, yesterday, this_week, last_week, this_month, last_month, this_pay_period, last_pay_period, a date (2026-12-20), or two dates (2026-12-01..2026-12-20)"

// now is the clock, in the stores' time zone; tests may move it.
var now = func() time.Time { return time.Now().In(domain.WIB) }

// dates turns a when into its first and last day, both included. Empty is today.
func dates(when string) (from, to string, err error) {
	today := now()
	day := func(t time.Time) string { return t.Format(time.DateOnly) }
	monday := today.AddDate(0, 0, -((int(today.Weekday()) + 6) % 7))
	first := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, domain.WIB)
	switch w := strings.TrimSpace(strings.ToLower(when)); w {
	case "", "today":
		return day(today), day(today), nil
	case "yesterday":
		y := today.AddDate(0, 0, -1)
		return day(y), day(y), nil
	case "this_week":
		return day(monday), day(today), nil
	case "last_week":
		return day(monday.AddDate(0, 0, -7)), day(monday.AddDate(0, 0, -1)), nil
	case "this_month":
		return day(first), day(today), nil
	case "last_month":
		return day(first.AddDate(0, -1, 0)), day(first.AddDate(0, 0, -1)), nil
	default:
		a, b, two := strings.Cut(w, "..")
		if !two {
			b = a
		}
		fa, errA := time.ParseInLocation(time.DateOnly, strings.TrimSpace(a), domain.WIB)
		fb, errB := time.ParseInLocation(time.DateOnly, strings.TrimSpace(b), domain.WIB)
		if errA != nil || errB != nil || fb.Before(fa) {
			return "", "", fmt.Errorf("when %q: use %s", when, rangeWords)
		}
		if fb.Sub(fa) > 400*24*time.Hour {
			return "", "", fmt.Errorf("when %q: at most 400 days", when)
		}
		return day(fa), day(fb), nil
	}
}

// dates is the package's dates with the business's pay periods too.
func (s *Session) dates(when string) (from, to string, err error) {
	w := strings.TrimSpace(strings.ToLower(when))
	if w != "this_pay_period" && w != "last_pay_period" {
		return dates(when)
	}
	start, end, err := domain.PayWindow(now(), s.Me.PayFrequency)
	if err != nil {
		return "", "", err
	}
	if w == "last_pay_period" {
		start, end, err = domain.PayWindow(start.AddDate(0, 0, -1), s.Me.PayFrequency)
	}
	return start.Format(time.DateOnly), end.Format(time.DateOnly), err
}

// wib writes a UTC time from a route as the stores' clock, always with its date: "2026-12-20 10:36".
func wib(raw string) string {
	if raw == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return raw
	}
	return wibTime(t)
}

func wibTime(t time.Time) string { return t.In(domain.WIB).Format("2006-01-02 15:04") }
