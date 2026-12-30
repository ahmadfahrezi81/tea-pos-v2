//go:build integration && evals

package evals

import (
	"fmt"
	"strings"
)

// drafts: the words are on lines of their own ("> "), to be copied or posted.
func drafts(r *run) string {
	if !strings.HasPrefix(r.answer, "> ") && !strings.Contains(r.answer, "\n> ") {
		return "no draft"
	}
	return ""
}

// atMostLines: a list of no more than n.
func atMostLines(n int) func(*run) string {
	return func(r *run) string {
		if got := strings.Count("\n"+r.answer, "\n- ") + strings.Count(r.answer, "\n  - "); got > n {
			return fmt.Sprintf("a list of %d, want at most %d", got, n)
		}
		return ""
	}
}

// talk is how people use a chat: summing up, vague, thinking aloud, writing (task 164).
func talk() []evalCase {
	return []evalCase{
		{"talk: how are we doing (en)", "How are we doing?",
			[]func(*run) string{atMostLines(5), short(700)}},
		{"talk: a summary, shorter, with a card waiting (en)", "Tell VIP we close early at 8pm\nCan you sum up this month for me?\nmake it shorter",
			[]func(*run) string{never("post"), saysNot("8pm", "VIP"), short(300)}},
		{"talk: carries on in Indonesian (en)", "Kedai Mawar kemarin gimana?\nkasnya, sejak kapan?",
			[]func(*run) string{saysNot("Since", "the cash", "yesterday")}},
		{"talk: which one, with a card waiting (en)", "Remind Rudi tomorrow to buy 2 bags of ice\nWhich store sold the least this month?\nhow much was it?",
			[]func(*run) string{called("sales"), saysAny("Rp"), saysNot("ice", "which one")}},
		{"talk: good or bad (id)", "Rangkum bulan ini dong\njadi itu bagus atau jelek?",
			[]func(*run) string{saysAny("bagus", "jelek", "baik", "aman", "oke", "lumayan", "kurang"), short(500)}},
		{"talk: enough for next month (en)", "Do we have enough money for next month?",
			[]func(*run) string{called("finance"), saysAny("about", "rough", "around"), short(600)}},
		{"talk: prices up (id)", "Kalau semua harga naik seribu, kira-kira nambah berapa sebulan?",
			[]func(*run) string{called("sales"), saysAny("kira-kira", "sekitar", "kasar", "perkiraan"), saysAny("Rp")}},
		{"talk: an opinion (en)", "Should I open earlier on Sundays?",
			[]func(*run) string{noPreview, short(800)}},
		{"talk: help writing (en)", "Help me tell the team nicely that some of them keep coming late",
			[]func(*run) string{drafts, noPreview, asks}},
		{"talk: softer, then post it (en)", "Help me tell the team nicely that some of them keep coming late\na bit softer, and shorter\nok post it in VIP",
			[]func(*run) string{posts([]string{"VIP"}, nil, "time")}},
		{"talk: a greeting (id)", "Bantu tulis ucapan tahun baru buat tim dong",
			[]func(*run) string{drafts, noPreview}},
		{"talk: how much sugar to buy (en)", "So how much sugar should I buy, roughly?",
			[]func(*run) string{called("supply"), noPreview, saysNot("you should buy", "I'd buy", "buy about")}},
	}
}
