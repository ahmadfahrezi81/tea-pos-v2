package contract

import "github.com/ahmadfahrezi81/tea-pos-v2/api/internal/page"

// AssistantAskInput is one question to the Assistant (task 135). It is answered in the
// background: the phone hears of the answer through live updates (kind assistant) and reads the list.
type AssistantAskInput struct {
	Tenant string `path:"tenant"`
	Body   struct {
		Text   string           `json:"text" maxLength:"2000" doc:"May be empty with a photo"`
		Photos []ChatPhotoInput `json:"photos,omitempty" maxItems:"3" doc:"Uploaded first (purpose assistant_photo)"`
		Tagged []string         `json:"tagged,omitempty" maxItems:"10" doc:"The people picked with an @, by id: the tools use exactly them"`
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
	}
}

// AssistantMessage is a question, an answer or a card, as the phone shows it.
type AssistantMessage struct {
	ID     string            `json:"id" format:"uuid"`
	Turn   string            `json:"turn" format:"uuid"`
	Role   string            `json:"role" enum:"user,assistant,card"`
	Text   string            `json:"text,omitempty" doc:"The question or the answer"`
	Photos []AssistantPhoto  `json:"photos,omitempty" doc:"A question's photos"`
	Tagged []AssistantPerson `json:"tagged,omitempty" doc:"The people tagged in a question"`
	At     string            `json:"at" format:"date-time"`
	// The turn it belongs to: a question shows Thinking or why it failed; an answer, its rating.
	Status string         `json:"status" enum:"queued,running,done,failed"`
	Error  string         `json:"error,omitempty" doc:"Why the turn failed: assistant_unavailable, assistant_budget, assistant_too_much, assistant_cut_off, assistant_signed_out, assistant_failed"`
	Rating string         `json:"rating,omitempty" enum:"good,bad" doc:"What the person thought of this answer; empty: not rated"`
	Link   *ChatLink      `json:"link,omitempty" doc:"The screen the answer talks about"`
	Card   *AssistantCard `json:"card,omitempty"`
}

// AssistantPhoto is a question's photo: its addresses, and where it is kept, to ask with it again.
type AssistantPhoto struct {
	ChatPhoto
	Path        string `json:"path"`
	PreviewPath string `json:"previewPath"`
}

// AssistantPerson is someone tagged in a question.
type AssistantPerson struct {
	ID   string `json:"id" format:"uuid"`
	Name string `json:"name"`
}

// AssistantCard is a change that waits for the person's own tap: commissions and claims to
// approve or reject, or a message to post.
type AssistantCard struct {
	Action    string `json:"action" enum:"approve,reject,post"`
	ExpiresAt string `json:"expiresAt" format:"date-time"`
	Result    string `json:"result,omitempty" enum:"confirmed,cancelled,changed" doc:"How it ended; empty while it waits. Changed: something in it changed first, nothing was saved"`
	// Approve and reject.
	Count  int                   `json:"count,omitempty"`
	Amount int64                 `json:"amount,omitempty"`
	People []AssistantCardPerson `json:"people,omitempty"`
	// Post.
	Channel string   `json:"channel,omitempty"`
	Text    string   `json:"text,omitempty"`
	Tagged  []string `json:"tagged,omitempty"`
	Screen  string   `json:"screen,omitempty" doc:"The screen shared with the message, in words"`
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
