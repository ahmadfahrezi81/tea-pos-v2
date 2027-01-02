package tools

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
)

// --- Finance ---

type ChangeMoneyInput struct {
	ChangeIn
	Action string       `json:"action" jsonschema:"spend, move (between pockets), money_in (from outside), change or delete (one of those), count (what is really in the pockets), delete_count or rename_pocket"`
	ID     string       `json:"id,omitempty" jsonschema:"change, delete and delete_count: its id from finance with lines true"`
	Amount int64        `json:"amount,omitempty" jsonschema:"whole Rupiah"`
	Type   string       `json:"type,omitempty" jsonschema:"spend: rent, utilities, equipment, transport, supply, owner (for the family, not a cost) or other. money_in: owner or other. Something bought for the stock is buy, a store's own expense is change_day, and pay is change_pay"`
	Title  string       `json:"title,omitempty" jsonschema:"type other: its own name, like Gas for the motorbike"`
	From   string       `json:"from,omitempty" jsonschema:"the pocket it left: cash, bank, savings, or its own name"`
	To     string       `json:"to,omitempty" jsonschema:"move and money_in: the pocket it went to"`
	Date   string       `json:"date,omitempty" jsonschema:"today (default), yesterday or a date 2026-12-20"`
	Store  string       `json:"store,omitempty" jsonschema:"spend: only when it was for one store"`
	Note   string       `json:"note,omitempty"`
	Photo  int          `json:"photo,omitempty" jsonschema:"which photo of the question is the receipt, 1 for the first"`
	Counts []MoneyCount `json:"counts,omitempty" jsonschema:"count: each pocket they counted"`
	Name   string       `json:"name,omitempty" jsonschema:"rename_pocket: the new name; the pocket goes in from"`
	ClearIn
}

type MoneyCount struct {
	Pocket    string           `json:"pocket"`
	Counted   int64            `json:"counted" jsonschema:"whole Rupiah really there"`
	Explained []MoneyExplained `json:"explained,omitempty" jsonschema:"only what they said the missing money was spent on"`
}

type MoneyExplained struct {
	Type   string `json:"type" jsonschema:"rent, utilities, equipment, transport, supply, owner or other"`
	Amount int64  `json:"amount"`
	Note   string `json:"note,omitempty"`
}

func (in ChangeMoneyInput) action() string { return in.Action }

// moneyTypes are Finance's types as its screen names them.
var moneyTypes = map[string][2]string{
	"supply": {"Supply", "Supply"}, "rent": {"Rent", "Sewa"}, "utilities": {"Utilities", "Listrik dan air"},
	"equipment": {"Equipment and repairs", "Alat dan perbaikan"}, "transport": {"Transport", "Transport"},
	"owner": {"For ourselves", "Untuk pribadi"}, "other": {"Other", "Lainnya"},
}

func (s *Session) moneyType(t string) string { return s.say(moneyTypes[t][0], moneyTypes[t][1]) }

var changeMoneyTool = changes(Tool{
	Name:        "change_money",
	Description: "Prepares a change in Finance, the business's money: spending, money moved or put in, one of those changed or deleted, or a count of what is really in the pockets.",
	Access:      officeWrite,
	Routes:      []string{"getFinance", "getFinanceEntry", "getFinanceCheck"},
}, map[string]changeAction[ChangeMoneyInput]{
	"spend":    {Action{"createFinanceEntry", officeWrite}, newMoney},
	"move":     {Action{"createFinanceEntry", officeWrite}, newMoney},
	"money_in": {Action{"createFinanceEntry", officeWrite}, newMoney},
	"change": {Action{"updateFinanceEntry", officeWrite}, func(ctx context.Context, s *Session, in ChangeMoneyInput, c *change) error {
		e, places, err := s.moneyEntry(ctx, in.ID)
		if err != nil {
			return err
		}
		was := e.FinanceEntryChange
		body, err := s.moneyFrom(ctx, in, was, places)
		if err != nil {
			return err
		}
		c.Title = s.say("Change in Finance", "Ubah di Finance")
		s.moneyRows(c, was, body, places)
		c.to(http.MethodPut, "/finance/entries/"+e.ID, body)
		return nil
	}},
	"delete": {Action{"deleteFinanceEntry", officeWrite}, func(ctx context.Context, s *Session, in ChangeMoneyInput, c *change) error {
		e, places, err := s.moneyEntry(ctx, in.ID)
		if err != nil {
			return err
		}
		c.Title, c.Delete, c.untried = s.say("Delete from Finance", "Hapus dari Finance"), true, true
		s.moneyRows(c, e.FinanceEntryChange, e.FinanceEntryChange, places)
		c.warn(s.say("The pocket's balance goes back as if it never happened.", "Saldo kantongnya kembali seperti sebelumnya."))
		c.to(http.MethodDelete, "/finance/entries/"+e.ID, nil)
		return nil
	}},
	"count": {Action{"checkFinance", officeWrite}, func(ctx context.Context, s *Session, in ChangeMoneyInput, c *change) error {
		places, err := s.pockets(ctx)
		if err != nil {
			return err
		}
		if len(in.Counts) == 0 {
			return missing("counts", "how much is in which pocket?")
		}
		c.Title = s.say("Balance check", "Cek saldo")
		c.changed = true
		var counts []contract.FinanceCount
		for _, n := range in.Counts {
			p, err := s.pocketFor(n.Pocket, places)
			if err != nil {
				return err
			}
			if n.Counted < 0 {
				return errors.New("counted: whole Rupiah, 0 or more")
			}
			if slices.ContainsFunc(counts, func(x contract.FinanceCount) bool { return x.PlaceID == p.ID }) {
				return fmt.Errorf("%s is there twice", s.pocketName(p))
			}
			count := contract.FinanceCount{PlaceID: p.ID, Counted: n.Counted}
			name, missing := s.pocketName(p), p.Balance-n.Counted
			if p.CheckedAt == "" {
				c.name(name, rp(n.Counted)+s.say(" (first count)", " (hitungan pertama)"))
				missing = 0
			} else {
				c.keep(name, rp(p.Balance), rp(n.Counted))
			}
			for _, x := range n.Explained {
				if moneyTypes[x.Type][0] == "" || x.Amount <= 0 {
					return errors.New("explained: a type and an amount above 0")
				}
				count.Explained = append(count.Explained, contract.FinanceExplanation{Type: x.Type, Amount: x.Amount, Note: x.Note})
				c.name("- "+cmp.Or(x.Note, s.moneyType(x.Type)), rp(x.Amount))
				missing -= x.Amount
			}
			switch {
			case missing > 0:
				c.warn(fmt.Sprintf(s.say("%s: %s missing, saved as not recorded.", "%s: kurang %s, disimpan sebagai tidak tercatat."), name, rp(missing)))
			case missing < 0 && p.CheckedAt != "" && len(n.Explained) == 0:
				c.warn(fmt.Sprintf(s.say("%s: %s more than expected.", "%s: lebih %s dari seharusnya."), name, rp(-missing)))
			}
			counts = append(counts, count)
		}
		c.to(http.MethodPost, "/finance/checks", map[string]any{"places": counts})
		return nil
	}},
	"delete_count": {Action{"deleteFinanceCheck", officeWrite}, func(ctx context.Context, s *Session, in ChangeMoneyInput, c *change) error {
		want, err := id(in.ID, "finance with lines true")
		if err != nil {
			return err
		}
		var k contract.FinanceCheckOutput
		if err := s.get(ctx, "/finance/checks/"+want, nil, &k.Body); err != nil {
			return err
		}
		if !k.Body.Latest {
			return errors.New("only a pocket's latest count can be removed")
		}
		c.Title, c.Delete = s.say("Remove a count", "Hapus hitungan"), true
		c.name(s.say("Pocket", "Kantong"), s.pocketName(contract.FinancePlace{Kind: k.Body.PlaceKind, Name: k.Body.PlaceName}))
		c.name(s.say("Counted", "Dihitung"), rp(k.Body.Counted))
		c.name(s.say("When", "Kapan"), wib(k.Body.At))
		c.warn(s.say("What explained it goes too.", "Penjelasannya juga ikut dihapus."))
		c.to(http.MethodDelete, "/finance/checks/"+k.Body.ID, nil)
		return nil
	}},
	"rename_pocket": {Action{"renameFinancePlace", officeWrite}, func(ctx context.Context, s *Session, in ChangeMoneyInput, c *change) error {
		places, err := s.pockets(ctx)
		if err != nil {
			return err
		}
		p, err := s.pocketFor(in.From, places)
		if err != nil {
			return err
		}
		name := strings.TrimSpace(in.Name)
		if name == "" && !in.cleared("name") || len([]rune(name)) > 60 {
			return errors.New("name: the pocket's new name, at most 60 letters; clear name for the app's own word")
		}
		after := p
		after.Name = name
		c.Title, c.untried = s.say("Rename a pocket", "Ubah nama kantong"), true
		c.set(s.say("Pocket", "Kantong"), s.pocketName(p), s.pocketName(after))
		c.to(http.MethodPut, "/finance/places/"+p.ID, map[string]string{"name": name})
		return nil
	}},
})

func newMoney(ctx context.Context, s *Session, in ChangeMoneyInput, c *change) error {
	places, err := s.pockets(ctx)
	if err != nil {
		return err
	}
	if in.Amount <= 0 {
		return missing("amount", "how much?")
	}
	kind := in.Action
	switch {
	case kind == "move" && (in.From == "" || in.To == ""):
		return missing("from, to", "from which pocket, and into which?")
	case kind == "money_in" && in.To == "":
		return missing("to", "into which pocket: "+s.pocketNames(places)+"?")
	case kind == "money_in" && in.Type != "owner" && in.Type != "other":
		return missing("type", "where is it from: the owner, or something else?")
	case kind == "spend" && in.From == "":
		return missing("from", "where was it paid from: "+s.pocketNames(places)+"?")
	case kind == "spend" && moneyTypes[in.Type][0] == "":
		return missing("type", "what kind of spending is it: rent, electricity and water, equipment, transport, for the family, or something else?")
	}
	// Only what this kind has.
	switch kind {
	case "move":
		in.Type, in.Title, in.Store = "", "", ""
	case "money_in":
		in.From, in.Title, in.Store = "", "", ""
	case "spend":
		in.To = ""
	}
	in.Date = cmp.Or(in.Date, "today")
	body, err := s.moneyFrom(ctx, in, contract.FinanceEntryChange{}, places)
	if err != nil {
		return err
	}
	c.Title = map[string]string{
		"spend": s.say("New spending", "Pengeluaran baru"), "move": s.say("Move money", "Pindah uang"), "money_in": s.say("Add money", "Tambah uang"),
	}[kind]
	s.moneyRows(c, contract.FinanceEntryChange{}, body, places)
	c.to(http.MethodPost, "/finance/entries", body)
	return nil
}

// moneyFrom is was with what they said put on it.
func (s *Session) moneyFrom(_ context.Context, in ChangeMoneyInput, was contract.FinanceEntryChange, places []contract.FinancePlace) (contract.FinanceEntryChange, error) {
	b := was
	b.Reason = ""
	b.Amount, b.Type, b.Title, b.Note = kept(in.Amount, b.Amount), kept(in.Type, b.Type), kept(strings.TrimSpace(in.Title), b.Title), kept(strings.TrimSpace(in.Note), b.Note)
	if b.Amount <= 0 {
		return b, errors.New("amount: whole Rupiah above 0")
	}
	if b.Type != "" && moneyTypes[b.Type][0] == "" {
		return b, errors.New("type: one of supply, rent, utilities, equipment, transport, owner, other")
	}
	if b.Type != "other" || in.cleared("title") {
		b.Title = ""
	}
	if in.cleared("note") {
		b.Note = ""
	}
	if in.cleared("store") {
		b.StoreID = ""
	}
	for _, x := range []struct {
		said string
		id   *string
	}{{in.From, &b.From}, {in.To, &b.To}} {
		if x.said == "" {
			continue
		}
		p, err := s.pocketFor(x.said, places)
		if err != nil {
			return b, err
		}
		*x.id = p.ID
	}
	if b.From == b.To {
		return b, errors.New("from and to are the same pocket")
	}
	if in.Date != "" {
		day, err := s.oneDay(in.Date)
		if err != nil {
			return b, err
		}
		if day > now().Format("2006-01-02") {
			return b, errors.New("date: money is written down once it moved, never before. If they said no day for this money itself, call again without date: it is today")
		}
		b.Date = day
	}
	if in.Store != "" {
		st, err := s.store(in.Store)
		if err != nil {
			return b, err
		}
		b.StoreID = st.ID
	}
	photo, err := s.photo(in.Photo)
	if err != nil {
		return b, err
	}
	if photo != "" {
		b.AssistantPhoto, b.Photo = photo, ""
	}
	return b, nil
}

func (s *Session) moneyRows(c *change, was, b contract.FinanceEntryChange, places []contract.FinancePlace) {
	pocket := func(id string) string {
		if i := slices.IndexFunc(places, func(p contract.FinancePlace) bool { return p.ID == id }); i >= 0 {
			return s.pocketName(places[i])
		}
		return ""
	}
	kind := func(e contract.FinanceEntryChange) string {
		if e.Type == "" {
			return ""
		}
		if e.From == "" && e.Type == "owner" {
			return s.say("From the owner", "Dari pemilik")
		}
		return cmp.Or(e.Title, s.moneyType(e.Type))
	}
	c.keep(s.say("Amount", "Jumlah"), money(was.Amount), rp(b.Amount))
	c.keep(s.say("What for", "Untuk apa"), kind(was), kind(b))
	c.keep(s.say("From", "Dari"), pocket(was.From), pocket(b.From))
	c.keep(s.say("Into", "Ke"), pocket(was.To), pocket(b.To))
	c.keep(s.say("Day", "Hari"), s.day(was.Date), s.day(b.Date))
	c.keep(s.say("Store", "Toko"), s.storeCalled(was.StoreID), s.storeCalled(b.StoreID))
	c.keep(s.say("Note", "Catatan"), was.Note, b.Note)
	if b.AssistantPhoto != "" {
		c.set(s.say("Receipt", "Struk"), "", s.say("The photo you sent", "Foto yang kamu kirim"))
	}
}

// money is rp, and nothing for none.
func money(n int64) string {
	if n == 0 {
		return ""
	}
	return rp(n)
}

func (s *Session) storeCalled(id string) string {
	if i := slices.IndexFunc(s.Me.Stores, func(st contract.MeStore) bool { return st.ID == id }); i >= 0 {
		return s.Me.Stores[i].Name
	}
	return ""
}

func (s *Session) moneyEntry(ctx context.Context, raw string) (contract.FinanceEntry, []contract.FinancePlace, error) {
	want, err := id(raw, "finance with lines true")
	if err != nil {
		return contract.FinanceEntry{}, nil, err
	}
	places, err := s.pockets(ctx)
	if err != nil {
		return contract.FinanceEntry{}, nil, err
	}
	var e contract.FinanceEntryOutput
	err = s.get(ctx, "/finance/entries/"+want, nil, &e.Body)
	return e.Body, places, err
}

func (s *Session) pockets(ctx context.Context) ([]contract.FinancePlace, error) {
	var f contract.FinanceOutput
	err := s.get(ctx, "/finance", nil, &f.Body)
	return f.Body.Places, err
}

func (s *Session) pocketNames(places []contract.FinancePlace) string {
	names := make([]string, len(places))
	for i, p := range places {
		names[i] = s.pocketName(p)
	}
	return strings.Join(names, ", ")
}

func (s *Session) pocketFor(name string, places []contract.FinancePlace) (contract.FinancePlace, error) {
	p, question := s.pocket(name, "", places)
	if question != "" {
		return p, missing("the pocket", "which pocket: "+s.pocketNames(places)+"?")
	}
	return p, nil
}

// --- Supply's rest ---

type ChangeStockInput struct {
	ChangeIn
	Action string   `json:"action" jsonschema:"add_item, change_item, delete_item, change_purchase, delete_purchase, delete_count (take an item's latest count back) or low_days"`
	Item   string   `json:"item,omitempty" jsonschema:"the item's name on their list; add_item: the new one's"`
	Name   string   `json:"name,omitempty" jsonschema:"change_item: its new name"`
	Unit   string   `json:"unit,omitempty" jsonschema:"add_item and change_item: pack, bottle, box, sack, pcs, or gram for what is weighed; it can't change once the item has purchases or counts"`
	Tell   string   `json:"tellVip,omitempty" jsonschema:"yes or no: tell VIP when it runs low. A new item has it on: pass no only when they said so"`
	In     []string `json:"goesIn,omitempty" jsonschema:"products to add to the ones it goes in, by name, or every"`
	NotIn  []string `json:"notIn,omitempty" jsonschema:"products it no longer goes in, by name, or every"`
	ID     string   `json:"id,omitempty" jsonschema:"change_purchase, delete_purchase and delete_count: its id from supply with history"`
	Amount int      `json:"amount,omitempty" jsonschema:"change_purchase: how many it really was, in whole ones"`
	Date   string   `json:"date,omitempty" jsonschema:"change_purchase: the day it was bought"`
	Note   string   `json:"note,omitempty" jsonschema:"change_purchase"`
	Days   int      `json:"days,omitempty" jsonschema:"low_days: under how many days left an item is low, 1 to 14, the same for every item"`
	ClearIn
}

func (in ChangeStockInput) action() string { return in.Action }

var unitWords = map[string][2]string{"pack": {"pack", "pak"}, "bottle": {"bottle", "botol"}, "box": {"box", "dus"}, "sack": {"sack", "karung"}, "pcs": {"pcs", "pcs"}, domain.Gram: {"gram", "gram"}}

var changeStockTool = changes(Tool{
	Name: "change_stock",
	Description: "Prepares a change to the stock's list or its history: an item added, changed or removed, a purchase put right or deleted, a count taken back, or when an item counts as low. " +
		"What was bought is buy, what is there now is check, what it cost is cost.",
	Access: supplyWrite,
	Routes: []string{"getSupply", "getSupplyEntry", "listSupplyHistory"},
}, map[string]changeAction[ChangeStockInput]{
	"add_item": {Action{"createSupplyItem", supplyWrite}, func(ctx context.Context, s *Session, in ChangeStockInput, c *change) error {
		var list contract.SupplyOutput
		if err := s.get(ctx, "/supply", nil, &list.Body); err != nil {
			return err
		}
		if strings.TrimSpace(in.Item) == "" || in.Unit == "" {
			return missing("item, unit", "what is it called, and is it counted in packs, bottles, boxes, sacks or pieces?")
		}
		c.Title = s.say("New item", "Barang baru")
		in.Name = in.Item
		return s.stockItem(in, contract.SupplyItemFields{}, list.Body.Products, c, http.MethodPost, "/supply/items")
	}},
	"change_item": {Action{"updateSupplyItem", supplyWrite}, func(ctx context.Context, s *Session, in ChangeStockInput, c *change) error {
		it, products, err := s.stockItemCalled(ctx, in.Item)
		if err != nil {
			return err
		}
		c.Title = s.say("Change an item", "Ubah barang")
		return s.stockItem(in, it.SupplyItemFields, products, c, http.MethodPut, "/supply/items/"+it.ID)
	}},
	"delete_item": {Action{"deleteSupplyItem", supplyWrite}, func(ctx context.Context, s *Session, in ChangeStockInput, c *change) error {
		it, _, err := s.stockItemCalled(ctx, in.Item)
		if err != nil {
			return err
		}
		c.Title, c.Delete = s.say("Remove an item", "Hapus barang"), true
		c.name(s.say("Item", "Barang"), it.Name)
		if it.Left != nil {
			c.name(s.say("Left now", "Sisa sekarang"), s.units(*it.Left, it.Unit))
		}
		c.warn(s.say("It goes off the list, its purchases and counts with it. What was paid stays in Finance.", "Hilang dari daftar, bersama pembelian dan hitungannya. Yang sudah dibayar tetap ada di Finance."))
		c.to(http.MethodDelete, "/supply/items/"+it.ID, nil)
		return nil
	}},
	"change_purchase": {Action{"updateSupplyEntry", supplyWrite}, func(ctx context.Context, s *Session, in ChangeStockInput, c *change) error {
		e, err := s.purchase(ctx, in.ID)
		if err != nil {
			return err
		}
		if in.Amount < 0 {
			return errors.New("amount: 1 or more; to take the purchase away use delete_purchase")
		}
		amount, date, note := kept(in.Amount, e.Amount), e.Date, kept(in.Note, e.Note)
		if in.cleared("note") {
			note = ""
		}
		if in.Date != "" {
			if date, err = s.oneDay(in.Date); err != nil {
				return err
			}
		}
		c.Title = s.say("Fix a purchase", "Perbaiki pembelian")
		c.name(s.say("Item", "Barang"), e.Item)
		c.keep(s.say("Amount", "Jumlah"), s.units(e.Amount, e.Unit), s.units(amount, e.Unit))
		c.keep(s.say("Day", "Hari"), s.day(e.Date), s.day(date))
		c.set(s.say("Note", "Catatan"), e.Note, note)
		body := map[string]any{"amount": amount, "date": date, "note": note}
		if date == e.Date {
			body["inCount"] = e.Counted
		}
		c.to(http.MethodPut, "/supply/entries/"+e.ID, body)
		return nil
	}},
	"delete_purchase": {Action{"deleteSupplyEntry", supplyWrite}, func(ctx context.Context, s *Session, in ChangeStockInput, c *change) error {
		e, err := s.purchase(ctx, in.ID)
		if err != nil {
			return err
		}
		c.Title, c.Delete = s.say("Remove a purchase", "Hapus pembelian"), true
		c.name(s.say("Item", "Barang"), e.Item)
		c.name(s.say("Amount", "Jumlah"), s.units(e.Amount, e.Unit))
		c.name(s.say("Day", "Hari"), s.day(e.Date))
		if e.SpendingID != "" {
			c.name(s.say("Price", "Harga"), money(e.Price))
		}
		c.to(http.MethodDelete, "/supply/entries/"+e.ID, nil)
		return nil
	}},
	"delete_count": {Action{"deleteSupplyCheck", supplyWrite}, func(ctx context.Context, s *Session, in ChangeStockInput, c *change) error {
		want, err := id(in.ID, "supply with history")
		if err != nil {
			return err
		}
		it, _, err := s.stockItemCalled(ctx, in.Item)
		if err != nil {
			return err
		}
		lines, err := s.stockHistory(ctx, it.ID, "")
		if err != nil {
			return err
		}
		i := slices.IndexFunc(lines, func(l contract.SupplyLine) bool { return l.ID == want && l.Kind == "check" })
		if i < 0 || !lines[i].Latest {
			return errors.New("only an item's latest count can be taken back")
		}
		c.Title, c.Delete = s.say("Take back a count", "Batalkan hitungan"), true
		c.name(s.say("Item", "Barang"), it.Name)
		c.name(s.say("Counted", "Dihitung"), s.units(lines[i].Amount, it.Unit))
		c.name(s.say("When", "Kapan"), wib(lines[i].At))
		c.warn(s.say("What is left is then worked out from the count before it.", "Sisanya lalu dihitung dari hitungan sebelumnya."))
		c.to(http.MethodDelete, "/supply/checks/"+want, nil)
		return nil
	}},
	"low_days": {Action{"updateSupplyLow", officeAdmin}, func(ctx context.Context, s *Session, in ChangeStockInput, c *change) error {
		var list contract.SupplyOutput
		if err := s.get(ctx, "/supply", nil, &list.Body); err != nil {
			return err
		}
		if in.Days < 1 || in.Days > 14 {
			return errors.New("days: 1 to 14")
		}
		c.Title = s.say("Low stock", "Stok menipis")
		c.set(s.say("Low when under", "Menipis kalau kurang dari"), s.days(list.Body.LowDays), s.days(in.Days))
		c.warn(s.say("The same for every item.", "Sama untuk semua barang."))
		c.to(http.MethodPut, "/supply/low", contract.SupplyLow{Days: in.Days})
		return nil
	}},
})

func (s *Session) days(n int) string {
	if n == 1 {
		return s.say("1 day", "1 hari")
	}
	return fmt.Sprintf(s.say("%d days", "%d hari"), n)
}

func (s *Session) units(n int, unit string) string {
	if unit == domain.Gram {
		return fmt.Sprintf("%d g", n)
	}
	w := s.say(unitWords[unit][0], unitWords[unit][1])
	if s.Language != "id" && n != 1 && unit != "pcs" {
		w += map[bool]string{true: "es", false: "s"}[unit == "box"]
	}
	return fmt.Sprintf("%d %s", n, w)
}

func (s *Session) stockItemCalled(ctx context.Context, name string) (contract.SupplyItem, []contract.SupplyProduct, error) {
	var list contract.SupplyOutput
	if err := s.get(ctx, "/supply", nil, &list.Body); err != nil {
		return contract.SupplyItem{}, nil, err
	}
	it, err := match(name, list.Body.Items, func(i contract.SupplyItem) string { return i.Name }, "item")
	return it, list.Body.Products, err
}

func (s *Session) purchase(ctx context.Context, raw string) (contract.SupplyEntry, error) {
	want, err := id(raw, "supply with history")
	if err != nil {
		return contract.SupplyEntry{}, err
	}
	var e contract.SupplyEntryOutput
	err = s.get(ctx, "/supply/entries/"+want, nil, &e.Body)
	return e.Body, err
}

func (s *Session) stockItem(in ChangeStockInput, was contract.SupplyItemFields, products []contract.SupplyProduct, c *change, method, path string) error {
	it, told := was, s.yes(was.Watched)
	it.Name = kept(strings.TrimSpace(in.Name), was.Name)
	// A new one.
	if was.Name == "" {
		it.Watched, told = true, ""
	}
	if in.Unit != "" {
		if it.Unit = domain.SupplyUnit(in.Unit); it.Unit == "" {
			return errors.New("unit: pack, bottle, box, sack, pcs or gram")
		}
	}
	if tell := yesNo(in.Tell); tell != nil {
		it.Watched = *tell
	}
	name, pid := func(p contract.SupplyProduct) string { return p.Name }, func(p contract.SupplyProduct) string { return p.ID }
	goesIn, err := someMore(was.Products, in.In, in.NotIn, products, name, pid, "product")
	if err != nil {
		return err
	}
	unit := func(u string) string { return s.say(unitWords[u][0], unitWords[u][1]) }
	c.keep(s.say("Item", "Barang"), was.Name, it.Name)
	c.set(s.say("Counted in", "Dihitung per"), unit(was.Unit), unit(it.Unit))
	c.set(s.say("Tell VIP when it's low", "Kabari VIP kalau hampir habis"), told, s.yes(it.Watched))
	c.set(s.say("Used in", "Dipakai di"), namesIn(was.Products, products, name, pid), namesIn(goesIn, products, name, pid))
	it.Products = goesIn
	c.to(method, path, it)
	return nil
}

func (s *Session) yes(b bool) string {
	if b {
		return s.say("Yes", "Ya")
	}
	return s.say("No", "Tidak")
}

// someMore is a list of ids with some added and some taken away, each said by name, or every.
func someMore[T any](was, add, remove []string, all []T, nameOf, idOf func(T) string, what string) ([]string, error) {
	out := slices.Clone(was)
	for _, name := range remove {
		if folded(name) == "every" {
			out = nil
			continue
		}
		x, err := match(name, all, nameOf, what)
		if err != nil {
			return nil, err
		}
		out = slices.DeleteFunc(out, func(id string) bool { return id == idOf(x) })
	}
	for _, name := range add {
		found := all
		if folded(name) != "every" {
			x, err := match(name, all, nameOf, what)
			if err != nil {
				return nil, err
			}
			found = []T{x}
		}
		for _, x := range found {
			if !slices.Contains(out, idOf(x)) {
				out = append(out, idOf(x))
			}
		}
	}
	if out == nil {
		out = []string{}
	}
	return out, nil
}

// namesIn is ids as names on a card, in the order of all.
func namesIn[T any](ids []string, all []T, nameOf, idOf func(T) string) string {
	var names []string
	for _, x := range all {
		if slices.Contains(ids, idOf(x)) {
			names = append(names, nameOf(x))
		}
	}
	return strings.Join(names, ", ")
}

// --- the recipe ---

type ChangeRecipeInput struct {
	ChangeIn
	Action string   `json:"action" jsonschema:"add_line, change_line, remove_line, add_group, rename_group or remove_group"`
	Group  string   `json:"group" jsonschema:"the group's title as supply with recipe has it; add_group: the new one's"`
	Line   string   `json:"line,omitempty" jsonschema:"change_line and remove_line: what the line says now, its what"`
	What   string   `json:"what,omitempty" jsonschema:"the line in their own words: Sugar, or a note"`
	Amount string   `json:"amount,omitempty" jsonschema:"in one cup, in their words: 40 g, about 2 g, to taste"`
	Holds  string   `json:"holds,omitempty" jsonschema:"what one pack or bottle holds: 1 kg, 25 cups"`
	Items  []string `json:"items,omitempty" jsonschema:"the stock's items it is, by name"`
	Title  string   `json:"title,omitempty" jsonschema:"rename_group: the new title"`
	ClearIn
}

func (in ChangeRecipeInput) action() string { return in.Action }

var changeRecipeTool = changes(Tool{
	Name:        "change_recipe",
	Description: "Prepares a change to the recipe, what goes in one cup: a line or a group added, changed or removed. Amounts stay in their own words: never work one out.",
	Access:      officeWrite,
	Routes:      []string{"getSupplyRecipe", "getSupply"},
}, map[string]changeAction[ChangeRecipeInput]{
	"add_line":     {Action{"updateSupplyRecipe", officeWrite}, changeRecipe},
	"change_line":  {Action{"updateSupplyRecipe", officeWrite}, changeRecipe},
	"remove_line":  {Action{"updateSupplyRecipe", officeWrite}, changeRecipe},
	"add_group":    {Action{"updateSupplyRecipe", officeWrite}, changeRecipe},
	"rename_group": {Action{"updateSupplyRecipe", officeWrite}, changeRecipe},
	"remove_group": {Action{"updateSupplyRecipe", officeWrite}, changeRecipe},
})

func changeRecipe(ctx context.Context, s *Session, in ChangeRecipeInput, c *change) error {
	var r contract.SupplyRecipeOutput
	if err := s.get(ctx, "/supply/recipe", nil, &r.Body); err != nil {
		return err
	}
	var list contract.SupplyOutput
	if err := s.get(ctx, "/supply", nil, &list.Body); err != nil {
		return err
	}
	itemName, itemID := func(i contract.SupplyItem) string { return i.Name }, func(i contract.SupplyItem) string { return i.ID }
	groups := make([]contract.SupplyRecipeGroupFields, len(r.Body.Groups))
	for i, g := range r.Body.Groups {
		groups[i] = contract.SupplyRecipeGroupFields{Title: g.Title, Lines: []contract.SupplyRecipeLineFields{}}
		for _, l := range g.Lines {
			groups[i].Lines = append(groups[i].Lines, l.SupplyRecipeLineFields)
		}
	}
	in.Group, in.Title, in.What = strings.TrimSpace(in.Group), strings.TrimSpace(in.Title), strings.TrimSpace(in.What)
	if in.Group == "" {
		return errors.New("group: say which one")
	}
	if in.Action == "add_group" {
		if slices.ContainsFunc(groups, func(g contract.SupplyRecipeGroupFields) bool { return folded(g.Title) == folded(in.Group) }) {
			return errors.New("that group is there already: use add_line")
		}
		groups = append(groups, contract.SupplyRecipeGroupFields{Title: in.Group, Lines: []contract.SupplyRecipeLineFields{}})
	}
	type at struct{ i int }
	var places []at
	for i := range groups {
		places = append(places, at{i})
	}
	found, err := match(in.Group, places, func(a at) string { return groups[a.i].Title }, "group in the recipe")
	if err != nil {
		return err
	}
	g := &groups[found.i]
	group, line := s.say("Group", "Kelompok"), s.say("Line", "Baris")
	rows := func(was, l contract.SupplyRecipeLineFields) {
		c.keep(line, was.What, l.What)
		c.set(s.say("In one cup", "Dalam satu cup"), was.Amount, l.Amount)
		c.set(s.say("One pack or bottle holds", "Isi satu pak atau botol"), was.Holds, l.Holds)
		c.set(s.say("In Supply", "Di Supply"), namesIn(was.Items, list.Body.Items, itemName, itemID), namesIn(l.Items, list.Body.Items, itemName, itemID))
	}
	say := func(l contract.SupplyRecipeLineFields) (contract.SupplyRecipeLineFields, error) {
		l.What, l.Amount, l.Holds = kept(in.What, l.What), kept(in.Amount, l.Amount), kept(in.Holds, l.Holds)
		if in.cleared("amount") {
			l.Amount = ""
		}
		if in.cleared("holds") {
			l.Holds = ""
		}
		if in.cleared("items") {
			l.Items = nil
		}
		if len(in.Items) > 0 {
			ids, err := someMore(nil, in.Items, nil, list.Body.Items, itemName, itemID, "item")
			if err != nil {
				return l, err
			}
			l.Items = ids
		}
		if l.What == "" {
			return l, errors.New("what: the line's words")
		}
		return l, nil
	}
	lineAt := func() (int, error) {
		n := -1
		for i, l := range g.Lines {
			if folded(l.What) != folded(in.Line) {
				continue
			}
			if n >= 0 {
				return 0, fmt.Errorf("%q is in %s twice: change it in the app, in Supply, Recipe", in.Line, g.Title)
			}
			n = i
		}
		if n < 0 {
			return 0, fmt.Errorf("no line %q in %s: look at supply with recipe", in.Line, g.Title)
		}
		return n, nil
	}
	switch in.Action {
	case "add_group":
		c.Title = s.say("New group in the recipe", "Kelompok baru di resep")
		c.set(group, "", g.Title)
	case "rename_group":
		if in.Title == "" {
			return missing("title", "what should it be called?")
		}
		c.Title = s.say("Rename a group in the recipe", "Ubah nama kelompok resep")
		c.set(group, g.Title, in.Title)
		g.Title = in.Title
	case "remove_group":
		c.Title, c.Delete = s.say("Remove a group from the recipe", "Hapus kelompok dari resep"), true
		c.name(group, g.Title)
		for _, l := range g.Lines {
			c.name(l.What, cmp.Or(l.Amount, "-"))
		}
		groups = slices.Delete(groups, found.i, found.i+1)
	case "add_line":
		l, err := say(contract.SupplyRecipeLineFields{})
		if err != nil {
			return err
		}
		c.Title = s.say("Add to the recipe", "Tambah ke resep")
		c.name(group, g.Title)
		rows(contract.SupplyRecipeLineFields{}, l)
		g.Lines = append(g.Lines, l)
	case "change_line":
		i, err := lineAt()
		if err != nil {
			return err
		}
		l, err := say(g.Lines[i])
		if err != nil {
			return err
		}
		c.Title = s.say("Change the recipe", "Ubah resep")
		c.name(group, g.Title)
		rows(g.Lines[i], l)
		g.Lines[i] = l
	case "remove_line":
		i, err := lineAt()
		if err != nil {
			return err
		}
		c.Title, c.Delete = s.say("Remove from the recipe", "Hapus dari resep"), true
		c.name(group, g.Title)
		c.name(line, g.Lines[i].What)
		c.name(s.say("In one cup", "Dalam satu cup"), g.Lines[i].Amount)
		g.Lines = slices.Delete(g.Lines, i, i+1)
	}
	body := map[string]any{"groups": groups}
	if r.Body.UpdatedAt != "" {
		body["seen"] = r.Body.UpdatedAt
	}
	c.to(http.MethodPut, "/supply/recipe", body)
	return nil
}
