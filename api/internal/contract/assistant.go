package contract

import "github.com/ahmadfahrezi81/tea-pos-v2/api/internal/page"

// AssistantAskInput is one question to the Assistant (task 135). It is answered in the
// background: the phone hears of the answer through live updates (kind assistant) and reads the list.
type AssistantAskInput struct {
	Tenant string `path:"tenant"`
	Body   struct {
		Text   string           `json:"text" maxLength:"2000" doc:"May be empty with a photo"`
		Photos []ChatPhotoInput `json:"photos,omitempty" maxItems:"3" doc:"Uploaded first (purpose assistant_photo)"`
		Tagged []string         `json:"tagged,omitempty" maxItems:"10" doc:"The people and stores picked from the lists, by id: the tools use exactly them"`
	}
}

type AssistantAskOutput struct {
	Body struct {
		Turn string `json:"turn" format:"uuid"`
	}
}

type AssistantMessagesInput struct {
	Tenant string `path:"tenant"`
	page.Input
}

type AssistantMessagesOutput struct {
	Body struct {
		page.Output[AssistantMessage]
		// Closed: the business's limit for today is reached; the box is closed until tomorrow.
		Closed bool `json:"closed,omitempty"`
		// Dictation: the box has a mic.
		Dictation bool `json:"dictation,omitempty"`
	}
}

// AssistantDictationOutput is what the phone needs to talk to Soniox itself (task 170).
type AssistantDictationOutput struct {
	Body struct {
		Key       string   `json:"key" doc:"Works once, for a minute"`
		Model     string   `json:"model"`
		Languages []string `json:"languages"`
		Words     []string `json:"words" doc:"Names and words to listen for"`
	}
}

// AssistantRecordingInput is a whole recording, for when live dictation did not work.
type AssistantRecordingInput struct {
	Tenant string `path:"tenant"`
	Body   struct {
		Audio  []byte `json:"audio" minLength:"1"`
		Format string `json:"format" enum:"webm,m4a"`
		Why    string `json:"why,omitempty" maxLength:"100" doc:"What stopped it from being live, for our log"`
	}
}

type AssistantRecordingOutput struct {
	Body struct {
		Text string `json:"text" doc:"Empty when nothing was said"`
	}
}

// AssistantRecapInput is what dictation heard, to be tidied up (task 174).
type AssistantRecapInput struct {
	Tenant string `path:"tenant"`
	Body   struct {
		Text string `json:"text" minLength:"1" maxLength:"2000"`
	}
}

type AssistantRecapOutput struct {
	Body struct {
		Text string `json:"text" doc:"The same, without fillers and repeats; as it was said when that could not be trusted"`
	}
}

// AssistantMessage is a question, an answer or a card, as the phone shows it.
type AssistantMessage struct {
	ID     string           `json:"id" format:"uuid"`
	Turn   string           `json:"turn" format:"uuid"`
	Role   string           `json:"role" enum:"user,assistant,card"`
	Text   string           `json:"text,omitempty" doc:"The question or the answer"`
	Photos []AssistantPhoto `json:"photos,omitempty" doc:"A question's photos"`
	Tagged []AssistantTag   `json:"tagged,omitempty" doc:"The people and stores picked in a question"`
	At     string           `json:"at" format:"date-time"`
	// The turn it belongs to: a question shows Thinking or why it failed; an answer, its rating.
	Status string         `json:"status" enum:"queued,running,done,failed"`
	Error  string         `json:"error,omitempty" doc:"Why the turn failed: assistant_unavailable, assistant_budget, assistant_too_much, assistant_cut_off, assistant_signed_out, assistant_failed"`
	Rating string         `json:"rating,omitempty" enum:"good,bad" doc:"What the person thought of this answer; empty: not rated"`
	Link   *ChatLink      `json:"link,omitempty" doc:"The screen the answer talks about"`
	Card   *AssistantCard `json:"card,omitempty"`
	// Steps: only on a question being answered now.
	Steps []AssistantStep `json:"steps,omitempty" doc:"What the Assistant has looked at so far, in order"`
}

// AssistantStep is one thing the Assistant looks up or prepares; the phone words it.
type AssistantStep struct {
	Tool  string `json:"tool" doc:"The tool's name: sales, waiting, change_tasks"`
	About string `json:"about,omitempty" doc:"The store, person, chat or thing it is about, as asked"`
	When  string `json:"when,omitempty" doc:"last_month, 2026-12, 2026-12-20 or 2026-12-01..2026-12-20"`
	Done  bool   `json:"done"`
}

// AssistantPhoto is a question's photo: its addresses, and where it is kept, to ask with it again.
type AssistantPhoto struct {
	ChatPhoto
	Path        string `json:"path"`
	PreviewPath string `json:"previewPath"`
}

// AssistantTag is a person or a store picked in a question.
type AssistantTag struct {
	ID   string `json:"id" format:"uuid"`
	Name string `json:"name"`
	Kind string `json:"kind,omitempty" enum:"store" doc:"Absent for a person"`
}

// AssistantStoresOutput is what the box's store button offers.
type AssistantStoresOutput struct {
	Body struct {
		Stores []AssistantTag `json:"stores"`
	}
}

// AssistantCard is a change that waits for the person's own tap: commissions and claims to
// approve or reject, a message to post, what was bought, counted or paid for Supply, or any other change.
type AssistantCard struct {
	Action    string `json:"action" enum:"approve,reject,post,buy,check,cost,change"`
	ExpiresAt string `json:"expiresAt" format:"date-time"`
	Result    string `json:"result,omitempty" enum:"confirmed,cancelled,changed" doc:"How it ended; empty while it waits. Changed: something in it changed first, nothing was saved"`
	// Approve and reject.
	Count  int                   `json:"count,omitempty"`
	Amount int64                 `json:"amount,omitempty"`
	People []AssistantCardPerson `json:"people,omitempty"`
	// Post.
	Channel string   `json:"channel,omitempty"`
	Thread  string   `json:"thread,omitempty" doc:"The message whose thread it goes in, in a few words"`
	Text    string   `json:"text,omitempty"`
	Tagged  []string `json:"tagged,omitempty"`
	Screen  string   `json:"screen,omitempty" doc:"The screen shared with the message, in words"`
	// Buy, check and cost; amount is what was paid.
	AssistantSupply
	NoPrice []string `json:"noPrice,omitempty" doc:"Saved purchases that have no price yet, by id, for someone who may give one"`
	AssistantChange
}

// AssistantChange is what a card of any other change shows, in the language of the person's apps.
type AssistantChange struct {
	Title  string             `json:"title,omitempty" doc:"What it does, in words: New task"`
	Rows   []AssistantCardRow `json:"rows,omitempty"`
	Warn   []string           `json:"warn,omitempty" doc:"What else happens with it, to read before saving"`
	Delete bool               `json:"delete,omitempty" doc:"It takes something away: the button says Delete, in red"`
}

// AssistantCardRow is one thing a change sets.
type AssistantCardRow struct {
	Label string `json:"label"`
	Was   string `json:"was,omitempty" doc:"Before; none: new, or only named"`
	Now   string `json:"now"`
}

// AssistantSupply is what a card about Supply shows.
type AssistantSupply struct {
	Lines    []AssistantCardLine  `json:"lines,omitempty"`
	Date     string               `json:"date,omitempty" format:"date" doc:"buy: the day it was bought"`
	PaidFrom string               `json:"paidFrom,omitempty" doc:"The pocket's name, in the person's language"`
	Also     []AssistantCardExtra `json:"also,omitempty" doc:"Paid too, but not kept in stock"`
	LeftOut  []string             `json:"leftOut,omitempty" doc:"On the receipt, not for the business"`
	Receipt  bool                 `json:"receipt,omitempty" doc:"The question's photo goes to Finance with it"`
	Prices   int64                `json:"prices,omitempty" doc:"The lines' own prices together, when that is not amount"`
	// NoPriceHere: a price was said by someone who may not see prices.
	NoPriceHere bool `json:"noPriceHere,omitempty" doc:"A price was said, and left out: prices are the Office's"`
}

type AssistantCardExtra struct {
	Name  string `json:"name"`
	Price int64  `json:"price"`
}

// AssistantCardLine is an item bought, counted or paid for.
type AssistantCardLine struct {
	Name      string `json:"name"`
	Amount    int    `json:"amount" doc:"check: what is really there"`
	Unit      string `json:"unit" enum:"pack,bottle,box,sack,pcs,gram"`
	New       bool   `json:"new,omitempty" doc:"Added to the list with this"`
	Price     int64  `json:"price,omitempty"`
	Date      string `json:"date,omitempty" format:"date" doc:"cost: the day it was bought"`
	DaysLeft  *int   `json:"daysLeft,omitempty" doc:"After this"`
	Said      string `json:"said,omitempty" doc:"The amount as they or the receipt said it (5 pcs), when its unit was taken as the item's own"`
	Same      bool   `json:"same,omitempty" doc:"buy: the same item, amount and day is saved already"`
	CountedOn string `json:"countedOn,omitempty" format:"date" doc:"buy: the count that already saw it, so it does not add"`
	Expected  *int   `json:"expected,omitempty" doc:"check: what the app thought"`
}

type AssistantCardPerson struct {
	Name        string `json:"name"`
	Commissions int    `json:"commissions,omitempty"`
	Claims      int    `json:"claims,omitempty"`
	Amount      int64  `json:"amount"`
}

type AssistantCardInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
}

type AssistantCardOutput struct {
	Body struct {
		Result string `json:"result" enum:"confirmed,cancelled,changed"`
	}
}

type AssistantReadInput struct {
	Tenant string `path:"tenant"`
	Body   struct {
		At string `json:"at" format:"date-time" doc:"The newest message shown"`
	}
}

type RateAssistantInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Body   struct {
		Rating string `json:"rating" enum:"good,bad,none" doc:"None takes it back"`
	}
}
