package domain

import (
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Supply's rules (tasks 149, 156, 158): stock is counted in whole units, the ones on the shelf. The app works
// out what the cups sold took, with decimals; people only put it right.

// Round3 is an amount as it is kept.
func Round3(v float64) float64 { return math.Round(v*1000) / 1000 }

// Gram is the one unit that is weighed, for loose things (task 171); the others are counted.
const Gram = "gram"

var unitWords = map[string]string{
	"pcs": "pcs", "pc": "pcs", "piece": "pcs", "pieces": "pcs", "buah": "pcs", "biji": "pcs",
	"bottle": "bottle", "bottles": "bottle", "botol": "bottle", "btl": "bottle",
	"pack": "pack", "packs": "pack", "pak": "pack", "bungkus": "pack", "bag": "pack", "bags": "pack",
	"sack": "sack", "sacks": "sack", "karung": "sack", "sak": "sack",
	"box": "box", "boxes": "box", "carton": "box", "cartons": "box", "dus": "box", "kardus": "box", "karton": "box",
	Gram: Gram, "g": Gram, "gr": Gram, "grams": Gram,
}

// SupplyUnit is a unit by its short name; empty: not one we count in (kg, a cup).
func SupplyUnit(s string) string { return unitWords[strings.ToLower(strings.TrimSpace(s))] }

// SupplyUnitMeant: a line said in another unit most likely means the item's own. A receipt says pcs of
// anything, and people say a pack of what comes in bottles; a box or a sack holds several.
func SupplyUnitMeant(said, own string) bool {
	said = SupplyUnit(said)
	each := func(u string) bool { return u == "pack" || u == "bottle" }
	return said != own && own != "pcs" && own != Gram && (said == "pcs" || each(said) && each(own))
}

// SupplyName is a name off a receipt: receipts shout, our list doesn't.
func SupplyName(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" || s != strings.ToUpper(s) {
		return s
	}
	first, n := utf8.DecodeRuneInString(s)
	return string(first) + strings.ToLower(s[n:])
}

// SupplyWhole is what is left as people count it, in whole ones. A count of 20 is 20 full ones and usually one
// in use, so it turns 19 when half of one is gone. Below 0: more was used than there was.
func SupplyWhole(v float64) int { return int(math.Floor(v + 0.5)) }

// SupplyDaysLeft is how many whole days left lasts when a day uses perDay; false when nothing uses it.
func SupplyDaysLeft(left, perDay float64) (int, bool) {
	if perDay <= 0 {
		return 0, false
	}
	return int(math.Floor(max(0, left) / perDay)), true
}

// SupplyNormalDays is how many full days a normal day is the average of: the last 14, or fewer when the
// first sale is younger than that; 0: none yet.
func SupplyNormalDays(first, today time.Time) int {
	if first.IsZero() {
		return 0
	}
	return max(0, min(14, int(today.Sub(first).Hours()/24)))
}

// SupplyWhen is when a purchase counts from, against the item's last count (zero: never counted).
type SupplyWhen struct {
	At time.Time
	// Counted: that count already saw it, so it does not add to what is left.
	Counted bool
	// Ask: bought the day of the count, so only the person knows.
	Ask bool
}

// SupplyAt places a purchase bought on day (its midnight in WIB): now when that is today, noon for an
// earlier day; inCount, when said, puts it just before or just after the last count.
func SupplyAt(day, now, count time.Time, inCount *bool) SupplyWhen {
	w := SupplyWhen{At: day.Add(12 * time.Hour)}
	if sameDay(day, now) {
		w.At = now
	}
	if count.IsZero() {
		return w
	}
	w.Ask = sameDay(day, count)
	switch {
	case inCount == nil:
	case *inCount && w.At.After(count):
		w.At = count.Add(-time.Millisecond)
	case !*inCount && !w.At.After(count):
		w.At = count.Add(time.Millisecond)
	}
	w.Counted = !w.At.After(count)
	return w
}

func sameDay(a, b time.Time) bool {
	return a.In(WIB).Format(time.DateOnly) == b.In(WIB).Format(time.DateOnly)
}

// SupplyCount is one count of an item, with what was bought and how many cups of its products were sold since
// the count before it.
type SupplyCount struct {
	At      time.Time
	Counted float64
	// Same: it said what the app thought, so perhaps nobody looked.
	Same   bool
	Bought float64
	Cups   int64
}

const (
	supplyLessons = 4   // the last counts that say how much a cup takes, together
	supplyEnough  = 5.0 // packs or bottles gone before the counts replace the recipe
	gramsEnough   = 500.0
	supplyApart   = 1.25
)

// SupplyCup is how much of an item one cup takes.
type SupplyCup struct {
	// Takes is what the app reckons with; 0: not known, it does not go down by itself.
	Takes float64
	// Recipe and Counts are what each says by itself; 0: nothing.
	Recipe, Counts float64
}

// Apart: the recipe and the counts say something clearly different.
func (c SupplyCup) Apart() bool {
	if c.Recipe <= 0 || c.Counts <= 0 {
		return false
	}
	r := c.Counts / c.Recipe
	return r >= supplyApart || r <= 1/supplyApart
}

// SupplyPerCup starts from the recipe (0: none) and is put right by the counts, the oldest first. Nothing is
// learned from a count that agreed with the app, from one higher than there could be, or from any but the
// last of a day (a typo and its fix).
func SupplyPerCup(recipe float64, unit string, counts []SupplyCount) SupplyCup {
	type lesson struct {
		gone float64
		cups int64
	}
	var lessons []lesson
	var from *SupplyCount
	var bought float64
	var cups int64
	for i, c := range counts {
		bought += c.Bought
		cups += c.Cups
		again := slices.ContainsFunc(counts[i+1:], func(l SupplyCount) bool { return !l.Same && sameDay(l.At, c.At) })
		if c.Same || again {
			if from == nil {
				bought, cups = 0, 0
			}
			continue
		}
		if from != nil {
			if gone := from.Counted + bought - c.Counted; gone >= 0 && cups > 0 {
				lessons = append(lessons, lesson{gone, cups})
			}
		}
		from, bought, cups = &counts[i], 0, 0
	}
	var gone float64
	var sold int64
	for _, l := range lessons[max(0, len(lessons)-supplyLessons):] {
		gone += l.gone
		sold += l.cups
	}
	out := SupplyCup{Takes: recipe, Recipe: recipe}
	enough := supplyEnough
	if unit == Gram {
		enough = gramsEnough
	}
	if recipe > 0 && gone >= enough || recipe <= 0 && len(lessons) >= 2 && gone > 0 {
		out.Counts = gone / float64(sold)
		out.Takes = out.Counts
	}
	return out
}

// SupplyWeek is what a week uses, to one decimal.
func SupplyWeek(perDay float64) float64 { return math.Round(perDay*70) / 10 }

// SupplyCheckDue is whether this week's stock check is still to be done: since Monday, none was.
func SupplyCheckDue(last, now time.Time) bool {
	now = now.In(WIB)
	monday := time.Date(now.Year(), now.Month(), now.Day()-(int(now.Weekday())+6)%7, 0, 0, 0, 0, WIB)
	return last.Before(monday)
}

// SupplyMarket is the market price an item goes with, by its name; empty: none.
func SupplyMarket(name string) string {
	for _, w := range strings.Fields(strings.ToLower(name)) {
		if w == "sugar" || w == "gula" {
			return "sugar"
		}
	}
	return ""
}

// The numbers the messages start with (task 151), each here once.
const (
	// SupplyLowDays: under this many days an item is low, until an admin sets another number.
	SupplyLowDays = 3
	// supplyHolidayAhead: from this many days before a holiday, stock should last supplyMoreDays.
	supplyHolidayAhead = 10
	supplyMoreDays     = 7
	supplyUpFrom       = 3 // percent: a price under this has not really gone up
)

// SupplyNeed is an item as the morning's warning sees it.
type SupplyNeed struct {
	// Left is nil when it was never counted; PerDay is 0 when nothing takes from it by itself.
	Left   *float64
	PerDay float64
	// LowDays is the business's own number: under it, the item is low.
	LowDays int
	// More: something is coming, so it should last supplyMoreDays.
	More bool
}

func (n SupplyNeed) under(days int) bool {
	if n.Left == nil {
		return false
	}
	left, ok := SupplyDaysLeft(*n.Left, n.PerDay)
	return ok && left < days
}

// Low: it runs out soon. The screens and VIP's message both go by this.
func (n SupplyNeed) Low() bool { return n.under(n.LowDays) }

// LowForMore: nor does it last while something is coming.
func (n SupplyNeed) LowForMore() bool { return n.More && n.under(supplyMoreDays) }

// SupplyUp is by how many percent a price went up; 0: not enough to say.
func SupplyUp(now, before float64) int {
	if before <= 0 {
		return 0
	}
	if p := (now/before - 1) * 100; p >= supplyUpFrom-1e-9 {
		return int(math.Round(p))
	}
	return 0
}
