package contract

// Why something on a day was fixed (task 106), picked from a list; "other" needs a note.
type Fix struct {
	Reason string `json:"reason" enum:"wrong_amount,counted_wrong,forgot,twice,wrong_items,cancelled,test,other"`
	Note   string `json:"note,omitempty" required:"false" maxLength:"200"`
}

type FixDayInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Body   struct {
		Fix
		Field  string `json:"field" enum:"opening,counted"`
		Amount int32  `json:"amount" minimum:"0" maximum:"100000000"`
	}
}

type FixDayExpenseInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid" doc:"The day"`
	Body   struct {
		Fix
		Type   string `json:"type" minLength:"1" maxLength:"100"`
		Amount int32  `json:"amount" minimum:"1" maximum:"100000000"`
	}
}

type FixExpenseInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Body   struct {
		Fix
		Type   string `json:"type" minLength:"1" maxLength:"100"`
		Amount int32  `json:"amount" minimum:"1" maximum:"100000000"`
	}
}

type RemoveExpenseInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Body   Fix
}

type FixOrderInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Body   struct {
		Fix
		Items []FixOrderItem `json:"items" minItems:"1" maxItems:"50" nullable:"false"`
	}
}

type FixOrderItem struct {
	ProductID string `json:"productId" format:"uuid"`
	Quantity  int32  `json:"quantity" minimum:"1" maximum:"999"`
}

type RemoveOrderInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Body   Fix
}

type FixOutput struct {
	Body struct {
		PaySent bool `json:"paySent" doc:"Someone's pay covering the day was sent already: their commission stays as it was paid"`
	}
}

type OrderFixInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
}

type OrderFixOutput struct {
	Body struct {
		ID        string         `json:"id" format:"uuid"`
		DayID     string         `json:"dayId" format:"uuid"`
		At        string         `json:"at" format:"date-time"`
		StoreName string         `json:"storeName"`
		Total     int64          `json:"total"`
		Items     []OrderFixLine `json:"items" nullable:"false"`
		Products  []OrderFixLine `json:"products" nullable:"false" doc:"What the stores sell now, at today's price, to add"`
	}
}

type OrderFixLine struct {
	ProductID string `json:"productId" format:"uuid"`
	Name      string `json:"name"`
	Quantity  int64  `json:"quantity"`
	UnitPrice int64  `json:"unitPrice"`
}
