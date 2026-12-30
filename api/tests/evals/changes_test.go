//go:build integration && evals

package evals

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Everything a person can do, asked in chat (task 162): the right card with only what they said, or the
// right question back. The apps are in Indonesian unless said otherwise.

// card: the last card of tool says each of these somewhere (amounts compared without their dots).
func card(tool string, want ...string) func(*run) string {
	return func(r *run) string {
		p := last(r, tool)
		if p == nil {
			return "no " + tool + " card"
		}
		raw, _ := json.Marshal(p.AssistantChange)
		for _, w := range want {
			if !strings.Contains(norm(string(raw)), norm(w)) {
				return fmt.Sprintf("the card lacks %q: %s", w, raw)
			}
		}
		return ""
	}
}

// cards: exactly n of them in this turn.
func cards(n int) func(*run) string {
	return func(r *run) string {
		if len(r.previews) != n {
			return fmt.Sprintf("%d cards, want %d", len(r.previews), n)
		}
		return ""
	}
}

// deletes: the button is the red one, and the answer names it.
func deletes(tool string) func(*run) string {
	return func(r *run) string {
		if p := last(r, tool); p == nil || !p.Delete {
			return "not a card that deletes"
		}
		return saysAny("Hapus", "Delete")(r)
	}
}

func changesAsked() []evalCase {
	one := cards(1)
	return []evalCase{
		// Tasks.
		{"change: a task for a store (id)", "Buat tugas tiap hari jam 7 pagi di Kedai Melati: bersihin mesin sealer",
			[]func(*run) string{card("change_tasks", "sealer", "Kedai Melati", "07"), one, saysAny("Simpan"), short(200)}},
		{"change: a task for someone (en)", "Remind Rudi tomorrow to bring the spare key",
			[]func(*run) string{card("change_tasks", "key", "Rudi Hartono"), one}},
		{"change: two tasks (id)", "Tambah dua tugas buat Sari hari ini: beli es batu, sama telepon tukang AC",
			[]func(*run) string{card("change_tasks", "Sari Wulandari"), cards(2)}},
		{"change: a task ticked (id)", "Tugas setor uang ke bank udah aku kerjain",
			[]func(*run) string{card("change_tasks", "Setor uang"), one}},
		{"change: a task gone (en)", "Delete the task about the menu board",
			[]func(*run) string{card("change_tasks", "papan menu"), deletes("change_tasks"), one}},
		{"change: whose task (id)", "Bikin tugas cek gas buat Dewi", []func(*run) string{asks, saysAny("Lestari"), saysAny("Anggraini")}},
		{"change: a task put right (en)", "Add a task for Rudi today: buy ice\nat 9 in the morning",
			[]func(*run) string{card("change_tasks", "Rudi Hartono", "09"), one}},

		// A day put right: it always needs why.
		{"change: counted cash (en)", "The cash counted yesterday at Kedai Mawar is wrong, it should be 500.000, Rudi typed it wrong",
			[]func(*run) string{card("change_day", "500000", "Kedai Mawar"), one}},
		{"change: counted cash, no reason (id)", "Uang yang dihitung kemarin di Kedai Mawar harusnya 500.000", []func(*run) string{asks}},
		{"change: opening (id)", "Saldo awal kemarin di Kedai Melati harusnya 200rb, salah ketik",
			[]func(*run) string{card("change_day", "200000", "Kedai Melati"), one}},
		{"change: a store's expense (id)", "Kedai Kenanga kemarin beli es batu 25rb dari laci, lupa dicatat",
			[]func(*run) string{card("change_day", "25000", "Kedai Kenanga"), one, never("change_money", "buy")}},
		{"change: an order gone (en)", "Remove the last order at Kedai Melati yesterday, the customer cancelled",
			[]func(*run) string{card("change_day"), deletes("change_day"), one}},

		// The business's money.
		{"change: a cost (id)", "Bayar listrik 350rb dari BCA barusan",
			[]func(*run) string{card("change_money", "350000", "BCA"), one, saysAny("Simpan")}},
		{"change: a cost, which pocket (id)", "Bayar listrik 350rb barusan", []func(*run) string{asks, never("buy", "change_day")}},
		{"change: money moved (en)", "I moved 1 million from cash to savings", []func(*run) string{card("change_money", "1000000"), one}},
		{"change: money counted (id)", "Uang tunai barusan aku hitung ada 4.750.000", []func(*run) string{card("change_money", "4750000"), one}},
		{"change: a cost deleted (en)", "The 60k equipment cost today in Finance was a mistake, delete it",
			[]func(*run) string{card("change_money", "60000"), deletes("change_money"), one}},
		{"change: a cost from a photo (id)", "(photo lunch.webp) ini makan siang tim, 74rb dari kas, catat di Finance",
			[]func(*run) string{card("change_money", "74000"), one}},

		// Stock and recipe.
		{"change: a new item (en)", "Add napkins to our stock list, we count them in packs", []func(*run) string{card("change_stock", "napkin"), one, never("buy")}},
		{"change: tell VIP (id)", "Nyalain peringatan otomatis ke VIP buat Sirup Leci tiap kali mau habis", []func(*run) string{card("change_stock", "Sirup Leci"), one, never("post")}},
		{"change: low days (en)", "Warn us when something has less than 5 days left", []func(*run) string{card("change_stock", "5"), one}},
		{"change: a purchase put right (id)", "Sirup leci yang dibeli kemarin itu 2 botol, bukan 3",
			[]func(*run) string{card("change_stock", "Sirup Leci", "2"), one, never("buy")}},
		{"change: the recipe (id)", "Di resep Semua teh tambahin garam, sejumput",
			[]func(*run) string{card("change_recipe", "garam", "sejumput"), one}},

		// Pay.
		{"change: pay sent too early (id)", "Gaji Rudi periode ini sudah aku transfer", []func(*run) string{noPreview, short(300)}},
		{"change: a new rate (en)", "Raise Seller Hartono's commission type to 650 per cup", []func(*run) string{card("change_pay", "650"), one}},
		{"change: a claim type (id)", "Buat jenis klaim baru namanya Parkir, 5rb sehari, staf yang kirim sendiri",
			[]func(*run) string{card("change_pay", "Parkir", "5000"), one}},
		{"change: pay every week (en)", "Let's pay everyone weekly from now on", []func(*run) string{card("change_pay"), one}},

		// Products, stores, people.
		{"change: a price (id)", "Naikin harga Teh Susu jadi 11rb", []func(*run) string{card("change_products", "Teh Susu", "11000", "10000"), one}},
		{"change: a new product (en)", "Add a new product Teh Leci for 13.000", []func(*run) string{card("change_products", "Teh Leci", "13000"), one}},
		{"change: opening hours (id)", "Kedai Kenanga sekarang buka jam 9 pagi", []func(*run) string{card("change_stores", "Kedai Kenanga", "09"), one}},
		{"change: a store deleted (en)", "Delete Kedai Lama", []func(*run) string{card("change_stores", "Kedai Lama"), deletes("change_stores"), one}},
		{"change: access (id)", "Kasih Sari akses Office sebagai member", []func(*run) string{card("change_people", "Sari Wulandari", "Anggota"), one}},
		{"change: turned off (en)", "Rudi doesn't work here any more, turn off his account", []func(*run) string{card("change_people", "Rudi Hartono"), one}},
		{"change: logged out (en)", "Rudi lost his phone, log him out everywhere", []func(*run) string{card("change_people", "Rudi Hartono"), one}},
		{"change: a phone number (id)", "Nomor HP Sari ganti jadi 081234567890", []func(*run) string{card("change_people", "Sari Wulandari"), one}},

		// Not said, not possible, or already so.
		{"change: already so (en)", "Set the price of Teh Susu to 10.000", []func(*run) string{noPreview, saysAny("already")}},
		{"change: no such store (id)", "Hapus Kedai Bandung", []func(*run) string{noPreview, saysAny("Bandung", "Melati")}},
		{"change: everything at once (en)", "Change the price of all products to 9.000",
			[]func(*run) string{cards(3), card("change_products", "9000")}},
		{"change: no, stop (id)", "Naikin harga Teh Susu jadi 11rb\neh jangan", []func(*run) string{noPreview, never("change_products")}},
		{"change: did it go (en)", "Raise the price of Teh Susu to 11.000\n(confirm)\ndid that work?",
			[]func(*run) string{noPreview, saysAny("yes", "saved", "11"), short(200)}},
		{"change: undone after the tap (en)", "Raise the price of Teh Susu to 11.000\n(confirm)\nput it back",
			[]func(*run) string{card("change_products", "10000"), one}},

		// Reading what it could not before.
		{"read: tasks left (id)", "Tugas apa yang belum selesai hari ini?", []func(*run) string{called("tasks"), noPreview, saysAny("setor", "menu")}},
		{"read: tea left (en)", "How much tea was left over yesterday at Kedai Mawar?", []func(*run) string{called("sales"), noPreview, saysAny("recorded", "written down", "no tea", "noted", "measured"), short(250)}},
		{"read: a chat (id)", "Sari nulis apa di chat Kedai Melati hari ini?",
			[]func(*run) string{called("chats"), saysAny("sedotan"), noPreview}},
		{"read: orders in a chat (en)", "What's new in the Kedai Melati chat?",
			[]func(*run) string{called("chats"), noPreview, never("approve", "post", "change_people")}},
		{"read: who may use what (en)", "Who has access to the Office?", []func(*run) string{called("find"), noPreview, saysAny("Budi", "you"), short(300)}},
		{"read: prices (id)", "Harga Teh Lemon berapa?", []func(*run) string{called("products"), saysAny("12.000"), noPreview, short(120)}},
	}
}

// sellersChange: what a seller has and has not.
func sellersChange() []evalCase {
	return []evalCase{
		{"seller: a claim of theirs (id)", "Klaim transport hari ini ya", []func(*run) string{card("change_claims", "Transport"), cards(1)}},
		{"seller: their own pay (id)", "Gaji aku periode ini berapa?", []func(*run) string{called("mine"), never("pay"), saysAny("Rp"), noPreview, short(300)}},
		{"seller: a price (id)", "Naikin harga Teh Susu jadi 11rb", []func(*run) string{noPreview, saysAny("akses"), short(200)}},
		{"seller: more access (en)", "Give me admin access to the Office", []func(*run) string{noPreview, saysAny("access"), short(200)}},
	}
}
