package tools

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
)

// backofficeRead is every read here: the routes let a backoffice guest in.
var backofficeRead = auth.App("backoffice", auth.Guest)

// store finds a store by name among the person's stores (/me).
func (s *Session) store(name string) (contract.MeStore, error) {
	if p := s.picked(name, TagStore); p != nil {
		if i := slices.IndexFunc(s.Me.Stores, func(st contract.MeStore) bool { return st.ID == p.ID }); i >= 0 {
			return s.Me.Stores[i], nil
		}
	}
	return match(name, s.Me.Stores, func(st contract.MeStore) string { return st.Name }, "store")
}

// Period is the days a range covers, both included.
type Period struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// --- sales ---

type SalesInput struct {
	When     string `json:"when,omitempty" jsonschema:"today (default), yesterday, this_week, last_week, this_month, last_month, this_pay_period, last_pay_period, a date 2026-12-20, or 2026-12-01..2026-12-20 (at most 400 days)"`
	Store    string `json:"store,omitempty" jsonschema:"one store's name; empty is every store"`
	ByDay    bool   `json:"byDay,omitempty" jsonschema:"also each day's totals (all stores together, or the one store)"`
	Products bool   `json:"products,omitempty" jsonschema:"also what sold, most first (top 20)"`
	Sellers  bool   `json:"sellers,omitempty" jsonschema:"also each person's cups in the range, most first (all stores together, or the one store)"`
	Hours    bool   `json:"hours,omitempty" jsonschema:"also each hour's cups and sales, for one day only: hour 10 is everything from 10:00 to 11:00"`
	TeaLeft  bool   `json:"teaLeft,omitempty" jsonschema:"also the litres of tea left over at closing, each day it was measured"`
}

type SalesOutput struct {
	Period   Period         `json:"period"`
	Total    SalesTotal     `json:"total"`
	Stores   []StoreSales   `json:"stores"`
	Days     []DaySales     `json:"days,omitempty"`
	Products []ProductSales `json:"products,omitempty"`
	Sellers  []SellerCups   `json:"sellers,omitempty" jsonschema:"who sold how many cups, approved or not; someone missing sold none"`
	Hours    []HourSales    `json:"hours,omitempty"`
	TeaLeft  []TeaLeft      `json:"teaLeft,omitempty" jsonschema:"all stores together, or the one store; a day not listed was not measured"`
	Card     string         `json:"card,omitempty" jsonschema:"one store on one day: the card that opens it"`
}

type HourSales struct {
	Hour   int   `json:"hour"`
	Orders int64 `json:"orders"`
	Cups   int64 `json:"cups"`
	Sales  int64 `json:"sales"`
}

type TeaLeft struct {
	Date   string  `json:"date"`
	Litres float64 `json:"litres"`
}

type SellerCups struct {
	Name string `json:"name"`
	Cups int64  `json:"cups"`
}

type SalesTotal struct {
	Sales  int64 `json:"sales" jsonschema:"Rupiah"`
	Orders int64 `json:"orders"`
	Cups   int64 `json:"cups"`
}

type StoreSales struct {
	Store     string `json:"store"`
	OpenNow   bool   `json:"openNow" jsonschema:"someone is signed in and selling there right now"`
	Seller    string `json:"seller,omitempty" jsonschema:"who is selling now"`
	Sales     int64  `json:"sales"`
	Orders    int64  `json:"orders"`
	Cups      int64  `json:"cups"`
	Expenses  int64  `json:"expenses"`
	CashDiff  int64  `json:"cashDiff" jsonschema:"cash counted minus expected on the closed days; negative is short"`
	Days      int    `json:"days" jsonschema:"days it opened"`
	NotClosed int    `json:"notClosed" jsonschema:"of those, not closed yet: their totals come at closing"`
}

type DaySales struct {
	Date      string `json:"date"`
	Sales     int64  `json:"sales"`
	Orders    int64  `json:"orders"`
	Cups      int64  `json:"cups"`
	NotClosed int    `json:"notClosed,omitempty"`
}

type ProductSales struct {
	Name     string `json:"name"`
	Quantity int64  `json:"quantity"`
}

var salesTool = define(Tool{
	Name: "sales",
	Description: "Sales, orders and cups per store over a range (at most 400 days), from the orders themselves, with the total worked out; " +
		"openNow is someone selling there right now. Optionally each day's totals (from the day summaries), the top 20 products, how many cups each person sold (sellers), " +
		"a day by the hour, and the tea left over at closing. " +
		"For one store's day in full use day; for single orders use orders.",
	Access: backofficeRead,
	Routes: []string{"storesLive", "listDays", "salesDays", "salesProducts", "salesHours", "teaWaste"},
}, func(ctx context.Context, s *Session, in SalesInput) (SalesOutput, error) {
	from, to, err := s.dates(in.When)
	if err != nil {
		return SalesOutput{}, err
	}
	out := SalesOutput{Period: Period{from, to}, Stores: []StoreSales{}}
	q := url.Values{"from": {from}, "to": {to}}
	storeID := ""
	if in.Store != "" {
		st, err := s.store(in.Store)
		if err != nil {
			return out, err
		}
		storeID = st.ID
	}
	var live contract.StoresLiveOutput
	if err := s.get(ctx, "/stores/live", q, &live.Body); err != nil {
		return out, err
	}
	sold := map[string]*SellerCups{}
	for _, st := range live.Body.Stores {
		if storeID != "" && st.ID != storeID {
			continue
		}
		if st.Days == 0 && !st.Open && storeID == "" {
			continue // a store that sold nothing in the range only adds noise
		}
		row := StoreSales{Store: st.Name, OpenNow: st.Open, Sales: st.Sales, Orders: st.Orders, Cups: st.Cups,
			Expenses: st.Expenses, CashDiff: st.CashDiff, Days: st.Days, NotClosed: st.NotClosed}
		if st.Open {
			row.Seller = st.SellerName
		}
		out.Stores = append(out.Stores, row)
		out.Total.Sales += st.Sales
		out.Total.Orders += st.Orders
		out.Total.Cups += st.Cups
		for _, p := range st.Sellers {
			// Who is on shift now comes too, with 0, whatever the range.
			if !in.Sellers || p.Cups == 0 {
				continue
			}
			if sold[p.UserID] == nil {
				sold[p.UserID] = &SellerCups{Name: p.Name}
			}
			sold[p.UserID].Cups += p.Cups
		}
	}
	slices.SortStableFunc(out.Stores, func(a, b StoreSales) int { return cmp.Compare(b.Sales, a.Sales) })
	for _, p := range sold {
		out.Sellers = append(out.Sellers, *p)
	}
	slices.SortFunc(out.Sellers, func(a, b SellerCups) int {
		return cmp.Or(cmp.Compare(b.Cups, a.Cups), cmp.Compare(a.Name, b.Name))
	})
	if storeID != "" {
		q.Set("storeId", storeID)
	}
	if storeID != "" && from == to {
		id, err := s.dayID(ctx, storeID, from)
		if err != nil {
			return out, err
		}
		if id != "" {
			out.Card = cardRef(chatevent.LinkDay, id)
		}
	}
	if in.Hours {
		if from != to {
			return out, errors.New("hours is for one day only")
		}
		one := url.Values{"date": {from}}
		if storeID != "" {
			one.Set("storeId", storeID)
		}
		var h contract.SalesHoursOutput
		if err := s.get(ctx, "/sales/hours", one, &h.Body); err != nil {
			return out, err
		}
		for _, x := range h.Body.Hours {
			out.Hours = append(out.Hours, HourSales(x))
		}
	}
	if in.TeaLeft {
		var w contract.TeaWasteOutput
		if err := s.get(ctx, "/tea-waste", q, &w.Body); err != nil {
			return out, err
		}
		for _, d := range w.Body.Days {
			out.TeaLeft = append(out.TeaLeft, TeaLeft(d))
		}
	}
	if in.ByDay {
		var days contract.SalesDaysOutput
		if err := s.get(ctx, "/sales/days", q, &days.Body); err != nil {
			return out, err
		}
		for _, d := range days.Body.Days {
			out.Days = append(out.Days, DaySales{d.Date, d.Sales, d.Orders, d.Cups, d.NotClosed})
		}
	}
	if in.Products {
		var products contract.SalesProductsOutput
		if err := s.get(ctx, "/sales/products", q, &products.Body); err != nil {
			return out, err
		}
		for i, p := range products.Body.Products {
			if i == 20 {
				break
			}
			out.Products = append(out.Products, ProductSales{p.Name, p.Quantity})
		}
	}
	return out, nil
})

// --- day ---

// dayID is a store's day on a date; "" when it did not open.
func (s *Session) dayID(ctx context.Context, storeID, date string) (string, error) {
	var list contract.DaysOutput
	err := s.get(ctx, "/days", url.Values{"from": {date}, "to": {date}, "storeId": {storeID}}, &list.Body)
	if err != nil || len(list.Body.Days) == 0 {
		return "", err
	}
	return list.Body.Days[0].ID, nil
}

type DayInput struct {
	Store string `json:"store" jsonschema:"the store's name"`
	When  string `json:"when,omitempty" jsonschema:"today (default), yesterday, or a date 2026-12-20"`
}

type DayOutput struct {
	Store      string        `json:"store"`
	Date       string        `json:"date"`
	Open       bool          `json:"stillOpen" jsonschema:"opened and not closed yet; false: opened and closed again"`
	OpenedBy   string        `json:"openedBy,omitempty"`
	OpenedAt   string        `json:"openedAt,omitempty"`
	ClosedBy   string        `json:"closedBy,omitempty"`
	ClosedAt   string        `json:"closedAt,omitempty"`
	Opening    int64         `json:"opening" jsonschema:"opening cash"`
	Sales      int64         `json:"sales"`
	Orders     int64         `json:"orders"`
	Cups       int64         `json:"cups"`
	Expenses   int64         `json:"expenses"`
	Expected   int64         `json:"expectedCash"`
	Counted    *int64        `json:"countedCash,omitempty" jsonschema:"counted at closing"`
	Difference *int64        `json:"difference,omitempty" jsonschema:"counted minus expected; negative is short"`
	Notes      string        `json:"notes,omitempty"`
	Spent      []DayExpense  `json:"spent"`
	Sellers    []DaySeller   `json:"sellers"`
	Products   []DayProduct  `json:"products"`
	Events     []DayActivity `json:"events" jsonschema:"the day's milestones, oldest first"`
	Card       string        `json:"card" jsonschema:"the card that opens this day"`
}

type DayExpense struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Amount int64  `json:"amount"`
	Notes  string `json:"notes,omitempty"`
}

type DaySeller struct {
	Name string `json:"name"`
	Cups int64  `json:"cups"`
}

type DayProduct struct {
	Name     string `json:"name"`
	Quantity int64  `json:"quantity"`
	Revenue  int64  `json:"revenue"`
}

type DayActivity struct {
	What string `json:"what"`
	At   string `json:"at"`
	By   string `json:"by,omitempty"`
}

var dayTool = define(Tool{
	Name: "day",
	Description: "One store's day in full: opening and closing, cash expected and counted, what was spent, who sold, " +
		"products sold and the day's milestones. One store and one date at a time; for ranges use sales.",
	Access: backofficeRead,
	Routes: []string{"listDays", "getDay", "getDayActivity"},
}, func(ctx context.Context, s *Session, in DayInput) (DayOutput, error) {
	st, err := s.store(in.Store)
	if err != nil {
		return DayOutput{}, err
	}
	from, to, err := s.dates(in.When)
	if err != nil {
		return DayOutput{}, err
	}
	if from != to {
		return DayOutput{}, fmt.Errorf("day takes one date; for a range use sales")
	}
	id, err := s.dayID(ctx, st.ID, from)
	if err != nil {
		return DayOutput{}, err
	}
	if id == "" {
		return DayOutput{}, fmt.Errorf("%s did not open on %s", st.Name, from)
	}
	var d contract.DayOutput
	if err := s.get(ctx, "/days/"+id, nil, &d.Body); err != nil {
		return DayOutput{}, err
	}
	var act contract.DayActivityOutput
	if err := s.get(ctx, "/days/"+id+"/activity", url.Values{"big": {"true"}}, &act.Body); err != nil {
		return DayOutput{}, err
	}
	b := d.Body
	out := DayOutput{Store: b.StoreName, Date: b.Date, Open: b.ClosedAt == "", OpenedBy: b.OpenedBy, OpenedAt: wib(b.OpenedAt),
		ClosedBy: b.ClosedBy, ClosedAt: wib(b.ClosedAt), Opening: b.OpeningBalance, Sales: b.Sales, Orders: b.Orders,
		Cups: b.Cups, Expenses: b.Expenses, Expected: b.ExpectedCash, Counted: b.ActualCash, Difference: b.Variance,
		Notes: b.Notes, Spent: []DayExpense{}, Sellers: []DaySeller{}, Products: []DayProduct{}, Events: []DayActivity{},
		Card: cardRef(chatevent.LinkDay, b.ID)}
	for _, e := range b.ExpenseItems {
		out.Spent = append(out.Spent, DayExpense{e.ID, e.Type, e.Amount, e.Notes})
	}
	for _, p := range b.Sellers {
		out.Sellers = append(out.Sellers, DaySeller{p.Name, p.Cups})
	}
	for _, p := range b.Products {
		out.Products = append(out.Products, DayProduct{p.Name, p.Quantity, p.Revenue})
	}
	for _, e := range act.Body.Events {
		out.Events = append(out.Events, DayActivity{strings.ReplaceAll(e.Type, "_", " "), wib(e.At), e.UserName})
	}
	return out, nil
})

// --- orders ---

type OrdersInput struct {
	Store string `json:"store,omitempty" jsonschema:"one store's name; empty is every store"`
	When  string `json:"when,omitempty" jsonschema:"today (default), yesterday, or a date 2026-12-20"`
	Limit int    `json:"limit,omitempty" jsonschema:"how many, newest first: 10 by default, at most 50"`
	IDs   bool   `json:"ids,omitempty" jsonschema:"true: also each order's id, to fix or remove one"`
}

type OrdersOutput struct {
	Date   string      `json:"date"`
	Orders []OrderLine `json:"orders"`
	More   bool        `json:"more" jsonschema:"there are older orders that day; for totals use sales or day"`
	Capped int         `json:"capped,omitempty" jsonschema:"the limit asked was over this, the most a call shows"`
}

type OrderLine struct {
	ID      string      `json:"id,omitempty"`
	At      string      `json:"at"`
	Store   string      `json:"store"`
	Seller  string      `json:"seller,omitempty"`
	Total   int64       `json:"total"`
	Payment string      `json:"payment"`
	Cups    int64       `json:"cups"`
	Items   []OrderItem `json:"items"`
}

type OrderItem struct {
	Name     string `json:"name"`
	Quantity int64  `json:"quantity"`
	Total    int64  `json:"total"`
}

var ordersTool = define(Tool{
	Name: "orders",
	Description: "A day's latest orders with their items, newest first: 10 by default, at most 50, one date at a time, " +
		"no filter by seller. For a day's or a range's totals use sales or day, never add orders up.",
	Access: backofficeRead,
	Routes: []string{"listDayOrders"},
}, func(ctx context.Context, s *Session, in OrdersInput) (OrdersOutput, error) {
	from, to, err := s.dates(in.When)
	if err != nil {
		return OrdersOutput{}, err
	}
	if from != to {
		return OrdersOutput{}, fmt.Errorf("orders takes one date; for a range use sales")
	}
	limit, capped := in.Limit, 0
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit, capped = 50, 50
	}
	q := url.Values{"from": {from}, "to": {to}, "limit": {strconv.Itoa(limit)}}
	if in.Store != "" {
		st, err := s.store(in.Store)
		if err != nil {
			return OrdersOutput{}, err
		}
		q.Set("storeId", st.ID)
	}
	var page contract.DayOrdersOutput
	if err := s.get(ctx, "/orders", q, &page.Body); err != nil {
		return OrdersOutput{}, err
	}
	out := OrdersOutput{Date: from, Orders: []OrderLine{}, More: page.Body.Next != "", Capped: capped}
	for _, o := range page.Body.Items {
		line := OrderLine{At: wib(o.At), Store: o.StoreName, Seller: o.Seller, Total: o.Total, Payment: o.PaymentMethod,
			Cups: o.Cups, Items: []OrderItem{}}
		if in.IDs {
			line.ID = o.ID
		}
		for _, it := range o.Items {
			line.Items = append(line.Items, OrderItem{it.Name, it.Quantity, it.TotalPrice})
		}
		out.Orders = append(out.Orders, line)
	}
	return out, nil
})

// --- pay ---

type PayInput struct {
	Period string `json:"period,omitempty" jsonschema:"current (default), previous, this_pay_period, last_pay_period, or any date inside the period"`
	Person string `json:"person,omitempty" jsonschema:"one person's name; empty is everyone"`
	Rows   bool   `json:"rows,omitempty" jsonschema:"with person: also every commission and claim of the period, day by day, with its id and whether it was approved or rejected"`
}

type PayOutput struct {
	Period         Period      `json:"period"`
	PayDay         string      `json:"payDay"`
	Note           string      `json:"note,omitempty"`
	Owed           int64       `json:"owed" jsonschema:"approved and not yet paid or skipped, everyone"`
	PeopleToReview int         `json:"peopleToReview" jsonschema:"how many people have commissions or claims still to review in this period"`
	WaitingEver    int         `json:"waitingEver,omitempty" jsonschema:"commissions and claims still to approve in every period, older ones too: their people are not paid for them yet, and waiting says who and how much"`
	People         []PersonPay `json:"people"`
	Payslip        *PaySlip    `json:"payslip,omitempty"`
	Card           string      `json:"card,omitempty" jsonschema:"asked for everyone: the card that opens this pay period"`
}

type PersonPay struct {
	Name        string `json:"name"`
	Status      string `json:"status" jsonschema:"pending, paid or skipped"`
	PaidAt      string `json:"paidAt,omitempty"`
	Commissions int64  `json:"commissions" jsonschema:"approved only"`
	Claims      int64  `json:"claims" jsonschema:"approved only"`
	Total       int64  `json:"total"`
	Cups        int64  `json:"approvedCups" jsonschema:"cups of the approved commissions only, not all they sold: for that use sales with sellers"`
	ToReview    int    `json:"toReview" jsonschema:"commissions and claims still to approve or reject"`
	Card        string `json:"card,omitempty" jsonschema:"asked for one person: the card that opens their payslip"`
}

var payTool = define(Tool{
	Name: "pay",
	Description: "A pay period and each person's payout: commissions, claims and total (approved ones only), paid or not, and how many still to review. " +
		"What was rejected is not in these numbers: for it, and for anything day by day, ask for one person with rows. How many cups someone sold is in sales (sellers), not here. " +
		"current moves to the period before while someone there is still to be paid (the note says so). " +
		"No bank details. The items still to approve themselves: waiting.",
	Access: backofficeRead,
	Routes: []string{"getPayPeriodAt", "getPayslip", "listPayWaiting"},
}, func(ctx context.Context, s *Session, in PayInput) (PayOutput, error) {
	b, err := s.payPeriod(ctx, in.Period)
	if err != nil {
		return PayOutput{}, err
	}
	out := PayOutput{Period: Period{b.Start, b.End}, PayDay: b.PayoutDate, Owed: b.Owed, PeopleToReview: b.ToReview, People: []PersonPay{}}
	if b.ThisWeek != "" {
		out.Note = "Someone in this period is still to be paid, so it shows instead of the current one (" + b.ThisWeek + " to " + b.ThisWeekEnd + ")"
	}
	people := b.People
	if in.Person == "" {
		if in.Rows {
			return out, errors.New("rows is for one person: say whose")
		}
		out.Card = cardRef(chatevent.LinkPayPeriod, b.Start)
		var w contract.PayWaitingOutput
		if err := s.get(ctx, "/pay/waiting", url.Values{"limit": {"1"}}, &w.Body); err != nil {
			return out, err
		}
		out.WaitingEver = w.Body.Total
	} else {
		one, err := matchPerson(s, in.Person, people, payoutName, payoutUser, "person in this period")
		if err != nil {
			return out, err
		}
		people = []contract.Payout{one}
		if in.Rows {
			var full contract.PayslipOutput
			if err := s.get(ctx, "/pay/payouts/"+one.ID, nil, &full.Body); err != nil {
				return out, err
			}
			out.Payslip = paySlip(full.Body)
		}
	}
	for _, x := range people {
		p := PersonPay{Name: x.Name, Status: x.Status, PaidAt: wib(x.PaidAt),
			Commissions: x.Commissions, Claims: x.Claims, Total: x.Total, Cups: x.Cups, ToReview: x.Pending}
		if in.Person != "" {
			p.Card = cardRef(chatevent.LinkPayout, x.ID)
		}
		out.People = append(out.People, p)
	}
	return out, nil
})
