//go:build integration

package integration

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

func forward(t *testing.T, a *testkit.API, user, app, to, from, msg, note, key string) *http.Response {
	t.Helper()
	return a.Send(t, http.MethodPost, "/tenants/tenant-a/chat/channels/"+to+"/messages", app,
		`{"body":`+string(must(json.Marshal(note)))+`,"forward":{"channel":"`+from+`","message":"`+msg+`"}}`,
		[]string{"Idempotency-Key: " + key}, testkit.Session(a.SignIn(t, user, app)))
}

// forwarded is the page's one forwarded message.
func forwarded(t *testing.T, ms []contract.ChatMessage) contract.ChatMessage {
	t.Helper()
	for _, m := range ms {
		if m.Forward != nil {
			return m
		}
	}
	t.Fatalf("no forward in %+v", ms)
	return contract.ChatMessage{}
}

// TestChatForward: a forwarded message lands as a copy of the original; it stays when the original
// goes; only someone in the original's chat may open it; nobody forwards from a chat they cannot read.
func TestChatForward(t *testing.T) {
	pool := testkit.DB(t)
	giveChat(t, pool, testkit.GuestA, "member")
	giveChat(t, pool, testkit.AdminA, "admin")
	a := testkit.NewAPI(t, pool, "")
	general := channelOf(t, a, testkit.GuestA, "backoffice", "general", "")
	vip := channelOf(t, a, testkit.AdminA, "backoffice", "admin", "")
	_, gula := post(t, a, testkit.GuestA, "backoffice", general, "Gula habis", "fwd-gula-key-0")

	if resp := forward(t, a, testkit.AdminA, "backoffice", vip, general, gula.ID, "Lihat ini", "fwd-to-vip-key-1"); resp.StatusCode != http.StatusOK {
		t.Fatalf("forward: %d %q", resp.StatusCode, code(t, resp))
	}
	// The original goes; the copy stays as it was.
	if resp := deleteMessage(t, a, testkit.GuestA, "backoffice", general, gula.ID); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete: %d", resp.StatusCode)
	}
	f := forwarded(t, messages(t, a, testkit.AdminA, "backoffice", vip, ""))
	if f.Body != "Lihat ini" || f.Forward == nil || f.Forward.Body != "Gula habis" || f.Forward.Author != "Guest A" ||
		f.Forward.ChannelKind != "general" || f.Forward.MessageID != gula.ID || !f.Forward.Open {
		t.Fatalf("the forward in VIP: %+v %+v", f, f.Forward)
	}

	// From VIP to General: Guest A sees the card, but cannot open VIP.
	_, secret := post(t, a, testkit.AdminA, "backoffice", vip, "Gaji naik", "fwd-secret-key-2")
	if resp := forward(t, a, testkit.AdminA, "backoffice", general, vip, secret.ID, "", "fwd-to-general-key-3"); resp.StatusCode != http.StatusOK {
		t.Fatalf("forward to General: %d %q", resp.StatusCode, code(t, resp))
	}
	f = forwarded(t, messages(t, a, testkit.GuestA, "backoffice", general, ""))
	if f.Forward == nil || f.Forward.Body != "Gaji naik" || f.Forward.ChannelKind != "admin" || f.Forward.Open {
		t.Fatalf("the forward in General: %+v", f.Forward)
	}
	// Guest A cannot forward from VIP, which they cannot read; nor a deleted message.
	if resp := forward(t, a, testkit.GuestA, "backoffice", general, vip, secret.ID, "", "fwd-refused-key-4"); code(t, resp) != "message_not_found" {
		t.Errorf("forward from VIP by a member: %d", resp.StatusCode)
	}
	if resp := forward(t, a, testkit.AdminA, "backoffice", vip, general, gula.ID, "", "fwd-deleted-key-5"); code(t, resp) != "message_not_found" {
		t.Errorf("forward a deleted message: %d", resp.StatusCode)
	}
}
