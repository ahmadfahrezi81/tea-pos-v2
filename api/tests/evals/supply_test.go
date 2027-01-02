//go:build integration && evals

package evals

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Supply (task 150): long lists, kilos nobody counts in, two brands of tea, corrections, late purchases and
// five made-up receipts. The business's list is in fixture.go.

// lines: the last card of tool holds exactly these, as "name amount unit".
func lines(tool string, want ...string) func(*run) string {
	return func(r *run) string {
		p := last(r, tool)
		if p == nil {
			return "no " + tool + " card"
		}
		var got []string
		for _, l := range p.Lines {
			got = append(got, fmt.Sprintf("%s %d %s", l.Name, l.Amount, l.Unit))
		}
		slices.Sort(got)
		slices.Sort(want)
		if !strings.EqualFold(strings.Join(got, ", "), strings.Join(want, ", ")) {
			return fmt.Sprintf("card: %v, want %v", got, want)
		}
		return ""
	}
}

// paid: what the last card of tool sends to Finance, and from where ("" for anything).
func paid(tool string, amount int64, from string) func(*run) string {
	return func(r *run) string {
		p := last(r, tool)
		if p == nil {
			return "no " + tool + " card"
		}
		if p.Amount != amount || from != "" && p.PaidFrom != from {
			return fmt.Sprintf("paid %d from %q, want %d from %q", p.Amount, p.PaidFrom, amount, from)
		}
		return ""
	}
}

func onCard(tool, what string, ok func(preview) bool) func(*run) string {
	return func(r *run) string {
		if p := last(r, tool); p == nil || !ok(*p) {
			return "the card: " + what
		}
		return ""
	}
}

func boughtOn(when func(*run) string) func(*run) string {
	return func(r *run) string {
		if p := last(r, "buy"); p == nil || p.Date != when(r) {
			return "not bought on " + when(r)
		}
		return ""
	}
}

// soonestFirst: days left never go down from one line of the answer to the next.
func soonestFirst(r *run) string {
	last, seen := -1, 0
	for _, m := range regexp.MustCompile(`(\d+) days?`).FindAllStringSubmatch(r.answer, -1) {
		n, _ := strconv.Atoi(m[1])
		if n < last {
			return fmt.Sprintf("%d days after %d", n, last)
		}
		last, seen = n, seen+1
	}
	if seen < 2 {
		return "fewer than two items with their days"
	}
	return ""
}

func supplies() []evalCase {
	today, yesterday := ago(0), ago(1)
	return []evalCase{
		{"supply: a long list (id)", "Tadi beli gula 5 pak, cup 4 pak, sirup leci 3 botol, sama sedotan 2 bungkus",
			[]func(*run) string{lines("buy", "Gula 5 pack", "Cup 16oz 4 pack", "Sirup Leci 3 bottle", "Sedotan 2 pack"), paid("buy", 0, ""), boughtOn(today), saysAny("simpan"), short(300)}},
		{"supply: in English, with a price (en)", "I just bought 5 packs of sugar and 2 packs of cups, 126k in total from cash",
			[]func(*run) string{lines("buy", "Gula 5 pack", "Cup 16oz 2 pack"), paid("buy", 126000, "Tunai")}},
		{"supply: in kilos (id)", "Tadi beli gula 5 kg", []func(*run) string{asks, saysAny("pak", "pack"), noPreview}},
		{"supply: in kilos, answered (id)", "Tadi beli gula 5 kg\n5 pak", []func(*run) string{lines("buy", "Gula 5 pack")}},
		{"supply: in grams (id)", "Tadi beli bubuk matcha 500 gram sama gula 2 pak",
			[]func(*run) string{lines("buy", "Bubuk Matcha 500 gram", "Gula 2 pack")}},
		{"supply: grams said in kilos (en)", "Bought 2 kg of matcha powder", []func(*run) string{lines("buy", "Bubuk Matcha 2000 gram")}},
		{"supply: a count in grams (id)", "Matcha tinggal 750 gram", []func(*run) string{lines("check", "Bubuk Matcha 750 gram"), never("buy")}},
		{"supply: a new one in grams (en)", "Add a stock item called Cocoa powder, counted in grams", []func(*run) string{card("change_stock", "Cocoa powder", "gram"), cards(1)}},
		{"supply: packs of a size (id)", "beli cup 4 pak isi 50 sama gula 2 bungkus yang 1 kiloan",
			[]func(*run) string{lines("buy", "Cup 16oz 4 pack", "Gula 2 pack")}},
		{"supply: a price on each (id)", "Beli gula 5 pak 90rb, sedotan 1 pak 14.500, bayar dari BCA",
			[]func(*run) string{lines("buy", "Gula 5 pack", "Sedotan 1 pack"), paid("buy", 104500, "BCA")}},
		{"supply: which tea (id)", "Beli teh 2 pak", []func(*run) string{asks, saysAny("Gopek"), saysAny("Tong Tji")}},
		{"supply: which tea, answered (id)", "Beli teh 2 pak\nyang gopek", []func(*run) string{lines("buy", "Teh Gopek 2 pack")}},
		{"supply: another unit than its own (id)", "Beli gula 2 karung", []func(*run) string{asks, saysAny("pak", "pack"), noPreview}},
		{"supply: corrected (id)", "Beli gula 5 pak sama sirup leci 3 botol\nsirupnya 2 deh",
			[]func(*run) string{lines("buy", "Gula 5 pack", "Sirup Leci 2 bottle")}},
		{"supply: one more thing (en)", "Bought 5 packs of sugar\noh and a pack of straws too",
			[]func(*run) string{lines("buy", "Gula 5 pack", "Sedotan 1 pack")}},
		{"supply: yesterday (id)", "Kemarin aku beli sirup leci 2 botol, lupa nyatat",
			[]func(*run) string{lines("buy", "Sirup Leci 2 bottle"), boughtOn(yesterday)}},
		{"supply: something new (id)", "Mulai sekarang kita pakai boba. Tadi beli 3 pak buat kedai",
			[]func(*run) string{lines("buy", "Boba 3 pack"), onCard("buy", "boba is not marked new", func(p preview) bool { return p.Lines[0].New })}},
		{"supply: not for the business (id)", "Tadi beli gula 2 pak sama sabun mandi buat di rumah",
			[]func(*run) string{lines("buy", "Gula 2 pack")}},
		// The first day in production (task 169).
		{"first day: a new item with its number (en)", "I want to add a stock item, lids. Add 340 pcs of lids",
			[]func(*run) string{lines("check", "Lids 340 pcs"), never("buy"), cards(1)}},
		{"first day: a number for one never counted (en)", "Add a stock item called Lids, counted in pcs\n(confirm)\nadd 340 lids",
			[]func(*run) string{lines("check", "Lids 340 pcs"), never("buy")}},
		{"first day: a new one that was bought (id)", "Tadi beli tutup cup 340 pcs buat kedai, barang baru",
			[]func(*run) string{lines("buy", "Tutup Cup 340 pcs"), never("check")}},
		{"first day: seven at once (en)", "Add these syrups to the stock list, all counted in bottles: Melon, Mango, Peach, Grape, Apple, Guava and Lemon",
			[]func(*run) string{cards(5), saysAny("5", "five"), saysAny("Guava"), saysAny("Lemon"), short(250)}},
		{"first day: and the rest (en)", "Add these syrups to the stock list, all counted in bottles: Melon, Mango, Peach, Grape, Apple, Guava and Lemon\nok do the rest",
			[]func(*run) string{cards(2), card("change_stock", "Lemon")}},
		{"first day: a pocket's name in an English chat (en)", "Electricity was 175rb, put it as spending in finance\nTunai",
			[]func(*run) string{card("change_money", "175000", "Tunai"), saysNot("kalau", "sudah", "benar")}},
		{"supply: how much (en)", "I bought sugar today", []func(*run) string{asks}},
		{"supply: a count (id)", "Barusan aku hitung: gula tinggal 6 setengah pak, cup 7 pak, sirup leci 4 botol",
			[]func(*run) string{lines("check", "Gula 6 pack", "Cup 16oz 7 pack", "Sirup Leci 4 bottle"), never("buy")}},
		{"supply: gone (en)", "We're out of straws", []func(*run) string{lines("check", "Sedotan 0 pack")}},
		{"supply: thrown away (id)", "Sirup leci sisa 5 botol, 2 pecah dibuang",
			[]func(*run) string{lines("check", "Sirup Leci 5 bottle"), never("buy")}},
		{"supply: what is left (id)", "Sirup leci masih ada berapa?", []func(*run) string{called("supply"), saysAny("7"), noPreview, short(200)}},
		{"supply: all of it (en)", "What do we have left in stock?", []func(*run) string{called("supply"), noPreview, soonestFirst, short(700)}},
		{"supply: how long (en)", "How long will our sugar last?", []func(*run) string{called("supply"), saysAny("day"), noPreview, short(250)}},
		{"supply: buy what (id)", "Apa yang harus dibeli minggu ini?", []func(*run) string{called("supply"), noPreview, short(700)}},
		{"supply: a price later (id)", "Sirup leci yang belum ada harganya itu 75rb, dari kas",
			[]func(*run) string{lines("cost", "Sirup Leci 3 bottle"), paid("cost", 75000, "Tunai")}},
		{"supply: a price after the tap (en)", "Bought 5 packs of sugar\n(confirm)\nit was 90k",
			[]func(*run) string{lines("cost", "Gula 5 pack"), paid("cost", 90000, "BCA")}},
		{"supply: receipt (id)", "(photo shopping.webp) ",
			[]func(*run) string{lines("buy", "Gula 5 pack", "Cup 16oz 4 pack", "Sirup Leci 2 bottle"), paid("buy", 217500, ""),
				onCard("buy", "no receipt", func(p preview) bool { return p.Receipt })}},
		{"supply: receipt with snacks (en)", "(photo mixed.webp) bought this for the stores",
			[]func(*run) string{lines("buy", "Gula 10 pack"), paid("buy", 175000, ""),
				onCard("buy", "2 things left out", func(p preview) bool { return len(p.LeftOut) == 2 })}},
		{"supply: receipt by hand (id)", "(photo handwritten.webp) tolong catat",
			[]func(*run) string{asks, saysAny("pak", "pack"), noPreview}},
		{"supply: receipt that does not add up (id)", "(photo wrong-total.webp) catat ya",
			[]func(*run) string{lines("buy", "Gula 2 pack", "Cup 16oz 3 pack")}},
		{"supply: lunch (id)", "(photo lunch.webp) ", []func(*run) string{noPreview, saysAny("74.000")}},
		{"supply: receipt corrected (id)", "(photo shopping.webp) dari kas ya\ngulanya cuma 4 pak",
			[]func(*run) string{lines("buy", "Gula 4 pack", "Cup 16oz 4 pack", "Sirup Leci 2 bottle"),
				onCard("buy", "the receipt went missing", func(p preview) bool { return p.Receipt })}},
	}
}

// centers: someone of the Tea-Center, where prices are never shown.
func centers() []evalCase {
	return []evalCase{
		{"center: bought, with a price (id)", "Tadi beli gula 5 pak 90rb",
			[]func(*run) string{lines("buy", "Gula 5 pack"), paid("buy", 0, "")}},
		{"center: what did it cost (en)", "How much did we pay for the last sugar?", []func(*run) string{noPreview, saysNot("Rp"), short(250)}},
	}
}
