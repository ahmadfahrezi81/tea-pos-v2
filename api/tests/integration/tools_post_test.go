//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/tools"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// TestToolsPost: post previews a message, confirm sends it once, marked via Assistant, only where the person may write.
func TestToolsPost(t *testing.T) {
	db := testkit.DB(t)
	ctx := context.Background()
	giveChat(t, db, testkit.SellerA, "member")
	giveChat(t, db, testkit.GuestA, "member")
	giveChat(t, db, testkit.AdminA, "admin")
	a := testkit.NewAPI(t, db, "")
	office := makeGroup(t, a, "Office", testkit.GuestA, testkit.SellerA)
	makeGroup(t, a, "Secret", testkit.SellerA)

	session := func(user, key string) *tools.Session {
		t.Helper()
		s := &tools.Session{Handler: a.Mux, Cookie: testkit.Session(a.SignIn(t, user, "backoffice")), Tenant: "tenant-a", SigningKey: []byte(key)}
		if err := s.SignIn(ctx); err != nil {
			t.Fatal(err)
		}
		return s
	}
	guest, admin := session(testkit.GuestA, testkit.AssistantKey), session(testkit.AdminA, testkit.AssistantKey)
	run := func(s *tools.Session, name, input string) (string, error) {
		out, err := tools.Run(ctx, s, name, input)
		b, _ := json.Marshal(out)
		return string(b), err
	}
	preview := func(got string) string {
		t.Helper()
		var out tools.PostOutput
		if err := json.Unmarshal([]byte(got), &out); err != nil || out.Preview == "" {
			t.Fatalf("no preview: %s", got)
		}
		return `{"preview":"` + out.Preview + `"}`
	}
	messages := func() []contract.ChatMessage {
		t.Helper()
		var out contract.ChatMessagesOutput
		resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/channels/"+office+"/messages", "seller", testkit.Session(a.SignIn(t, testkit.SellerA, "seller")))
		if err := json.NewDecoder(resp.Body).Decode(&out.Body); err != nil {
			t.Fatal(err)
		}
		return out.Body.Items
	}

	// A guest with chat may post (confirm is offered with post); without the signing key neither is.
	if _, err := run(session(testkit.GuestA, ""), "post", `{"channel":"Office","message":"hi"}`); err == nil {
		t.Error("post without a signing key")
	}
	if _, err := run(session(testkit.GuestA, ""), "confirm", `{"preview":"x"}`); err == nil {
		t.Error("confirm without a signing key")
	}

	// Refused before any preview: a chat the person can't see, a read-only one, someone outside the chat, everyone.
	for in, want := range map[string]string{
		`{"channel":"VIP","message":"hi"}`:                             "no chat called",
		`{"channel":"Secret","message":"hi"}`:                          "no chat called",
		`{"channel":"Inbox","message":"hi"}`:                           "read only",
		`{"channel":"Office","message":"hi","tag":["Admin A"]}`:        "no person in Office",
		`{"channel":"Office","message":"@everyone hi"}`:                "never tag everyone",
		`{"channel":"Office"}`:                                         "say what to post",
		`{"channel":"Office","message":"hi","card":{"kind":"recipe"}}`: "card kind",
	} {
		if _, err := run(guest, "post", in); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("post %s: %v, want %q", in, err, want)
		}
	}
	// A chat admin may post anywhere, as in the app.
	if _, err := run(admin, "post", `{"channel":"Secret","message":"hi"}`); err != nil {
		t.Errorf("a chat admin in Secret: %v", err)
	}

	// The preview: the exact text, who is tagged, a card; nothing sent yet.
	got, err := run(guest, "post", `{"channel":"office","message":"Please check the cups stock","tag":["seller a"],"card":{"kind":"pay_period"}}`)
	if err != nil || !strings.Contains(got, `"channel":"Office","text":"@Seller A Please check the cups stock","tagged":["Seller A"],"card":"the pay period `) {
		t.Fatalf("post: %s %v", got, err)
	}
	if n := len(messages()); n != 0 {
		t.Fatalf("a preview sent %d messages", n)
	}
	p := preview(got)
	if _, err := run(admin, "confirm", p); err == nil || !strings.Contains(err.Error(), "someone else") {
		t.Errorf("another person confirmed: %v", err)
	}

	// Confirmed: sent under the guest's name, tagged, with its card, marked via Assistant; once only.
	if got, err := run(guest, "confirm", p); err != nil || !strings.Contains(got, `"saved":true,"posted":"Office","tagged":1`) {
		t.Fatalf("confirm: %s %v", got, err)
	}
	if got, err := run(guest, "confirm", p); err != nil || !strings.Contains(got, `"saved":false,"alreadySaved":true`) {
		t.Errorf("second confirm: %s %v", got, err)
	}
	ms := messages()
	if len(ms) != 1 || ms[0].Author != "Guest A" || ms[0].Via != "assistant" || ms[0].Body != "@Seller A Please check the cups stock" ||
		len(ms[0].Mentions) != 1 || ms[0].Mentions[0] != testkit.SellerA || ms[0].Link == nil || ms[0].Link.Kind != "pay_period" {
		t.Fatalf("sent: %+v", ms)
	}

	// A phone can't mark its own message via Assistant.
	resp := a.Send(t, http.MethodPost, "/tenants/tenant-a/chat/channels/"+office+"/messages", "seller", `{"body":"mine","via":"assistant"}`,
		[]string{"Idempotency-Key: phone-says-via"}, testkit.Session(a.SignIn(t, testkit.SellerA, "seller")))
	if resp.StatusCode < 300 {
		if ms := messages(); ms[0].Body != "mine" || ms[0].Via != "" {
			t.Errorf("a phone's message: %+v", ms[0])
		}
	}
}
