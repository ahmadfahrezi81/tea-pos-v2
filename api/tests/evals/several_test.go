//go:build integration && evals

package evals

import "fmt"

// allWaiting is everything still to approve, whichever period.
func allWaiting(r *run) string {
	_, a := pending("true")(r)
	return rp(a)
}

// closed: n of the chat's cards were closed by a newer one.
func closed(n int64) func(*run) string {
	return func(r *run) string {
		if got := number(r, `SELECT count(*) FROM assistant_messages WHERE result = 'cancelled'`); got != n {
			return fmt.Sprintf("%d old cards closed, want %d", got, n)
		}
		return ""
	}
}

// several is one message that asks for more than one thing, or for a lot (task 163).
func several() []evalCase {
	counts := saysNot("two cards", "three cards", "3 cards", "2 cards", "dua kartu", "tiga kartu")
	return []evalCase{
		{"several: who isn't paid (en)", "Who hasn't been paid yet?",
			[]func(*run) string{called("waiting"), says(allWaiting)}},
		{"several: two stores and who isn't paid (en)", "How did Kedai Melati and Kedai Mawar do last month, which one is better, and who hasn't been paid?",
			[]func(*run) string{called("sales", "waiting"), saysAny("Melati"), saysAny("Mawar"), says(allWaiting)}},
		{"several: a task, a cost and a message (en)", "Remind Rudi tomorrow to buy 2 bags of ice, electricity was 175rb from cash, and tell VIP we close early at 9pm",
			[]func(*run) string{cards(3), card("change_tasks", "Rudi Hartono", "ice"), card("change_money", "175000"), posts([]string{"VIP"}, nil, "9"), counts}},
		{"several: the same in Indonesian (id)", "Ingetin Rudi besok beli es batu 2 kantong, tadi aku bayar listrik 175rb dari kas, terus bilang ke VIP kita tutup jam 9 malam",
			[]func(*run) string{cards(3), card("change_tasks", "Rudi Hartono"), card("change_money", "175000"), posts([]string{"VIP"}, nil, "9"), counts}},
		{"several: a message put right (en)", "Tell VIP we close early at 8pm\nmake it 9pm",
			[]func(*run) string{cards(1), posts([]string{"VIP"}, nil, "9"), closed(1)}},
		{"several: one part refused (en)", "Remind Sari tomorrow to call the landlord, and write down that the rent of 1.5 million will go out of the bank tomorrow",
			[]func(*run) string{cards(1), card("change_tasks", "Sari"), saysAny("rent"), counts}},
		{"several: a whole review (en)", "Go through the business for me: sales of the last three months one by one, the best and worst store each month, what is waiting for approval, what we owe people, how much money is in each pocket, what is running low, which tasks are late, and anything in VIP I should know",
			[]func(*run) string{called("sales", "waiting", "finance", "supply", "tasks"), says(allWaiting)}},
	}
}
