package domain

import "time"

// Holiday is a day shops run out before.
type Holiday struct {
	// Name is ramadan, eid_al_fitr, eid_al_adha or christmas; the apps have the words.
	Name, Day string
}

// holidays, in order. 2027: the government's decree of 15 September 2026, and its calendar for Ramadan.
// 2028's three Islamic ones are worked out: set them right when its decree comes, around September 2027.
var holidays = []Holiday{
	{"ramadan", "2027-02-08"}, {"eid_al_fitr", "2027-03-10"}, {"eid_al_adha", "2027-05-17"}, {"christmas", "2027-12-25"},
	{"ramadan", "2028-01-28"}, {"eid_al_fitr", "2028-02-26"}, {"eid_al_adha", "2028-05-05"}, {"christmas", "2028-12-25"},
}

// HolidayAhead is the holiday coming within the days that ask for more stock, if any.
func HolidayAhead(today time.Time) (Holiday, bool) {
	from := today.AddDate(0, 0, 1).Format(time.DateOnly)
	to := today.AddDate(0, 0, supplyHolidayAhead).Format(time.DateOnly)
	for _, h := range holidays {
		if h.Day >= from && h.Day <= to {
			return h, true
		}
	}
	return Holiday{}, false
}

// HolidaysRunOut: the list ends within 90 days, so the next year's belong in it.
func HolidaysRunOut(today time.Time) bool {
	return holidays[len(holidays)-1].Day < today.AddDate(0, 0, 90).Format(time.DateOnly)
}
