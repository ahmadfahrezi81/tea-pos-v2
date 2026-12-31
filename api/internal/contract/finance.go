package contract

// FinancePlace is a pocket: the cash in hand (closed days come in here), the bank (pay leaves it) or savings.
type FinancePlace struct {
	ID        string `json:"id" format:"uuid"`
	Name      string `json:"name,omitempty" doc:"Its own name, like BCA; none: the app's word"`
	Kind      string `json:"kind" enum:"cash,bank,savings"`
	CheckedAt string `json:"checkedAt,omitempty" format:"date-time" doc:"Its last balance check; none: never counted"`
	Balance   int64  `json:"balance" doc:"Rupiah: the last count plus every line since; before the first count, from 0 at its start (may be below 0)"`
}

type FinanceInput struct {
	Tenant string `path:"tenant"`
	Month  string `query:"month" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" example:"2026-12" doc:"This month (WIB) when left out"`
}

// FinanceMonth is a month's money: sales in, the business's costs by type, what no one recorded, the profit,
// and apart what the family took for itself.
type FinanceMonth struct {
	Month       string       `json:"month" example:"2026-12"`
	In          int64        `json:"in" doc:"Rupiah: the days' sales"`
	Out         []FinanceOut `json:"out" nullable:"false" doc:"The business's costs by type, largest first; none at 0; never owner"`
	OutTotal    int64        `json:"outTotal" doc:"Rupiah: every type's out together"`
	Ours        int64        `json:"ours" doc:"Rupiah: spending of type owner, what the family took for itself; not a cost, so not in left"`
	NotRecorded int64        `json:"notRecorded" doc:"Rupiah: the checks' gaps nobody explained; below 0, more was there than expected"`
	Left        int64        `json:"left" doc:"Rupiah: in, less out and not recorded"`
}

type FinanceOut struct {
	Type   string `json:"type" enum:"store,pay,supply,rent,utilities,equipment,transport,owner,other" doc:"store: the stores' expenses from their days; pay: paid payouts"`
	Amount int64  `json:"amount" doc:"Rupiah"`
}

type FinanceOutput struct {
	Body struct {
		Places []FinancePlace `json:"places" nullable:"false" doc:"The cash, the bank, then savings; made the first time"`
		Month  FinanceMonth   `json:"month"`
		Totals []FinanceTotal `json:"totals" nullable:"false" doc:"The total money at the end of each of the last 30 days and now, oldest first; none before every pocket's start"`
	}
}

type FinanceTotal struct {
	Date  string `json:"date" format:"date" doc:"The day it closed; today: now"`
	Total int64  `json:"total" doc:"Rupiah"`
}

type FinanceMonthsOutput struct {
	Body struct {
		Months []FinanceMonth `json:"months" nullable:"false" doc:"The 12 months up to the asked one, oldest first"`
	}
}

// FinanceLine is one line of a month: money in from a day or from outside, a payout, spending, a move, or a check.
type FinanceLine struct {
	Kind    string `json:"kind" enum:"day,payout,spending,move,in,check"`
	ID      string `json:"id" format:"uuid" doc:"The day, payout, entry or check"`
	Date    string `json:"date" format:"date"`
	At      string `json:"at" format:"date-time"`
	Amount  int64  `json:"amount" doc:"Rupiah. day and in: in; payout and spending: out; move: from one place to another; check: not recorded (below 0: more was there), or for an opening what was counted"`
	Type    string `json:"type,omitempty" doc:"Spending's type (owner: for ourselves); in: where from (owner, other); pay for a payout; opening for a pocket's first count"`
	Title   string `json:"title,omitempty" doc:"Spending of type other: its own name"`
	Label   string `json:"label,omitempty" doc:"day: the store; payout: the person; spending: the store, if any"`
	Note    string `json:"note,omitempty"`
	RefID   string `json:"refId,omitempty" format:"uuid" doc:"day: the store; payout: the person; spending and move: the place it left; in: the place it went to; check: the place counted"`
	ToID    string `json:"toId,omitempty" format:"uuid" doc:"move: the place it went to"`
	RefDate string `json:"refDate,omitempty" format:"date" doc:"payout: its period's first day"`
	Was     int64  `json:"was,omitempty" doc:"A typed entry whose amount was changed: the amount before"`
	Edited  bool   `json:"edited,omitempty" doc:"A typed entry changed since it was added"`
}

type FinanceLinesOutput struct {
	Body struct {
		Lines []FinanceLine `json:"lines" nullable:"false" doc:"Newest first, at most 500"`
	}
}

type RenameFinancePlaceInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Body   struct {
		Name string `json:"name" maxLength:"60" doc:"Empty: back to the app's word"`
	}
}

type FinancePlacesOutput struct {
	Body struct {
		Places []FinancePlace `json:"places" nullable:"false"`
	}
}

// FinanceEntryChange is spending (from, a type), a move (from and to, no type) or money in (to, owner or other).
type FinanceEntryChange struct {
	Date           string `json:"date" format:"date"`
	Amount         int64  `json:"amount" minimum:"1" maximum:"1000000000" doc:"Rupiah"`
	From           string `json:"from,omitempty" format:"uuid" doc:"The place it left; none: money in from outside"`
	To             string `json:"to,omitempty" format:"uuid" doc:"A move or money in: the place it went to"`
	Type           string `json:"type,omitempty" enum:"supply,rent,utilities,equipment,transport,owner,other" doc:"Spending's type (owner: for ourselves, not a cost); money in: where from (owner or other)"`
	Title          string `json:"title,omitempty" maxLength:"60" doc:"Spending of type other: its own name, like Gas for the motorbike"`
	StoreID        string `json:"storeId,omitempty" format:"uuid"`
	Note           string `json:"note,omitempty" maxLength:"500"`
	Photo          string `json:"photo,omitempty" doc:"The receipt's address, from POST /files (purpose reimbursement)"`
	AssistantPhoto string `json:"assistantPhoto,omitempty" maxLength:"300" doc:"In place of photo: the path of the caller's own photo to the Assistant, copied to where these are kept"`
	Reason         string `json:"reason,omitempty" maxLength:"500" doc:"Ignored: apps from before task 104 still send it"`
}

type FinanceEntry struct {
	FinanceEntryChange
	ID           string `json:"id" format:"uuid"`
	PhotoURL     string `json:"photoUrl,omitempty" doc:"Signed, for a while"`
	FromCheck    bool   `json:"fromCheck" doc:"Typed to explain a balance check's gap"`
	CreatedBy    string `json:"createdBy"`
	CreatedAt    string `json:"createdAt" format:"date-time"`
	ChangedBy    string `json:"changedBy,omitempty"`
	ChangedAt    string `json:"changedAt,omitempty" format:"date-time"`
	ChangeReason string `json:"changeReason,omitempty" doc:"Why, when it was changed before reasons were dropped"`
	AmountBefore int64  `json:"amountBefore,omitempty" doc:"The amount before its latest amount change"`
}

type CreateFinanceEntryInput struct {
	Tenant string `path:"tenant"`
	Body   FinanceEntryChange
}

type UpdateFinanceEntryInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Body   FinanceEntryChange
}

type FinanceEntryInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
}

type DeleteFinanceEntryInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
}

type FinanceEntryOutput struct {
	Body FinanceEntry
}

// FinanceCheckInput is a balance check: what is really in each place, and what explains a gap.
type FinanceCheckInput struct {
	Tenant string `path:"tenant"`
	Body   struct {
		Places []FinanceCount `json:"places" minItems:"1"`
	}
}

type FinanceCount struct {
	PlaceID   string               `json:"placeId" format:"uuid"`
	Counted   int64                `json:"counted" minimum:"0" maximum:"1000000000" doc:"Rupiah really there"`
	Explained []FinanceExplanation `json:"explained,omitempty" doc:"Spending nobody typed, saved as spending from this place; the rest is Not recorded"`
}

type FinanceExplanation struct {
	Type   string `json:"type" enum:"supply,rent,utilities,equipment,transport,owner,other"`
	Amount int64  `json:"amount" minimum:"1" maximum:"1000000000"`
	Note   string `json:"note,omitempty" maxLength:"500"`
}

type FinanceCheckGetInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
}

type FinanceCheckOutput struct {
	Body FinanceCheck
}

// FinanceCheck is one balance check as its page shows it (task 108).
type FinanceCheck struct {
	ID        string `json:"id" format:"uuid"`
	PlaceID   string `json:"placeId" format:"uuid"`
	PlaceKind string `json:"placeKind" enum:"cash,bank,savings"`
	PlaceName string `json:"placeName,omitempty" doc:"Its own name; none: the kind's"`
	At        string `json:"at" format:"date-time"`
	Counted   int64  `json:"counted" doc:"Rupiah really there"`
	Expected  int64  `json:"expected" doc:"Rupiah the app expected then; at a pocket's first count, the count itself"`
	Explained int64  `json:"explained" doc:"Rupiah of the gap explained as spending"`
	First     bool   `json:"first" doc:"The pocket's first count: where it starts"`
	Latest    bool   `json:"latest" doc:"The pocket's latest count: the only one that can be removed"`
	CreatedBy string `json:"createdBy,omitempty"`
}
