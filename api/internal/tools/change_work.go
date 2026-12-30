package tools

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
)

var (
	officeWrite  = auth.App(office, auth.Member)
	officeAdmin  = auth.App(office, auth.Admin)
	inBusiness   = auth.SignedIn.InTenant()
	sellerAccess = auth.App("seller", auth.Member)
)

// --- tasks ---

type ChangeTasksInput struct {
	ChangeIn
	Action  string   `json:"action" jsonschema:"add, change, delete, tick (done today) or untick. Anyone ticks their own and their store's; the rest needs the Office"`
	Task    string   `json:"task,omitempty" jsonschema:"all but add: its id from tasks"`
	Title   string   `json:"title,omitempty" jsonschema:"add and change: what to do, in their words"`
	Details string   `json:"details,omitempty"`
	Person  string   `json:"person,omitempty" jsonschema:"whose task it is; or store"`
	Store   string   `json:"store,omitempty" jsonschema:"for whoever is on shift there: a store's name, or every for every store. With tick and untick: which store's list, for a store's task"`
	At      string   `json:"at,omitempty" jsonschema:"a time like 07:00"`
	Repeat  string   `json:"repeat,omitempty" jsonschema:"none, daily or weekly"`
	Days    []string `json:"days,omitempty" jsonschema:"weekly: mon, tue, wed, thu, fri, sat, sun"`
	Starts  string   `json:"starts,omitempty" jsonschema:"the day it is for, or the first day of one that repeats: today (default), tomorrow or a date 2026-12-20"`
	ClearIn
}

func (in ChangeTasksInput) action() string { return in.Action }

var changeTasksTool = changes(Tool{
	Name:        "change_tasks",
	Description: "Prepares a change to the tasks: a new one for a person, a store or every store, a change, one deleted, or one ticked as done today and back.",
	Access:      inBusiness,
	Routes:      []string{"listDueTasks"},
	// Only add, change and delete need them.
	OfficeRoutes: []string{"listTasks", "getUac"},
}, map[string]changeAction[ChangeTasksInput]{
	"add": {Action{"createTask", officeWrite}, func(ctx context.Context, s *Session, in ChangeTasksInput, c *change) error {
		if in.Person == "" && in.Store == "" {
			return missing("person or store", "who is it for: a person, a store or every store?")
		}
		task := contract.TaskChange{Repeat: "none", StartsOn: now().Format("2006-01-02")}
		who, err := s.taskFrom(ctx, in, &task)
		if err != nil {
			return err
		}
		c.Title = s.say("New task", "Tugas baru")
		s.taskRows(c, contract.TaskChange{}, "", task, who)
		c.to(http.MethodPost, "/tasks", task)
		return nil
	}},
	"change": {Action{"updateTask", officeWrite}, func(ctx context.Context, s *Session, in ChangeTasksInput, c *change) error {
		t, err := s.task(ctx, in.Task)
		if err != nil {
			return err
		}
		was := contract.TaskChange{Title: t.Title, Details: t.Details, AssigneeID: t.AssigneeID, StoreID: t.StoreID,
			EveryStore: t.EveryStore, At: t.At, Repeat: t.Repeat, Weekdays: t.Weekdays, StartsOn: t.StartsOn}
		task := was
		who, err := s.taskFrom(ctx, in, &task)
		if err != nil {
			return err
		}
		c.Title = s.say("Change a task", "Ubah tugas")
		s.taskRows(c, was, s.taskWho(t), task, cmp.Or(who, s.taskWho(t)))
		c.to(http.MethodPut, "/tasks/"+t.ID, task)
		return nil
	}},
	"delete": {Action{"deleteTask", officeWrite}, func(ctx context.Context, s *Session, in ChangeTasksInput, c *change) error {
		t, err := s.task(ctx, in.Task)
		if err != nil {
			return err
		}
		c.Title, c.Delete, c.untried = s.say("Delete a task", "Hapus tugas"), true, true
		c.name(s.say("Task", "Tugas"), t.Title)
		c.name(s.say("For", "Untuk"), s.taskWho(t))
		c.warn(s.say("It goes off every list. Days already ticked are kept.", "Hilang dari semua daftar. Hari yang sudah dicentang tetap ada."))
		c.to(http.MethodDelete, "/tasks/"+t.ID, nil)
		return nil
	}},
	"tick": {Action{"tickTask", inBusiness}, func(ctx context.Context, s *Session, in ChangeTasksInput, c *change) error {
		t, err := s.dueTask(ctx, in)
		if err != nil || t.Tick != nil {
			return err
		}
		c.Title = s.say("Tick a task", "Centang tugas")
		c.name(s.say("Task", "Tugas"), t.Title)
		c.name(s.say("For", "Untuk"), s.taskWho(t.Task))
		c.set(s.say("Today", "Hari ini"), s.say("Not done yet", "Belum selesai"), s.say("Done", "Selesai"))
		body := map[string]string{}
		if t.StoreID != "" {
			body["storeId"] = t.StoreID
		}
		c.to(http.MethodPost, "/tasks/"+t.ID+"/ticks", body)
		return nil
	}},
	"untick": {Action{"untickTask", inBusiness}, func(ctx context.Context, s *Session, in ChangeTasksInput, c *change) error {
		t, err := s.dueTask(ctx, in)
		if err != nil || t.Tick == nil {
			return err
		}
		c.Title, c.untried = s.say("Take a tick back", "Batalkan centang"), true
		c.name(s.say("Task", "Tugas"), t.Title)
		c.name(s.say("For", "Untuk"), s.taskWho(t.Task))
		c.set(s.say("Today", "Hari ini"), s.say("Done by ", "Selesai oleh ")+t.Tick.DoneBy, s.say("Not done yet", "Belum selesai"))
		c.to(http.MethodDelete, "/tasks/"+t.ID+"/ticks/"+t.Tick.ID, nil)
		return nil
	}},
})

func (s *Session) task(ctx context.Context, raw string) (contract.Task, error) {
	want, err := id(raw, "tasks with every true")
	if err != nil {
		return contract.Task{}, err
	}
	var all contract.TasksOutput
	if err := s.get(ctx, "/tasks/all", nil, &all.Body); err != nil {
		return contract.Task{}, err
	}
	i := slices.IndexFunc(all.Body.Tasks, func(t contract.Task) bool { return t.ID == want })
	if i < 0 {
		return contract.Task{}, errors.New("that task is no longer there")
	}
	return all.Body.Tasks[i], nil
}

// dueToday is today's list as far as the person sees it: everyone's in the Office, else theirs and their stores'.
func (s *Session) due(ctx context.Context, day string) (contract.DueTasksOutput, error) {
	view := "mine"
	if s.Office() {
		view = "everyone"
	}
	var due contract.DueTasksOutput
	err := s.get(ctx, "/tasks", url.Values{"view": {view}, "date": {day}}, &due.Body)
	return due, err
}

func (s *Session) dueTask(ctx context.Context, in ChangeTasksInput) (contract.DueTask, error) {
	want, err := id(in.Task, "tasks")
	if err != nil {
		return contract.DueTask{}, err
	}
	due, err := s.due(ctx, now().Format("2006-01-02"))
	if err != nil {
		return contract.DueTask{}, err
	}
	var found []contract.DueTask
	for _, t := range due.Body.Tasks {
		if t.ID == want {
			found = append(found, t)
		}
	}
	switch {
	case len(found) == 0:
		return contract.DueTask{}, errors.New("that task is not on today's list: only today's can be ticked")
	case len(found) == 1:
		return found[0], nil
	case in.Store == "":
		return contract.DueTask{}, missing("store", "which store's? It is on several stores' lists")
	}
	return match(in.Store, found, func(t contract.DueTask) string { return t.StoreName }, "store with this task")
}

func (s *Session) taskWho(t contract.Task) string {
	switch {
	case t.StoreName != "":
		return t.StoreName
	case t.EveryStore:
		return s.say("Every store", "Semua toko")
	}
	return t.AssigneeName
}

// taskFrom puts what was said on t; who is empty when that stays.
func (s *Session) taskFrom(ctx context.Context, in ChangeTasksInput, t *contract.TaskChange) (who string, err error) {
	t.Title, t.Details, t.At = kept(strings.TrimSpace(in.Title), t.Title), kept(in.Details, t.Details), kept(in.At, t.At)
	if in.cleared("details") {
		t.Details = ""
	}
	if in.cleared("at") {
		t.At = ""
	}
	if t.Title == "" {
		return "", missing("title", "what is the task?")
	}
	switch {
	case in.Person != "" && in.Store != "":
		return "", errors.New("a task is for a person or for a store, not both")
	case in.Person != "":
		p, err := s.personCalled(ctx, in.Person)
		if err != nil {
			return "", err
		}
		t.AssigneeID, t.StoreID, t.EveryStore, who = p.ID, "", false, p.Name
	case folded(in.Store) == "every" || folded(in.Store) == "every store":
		t.AssigneeID, t.StoreID, t.EveryStore, who = "", "", true, s.say("Every store", "Semua toko")
	case in.Store != "":
		st, err := s.store(in.Store)
		if err != nil {
			return "", err
		}
		t.AssigneeID, t.StoreID, t.EveryStore, who = "", st.ID, false, st.Name
	}
	if in.Repeat != "" {
		if !slices.Contains([]string{"none", "daily", "weekly"}, in.Repeat) {
			return "", errors.New("repeat: none, daily or weekly")
		}
		t.Repeat = in.Repeat
	}
	if len(in.Days) > 0 {
		t.Repeat, t.Weekdays = "weekly", 0
		for _, d := range in.Days {
			i := slices.Index(weekdays, folded(d)[:min(3, len(folded(d)))])
			if i < 0 {
				return "", errors.New("days: mon, tue, wed, thu, fri, sat, sun")
			}
			t.Weekdays |= 1 << i
		}
	}
	if t.Repeat != "weekly" {
		t.Weekdays = 0
	} else if t.Weekdays == 0 {
		return "", missing("days", "on which days?")
	}
	if in.Starts != "" {
		if t.StartsOn, err = s.oneDay(in.Starts); err != nil {
			return "", err
		}
	}
	return who, nil
}

var (
	weekdays   = []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}
	weekdaysEN = []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	weekdaysID = []string{"Sen", "Sel", "Rab", "Kam", "Jum", "Sab", "Min"}
)

func (s *Session) repeats(repeat string, bits int) string {
	switch repeat {
	case "daily":
		return s.say("Every day", "Setiap hari")
	case "weekly":
		names := weekdaysEN
		if s.Language == "id" {
			names = weekdaysID
		}
		var out []string
		for i, n := range names {
			if bits&(1<<i) != 0 {
				out = append(out, n)
			}
		}
		return s.say("Every ", "Setiap ") + strings.Join(out, ", ")
	case "none":
		return s.say("Does not repeat", "Tidak diulang")
	}
	return ""
}

func (s *Session) taskRows(c *change, was contract.TaskChange, wasWho string, t contract.TaskChange, who string) {
	c.keep(s.say("Task", "Tugas"), was.Title, t.Title)
	c.keep(s.say("For", "Untuk"), wasWho, who)
	if was.Repeat != "" || t.Repeat != "none" {
		c.set(s.say("Repeats", "Berulang"), s.repeats(was.Repeat, was.Weekdays), s.repeats(t.Repeat, t.Weekdays))
	}
	c.set(s.say("Starts", "Mulai"), s.day(was.StartsOn), s.day(t.StartsOn))
	c.set(s.say("Time", "Jam"), was.At, t.At)
	c.set(s.say("Details", "Keterangan"), was.Details, t.Details)
}

// --- the person's own claims ---

type ClaimInput struct {
	ChangeIn
	Action string `json:"action" jsonschema:"add: the one there is"`
	Type   string `json:"type" jsonschema:"the claim type's name, from mine"`
	Date   string `json:"date,omitempty" jsonschema:"the day it is for: today (default), yesterday or a date 2026-12-20; at most 14 days ago"`
	Store  string `json:"store,omitempty" jsonschema:"only when they said which store"`
	Note   string `json:"note,omitempty" jsonschema:"in their words"`
	Photo  int    `json:"photo,omitempty" jsonschema:"which photo of the question is the receipt, 1 for the first"`
}

func (in ClaimInput) action() string { return cmp.Or(in.Action, "add") }

var claimTool = changes(Tool{
	Name:        "change_claims",
	Description: "Prepares a claim of the person's own (transport, meals and the like), for an admin to approve. The amount is the claim type's: nobody types it. Never for someone else.",
	Access:      sellerAccess,
	Routes:      []string{"listMyClaimTypes"},
}, map[string]changeAction[ClaimInput]{
	"add": {Action{"createMyClaim", sellerAccess}, func(ctx context.Context, s *Session, in ClaimInput, c *change) error {
		var types contract.MyClaimTypesOutput
		if err := s.get(ctx, "/my/claim-types", nil, &types.Body); err != nil {
			return err
		}
		name := func(t contract.MyClaimType) string { return t.Name }
		mine := slices.DeleteFunc(types.Body.Types, func(t contract.MyClaimType) bool { return t.Source != "manual" })
		if len(mine) == 0 {
			return errors.New("there is no claim they can make: the others come by themselves")
		}
		t, err := match(in.Type, mine, name, "claim type")
		if err != nil {
			return err
		}
		day, err := s.oneDay(in.Date)
		if err != nil {
			return err
		}
		body := map[string]string{"typeId": t.ID, "date": day}
		c.Title = s.say("New claim", "Klaim baru")
		c.set(s.say("Claim", "Klaim"), "", t.Name)
		c.set(s.say("Amount", "Jumlah"), "", rp(t.Amount))
		c.set(s.say("Day", "Hari"), "", s.day(day))
		if in.Store != "" {
			st, err := s.store(in.Store)
			if err != nil {
				return err
			}
			body["storeId"] = st.ID
			c.set(s.say("Store", "Toko"), "", st.Name)
		}
		if in.Note != "" {
			body["notes"] = in.Note
			c.set(s.say("Note", "Catatan"), "", in.Note)
		}
		photo, err := s.photo(in.Photo)
		if err != nil {
			return err
		}
		if photo != "" {
			body["assistantPhoto"] = photo
			c.set(s.say("Receipt", "Struk"), "", s.say("The photo you sent", "Foto yang kamu kirim"))
		}
		c.to(http.MethodPost, "/my/claims", body)
		return nil
	}},
})

// --- a store's day ---

type ChangeDayInput struct {
	ChangeIn
	Action  string    `json:"action" jsonschema:"opening (the opening cash), counted (the cash counted at closing), add_expense, change_expense, remove_expense, change_order or remove_order"`
	Store   string    `json:"store,omitempty" jsonschema:"all but an order's: the store"`
	When    string    `json:"when,omitempty" jsonschema:"all but an order's: today (default), yesterday or a date 2026-12-20"`
	Amount  int64     `json:"amount,omitempty" jsonschema:"whole Rupiah: what it should be"`
	Zero    bool      `json:"zero,omitempty" jsonschema:"opening and counted: true only when they said it should be 0"`
	Expense string    `json:"expense,omitempty" jsonschema:"change_expense and remove_expense: its id from day"`
	Type    string    `json:"type,omitempty" jsonschema:"what the expense was: Ice, Electricity, or their own word"`
	Order   string    `json:"order,omitempty" jsonschema:"its id from orders with ids true"`
	Items   []OrderIn `json:"items,omitempty" jsonschema:"change_order: every item the order should have, also the ones that stay"`
	Note    string    `json:"note" jsonschema:"the reason they gave for this fix, in their words. No reason in their message: leave it out, they are asked. Never think of one, and what it should be is not a reason"`
}

type OrderIn struct {
	Product  string `json:"product"`
	Quantity int32  `json:"quantity"`
}

func (in ChangeDayInput) action() string { return in.Action }

var changeDayTool = changes(Tool{
	Name: "change_day",
	Description: "Prepares a fix to a store's day that was typed wrong: its opening cash, the cash counted at closing, an expense, or an order. " +
		"Every fix keeps a note of what happened and shows in the day's activity. It never opens, closes or sells.",
	Access: officeWrite,
	Routes: []string{"listDays", "getDay", "getOrderFix"},
}, map[string]changeAction[ChangeDayInput]{
	"opening": {Action{"fixDay", officeWrite}, func(ctx context.Context, s *Session, in ChangeDayInput, c *change) error {
		return s.fixDay(ctx, in, c, "opening")
	}},
	"counted": {Action{"fixDay", officeWrite}, func(ctx context.Context, s *Session, in ChangeDayInput, c *change) error {
		return s.fixDay(ctx, in, c, "counted")
	}},
	"add_expense": {Action{"addDayExpense", officeWrite}, func(ctx context.Context, s *Session, in ChangeDayInput, c *change) error {
		d, err := s.dayToFix(ctx, in, c)
		if err != nil {
			return err
		}
		if in.Type == "" || in.Amount <= 0 {
			return missing("type, amount", "what was the expense, and how much?")
		}
		c.Title = s.say("Add an expense", "Tambah pengeluaran")
		c.set(s.say("Expense", "Pengeluaran"), "", in.Type)
		c.set(s.say("Amount", "Jumlah"), "", rp(in.Amount))
		return s.fixed(in, c, http.MethodPost, "/days/"+d.ID+"/expenses", map[string]any{"type": in.Type, "amount": in.Amount})
	}},
	"change_expense": {Action{"fixExpense", officeWrite}, func(ctx context.Context, s *Session, in ChangeDayInput, c *change) error {
		e, err := s.expenseToFix(ctx, in, c)
		if err != nil {
			return err
		}
		c.Title = s.say("Fix an expense", "Perbaiki pengeluaran")
		kind, amount := kept(in.Type, e.Type), kept(in.Amount, e.Amount)
		c.keep(s.say("Expense", "Pengeluaran"), e.Type, kind)
		c.keep(s.say("Amount", "Jumlah"), rp(e.Amount), rp(amount))
		return s.fixed(in, c, http.MethodPatch, "/expenses/"+e.ID, map[string]any{"type": kind, "amount": amount})
	}},
	"remove_expense": {Action{"removeExpense", officeWrite}, func(ctx context.Context, s *Session, in ChangeDayInput, c *change) error {
		e, err := s.expenseToFix(ctx, in, c)
		if err != nil {
			return err
		}
		c.Title, c.Delete = s.say("Remove an expense", "Hapus pengeluaran"), true
		c.name(s.say("Expense", "Pengeluaran"), e.Type)
		c.name(s.say("Amount", "Jumlah"), rp(e.Amount))
		return s.fixed(in, c, http.MethodDelete, "/expenses/"+e.ID, map[string]any{})
	}},
	"change_order": {Action{"fixOrder", officeWrite}, func(ctx context.Context, s *Session, in ChangeDayInput, c *change) error {
		o, err := s.orderToFix(ctx, in, c)
		if err != nil {
			return err
		}
		c.Title = s.say("Fix an order", "Perbaiki pesanan")
		if len(in.Items) == 0 {
			return errors.New("items: say every item the order should have; to take the whole order away use remove_order")
		}
		lineName := func(l contract.OrderFixLine) string { return l.Name }
		// What is on the order keeps the price it had.
		known := slices.Clone(o.Items)
		for _, p := range o.Products {
			if !slices.ContainsFunc(known, func(l contract.OrderFixLine) bool { return l.ProductID == p.ProductID }) {
				p.Quantity = 0
				known = append(known, p)
			}
		}
		now := map[string]int64{}
		var items []map[string]any
		for _, it := range in.Items {
			p, err := match(it.Product, known, lineName, "product")
			if err != nil {
				return err
			}
			if it.Quantity <= 0 {
				return errors.New("items: an amount above 0; leave out what should not be on it")
			}
			if _, twice := now[p.ProductID]; twice {
				return fmt.Errorf("items: %s is there twice", p.Name)
			}
			now[p.ProductID] = int64(it.Quantity)
			items = append(items, map[string]any{"productId": p.ProductID, "quantity": it.Quantity})
		}
		var total int64
		for _, l := range known {
			total += now[l.ProductID] * l.UnitPrice
			if l.Quantity > 0 || now[l.ProductID] > 0 {
				c.set(l.Name, fmt.Sprint(l.Quantity), fmt.Sprint(now[l.ProductID]))
			}
		}
		c.set("Total", rp(o.Total), rp(total))
		return s.fixed(in, c, http.MethodPut, "/orders/"+o.ID, map[string]any{"items": items})
	}},
	"remove_order": {Action{"removeOrder", officeWrite}, func(ctx context.Context, s *Session, in ChangeDayInput, c *change) error {
		o, err := s.orderToFix(ctx, in, c)
		if err != nil {
			return err
		}
		c.Title, c.Delete = s.say("Delete an order", "Hapus pesanan"), true
		for _, l := range o.Items {
			c.name(l.Name, fmt.Sprint(l.Quantity))
		}
		c.name("Total", rp(o.Total))
		return s.fixed(in, c, http.MethodDelete, "/orders/"+o.ID, map[string]any{})
	}},
})

// fixed ends every fix: its note, and that the pay was sent already when the route says so.
func (s *Session) fixed(in ChangeDayInput, c *change, method, path string, body map[string]any) error {
	if strings.TrimSpace(in.Note) == "" {
		return missing("note", "what happened? A fix always keeps a short note with why")
	}
	body["note"] = in.Note
	c.name(s.say("What happened", "Apa yang terjadi"), in.Note)
	c.to(method, path, body)
	heard := &contract.FixOutput{}
	c.heard, c.then = &heard.Body, func() {
		if heard.Body.PaySent {
			c.warn(s.say("Someone's pay for this day was sent already: their commission stays as it was paid.", "Gaji untuk hari ini sudah dikirim: komisinya tetap seperti yang dibayar."))
		}
	}
	return nil
}

func (s *Session) dayToFix(ctx context.Context, in ChangeDayInput, c *change) (contract.DayDetail, error) {
	st, err := s.store(in.Store)
	if err != nil {
		return contract.DayDetail{}, err
	}
	date, err := s.oneDay(in.When)
	if err != nil {
		return contract.DayDetail{}, err
	}
	dayID, err := s.dayID(ctx, st.ID, date)
	if err != nil {
		return contract.DayDetail{}, err
	}
	if dayID == "" {
		return contract.DayDetail{}, fmt.Errorf("%s did not open on %s", st.Name, date)
	}
	var d contract.DayOutput
	if err := s.get(ctx, "/days/"+dayID, nil, &d.Body); err != nil {
		return contract.DayDetail{}, err
	}
	c.name(s.say("Store", "Toko"), st.Name)
	c.name(s.say("Day", "Hari"), s.day(date))
	return d.Body, nil
}

func (s *Session) fixDay(ctx context.Context, in ChangeDayInput, c *change, field string) error {
	d, err := s.dayToFix(ctx, in, c)
	if err != nil {
		return err
	}
	if in.Amount < 0 {
		return errors.New("amount: whole Rupiah, 0 or more")
	}
	// A forgotten amount is never a 0.
	if in.Amount == 0 && !in.Zero {
		return missing("amount", "how much should it be? When they said 0: zero true")
	}
	if field == "opening" {
		c.Title = s.say("Fix the opening cash", "Perbaiki saldo awal")
		c.set(s.say("Opening cash", "Saldo awal"), rp(d.OpeningBalance), rp(in.Amount))
	} else {
		if d.ActualCash == nil {
			return errors.New("the day is not closed yet, so nothing was counted")
		}
		c.Title = s.say("Fix the counted cash", "Perbaiki kas dihitung")
		c.set(s.say("Counted cash", "Kas dihitung"), rp(*d.ActualCash), rp(in.Amount))
	}
	return s.fixed(in, c, http.MethodPatch, "/days/"+d.ID, map[string]any{"field": field, "amount": in.Amount})
}

func (s *Session) expenseToFix(ctx context.Context, in ChangeDayInput, c *change) (contract.DayExpense, error) {
	want, err := id(in.Expense, "day (spent)")
	if err != nil {
		return contract.DayExpense{}, err
	}
	d, err := s.dayToFix(ctx, in, c)
	if err != nil {
		return contract.DayExpense{}, err
	}
	i := slices.IndexFunc(d.ExpenseItems, func(e contract.DayExpense) bool { return e.ID == want })
	if i < 0 {
		return contract.DayExpense{}, errors.New("that expense is not on that store's day")
	}
	return d.ExpenseItems[i], nil
}

func (s *Session) orderToFix(ctx context.Context, in ChangeDayInput, c *change) (o struct {
	ID              string
	Total           int64
	Items, Products []contract.OrderFixLine
}, err error) {
	want, err := id(in.Order, "orders with ids true")
	if err != nil {
		return o, err
	}
	var out contract.OrderFixOutput
	if err := s.get(ctx, "/orders/"+want, nil, &out.Body); err != nil {
		return o, err
	}
	b := out.Body
	c.name(s.say("Store", "Toko"), b.StoreName)
	c.name(s.say("Order", "Pesanan"), wib(b.At))
	o.ID, o.Total, o.Items, o.Products = b.ID, b.Total, b.Items, b.Products
	return o, nil
}
