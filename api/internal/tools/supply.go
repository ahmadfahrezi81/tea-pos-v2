package tools

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
)

// Supply (task 150): the same routes the screens use, as the Office where the person's level there is
// enough, else as the Tea-Center, which has no prices.
var (
	supplyRead  = auth.App(office, auth.Guest).Or(auth.Center, auth.Member)
	supplyWrite = auth.App(office, auth.Member).Or(auth.Center, auth.Member)
	supplyMoney = auth.App(office, auth.Member)
)

// maxSupplyLines is the routes' maxItems.
const maxSupplyLines = 30

// --- supply ---

type SupplyInput struct {
	Item         string `json:"item,omitempty" jsonschema:"one item by its name on the list; empty is all of them"`
	Purchases    bool   `json:"purchases,omitempty" jsonschema:"true: also the last purchases, newest first"`
	WithoutPrice bool   `json:"withoutPrice,omitempty" jsonschema:"true: also the purchases nobody gave a price, with their ids for cost"`
	History      bool   `json:"history,omitempty" jsonschema:"true: also purchases and counts together, newest first, with their ids: to change, delete or take one back"`
	Month        string `json:"month,omitempty" jsonschema:"with history: all of that month, as 2026-12; empty is the latest"`
	Recipe       bool   `json:"recipe,omitempty" jsonschema:"true, only for an Office admin: also what goes in one cup, as they wrote it"`
}

type SupplyOutput struct {
	Items        []SupplyItem     `json:"items" jsonschema:"what runs out first, then the rest by name"`
	Purchases    []SupplyPurchase `json:"purchases,omitempty"`
	WithoutPrice []SupplyPurchase `json:"withoutPrice,omitempty"`
	History      []SupplyEvent    `json:"history,omitempty"`
	Recipe       []RecipeGroup    `json:"recipe,omitempty"`
	LowUnder     int              `json:"lowUnderDays" jsonschema:"an item is low under this many days left"`
	Note         string           `json:"note,omitempty"`
}

type SupplyItem struct {
	Name       string  `json:"name"`
	Left       *int    `json:"left,omitempty" jsonschema:"the full ones, not the one in use; absent when nobody counted it yet"`
	LastOpen   bool    `json:"lastOpen,omitempty" jsonschema:"left is 0, but the last one is still in use: less than 1 left"`
	Unit       string  `json:"unit"`
	DaysLeft   *int    `json:"daysLeft,omitempty" jsonschema:"on normal days; absent when it does not go down by itself"`
	Counted    string  `json:"counted,omitempty" jsonschema:"when someone last counted it"`
	Bought     int     `json:"bought,omitempty" jsonschema:"bought since that count, or ever when never counted"`
	PerWeek    float64 `json:"perWeek,omitempty" jsonschema:"how much a normal week uses, by the last 14 days"`
	GoesIn     string  `json:"goesIn,omitempty" jsonschema:"asked for one item: the products it goes in"`
	TellVIP    bool    `json:"tellVip,omitempty" jsonschema:"VIP is told when it runs low"`
	CountAgain bool    `json:"countAgain,omitempty" jsonschema:"more was sold than the app thinks was there: the number is wrong until someone counts it"`
}

type SupplyEvent struct {
	ID      string `json:"id"`
	Kind    string `json:"kind" jsonschema:"bought, or check (a count)"`
	Item    string `json:"item"`
	Date    string `json:"date"`
	Amount  int    `json:"amount" jsonschema:"check: what was counted"`
	Thought *int   `json:"thought,omitempty" jsonschema:"check: what the app thought was there"`
	Latest  bool   `json:"latest,omitempty" jsonschema:"check: the item's latest, the only one that can be taken back"`
	By      string `json:"by"`
	Note    string `json:"note,omitempty"`
}

type RecipeGroup struct {
	Title string       `json:"title"`
	Lines []RecipeLine `json:"lines"`
}

type RecipeLine struct {
	What   string   `json:"what"`
	Amount string   `json:"amount,omitempty" jsonschema:"in one cup"`
	Holds  string   `json:"holds,omitempty" jsonschema:"what one pack or bottle holds"`
	Items  []string `json:"items,omitempty" jsonschema:"the stock's items it is"`
	Cups   int      `json:"cups,omitempty" jsonschema:"how many cups one pack or bottle is enough for by this"`
}

type SupplyPurchase struct {
	ID     string `json:"id,omitempty"`
	Item   string `json:"item"`
	Amount int    `json:"amount"`
	Unit   string `json:"unit"`
	Date   string `json:"date"`
	By     string `json:"by"`
	Price  int64  `json:"price,omitempty" jsonschema:"Rupiah, its own"`
	PaidAs string `json:"paidAs,omitempty" jsonschema:"when it was paid together with others: the whole amount"`
}

var supplyTool = define(Tool{
	Name: "supply",
	Description: "The business's stock (Supply): what is left of each item (sugar, tea, cups) and for how many days, when it was last counted, " +
		"and on request the last purchases and the ones without a price. Everything is counted in whole packs, bottles, boxes, sacks or pieces, never in kg. One stock for the whole business, never one per store.",
	Access:      supplyRead,
	Routes:      []string{"getSupply", "listSupplyEntries", "listSupplyHistory"},
	AdminRoutes: []string{"getSupplyRecipe"},
}, func(ctx context.Context, s *Session, in SupplyInput) (SupplyOutput, error) {
	s = s.in(supplyRead)
	list, err := s.supplyList(ctx)
	if err != nil {
		return SupplyOutput{}, err
	}
	items := list.Items
	if in.Item != "" {
		one, err := supplyCalled(in.Item, items)
		if err != nil {
			return SupplyOutput{}, err
		}
		items = []contract.SupplyItem{one}
	}
	out := SupplyOutput{Items: []SupplyItem{}, LowUnder: list.LowDays}
	for _, i := range items {
		it := SupplyItem{Name: i.Name, Left: i.Left, LastOpen: i.LastOpen, Unit: i.Unit, DaysLeft: i.DaysLeft, Counted: wib(i.CheckedAt), Bought: i.Bought, PerWeek: i.PerWeek, TellVIP: i.Watched}
		if in.Item != "" {
			it.GoesIn = namesIn(i.Products, list.Products, func(p contract.SupplyProduct) string { return p.Name }, func(p contract.SupplyProduct) string { return p.ID })
		}
		it.CountAgain = i.Left != nil && *i.Left < 0
		out.Items = append(out.Items, it)
	}
	if len(list.Items) == 0 {
		out.Note = "The list is still empty: nobody set it up yet"
	} else if len(items) > 1 {
		out.Note = "In order of what runs out first: list them in this order, not the largest first. daysLeft 0 runs out today"
	}
	purchases := func(q url.Values) ([]SupplyPurchase, error) {
		var page contract.SupplyEntriesOutput
		if err := s.get(ctx, "/supply/entries", q, &page.Body); err != nil {
			return nil, err
		}
		var rows []SupplyPurchase
		for _, e := range page.Body.Items {
			if in.Item != "" && e.ItemID != items[0].ID {
				continue
			}
			p := SupplyPurchase{Item: e.Item, Amount: e.Amount, Unit: e.Unit, Date: e.Date, By: e.CreatedBy, Price: e.Price}
			if e.SpendingItems > 1 {
				p.PaidAs = fmt.Sprintf("Rp %d for %d purchases together", e.Spending, e.SpendingItems)
			} else if e.Spending != e.Price {
				p.PaidAs = fmt.Sprintf("Rp %d together with other things", e.Spending)
			}
			if q.Has("noPrice") {
				p.ID = e.ID
			}
			if rows = append(rows, p); len(rows) == maxSupplyLines {
				break
			}
		}
		return rows, nil
	}
	if in.Purchases {
		if out.Purchases, err = purchases(url.Values{"limit": {"15"}}); err != nil {
			return SupplyOutput{}, err
		}
	}
	if in.History {
		one := ""
		if in.Item != "" {
			one = items[0].ID
		}
		lines, err := s.stockHistory(ctx, one, in.Month)
		if err != nil {
			return SupplyOutput{}, err
		}
		for _, l := range lines[:min(len(lines), maxSupplyLines)] {
			out.History = append(out.History, SupplyEvent{l.ID, l.Kind, l.Item, l.Date, l.Amount, l.Expected, l.Latest, l.CreatedBy, l.Note})
		}
		if n := len(lines) - maxSupplyLines; n > 0 {
			out.Note = strings.TrimSpace(fmt.Sprintf("%d older ones are not in history: ask for one item or a month. ", n) + out.Note)
		}
	}
	if in.Recipe {
		if s.as != office || !s.may(officeAdmin) {
			return SupplyOutput{}, errors.New("the recipe is only for Office admins: they don't have access to it")
		}
		var r contract.SupplyRecipeOutput
		if err := s.get(ctx, "/supply/recipe", nil, &r.Body); err != nil {
			return SupplyOutput{}, err
		}
		out.Recipe = []RecipeGroup{}
		for _, g := range r.Body.Groups {
			group := RecipeGroup{Title: g.Title, Lines: []RecipeLine{}}
			for _, l := range g.Lines {
				line := RecipeLine{What: l.What, Amount: l.Amount, Holds: l.Holds, Cups: l.Cups}
				for _, i := range list.Items {
					if slices.Contains(l.Items, i.ID) {
						line.Items = append(line.Items, i.Name)
					}
				}
				group.Lines = append(group.Lines, line)
			}
			out.Recipe = append(out.Recipe, group)
		}
	}
	if in.WithoutPrice {
		if s.as != office {
			return SupplyOutput{}, errors.New("prices are only for the Office: they don't have access to them")
		}
		if out.WithoutPrice, err = purchases(url.Values{"limit": {"100"}, "noPrice": {"true"}}); err != nil {
			return SupplyOutput{}, err
		}
	}
	return out, nil
})

// --- buy ---

// SupplyLineIn is an item and an amount, as the person said them.
type SupplyLineIn struct {
	Item string `json:"item" jsonschema:"its name on the business's list, whatever word they used for it"`
	Unit string `json:"unit" jsonschema:"the word they said after the amount: pak, botol, dus, karung, pcs, gram, or kg when that is what they said (but gram, with the amount in grams, for what is counted in grams); an empty string only when they said none"`
	New  bool   `json:"new,omitempty" jsonschema:"true: it is not on the list and must be added. Only when they said it is for the business; unit is then needed"`
}

type BuyLine struct {
	SupplyLineIn
	Amount  int    `json:"amount" jsonschema:"how many were bought, whole ones. A receipt's Gula 1kg x5 is 5"`
	Price   int64  `json:"price,omitempty" jsonschema:"what the whole line cost, not one of them (5 x 17.500 is 87500), whole Rupiah, only when they or the receipt said it"`
	InCount string `json:"inCount,omitempty" jsonschema:"only after buy told you to ask and they answered: yes when it was already there at the last count, no when it came after"`
}

// CostIn is what was paid, for buy and cost.
type CostIn struct {
	Total      int64       `json:"total,omitempty" jsonschema:"what was paid for these together, whole Rupiah. With leftOut things on a receipt: only what stays in. Leave it out when every line has a price: they are added up here"`
	From       string      `json:"from,omitempty" jsonschema:"paid from: cash, bank, savings or a pocket's own name (BCA); empty when they did not say: the one used last"`
	Also       []SupplyAlo `json:"also,omitempty" jsonschema:"other things for the business on the same receipt that are not kept in stock (soap for the store), with their price"`
	Receipt    int         `json:"receipt,omitempty" jsonschema:"which photo of the question is the receipt, 1 for the first: it is kept in Finance. Also when correcting a card made from a photo"`
	WasMissing string      `json:"wasMissing,omitempty" jsonschema:"only after you were told to ask and they answered: yes when that pocket's missing money was this, else no"`
}

type SupplyAlo struct {
	Name  string `json:"name"`
	Price int64  `json:"price" jsonschema:"whole Rupiah"`
}

type BuyInput struct {
	Lines []BuyLine `json:"lines" jsonschema:"everything that was bought for the stock, one line each, at most 30"`
	Date  string    `json:"date,omitempty" jsonschema:"the day it was bought: today, yesterday or a date 2026-12-20; empty is today"`
	CostIn
	LeftOut []string `json:"leftOut,omitempty" jsonschema:"what is on the receipt but not for the business (snacks, soap for home), by name: the card says so"`
}

// SupplyCardOutput is what buy, check and cost prepared: what the person's card shows.
type SupplyCardOutput struct {
	Preview string `json:"preview" jsonschema:"pass to confirm, unchanged, only after the person says yes"`
	Expires string `json:"expires"`
	Amount  int64  `json:"amount,omitempty" jsonschema:"Rupiah: what goes to Finance as spent on supply"`
	contract.AssistantSupply
	Ask string `json:"ask"`
}

const saysAsk = "Nothing is prepared yet. Ask the person this, in one message, then call the tool again with everything:\n- "

var buyTool = define(Tool{
	Name: "buy",
	Description: "Prepares what was bought for the stock (Supply): the whole shopping trip in one call, every line together, with the price if they said it. " +
		"Saves nothing: it returns a preview to show the person; only after they say yes, call confirm with the preview. " +
		"A price is never needed. It says so when something must be asked first. Adding an item with how many there are, without a word of buying, a price or a shop, is check.",
	Access: supplyWrite,
	Routes: []string{"getSupply", "previewBuySupply"},
	// Where it was paid from.
	OfficeRoutes: []string{"getFinance"},
	Saves:        "buySupply",
}, func(ctx context.Context, s *Session, in BuyInput) (SupplyCardOutput, error) {
	s = s.in(supplyWrite)
	if err := fewLines(len(in.Lines)); err != nil {
		return SupplyCardOutput{}, err
	}
	from, to, err := s.dates(in.Date)
	if err != nil {
		return SupplyCardOutput{}, err
	}
	if from != to {
		return SupplyCardOutput{}, errors.New("date: the one day it was bought")
	}
	list, err := s.supplyList(ctx)
	if err != nil {
		return SupplyCardOutput{}, err
	}
	out := SupplyCardOutput{AssistantSupply: contract.AssistantSupply{Date: from, LeftOut: in.LeftOut}}
	var body contract.SupplyBuyInput
	body.Body.Date = from
	var ask []string
	var prices int64
	priced := 0
	for _, l := range in.Lines {
		what, q, err := supplyWhat(l.SupplyLineIn, list.Items)
		if err != nil {
			return SupplyCardOutput{}, err
		}
		ask = append(ask, q...)
		if l.Amount <= 0 {
			ask = append(ask, l.Item+": how many were bought?")
		}
		if l.Price > 0 {
			priced++
			prices += l.Price
		}
		body.Body.Lines = append(body.Body.Lines, contract.SupplyBuyLine{SupplyWhat: what, Amount: l.Amount, InCount: yesNo(l.InCount), Price: l.Price})
	}
	if len(ask) > 0 {
		return SupplyCardOutput{}, askFirst(ask)
	}
	if priced > 0 || in.Total > 0 || len(in.Also) > 0 {
		switch {
		case s.as != office:
			// Prices are the Office's: what was bought still counts.
			out.NoPriceHere = true
			for i := range body.Body.Lines {
				body.Body.Lines[i].Price = 0
			}
		case in.Total == 0 && priced < len(in.Lines):
			return SupplyCardOutput{}, errors.New("only some lines have a price. A corrected amount keeps the price it had, so pass that. Otherwise call buy twice, once for the ones with a price and once for the rest, or pass total when they said what all of it cost")
		default:
			cost, q, err := s.cost(ctx, in.CostIn, prices, priced == len(in.Lines), list.PaidFrom, &out)
			if err != nil {
				return SupplyCardOutput{}, err
			}
			ask = append(ask, q...)
			body.Body.Cost = cost
		}
	}
	if len(ask) > 0 {
		return SupplyCardOutput{}, askFirst(ask)
	}
	var seen contract.SupplyBuyOutput
	if err := s.preview(ctx, "entries", body.Body, &seen.Body); err != nil {
		return SupplyCardOutput{}, err
	}
	for i, l := range seen.Body.Lines {
		if l.Unclear != "" {
			ask = append(ask, unclear(in.Lines[i].SupplyLineIn, l.Unit))
		}
		if l.Ask {
			ask = append(ask, fmt.Sprintf("%s was counted on %s, the day it was bought: was this already there when it was counted? (inCount)", l.Name, l.CountedOn))
		}
		line := contract.AssistantCardLine{Name: l.Name, Amount: l.Amount, Unit: l.Unit, New: l.New, Price: l.Price, DaysLeft: l.DaysLeft, Same: l.Same,
			Said: saidAs(in.Lines[i].SupplyLineIn, l.Amount, body.Body.Lines[i].Unit)}
		if l.Counted {
			line.CountedOn = l.CountedOn
		}
		out.Lines = append(out.Lines, line)
	}
	if c := seen.Body.Cost; c != nil && c.Missing != nil && yesNo(in.WasMissing) == nil {
		ask = append(ask, wasMissing(out.PaidFrom, c.Missing))
	} else if c != nil && c.Missing != nil && *yesNo(in.WasMissing) {
		body.Body.Cost.CheckID = c.Missing.CheckID
		if err := s.preview(ctx, "entries", body.Body, &seen.Body); err != nil {
			return SupplyCardOutput{}, err
		}
	}
	if len(ask) > 0 {
		return SupplyCardOutput{}, askFirst(ask)
	}
	body.Body.Expect = seen.Body.Seen
	return s.signSupply(out, "entries", body.Body)
})

// --- check ---

type CheckLine struct {
	SupplyLineIn
	Counted int `json:"counted" jsonschema:"how many full ones are really there, not the one in use: 10, 0 when it is gone"`
}

type CheckInput struct {
	Lines []CheckLine `json:"lines" jsonschema:"every item they counted, once each, at most 30"`
}

var checkTool = define(Tool{
	Name: "check",
	Description: "Prepares a count of the stock (Supply): how many are really there now, several items at once. It replaces what the app thinks is left, higher or lower, and never adds a purchase, " +
		"so use buy for something bought and check only for what is there. Also the first count of an item, new ones too: \"add 300 lids\" for an item nobody counted yet. " +
		"Saves nothing: it returns a preview to show the person; only after they say yes, call confirm with the preview.",
	Access: supplyWrite,
	Routes: []string{"getSupply", "previewCheckSupply"},
	Saves:  "checkSupply",
}, func(ctx context.Context, s *Session, in CheckInput) (SupplyCardOutput, error) {
	s = s.in(supplyWrite)
	if err := fewLines(len(in.Lines)); err != nil {
		return SupplyCardOutput{}, err
	}
	list, err := s.supplyList(ctx)
	if err != nil {
		return SupplyCardOutput{}, err
	}
	var body contract.SupplyCheckInput
	// The moment they said it, however late the card is tapped.
	at := s.AskedAt
	if at.IsZero() {
		at = time.Now()
	}
	body.Body.At = at.UTC().Format(time.RFC3339)
	var ask []string
	for _, l := range in.Lines {
		what, q, err := supplyWhat(l.SupplyLineIn, list.Items)
		if err != nil {
			return SupplyCardOutput{}, err
		}
		ask = append(ask, q...)
		body.Body.Lines = append(body.Body.Lines, contract.SupplyCountLine{SupplyWhat: what, Counted: l.Counted})
	}
	if len(ask) > 0 {
		return SupplyCardOutput{}, askFirst(ask)
	}
	var seen contract.SupplyCheckOutput
	if err := s.preview(ctx, "checks", body.Body, &seen.Body); err != nil {
		return SupplyCardOutput{}, err
	}
	out := SupplyCardOutput{}
	for i, l := range seen.Body.Lines {
		if l.Unclear != "" {
			ask = append(ask, unclear(in.Lines[i].SupplyLineIn, l.Unit))
		}
		out.Lines = append(out.Lines, contract.AssistantCardLine{
			Name: l.Name, Amount: l.Counted, Unit: l.Unit, New: l.New, DaysLeft: l.DaysLeft, Expected: l.Expected,
			Said: saidAs(in.Lines[i].SupplyLineIn, l.Counted, body.Body.Lines[i].Unit),
		})
	}
	if len(ask) > 0 {
		return SupplyCardOutput{}, askFirst(ask)
	}
	body.Body.Expect = seen.Body.Seen
	return s.signSupply(out, "checks", body.Body)
})

// --- cost ---

type CostInput struct {
	Purchases []CostLine `json:"purchases" jsonschema:"the purchases it paid, from supply with withoutPrice true"`
	CostIn
}

type CostLine struct {
	ID    string `json:"id" jsonschema:"its id from supply"`
	Price int64  `json:"price,omitempty" jsonschema:"what this one cost, whole Rupiah, when each has its own price"`
}

var costTool = define(Tool{
	Name: "cost",
	Description: "Prepares the price of purchases that are already saved in Supply without one: one total, or a price on each. It goes to Finance as one spending. " +
		"For something not saved yet use buy with its price. " +
		"Saves nothing: it returns a preview to show the person; only after they say yes, call confirm with the preview.",
	Access: supplyMoney,
	Routes: []string{"getSupply", "listSupplyEntries", "getFinance", "previewCostSupply"},
	Saves:  "costSupply",
}, func(ctx context.Context, s *Session, in CostInput) (SupplyCardOutput, error) {
	s = s.in(supplyMoney)
	if err := fewLines(len(in.Purchases)); err != nil {
		return SupplyCardOutput{}, err
	}
	list, err := s.supplyList(ctx)
	if err != nil {
		return SupplyCardOutput{}, err
	}
	waiting := map[string]contract.SupplyEntry{}
	q := url.Values{"limit": {"100"}, "noPrice": {"true"}}
	for range 5 {
		var page contract.SupplyEntriesOutput
		if err := s.get(ctx, "/supply/entries", q, &page.Body); err != nil {
			return SupplyCardOutput{}, err
		}
		for _, e := range page.Body.Items {
			waiting[e.ID] = e
		}
		if page.Body.Next == "" {
			break
		}
		q.Set("cursor", page.Body.Next)
	}
	var out SupplyCardOutput
	var body contract.SupplyCostInput
	var prices int64
	priced := 0
	for _, p := range in.Purchases {
		e, ok := waiting[strings.ToLower(strings.TrimSpace(p.ID))]
		if !ok {
			return SupplyCardOutput{}, fmt.Errorf("%q is not a purchase without a price: take the ids from supply with withoutPrice true", p.ID)
		}
		if p.Price > 0 {
			priced++
			prices += p.Price
		}
		body.Body.Entries = append(body.Body.Entries, contract.SupplyPrice{ID: e.ID, Price: p.Price})
		out.Lines = append(out.Lines, contract.AssistantCardLine{Name: e.Item, Amount: e.Amount, Unit: e.Unit, Price: p.Price, Date: e.Date})
	}
	if in.Total == 0 && priced < len(in.Purchases) {
		return SupplyCardOutput{}, errors.New("say what they cost: a total, or a price on each")
	}
	cost, ask, err := s.cost(ctx, in.CostIn, prices, priced == len(in.Purchases), list.PaidFrom, &out)
	if err != nil {
		return SupplyCardOutput{}, err
	}
	if len(ask) > 0 {
		return SupplyCardOutput{}, askFirst(ask)
	}
	body.Body.SupplyCost = *cost
	var seen contract.SupplyCostOutput
	if err := s.preview(ctx, "costs", body.Body, &seen.Body); err != nil {
		return SupplyCardOutput{}, err
	}
	if m := seen.Body.Missing; m != nil {
		was := yesNo(in.WasMissing)
		if was == nil {
			return SupplyCardOutput{}, askFirst([]string{wasMissing(out.PaidFrom, m)})
		}
		if *was {
			body.Body.CheckID = m.CheckID
			if err := s.preview(ctx, "costs", body.Body, &seen.Body); err != nil {
				return SupplyCardOutput{}, err
			}
		}
	}
	body.Body.Expect = seen.Body.Seen
	return s.signSupply(out, "costs", body.Body)
})

// --- shared ---

// in is the session as it calls routes that need a: as the Office where the level there is enough,
// else as the second app a names.
func (s *Session) in(a auth.Access) *Session {
	c := *s
	// No app, or chat: heard in whichever app they are in.
	if a.App == "" || a.App == auth.Chat {
		return &c
	}
	c.as = a.App
	if a.AltApp != "" && !s.Me.Owner && !auth.Level(s.Me.Access.Backoffice).AtLeast(a.Level) {
		c.as = a.AltApp
	}
	return &c
}

func (s *Session) supplyList(ctx context.Context) (list struct {
	Items    []contract.SupplyItem
	Products []contract.SupplyProduct
	PaidFrom string
	LowDays  int
}, err error) {
	var out contract.SupplyOutput
	err = s.get(ctx, "/supply", nil, &out.Body)
	list.Items, list.Products, list.PaidFrom, list.LowDays = out.Body.Items, out.Body.Products, out.Body.PaidFrom, out.Body.LowDays
	return list, err
}

// preview asks a route what saving body would do.
func (s *Session) preview(ctx context.Context, route string, body, out any) error {
	_, err := s.post(ctx, "/supply/"+route+"/preview", body, "", out)
	return err
}

func (s *Session) signSupply(out SupplyCardOutput, route string, body any) (SupplyCardOutput, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return out, err
	}
	p := domain.NewSupplyPreview(s.UserID, s.Tenant, time.Now())
	p.Route, p.Body = route, string(raw)
	if out.Preview, err = p.Sign(s.SigningKey); err != nil {
		return out, err
	}
	out.Expires = wibTime(p.Expires) + " WIB"
	out.Ask = "Show the person every line, the date and the money, and ask. Call confirm with this preview only after they say yes; it ends at " + out.Expires + "."
	return out, nil
}

// sameSupply: now is the purchase, count or price that was is, put right. Buying the same again is a
// purchase of its own, unless it is the same receipt, or made after the first with only its price changed.
func sameSupply(was, now domain.SupplyPreview, later bool) bool {
	type saved struct {
		Date  string
		Lines []struct {
			ItemID string
			New    *struct{ Name string }
			Amount int
		}
		Entries []struct{ ID string }
		Cost    struct{ AssistantPhoto string }
	}
	var a, b saved
	if was.Route != now.Route || json.Unmarshal([]byte(was.Body), &a) != nil || json.Unmarshal([]byte(now.Body), &b) != nil {
		return false
	}
	receipt := a.Cost.AssistantPhoto != "" && a.Cost.AssistantPhoto == b.Cost.AssistantPhoto
	if !receipt && a.Date != b.Date || was.Route == "entries" && !receipt && !later {
		return false
	}
	things := func(x saved) map[string]int {
		out := map[string]int{}
		for _, l := range x.Lines {
			name := l.ItemID
			if l.New != nil {
				name = folded(l.New.Name)
			}
			out[name] += l.Amount
		}
		for _, e := range x.Entries {
			out[e.ID] = 0
		}
		return out
	}
	has := things(b)
	for name, amount := range things(a) {
		if n, ok := has[name]; !ok || was.Route == "entries" && !receipt && n != amount {
			return false
		}
	}
	return true
}

// confirmSupply saves what a Supply card showed: every line, or none.
func confirmSupply(ctx context.Context, s *Session, token, key string) (ConfirmOutput, error) {
	p, err := domain.ReadSupplyPreview(token, s.SigningKey, time.Now())
	if err != nil {
		return ConfirmOutput{}, err
	}
	if p.User != s.UserID || p.Tenant != s.Tenant {
		return ConfirmOutput{}, errSomeoneElses
	}
	access := supplyWrite
	if p.Route == "costs" {
		access = supplyMoney
	}
	var saved struct {
		Lines []struct {
			EntryID string `json:"entryId"`
		} `json:"lines"`
	}
	replayed, err := s.in(access).post(ctx, "/supply/"+p.Route, json.RawMessage(p.Body), key, &saved)
	var re *RouteError
	if errors.As(err, &re) && slices.Contains([]int{http.StatusBadRequest, http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity}, re.Status) {
		// The preview went through, so whatever is refused now changed since.
		return ConfirmOutput{}, ErrPreviewChanged
	}
	if err != nil {
		return ConfirmOutput{}, err
	}
	out := ConfirmOutput{Saved: !replayed, AlreadySaved: replayed}
	if p.Route == "entries" {
		for _, l := range saved.Lines {
			out.Purchases = append(out.Purchases, l.EntryID)
		}
	}
	return out, nil
}

// fillSupplyCard is a buy, check or cost card as the phone draws it, from the tool's answer.
func fillSupplyCard(c *contract.AssistantCard, tool, content string) {
	var out SupplyCardOutput
	_ = json.Unmarshal([]byte(content), &out)
	c.Action, c.Amount, c.AssistantSupply = tool, out.Amount, out.AssistantSupply
}

// yesNo is an answer they gave; nil: not asked yet.
func yesNo(s string) *bool {
	if s != "yes" && s != "no" {
		return nil
	}
	yes := s == "yes"
	return &yes
}

func fewLines(n int) error {
	switch {
	case n == 0:
		return errors.New("say what: at least one line")
	case n > maxSupplyLines:
		return fmt.Errorf("at most %d lines at once: ask them to send it in two parts", maxSupplyLines)
	}
	return nil
}

func askFirst(questions []string) error {
	return errors.New(saysAsk + strings.Join(slices.Compact(questions), "\n- "))
}

// supplyCalled is the one item on the list a name means. No word list of ours: the model gets the
// business's own list and sees that "gula" is their Sugar.
func supplyCalled(name string, items []contract.SupplyItem) (contract.SupplyItem, error) {
	itemName := func(i contract.SupplyItem) string { return i.Name }
	found := matches(name, items, itemName)
	switch {
	case len(found) == 1:
		return found[0], nil
	case len(found) > 1:
		_, err := match(name, items, itemName, "item")
		return contract.SupplyItem{}, err
	case len(items) == 0:
		return contract.SupplyItem{}, errors.New("the list is still empty")
	}
	names := make([]string, len(items))
	for i, it := range items {
		names[i] = it.Name
	}
	return contract.SupplyItem{}, fmt.Errorf("no item called %q on their list: %s. When one of these is the same thing in another language or words (gula is Sugar), "+
		"call again with that name, without asking. When they said it is for the business, it is new: call again, without asking, with \"new\": true, as {\"item\": %q, \"new\": true, ...}. Otherwise leave it out, or ask when that is not clear", name, strings.Join(names, ", "), name)
}

// supplyWhat is a line's item for the routes, and what must be asked first. An error is for the model to put right by itself.
func supplyWhat(l SupplyLineIn, items []contract.SupplyItem) (contract.SupplyWhat, []string, error) {
	name := strings.TrimSpace(l.Item)
	what := contract.SupplyWhat{Unit: strings.TrimSpace(l.Unit)}
	exact := slices.ContainsFunc(items, func(i contract.SupplyItem) bool { return folded(i.Name) == folded(name) })
	if !l.New || exact {
		it, err := supplyCalled(name, items)
		if err != nil && len(items) == 0 {
			return what, nil, errors.New(name + " is not on the list yet, which is still empty: call again with new: true if they said the business uses it")
		}
		if err != nil {
			if len(matches(name, items, func(i contract.SupplyItem) string { return i.Name })) > 1 {
				return what, []string{err.Error()}, nil
			}
			return what, nil, err
		}
		what.ItemID = it.ID
		if domain.SupplyUnitMeant(what.Unit, it.Unit) {
			what.Unit = it.Unit
		}
		return what, nil, nil
	}
	if name == "" {
		return what, []string{"what is it called?"}, nil
	}
	unit := domain.SupplyUnit(what.Unit)
	if unit == "" {
		return what, []string{name + " is new, and stock is counted in whole packs, bottles, boxes, sacks or pieces, or weighed in grams: which one, and how many?"}, nil
	}
	what.New = &contract.SupplyItemFields{Name: name, Unit: unit, Watched: true}
	return what, nil, nil
}

// saidAs is the amount in their own words, when its unit was taken as another one.
func saidAs(l SupplyLineIn, amount int, taken string) string {
	if said := strings.TrimSpace(l.Unit); said != taken {
		return fmt.Sprintf("%d %s", amount, said)
	}
	return ""
}

func unclear(l SupplyLineIn, own string) string {
	if own == domain.Gram {
		return fmt.Sprintf("%s is counted in grams, not by the %s. A weight: call again without asking, with the grams as the amount (1 kg is 1000) and unit gram. Else ask how many grams it is", l.Item, l.Unit)
	}
	return fmt.Sprintf("%s is counted by the %s, not by the %s: how many is it, in %s? Pass that as the amount, with unit %s", l.Item, own, l.Unit, own, own)
}

func wasMissing(pocket string, m *contract.SupplyMissing) string {
	return fmt.Sprintf("When %s was counted on %s, Rp %d was missing: was that money for this purchase? (wasMissing)", pocket, wib(m.At), m.Amount)
}

// cost is what was paid, for a route, and on the card; last is the pocket Supply was last paid from.
func (s *Session) cost(ctx context.Context, in CostIn, prices int64, allPriced bool, last string, out *SupplyCardOutput) (*contract.SupplyCost, []string, error) {
	c := &contract.SupplyCost{Total: in.Total}
	sum := prices
	var also []string
	for _, a := range in.Also {
		sum += a.Price
		also = append(also, a.Name)
		out.Also = append(out.Also, contract.AssistantCardExtra(a))
	}
	c.Also = strings.Join(also, ", ")
	if c.Total == 0 {
		c.Total = sum
	} else if allPriced && sum != c.Total || sum > c.Total {
		out.Prices = sum
	}
	out.Amount = c.Total
	if in.Receipt > 0 {
		if in.Receipt > len(s.Photos) {
			return nil, nil, fmt.Errorf("receipt: their question has %d photos", len(s.Photos))
		}
		c.AssistantPhoto, out.Receipt = s.Photos[in.Receipt-1], true
	}
	var f contract.FinanceOutput
	if err := s.get(ctx, "/finance", nil, &f.Body); err != nil {
		return nil, nil, err
	}
	pocket, question := s.pocket(in.From, last, f.Body.Places)
	if question != "" {
		return nil, []string{question}, nil
	}
	c.From, out.PaidFrom = pocket.ID, s.pocketName(pocket)
	return c, nil, nil
}

// pocketWords are the names a kind of pocket answers to; the first two are the app's own, English then Indonesian.
var pocketWords = map[string][]string{
	"cash": {"Cash", "Tunai", "kas"}, "bank": {"Bank", "Bank", "transfer"}, "savings": {"Savings", "Tabungan"},
}

func (s *Session) pocketName(p contract.FinancePlace) string {
	w := pocketWords[p.Kind]
	return cmp.Or(p.Name, s.say(w[0], w[1]))
}

// pocket is the pocket a name means; none said: the last one used, or the question.
func (s *Session) pocket(name, last string, places []contract.FinancePlace) (contract.FinancePlace, string) {
	var found []contract.FinancePlace
	for _, p := range places {
		is := func(w string) bool { return folded(w) == folded(name) }
		if name == "" && p.ID == last || name != "" && (is(p.Name) || slices.ContainsFunc(pocketWords[p.Kind], is)) {
			found = append(found, p)
		}
	}
	if len(found) == 1 {
		return found[0], ""
	}
	if len(found) == 0 {
		found = places
	}
	names := make([]string, len(found))
	for i, p := range found {
		names[i] = s.pocketName(p)
	}
	return contract.FinancePlace{}, "where was it paid from: " + strings.Join(names, ", ") + "? (from)"
}
