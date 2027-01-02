package contract

// SupplyItemFields is what a person says about an item: only a name and a unit are needed.
type SupplyItemFields struct {
	Name    string `json:"name" minLength:"1" maxLength:"60"`
	Unit    string `json:"unit" enum:"pack,bottle,box,sack,pcs,gram" doc:"What is counted, in whole ones"`
	Watched bool   `json:"watched,omitempty" doc:"Warn before it runs out"`
	Icon    string `json:"icon,omitempty" maxLength:"20" doc:"Its picture, by the apps' own names; none: guessed from its name"`
	// Products left out of a change: they stay as they are.
	Products []string `json:"products,omitempty" nullable:"false" maxItems:"200" format:"uuid" doc:"The products it goes in; left out of a change: as they were"`
}

// SupplyItem is an item and what is left of it, worked out.
type SupplyItem struct {
	SupplyItemFields
	ID       string  `json:"id" format:"uuid"`
	Left     *int    `json:"left,omitempty" doc:"The full ones; may be below 0 (then it needs a count). None: never counted"`
	LastOpen bool    `json:"lastOpen,omitempty" doc:"left is 0, but one is still in use"`
	Bought   int     `json:"bought" doc:"What came in since the last count, or ever when never counted"`
	PerWeek  float64 `json:"perWeek,omitempty" doc:"What a normal week uses, by the last 14 days"`
	// RecipePerWeek only when the counts say something clearly different.
	RecipePerWeek float64 `json:"recipePerWeek,omitempty" doc:"What a week would use by the recipe, when the counts say clearly otherwise"`
	DaysLeft      *int    `json:"daysLeft,omitempty" doc:"None: never counted, or nothing uses it by itself"`
	Low           bool    `json:"low,omitempty" doc:"It runs out in under lowDays"`
	CheckedAt     string  `json:"checkedAt,omitempty" format:"date-time"`
	CheckedBy     string  `json:"checkedBy,omitempty"`
	// CheckedByAvatar is their Google photo.
	CheckedByAvatar string `json:"checkedByAvatar,omitempty"`
}

// SupplyProduct is a product an item can go in; its price is left to the catalog.
type SupplyProduct struct {
	ID       string `json:"id" format:"uuid"`
	Name     string `json:"name"`
	ImageURL string `json:"imageUrl,omitempty"`
	Sold     bool   `json:"sold"`
}

type SupplyInput struct {
	Tenant string `path:"tenant"`
}

type SupplyOutput struct {
	Body struct {
		Items     []SupplyItem      `json:"items" nullable:"false" doc:"What runs out first, then the rest by name"`
		Products  []SupplyProduct   `json:"products" nullable:"false" doc:"What we sell, to say what an item goes in"`
		CheckDue  bool              `json:"checkDue" doc:"This week's stock check, since Monday, is still to be done"`
		LastCheck *SupplyStockCheck `json:"lastCheck,omitempty" doc:"The last one"`
		LowDays   int               `json:"lowDays" doc:"Under this many days an item is low, the same for every item"`
		// PaidFrom is the pocket Supply was last paid from.
		PaidFrom string `json:"paidFrom,omitempty" format:"uuid" doc:"The pocket last paid from; only in the Office"`
	}
}

// SupplyStockCheck is every item counted at once.
type SupplyStockCheck struct {
	At string `json:"at" format:"date-time"`
	By string `json:"by"`
}

type UpdateSupplyLowInput struct {
	Tenant string `path:"tenant"`
	Body   SupplyLow
}

type SupplyLowOutput struct {
	Body SupplyLow
}

// SupplyLow is under how many days an item is low.
type SupplyLow struct {
	Days int `json:"days" minimum:"1" maximum:"14"`
}

type SupplyItemOutput struct {
	Body SupplyItem
}

type SupplyItemInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
}

type CreateSupplyItemInput struct {
	Tenant string `path:"tenant"`
	Body   SupplyItemFields
}

type UpdateSupplyItemInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Body   SupplyItemFields
}

// SupplySpending is what a purchase cost, in Finance. Never sent to the Tea-Center.
type SupplySpending struct {
	Price         int64  `json:"price,omitempty" doc:"Rupiah: its own share, when known"`
	SpendingID    string `json:"spendingId,omitempty" format:"uuid" doc:"The spending in Finance; none: no price yet"`
	Spending      int64  `json:"spending,omitempty" doc:"Rupiah: that whole spending"`
	SpendingItems int    `json:"spendingItems,omitempty" doc:"How many purchases it paid"`
}

// SupplyEntry is one purchase.
type SupplyEntry struct {
	SupplySpending
	ID           string `json:"id" format:"uuid"`
	ItemID       string `json:"itemId" format:"uuid"`
	Item         string `json:"item"`
	Unit         string `json:"unit" enum:"pack,bottle,box,sack,pcs,gram"`
	Amount       int    `json:"amount"`
	AmountBefore int    `json:"amountBefore,omitempty" doc:"Before its latest change"`
	Date         string `json:"date" format:"date" doc:"The day it was bought"`
	Counted      bool   `json:"counted" doc:"The item's last count already saw it, so it does not add to what is left"`
	CountedOn    string `json:"countedOn,omitempty" format:"date" doc:"The day of the item's last count"`
	Note         string `json:"note,omitempty"`
	CreatedBy    string `json:"createdBy"`
	CreatedAt    string `json:"createdAt" format:"date-time"`
	ChangedBy    string `json:"changedBy,omitempty"`
	ChangedAt    string `json:"changedAt,omitempty" format:"date-time"`
}

type SupplyEntriesInput struct {
	Tenant  string `path:"tenant"`
	Cursor  string `query:"cursor"`
	Limit   int    `query:"limit" minimum:"1" maximum:"100" default:"30"`
	NoPrice bool   `query:"noPrice" doc:"Only those without a price; only in the Office"`
}

type SupplyEntriesOutput struct {
	Body struct {
		Items []SupplyEntry `json:"items" nullable:"false"`
		Next  string        `json:"next,omitempty"`
	}
}

type SupplyEntryInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
}

type SupplyEntryOutput struct {
	Body SupplyEntry
}

type UpdateSupplyEntryInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Body   struct {
		Amount  int    `json:"amount" minimum:"1" maximum:"9999999"`
		Date    string `json:"date" format:"date"`
		InCount *bool  `json:"inCount,omitempty" doc:"Whether the item's last count already saw it; none: by its date"`
		Note    string `json:"note,omitempty" maxLength:"500"`
	}
}

// SupplyLine is one line of the history: bought, or a check (then amount is what was counted).
type SupplyLine struct {
	SupplySpending
	Kind         string `json:"kind" enum:"bought,check"`
	ID           string `json:"id" format:"uuid"`
	ItemID       string `json:"itemId" format:"uuid"`
	Item         string `json:"item"`
	Unit         string `json:"unit" enum:"pack,bottle,box,sack,pcs,gram"`
	Date         string `json:"date" format:"date"`
	At           string `json:"at" format:"date-time"`
	Amount       int    `json:"amount"`
	AmountBefore int    `json:"amountBefore,omitempty"`
	Expected     *int   `json:"expected,omitempty" doc:"check: what the app thought; none at the first"`
	Latest       bool   `json:"latest,omitempty" doc:"check: the item's latest, the only one that can be taken back"`
	StockCheckID string `json:"stockCheckId,omitempty" format:"uuid" doc:"check: the stock check it was part of; none: one item by itself"`
	Note         string `json:"note,omitempty"`
	CreatedBy    string `json:"createdBy"`
}

type SupplyHistoryInput struct {
	Tenant string `path:"tenant"`
	ItemID string `query:"item" format:"uuid" doc:"Only this item's"`
	Month  string `query:"month" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" example:"2026-12" doc:"All of that month; the latest 60 when left out"`
}

type SupplyHistoryOutput struct {
	Body struct {
		Items []SupplyLine `json:"items" nullable:"false"`
	}
}

// SupplyWhat names an item on a line: one we have (itemId), or a new one, made with the line. A new one with
// a name we have is that one.
type SupplyWhat struct {
	ItemID string            `json:"itemId,omitempty" format:"uuid"`
	New    *SupplyItemFields `json:"new,omitempty"`
	Unit   string            `json:"unit,omitempty" maxLength:"20" doc:"The word said for what the amount is in; none: the item's own. Another than the item's own is refused, never worked out"`
}

// SupplyCost is what purchases cost: one total, or a price on each, from a pocket.
type SupplyCost struct {
	Total int64  `json:"total,omitempty" minimum:"0" maximum:"1000000000" doc:"Rupiah; none: the prices together"`
	From  string `json:"from" format:"uuid" doc:"The pocket it was paid from"`
	Photo string `json:"photo,omitempty" doc:"The receipt's address, from POST /files (purpose reimbursement)"`
	// AssistantPhoto is a photo the caller sent the Assistant, where those go after 30 days, or in a chat.
	AssistantPhoto string `json:"assistantPhoto,omitempty" maxLength:"300" doc:"In place of photo: the path of the caller's own photo to the Assistant; copied to the receipts"`
	Also           string `json:"also,omitempty" maxLength:"300" doc:"What else it paid for, not kept in stock (soap): added to the spending's note"`
	CheckID        string `json:"checkId,omitempty" format:"uuid" doc:"The pocket's balance check it was already missing at (missing in the preview), so it is not counted twice"`
}

type SupplyBuyLine struct {
	SupplyWhat
	Amount  int   `json:"amount" minimum:"1" maximum:"9999999"`
	InCount *bool `json:"inCount,omitempty" doc:"Whether the item's last count already saw it; none: by the date"`
	Price   int64 `json:"price,omitempty" minimum:"0" maximum:"1000000000" doc:"Rupiah: this line's own, when there is a cost"`
}

type SupplyBuyInput struct {
	Tenant string `path:"tenant"`
	Body   struct {
		Date  string          `json:"date,omitempty" format:"date" doc:"The day it was bought; none: today"`
		Note  string          `json:"note,omitempty" maxLength:"500"`
		Lines []SupplyBuyLine `json:"lines" minItems:"1" maxItems:"100" nullable:"false"`
		Cost  *SupplyCost     `json:"cost,omitempty" doc:"Only from the Office"`
		SupplyExpect
	}
}

// SupplyBoughtLine is a line as understood, and what is left after it.
type SupplyBoughtLine struct {
	EntryID   string `json:"entryId,omitempty" format:"uuid" doc:"None in a preview"`
	ItemID    string `json:"itemId,omitempty" format:"uuid" doc:"None for a new item in a preview"`
	Name      string `json:"name"`
	Unit      string `json:"unit" enum:"pack,bottle,box,sack,pcs,gram"`
	Amount    int    `json:"amount"`
	Price     int64  `json:"price,omitempty"`
	Left      *int   `json:"left,omitempty" doc:"After this; none: never counted"`
	DaysLeft  *int   `json:"daysLeft,omitempty"`
	New       bool   `json:"new,omitempty" doc:"The line made its item"`
	Unclear   string `json:"unclear,omitempty" enum:"unit" doc:"Preview: not the item's own unit; say how many of its own it is"`
	Same      bool   `json:"same,omitempty" doc:"The same item, amount and day is saved already"`
	Counted   bool   `json:"counted,omitempty" doc:"The last count already saw it: it does not add to what is left"`
	Ask       bool   `json:"ask,omitempty" doc:"Bought the day of the last count: only the person knows whether it was in it"`
	CountedOn string `json:"countedOn,omitempty" format:"date"`
}

type SupplyCostDone struct {
	Total      int64          `json:"total"`
	Prices     int64          `json:"prices,omitempty" doc:"The lines' own prices together, when given"`
	SpendingID string         `json:"spendingId,omitempty" format:"uuid" doc:"The spending made in Finance; none in a preview"`
	Missing    *SupplyMissing `json:"missing,omitempty" doc:"That pocket was counted after this was bought and was short by at least this: ask whether it was this"`
}

// SupplyExpect holds a save to what its preview showed: anything but cups sold changing it since is refused.
type SupplyExpect struct {
	Expect string `json:"expect,omitempty" maxLength:"64" doc:"seen, from the preview: refused (preview_changed) when an item, a purchase or a count it rests on changed since"`
}

type SupplyMissing struct {
	CheckID string `json:"checkId" format:"uuid"`
	At      string `json:"at" format:"date-time"`
	Amount  int64  `json:"amount" doc:"Rupiah still unexplained there"`
}

type SupplyBuyOutput struct {
	Body struct {
		Lines []SupplyBoughtLine `json:"lines" nullable:"false"`
		Cost  *SupplyCostDone    `json:"cost,omitempty"`
		Seen  string             `json:"seen" doc:"A preview's: send it back as expect"`
	}
}

type SupplyCostInput struct {
	Tenant string `path:"tenant"`
	Body   struct {
		SupplyCost
		SupplyExpect
		Entries []SupplyPrice `json:"entries" minItems:"1" maxItems:"30" nullable:"false"`
	}
}

type SupplyPrice struct {
	ID    string `json:"id" format:"uuid"`
	Price int64  `json:"price,omitempty" minimum:"0" maximum:"1000000000" doc:"Rupiah: this one's own"`
}

type SupplyCostOutput struct {
	Body struct {
		SupplyCostDone
		Seen string `json:"seen" doc:"A preview's: send it back as expect"`
	}
}

type SupplyCountLine struct {
	SupplyWhat
	Counted int `json:"counted" minimum:"0" maximum:"9999999" doc:"The full ones really there"`
}

type SupplyCheckInput struct {
	Tenant string `path:"tenant"`
	Body   struct {
		At         string            `json:"at,omitempty" format:"date-time" doc:"When it was counted, at most a day ago; none: now"`
		StockCheck bool              `json:"stockCheck,omitempty" doc:"The whole stock check, not only some items"`
		Lines      []SupplyCountLine `json:"lines" minItems:"1" maxItems:"200" nullable:"false"`
		SupplyExpect
	}
}

type SupplyCountedLine struct {
	CheckID  string `json:"checkId,omitempty" format:"uuid" doc:"None in a preview"`
	ItemID   string `json:"itemId,omitempty" format:"uuid"`
	Name     string `json:"name"`
	Unit     string `json:"unit" enum:"pack,bottle,box,sack,pcs,gram"`
	Counted  int    `json:"counted"`
	Expected *int   `json:"expected,omitempty" doc:"What the app thought; none at the first count"`
	DaysLeft *int   `json:"daysLeft,omitempty"`
	New      bool   `json:"new,omitempty" doc:"The line made its item"`
	Unclear  string `json:"unclear,omitempty" enum:"unit"`
}

type SupplyCheckOutput struct {
	Body struct {
		Lines []SupplyCountedLine `json:"lines" nullable:"false"`
		Seen  string              `json:"seen" doc:"A preview's: send it back as expect"`
	}
}

// SupplyReceiptInput asks to read a receipt's photo, to fill in a purchase. It saves no purchase.
type SupplyReceiptInput struct {
	Tenant string `path:"tenant"`
	Body   struct {
		Photo string `json:"photo" maxLength:"500" doc:"Its address, from POST /files (purpose reimbursement)"`
	}
}

type SupplyReceiptOutput struct {
	Body SupplyReceipt
}

// SupplyReceipt is what the model read on a receipt: a suggestion, to look over.
type SupplyReceipt struct {
	ID     string              `json:"id" format:"uuid"`
	Status string              `json:"status" enum:"reading,done,failed"`
	Date   string              `json:"date,omitempty" format:"date" doc:"The day on it, when it has one"`
	Total  int64               `json:"total,omitempty" doc:"Rupiah; only in the Office"`
	Lines  []SupplyReceiptLine `json:"lines" nullable:"false"`
}

type SupplyReceiptLine struct {
	ItemID string `json:"itemId,omitempty" format:"uuid" doc:"The item it is; none: not on our list"`
	Name   string `json:"name" doc:"As the receipt has it"`
	Unit   string `json:"unit" enum:"pack,bottle,box,sack,pcs,gram"`
	Amount int    `json:"amount" doc:"0: of something weighed, without its weight"`
}

type SupplyRecipeOutput struct {
	Body SupplyRecipe
}

// SupplyRecipe is what goes in a cup: groups of lines, named and written by people.
type SupplyRecipe struct {
	Groups    []SupplyRecipeGroup `json:"groups" nullable:"false"`
	UpdatedAt string              `json:"updatedAt,omitempty" format:"date-time"`
	UpdatedBy string              `json:"updatedBy,omitempty"`
}

type SupplyRecipeGroup struct {
	Title string             `json:"title"`
	Lines []SupplyRecipeLine `json:"lines" nullable:"false"`
}

type SupplyRecipeLine struct {
	SupplyRecipeLineFields
	Cups  int     `json:"cups,omitempty" doc:"How many cups one is enough for, by this; none: not known"`
	Grams float64 `json:"grams,omitempty" doc:"What a cup takes of its items counted in grams"`
	Again bool    `json:"again,omitempty" doc:"A line above already says it for these items: this one is not used"`
}

// SupplyRecipeLineFields is a line as typed; it is also how it is kept.
type SupplyRecipeLineFields struct {
	What   string   `json:"what" minLength:"1" maxLength:"200" doc:"In their own words; alone, a note"`
	Amount string   `json:"amount,omitempty" maxLength:"40" doc:"In one cup: 40 g, about 2 g, to taste"`
	Holds  string   `json:"holds,omitempty" maxLength:"40" doc:"What one pack or bottle holds: 1 kg, 25 cups"`
	Items  []string `json:"items,omitempty" nullable:"false" maxItems:"200" format:"uuid" doc:"The items it is; none: not kept in Supply"`
}

type SupplyRecipeGroupFields struct {
	Title string                   `json:"title" minLength:"1" maxLength:"60"`
	Lines []SupplyRecipeLineFields `json:"lines" nullable:"false" maxItems:"60"`
}

type UpdateSupplyRecipeInput struct {
	Tenant string `path:"tenant"`
	Body   struct {
		Groups []SupplyRecipeGroupFields `json:"groups" nullable:"false" maxItems:"30"`
		Seen   string                    `json:"seen,omitempty" format:"date-time" doc:"updatedAt of the one this was changed from; none: there was none"`
	}
}
