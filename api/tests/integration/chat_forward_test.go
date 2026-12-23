//go:build integration

package integration

import (
	"encoding/json"
	"net/http"
	neturl "net/url"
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
	// Forwarded from the old Developer channel: it says Notifications now (task 138).
	execT(t, pool, `UPDATE chat_messages SET metadata = jsonb_set(metadata, '{forward,kind}', '"owner"') WHERE channel_id = $1 AND metadata ? 'forward'`, general)
	if f = forwarded(t, messages(t, a, testkit.GuestA, "backoffice", general, "")); f.Forward == nil || f.Forward.ChannelKind != "personal" {
		t.Errorf("from the Developer channel: %+v", f.Forward)
	}
	// Guest A cannot forward from VIP, which they cannot read; nor a deleted message.
	if resp := forward(t, a, testkit.GuestA, "backoffice", general, vip, secret.ID, "", "fwd-refused-key-4"); code(t, resp) != "message_not_found" {
		t.Errorf("forward from VIP by a member: %d", resp.StatusCode)
	}
	if resp := forward(t, a, testkit.AdminA, "backoffice", vip, general, gula.ID, "", "fwd-deleted-key-5"); code(t, resp) != "message_not_found" {
		t.Errorf("forward a deleted message: %d", resp.StatusCode)
	}
}

// TestChatMessageLink: a pasted link to a message becomes its card, marked linked, the link taken out of
// the text; a link to a message the sender cannot read stays text.
func TestChatMessageLink(t *testing.T) {
	pool := testkit.DB(t)
	giveChat(t, pool, testkit.GuestA, "member")
	giveChat(t, pool, testkit.AdminA, "admin")
	a := testkit.NewAPI(t, pool, "")
	general := channelOf(t, a, testkit.GuestA, "backoffice", "general", "")
	vip := channelOf(t, a, testkit.AdminA, "backoffice", "admin", "")
	_, gula := post(t, a, testkit.GuestA, "backoffice", general, "Gula habis", "link-gula-key-0")
	url := "https://tea-office.pages.dev/tenant-a/chats/" + general + "?m=" + gula.ID

	_, m := post(t, a, testkit.AdminA, "backoffice", vip, "see this "+url, "link-to-vip-key-1")
	if m.Body != "see this" || m.Forward == nil || !m.Forward.Linked || m.Forward.Body != "Gula habis" || m.Forward.MessageID != gula.ID {
		t.Fatalf("linked: %q %+v", m.Body, m.Forward)
	}
	// The link alone is enough to post.
	if _, m := post(t, a, testkit.AdminA, "backoffice", vip, url, "link-alone-key-2"); m.Body != "" || m.Forward == nil {
		t.Errorf("link alone: %q %+v", m.Body, m.Forward)
	}

	// Guest A pastes a link to VIP, which they cannot read: it stays text.
	_, secret := post(t, a, testkit.AdminA, "backoffice", vip, "Gaji naik", "link-secret-key-3")
	vipURL := "https://tea-office.pages.dev/tenant-a/chats/" + vip + "?m=" + secret.ID
	if _, m := post(t, a, testkit.GuestA, "backoffice", general, vipURL, "link-refused-key-4"); m.Body != vipURL || m.Forward != nil {
		t.Errorf("a link they cannot read: %q %+v", m.Body, m.Forward)
	}

	// Its preview in the box (task 124): the same card for one they read, not found for VIP's.
	preview := func(user, link string) *http.Response {
		return a.Request(t, http.MethodGet, "/tenants/tenant-a/chat/preview?link="+neturl.QueryEscape(link), "backoffice", testkit.Session(a.SignIn(t, user, "backoffice")))
	}
	resp := preview(testkit.AdminA, url)
	var fw contract.ChatForward
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&fw) != nil || fw.Body != "Gula habis" || !fw.Linked {
		t.Errorf("preview: %d %+v", resp.StatusCode, fw)
	}
	if resp := preview(testkit.GuestA, vipURL); resp.StatusCode != http.StatusNotFound {
		t.Errorf("preview of VIP for a guest: %d", resp.StatusCode)
	}
}
