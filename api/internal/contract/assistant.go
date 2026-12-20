package contract

// AssistantAskInput is one question to the Assistant (task 135). It is answered in the
// background: the phone hears of the answer through live updates (kind assistant) and reads the chat.
type AssistantAskInput struct {
	Tenant string `path:"tenant"`
	Body   struct {
		Text string `json:"text" minLength:"1" maxLength:"2000"`
		Chat string `json:"chat,omitempty" format:"uuid" doc:"Carry on this chat; left out, the latest one if used in the last 30 minutes, else a new one"`
		New  bool   `json:"new,omitempty" doc:"Start a new chat"`
	}
}

type AssistantAskOutput struct {
	Body struct {
		Chat string `json:"chat" format:"uuid"`
		Turn string `json:"turn" format:"uuid"`
	}
}

type AssistantChatInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
}

type AssistantChatOutput struct {
	Body AssistantChat
}

// AssistantChat is one of the person's chats with the Assistant, as the phone shows it.
type AssistantChat struct {
	ID       string             `json:"id" format:"uuid"`
	Messages []AssistantMessage `json:"messages" nullable:"false"`
	Turns    []AssistantTurn    `json:"turns" nullable:"false"`
}

type AssistantMessage struct {
	ID   string `json:"id" format:"uuid"`
	Turn string `json:"turn" format:"uuid"`
	Role string `json:"role" enum:"user,assistant,preview"`
	// Text is the question or the answer; for a preview, what the tool showed, as JSON.
	Text string `json:"text"`
	Tool string `json:"tool,omitempty" doc:"A preview's tool: approve or post"`
	At   string `json:"at" format:"date-time"`
}

type AssistantTurn struct {
	ID     string `json:"id" format:"uuid"`
	Status string `json:"status" enum:"queued,running,done,failed"`
	Error  string `json:"error,omitempty" doc:"Why it failed: assistant_unavailable, assistant_budget, assistant_too_much, assistant_cut_off, assistant_signed_out, assistant_failed"`
}
