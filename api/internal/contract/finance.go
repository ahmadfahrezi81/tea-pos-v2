package contract

// FinancePlace is where money sits: the cash in hand, or a bank account.
type FinancePlace struct {
	ID          string `json:"id" format:"uuid"`
	Name        string `json:"name"`
	Kind        string `json:"kind" enum:"cash,bank"`
	GetsDays    bool   `json:"getsDays" doc:"A closed day's cash comes in here"`
	PaysPayouts bool   `json:"paysPayouts" doc:"Pay is paid from here"`
	CheckedAt   string `json:"checkedAt,omitempty" format:"date-time" doc:"Its last balance check; none: count it to start"`
	Balance     *int64 `json:"balance,omitempty" doc:"Rupiah: the last count plus every line since; none before the first check"`
}

type FinanceInput struct {
	Tenant string `path:"tenant"`
	Month  string `query:"month" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" example:"2026-12" doc:"This month (WIB) when left out"`
}

// FinanceMonth is a month's money: sales in, out by type, what no one recorded, and what is left.
type FinanceMonth struct {
	Month       string       `json:"month" example:"2026-12"`
	In          int64        `json:"in" doc:"Rupiah: the days' sales"`
	Out         []FinanceOut `json:"out" nullable:"false" doc:"By type, largest first; none at 0"`
	NotRecorded int64        `json:"notRecorded" doc:"Rupiah: the checks' gaps nobody explained; below 0, more was there than expected"`
	Left        int64        `json:"left" doc:"Rupiah: in, less out and not recorded"`
}

type FinanceOut struct {
	Type   string `json:"type" enum:"store,pay,supply,rent,utilities,equipment,transport,owner,other" doc:"store: the stores' expenses from their days; pay: paid payouts"`
	Amount int64  `json:"amount" doc:"Rupiah"`
}

type FinanceOutput struct {
	Body struct {
		Places    []FinancePlace `json:"places" nullable:"false" doc:"Cash first"`
		Month     FinanceMonth   `json:"month"`
		LastMonth FinanceMonth   `json:"lastMonth"`
	}
}

// FinanceLine is one line of a month: money in from a day, a payout, spending, a move, or a check's gap.
type FinanceLine struct {
	Kind    string `json:"kind" enum:"day,payout,spending,move,check"`
	ID      string `json:"id" format:"uuid" doc:"The day, payout, entry or check"`
	Date    string `json:"date" format:"date"`
	At      string `json:"at" format:"date-time"`
	Amount  int64  `json:"amount" doc:"Rupiah. day: in; payout and spending: out; move: from one place to another; check: not recorded (below 0: more was there)"`
	Type    string `json:"type,omitempty" doc:"Spending's type; pay for a payout"`
	Label   string `json:"label,omitempty" doc:"day: the store; payout: the person; spending: the store, if any; move: from → to; check: the place"`
	Note    string `json:"note,omitempty"`
	RefID   string `json:"refId,omitempty" format:"uuid" doc:"day: the store; payout: the person"`
	RefDate string `json:"refDate,omitempty" format:"date" doc:"payout: its period's first day"`
}

type FinanceLinesOutput struct {
	Body struct {
		Lines []FinanceLine `json:"lines" nullable:"false" doc:"Newest first, at most 500"`
	}
}

// FinancePlaceChange is a place's fields, set at once.
type FinancePlaceChange struct {
	Name        string `json:"name" minLength:"1" maxLength:"60"`
	Kind        string `json:"kind" enum:"cash,bank" doc:"Fixed once made"`
	GetsDays    bool   `json:"getsDays,omitempty" doc:"Takes the days from any other place"`
	PaysPayouts bool   `json:"paysPayouts,omitempty" doc:"Takes the payouts from any other place"`
}

type CreateFinancePlaceInput struct {
	Tenant string `path:"tenant"`
	Body   FinancePlaceChange
}

type UpdateFinancePlaceInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Body   FinancePlaceChange
}

type FinancePlacesOutput struct {
	Body struct {
		Places []FinancePlace `json:"places" nullable:"false"`
	}
}

// FinanceEntryChange is spending (a type, no to) or a move (to, no type).
type FinanceEntryChange struct {
	Date    string `json:"date" format:"date"`
	Amount  int64  `json:"amount" minimum:"1" doc:"Rupiah"`
	From    string `json:"from" format:"uuid" doc:"The place it left"`
	To      string `json:"to,omitempty" format:"uuid" doc:"A move: the place it went to"`
	Type    string `json:"type,omitempty" enum:"supply,rent,utilities,equipment,transport,owner,other" doc:"Spending only"`
	StoreID string `json:"storeId,omitempty" format:"uuid"`
	Note    string `json:"note,omitempty" maxLength:"500"`
	Photo   string `json:"photo,omitempty" doc:"The receipt's address, from POST /files (purpose reimbursement)"`
	Reason  string `json:"reason,omitempty" maxLength:"200" doc:"Changing an entry: why"`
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
	ChangeReason string `json:"changeReason,omitempty"`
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
	Body   struct {
		Reason string `json:"reason" minLength:"1" maxLength:"200"`
	}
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
	Counted   int64                `json:"counted" minimum:"0" doc:"Rupiah really there"`
	Explained []FinanceExplanation `json:"explained,omitempty" doc:"Spending nobody typed, saved as spending from this place; the rest is Not recorded"`
}

type FinanceExplanation struct {
	Type   string `json:"type" enum:"supply,rent,utilities,equipment,transport,owner,other"`
	Amount int64  `json:"amount" minimum:"1"`
	Note   string `json:"note,omitempty" maxLength:"500"`
}
