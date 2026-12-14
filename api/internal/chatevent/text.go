package chatevent

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
)

// picker chooses the English or the Indonesian words.
func picker(lang string) func(e, i string) string {
	return func(e, i string) string {
		if lang == "en" {
			return e
		}
		return i
	}
}

// Text is an event in lang ("en" or "id"): the body kept for old builds, and the push. The
// phone's own copy is packages/chat/events.ts; the two say the same.
func Text(event string, d map[string]any, lang string) string {
	pick := picker(lang)
	switch event {
	case DaySummary:
		cups := num(d["cups"])
		s := pick("Day recap", "Rekap hari")
		if day, err := time.Parse(time.DateOnly, str(d["date"])); err == nil {
			s += ", " + dayName(day, lang)
		}
		s += ": " + count(cups) + " cups · " + Money(num(d["sales"]))
		if prev, ok := d["prevCups"]; ok && prev != nil {
			diff := cups - num(prev)
			s += " · " + signed(diff) + pick(" cups on yesterday", " cups dari kemarin")
		}
		if avg, ok := d["avgCups"]; ok && avg != nil && num(avg) > 0 {
			pct := math.Round((cups - num(avg)) / num(avg) * 100)
			switch {
			case pct > 0:
				s += " · " + count(pct) + pick("% above the 7-day average", "% di atas rata-rata 7 hari")
			case pct < 0:
				s += " · " + count(-pct) + pick("% below the 7-day average", "% di bawah rata-rata 7 hari")
			default:
				s += pick(" · on the 7-day average", " · sama dengan rata-rata 7 hari")
			}
		}
		return s
	case RainStarted:
		if _, ok := d["from"]; ok {
			return weatherUpdate(pick, fmt.Sprintf(pick("Rain likely from %s to %s, most at %s (%s%%)", "Kemungkinan hujan dari %s sampai %s, paling deras %s (%s%%)"),
				clock(d["from"]), clock(d["to"]), clock(d["peak"]), count(num(d["peakChance"]))))
		}
		return weatherUpdate(pick, pick("Rain likely in the next 2 hours (", "Kemungkinan hujan dalam 2 jam ke depan (")+count(num(d["chance"]))+"%)")
	case RainStopped:
		if _, ok := d["hours"]; ok {
			return weatherUpdate(pick, fmt.Sprintf(pick("No more rain expected for the next 3 hours (%s%%)", "Tidak ada hujan untuk 3 jam ke depan (%s%%)"), count(num(d["chance"]))))
		}
		return weatherUpdate(pick, pick("Rain chance down to ", "Peluang hujan turun ke ")+count(num(d["chance"]))+"%")
	case WeatherDay:
		// The day it is for, simply (task 082); its rain is on the card.
		day, err := time.Parse(time.DateOnly, str(d["date"]))
		if err != nil {
			return pick("Weather today", "Cuaca hari ini")
		}
		return pick("Weather today, ", "Cuaca hari ini, ") + dayName(day, lang)
	case WeatherLine:
		return weatherUpdate(pick, weatherLine(d, pick))
	case PayoutPaid:
		period := Period(str(d["start"]), str(d["end"]), lang)
		total := Money(num(d["total"]))
		if d["vip"] == true {
			return fmt.Sprintf(pick("%s paid %s %s for %s", "%s membayar %s %s untuk %s"), str(d["payer"]), str(d["name"]), total, period)
		}
		return fmt.Sprintf(pick("Your pay for %s was paid: %s", "Gaji kamu untuk %s sudah dibayar: %s"), period, total)
	case PayoutChanged:
		return fmt.Sprintf(pick("%s changed %s's pay for %s: %s → %s", "%s mengubah gaji %s untuk %s: %s → %s"),
			str(d["payer"]), str(d["name"]), Period(str(d["start"]), str(d["end"]), lang), Money(num(d["before"])), Money(num(d["total"])))
	case PayTotal:
		period := Period(str(d["start"]), str(d["end"]), lang)
		return fmt.Sprintf(pick("Pay for %s: %s for %s people", "Gaji %s: %s untuk %s orang"), period, Money(num(d["total"])), count(num(d["people"])))
	case PayAllPaid:
		period := Period(str(d["start"]), str(d["end"]), lang)
		return fmt.Sprintf(pick("Everyone is paid for %s: %s 🎉\nThank you all for this week, see you next week!",
			"Semua sudah dibayar untuk %s: %s 🎉\nTerima kasih untuk minggu ini, sampai jumpa minggu depan!"), period, Money(num(d["total"])))
	case Release:
		return pick("What's new in ", "Yang baru di ") + str(d["version"])
	case DayFixed:
		return dayFixed(d, lang)
	}
	return ""
}

// weatherLine is a line in the weather card's thread: rain coming, its end moving, stopping.
func weatherLine(d map[string]any, pick func(e, i string) string) string {
	switch str(d["kind"]) {
	case LineComing:
		n := int(num(d["to"]) - num(d["from"]))
		long := pick(fmt.Sprintf("about %d hours", n), fmt.Sprintf("sekitar %d jam", n))
		if n <= 1 {
			long = pick("about an hour", "sekitar satu jam")
		}
		return fmt.Sprintf(pick("Rain from %s, %s (%s%%)", "Hujan mulai %s, %s (%s%%)"), clock(d["from"]), long, count(num(d["chance"])))
	case LineUntil:
		if d["raining"] == true {
			return fmt.Sprintf(pick("Rain now until about %s", "Hujan sekarang sampai sekitar %s"), clock(d["to"]))
		}
		return fmt.Sprintf(pick("Rain from %s, now until about %s", "Hujan mulai %s, sekarang sampai sekitar %s"), clock(d["from"]), clock(d["to"]))
	case LineStopping:
		return fmt.Sprintf(pick("Rain stopping around %s", "Hujan berhenti sekitar %s"), clock(d["to"]))
	case LineOff:
		return pick("No rain expected after all", "Ternyata tidak jadi hujan")
	}
	return ""
}

// weatherUpdate says what a rain line is about, where it is read on its own (a push, Activity).
func weatherUpdate(pick func(e, i string) string, s string) string {
	if s == "" {
		return ""
	}
	r, n := utf8.DecodeRuneInString(s)
	return pick("Weather update: ", "Info cuaca: ") + string(unicode.ToLower(r)) + s[n:]
}

// clock is an hour of the day, 14:00.
func clock(v any) string { return fmt.Sprintf("%02d:00", int(num(v))%24) }

var monthsID = [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

// Period is "17–23 Nov", or "28 Okt–3 Nov" across a month.
func Period(start, end, lang string) string {
	a, errA := time.Parse(time.DateOnly, start)
	b, errB := time.Parse(time.DateOnly, end)
	if errA != nil || errB != nil {
		return start + "–" + end
	}
	month := func(t time.Time) string {
		if lang == "en" {
			return t.Format("Jan")
		}
		return monthsID[t.Month()-1]
	}
	if a.Month() == b.Month() {
		return fmt.Sprintf("%d–%d %s", a.Day(), b.Day(), month(b))
	}
	return fmt.Sprintf("%d %s–%d %s", a.Day(), month(a), b.Day(), month(b))
}

// Money is "Rp 1.420.000", as the apps write it.
func Money(n float64) string {
	if n < 0 {
		return "-Rp " + count(-n)
	}
	return "Rp " + count(n)
}

// count is 6.203: a dot between thousands, whatever the language.
func count(n float64) string {
	s := strconv.FormatInt(int64(math.Round(n)), 10)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

func signed(n float64) string {
	if n > 0 {
		return "+" + count(n)
	}
	if n < 0 {
		return "−" + count(-n)
	}
	return "±0"
}

func num(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case int32:
		return float64(x)
	}
	return 0
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

// dayName is "Sun 7 Dec", or "Min 7 Des".
func dayName(day time.Time, lang string) string {
	names := [...]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	month := day.Format("Jan")
	if lang != "en" {
		names = [...]string{"Min", "Sen", "Sel", "Rab", "Kam", "Jum", "Sab"}
		month = monthsID[day.Month()-1]
	}
	return fmt.Sprintf("%s %d %s", names[day.Weekday()], day.Day(), month)
}

// dayFixed is "Day fixed, Sun 7 Dec · Owner: counted cash Rp 1.200.000 → Rp 1.240.000 · Counted twice".
func dayFixed(d map[string]any, lang string) string {
	pick := picker(lang)
	before, after := Money(num(d["before"])), Money(num(d["after"]))
	var what string
	switch str(d["kind"]) {
	case "opening":
		what = pick("opening balance ", "saldo awal ") + before + " → " + after
	case "counted":
		what = pick("counted cash ", "kas dihitung ") + before + " → " + after
	case "expense_added":
		what = pick("added expense ", "menambah pengeluaran ") + str(d["type"]) + " " + after
	case "expense_changed":
		what = pick("expense ", "pengeluaran ") + str(d["type"]) + " " + before + " → " + after
	case "expense_removed":
		what = pick("removed expense ", "menghapus pengeluaran ") + str(d["type"]) + " " + before
	case "order_changed":
		what = pick("order at ", "pesanan jam ") + orderClock(d["at"]) + " " + before + " → " + after
	case "order_deleted":
		what = pick("deleted the order at ", "menghapus pesanan jam ") + orderClock(d["at"]) + " " + before
	}
	s := pick("Day fixed", "Hari diperbaiki")
	if day, err := time.Parse(time.DateOnly, str(d["date"])); err == nil {
		s += ", " + dayName(day, lang)
	}
	s += " · " + str(d["by"]) + ": " + what
	if n := str(d["note"]); n != "" {
		s += " · " + n
	}
	return s
}

// orderClock is an order's time in the stores' zone, 14:05.
func orderClock(v any) string {
	t, err := time.Parse(time.RFC3339, str(v))
	if err != nil {
		return ""
	}
	return t.In(domain.WIB).Format("15:04")
}
