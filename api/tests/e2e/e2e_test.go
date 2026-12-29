//go:build e2e

// Package e2e runs against the deployed staging, through each app's /api forwarder as a phone
// would. Users come from seed.sql and sign in with the test sign-in (TEST_LOGIN_KEY).
package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// seller@test-a.test in seed.sql.
const sellerA = "0000e2e0-0000-0000-0001-00000000000a"

var (
	seller     = env("E2E_SELLER_URL", "https://tea-pos-staging.lykostech.app")
	backoffice = env("E2E_BACKOFFICE_URL", "https://tea-office-staging.lykostech.app")
)

// phone is one app on one phone: its own cookies, like a browser.
type phone struct {
	t      *testing.T
	app    string
	client *http.Client
}

func newPhone(t *testing.T, app string) *phone {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	return &phone{t: t, app: app, client: &http.Client{Jar: jar}}
}

// The API itself, as on a PR, where no app stands in front of it: the suite does the forwarder's job.
var (
	directAPI  = os.Getenv("E2E_API_URL")
	edgeSecret = os.Getenv("E2E_EDGE_SECRET")
)

func (p *phone) url(path string) string {
	if directAPI != "" {
		return directAPI + path
	}
	return p.app + "/api" + path
}

func (p *phone) forward(req *http.Request) {
	if directAPI == "" {
		return
	}
	app := "seller"
	if p.app == backoffice {
		app = "backoffice"
	}
	req.Header.Set("X-Edge-Secret", edgeSecret)
	req.Header.Set("X-App", app)
	req.Header.Set("X-App-Origin", "http://localhost")
}

func (p *phone) do(method, path, body string, header map[string]string) (*http.Response, map[string]any) {
	p.t.Helper()
	req, err := http.NewRequest(method, p.url(path), strings.NewReader(body))
	if err != nil {
		p.t.Fatal(err)
	}
	p.forward(req)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		p.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp, out
}

func (p *phone) signIn(email string) (*http.Response, map[string]any) {
	p.t.Helper()
	key := os.Getenv("TEST_LOGIN_KEY")
	if key == "" {
		p.t.Fatal("TEST_LOGIN_KEY is not set")
	}
	return p.do(http.MethodPost, "/auth/test", `{"email":"`+email+`"}`, map[string]string{"X-Test-Key": key})
}

func (p *phone) me() contract.Me {
	p.t.Helper()
	resp, body := p.do(http.MethodGet, "/me", "", nil)
	if resp.StatusCode != http.StatusOK {
		p.t.Fatalf("/me: status %d %v", resp.StatusCode, body["code"])
	}
	raw, _ := json.Marshal(body)
	var me contract.Me
	_ = json.Unmarshal(raw, &me)
	return me
}

func mustSignIn(t *testing.T, p *phone, email string) {
	t.Helper()
	if resp, body := p.signIn(email); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("sign in as %s: status %d %v", email, resp.StatusCode, body["code"])
	}
}

// E2E_COMMIT is the newest commit that changed the API: a deploy skips the API otherwise.
func TestHealth_RunsTheCommitUnderTest(t *testing.T) {
	want := os.Getenv("E2E_COMMIT")
	for _, app := range []string{seller, backoffice} {
		resp, body := newPhone(t, app).do(http.MethodGet, "/health", "", nil)
		if resp.StatusCode != http.StatusOK || body["status"] != "ok" {
			t.Fatalf("%s /health: status %d", app, resp.StatusCode)
		}
		if want != "" && body["commit"] != want {
			t.Errorf("%s runs %v, want %s", app, body["commit"], want)
		}
		if body["version"] != "staging" {
			t.Errorf("%s says version %v, want staging", app, body["version"])
		}
	}
}

func TestMonitoring_TimingAndEventsReachThePhone(t *testing.T) {
	p := newPhone(t, seller)
	mustSignIn(t, p, "seller@test-a.test")
	resp, _ := p.do(http.MethodGet, "/me", "", nil)
	if st := resp.Header.Get("Server-Timing"); !strings.Contains(st, "db;dur=") {
		t.Errorf("Server-Timing through the forwarder: %q", st)
	}
	at := time.Now().UTC().Format(time.RFC3339)
	if resp, body := p.do(http.MethodPost, "/events", `{"session":"0192f1a2-3b4c-7d5e-8f60-718293a4b5c6","device":{},"events":[{"type":"pageview","path":"/e2e","at":"`+at+`"}]}`, nil); resp.StatusCode != http.StatusNoContent {
		t.Errorf("/events: status %d %v", resp.StatusCode, body["code"])
	}
}

func TestSignIn_SignedOutAndStrangersAreRefused(t *testing.T) {
	p := newPhone(t, seller)
	if resp, body := p.do(http.MethodGet, "/me", "", nil); resp.StatusCode != http.StatusUnauthorized || body["code"] != "not_signed_in" {
		t.Errorf("/me signed out: status %d %v", resp.StatusCode, body["code"])
	}
	if resp, _ := p.signIn("nobody@test-a.test"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("unknown test user: status %d, want 404", resp.StatusCode)
	}
	if resp, _ := p.do(http.MethodPost, "/auth/test", `{"email":"seller@test-a.test"}`, map[string]string{"X-Test-Key": "wrong-wrong-wrong-wrong-wrong-wrong-00"}); resp.StatusCode != http.StatusNotFound {
		t.Errorf("wrong key: status %d, want 404", resp.StatusCode)
	}
}

func TestMe_SellerSeesOnlyTheirStore(t *testing.T) {
	p := newPhone(t, seller)
	mustSignIn(t, p, "seller@test-a.test")
	me := p.me()
	if len(me.Tenants) != 1 || me.Tenants[0].Slug != "test-a" {
		t.Fatalf("tenants: %+v", me.Tenants)
	}
	if s := me.Tenants[0].Stores; len(s) != 1 || s[0].Name != "Test A Central" || !s[0].IsDefault {
		t.Fatalf("stores: %+v", s)
	}
}

func TestMe_AdminSeesTheWholeTenantAndNoOther(t *testing.T) {
	p := newPhone(t, backoffice)
	mustSignIn(t, p, "admin@test-a.test")
	me := p.me()
	if len(me.Tenants) != 1 || me.Tenants[0].Slug != "test-a" || len(me.Tenants[0].Stores) != 2 {
		t.Fatalf("tenants: %+v", me.Tenants)
	}
	for _, s := range me.Tenants[0].Stores {
		if strings.HasPrefix(s.Name, "Test B") {
			t.Fatalf("admin of test-a sees %s", s.Name)
		}
	}
}

// Shut out, yet signed in: /me says why, and tenant routes refuse (task 111).
func TestSignIn_AppRules(t *testing.T) {
	for _, c := range []struct {
		base, email, shut string
	}{
		{backoffice, "seller@test-a.test", "app"},
		{seller, "inactive@test-a.test", "off"},
	} {
		p := newPhone(t, c.base)
		mustSignIn(t, p, c.email)
		if m := p.me(); m.Shut != c.shut {
			t.Errorf("%s: shut %q, want %q", c.email, m.Shut, c.shut)
		}
		if resp, _ := p.do(http.MethodGet, "/tenants/test-a/weather", "", nil); resp.StatusCode != http.StatusForbidden {
			t.Errorf("%s on a tenant route: status %d", c.email, resp.StatusCode)
		}
	}
}

func TestSignOut_EndsTheSession(t *testing.T) {
	p := newPhone(t, seller)
	mustSignIn(t, p, "seller@test-b.test")
	p.me()
	if resp, _ := p.do(http.MethodPost, "/auth/logout", "", nil); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("sign out: status %d", resp.StatusCode)
	}
	if resp, _ := p.do(http.MethodGet, "/me", "", nil); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("/me after sign out: status %d, want 401", resp.StatusCode)
	}
}

// Signing out everywhere ends the user's other sessions too (017b also closes their sockets).
func TestSignOutEverywhere(t *testing.T) {
	one, two := newPhone(t, seller), newPhone(t, seller)
	mustSignIn(t, one, "seller@test-b.test")
	mustSignIn(t, two, "seller@test-b.test")
	if resp, _ := one.do(http.MethodPost, "/auth/logout-everywhere", "", nil); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("sign out everywhere: status %d", resp.StatusCode)
	}
	if resp, _ := two.do(http.MethodGet, "/me", "", nil); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("the other phone's /me: status %d, want 401", resp.StatusCode)
	}
}

// The Store tab's numbers come through the backoffice's forwarder for the test admin, from
// seed.sql's days and orders, and a seller cannot read them.
func TestStore_AdminSeesTheTenantsSales(t *testing.T) {
	admin := newPhone(t, backoffice)
	mustSignIn(t, admin, "admin@test-a.test")
	today := time.Now().In(time.FixedZone("WIB", 7*3600)).Format(time.DateOnly)
	resp, body := admin.do(http.MethodGet, "/tenants/test-a/sales/days?from="+today[:8]+"01&to="+today, "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("sales/days: %d %v", resp.StatusCode, body["code"])
	}
	if days, _ := body["days"].([]any); len(days) == 0 {
		t.Fatal("no days this month: is seed.sql's Store data there?")
	}
	if resp, body := admin.do(http.MethodGet, "/tenants/test-a/orders?from="+today+"&to="+today, "", nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("orders: %d %v", resp.StatusCode, body["code"])
	}
	sellerPhone := newPhone(t, seller)
	mustSignIn(t, sellerPhone, "seller@test-a.test")
	if resp, _ := sellerPhone.do(http.MethodGet, "/tenants/test-a/sales/days?from="+today+"&to="+today, "", nil); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("seller: %d, want 403", resp.StatusCode)
	}
}

// The Pay tab answers the test admin through the forwarder: the period and the staff.
func TestPay_AdminSeesThePeriodAndStaff(t *testing.T) {
	admin := newPhone(t, backoffice)
	mustSignIn(t, admin, "admin@test-a.test")
	for _, path := range []string{"/tenants/test-a/pay/period", "/tenants/test-a/pay/staff", "/tenants/test-a/pay/commission-types", "/tenants/test-a/pay/claim-types"} {
		if resp, body := admin.do(http.MethodGet, path, "", nil); resp.StatusCode != http.StatusOK {
			t.Errorf("%s: %d %v", path, resp.StatusCode, body["code"])
		}
	}
}

// Every Store, Pay and People read the backoffice opens answers through the forwarder.
func TestBackoffice_EveryTabAnswers(t *testing.T) {
	admin := newPhone(t, backoffice)
	mustSignIn(t, admin, "admin@test-a.test")
	today := time.Now().In(time.FixedZone("WIB", 7*3600)).Format(time.DateOnly)
	week := "from=" + today + "&to=" + today
	for _, path := range []string{
		"/stores/live?" + week,
		"/sales/hours?date=" + today,
		"/sales/products?" + week,
		"/tea-waste?" + week,
		"/days?" + week,
		"/weather",
		"/pay/periods/current",
		"/pay/claim-types",
		"/uac",
		"/uac/people/" + sellerA,
	} {
		if resp, body := admin.do(http.MethodGet, "/tenants/test-a"+path, "", nil); resp.StatusCode != http.StatusOK {
			t.Errorf("%s: %d %v", path, resp.StatusCode, body["code"])
		}
	}
}

// A tenant's numbers and people stay inside it, and a seller cannot read People or Pay.
func TestBackoffice_Boundaries(t *testing.T) {
	admin := newPhone(t, backoffice)
	mustSignIn(t, admin, "admin@test-a.test")
	if resp, _ := admin.do(http.MethodGet, "/tenants/test-b/uac", "", nil); resp.StatusCode == http.StatusOK {
		t.Error("admin of test-a read test-b's people")
	}
	if resp, _ := admin.do(http.MethodGet, "/tenants/test-b/pay/staff", "", nil); resp.StatusCode == http.StatusOK {
		t.Error("admin of test-a read test-b's staff")
	}
	p := newPhone(t, seller)
	mustSignIn(t, p, "seller@test-a.test")
	for _, path := range []string{"/uac", "/pay/staff", "/pay/periods/current"} {
		if resp, _ := p.do(http.MethodGet, "/tenants/test-a"+path, "", nil); resp.StatusCode != http.StatusForbidden {
			t.Errorf("seller on %s: %d, want 403", path, resp.StatusCode)
		}
	}
}

// A write through the forwarder: an admin logs someone out, saved once per key.
func TestPeople_AdminLogsSomeoneOut(t *testing.T) {
	p := newPhone(t, seller)
	mustSignIn(t, p, "seller@test-a.test")
	p.me()
	admin := newPhone(t, backoffice)
	mustSignIn(t, admin, "admin@test-a.test")
	key := map[string]string{"Idempotency-Key": fmt.Sprintf("e2e-logout-%d", time.Now().UnixNano())}
	path := "/tenants/test-a/uac/people/" + sellerA + "/logout"
	if resp, body := admin.do(http.MethodPost, path, "", key); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("logout: %d %v", resp.StatusCode, body["code"])
	}
	if resp, _ := p.do(http.MethodGet, "/me", "", nil); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("their /me after: %d, want 401", resp.StatusCode)
	}
}

// The Assistant's flag is on for test-a alone on staging: test-b's admin is let in, then refused.
func TestAssistant_OffWithoutTheFlag(t *testing.T) {
	p := newPhone(t, backoffice)
	mustSignIn(t, p, "admin@test-b.test")
	resp, body := p.do(http.MethodPost, "/tenants/test-b/assistant/messages", `{"text":"How much did we sell today?"}`,
		map[string]string{"Idempotency-Key": fmt.Sprintf("e2e-assistant-%d", time.Now().UnixNano())})
	if resp.StatusCode != http.StatusForbidden || body["code"] != "assistant_off" {
		t.Errorf("status %d %v, want 403 assistant_off", resp.StatusCode, body["code"])
	}
	if resp, body := p.do(http.MethodGet, "/tenants/test-b/assistant/messages", "", nil); resp.StatusCode != http.StatusForbidden || body["code"] != "assistant_off" {
		t.Errorf("reading: status %d %v, want 403 assistant_off", resp.StatusCode, body["code"])
	}
	if _, body := p.do(http.MethodGet, "/tenants/test-b/chat/channels", "", nil); body["assistant"] != nil {
		t.Errorf("the Assistant's row shows while it is off: %v", body["assistant"])
	}
}

// A seller's whole day on Test A Central. seed.sql leaves today open with nobody selling, every run.
func TestSeller_AWholeDay(t *testing.T) {
	p := newPhone(t, seller)
	mustSignIn(t, p, "seller@test-a.test")
	const central = "0000e2e0-0000-0000-0010-00000000000a"
	base := "/tenants/test-a/stores/" + central
	run := time.Now().UnixNano()
	n := 0
	write := func(path, body string) map[string]any {
		t.Helper()
		n++
		resp, out := p.do(http.MethodPost, base+path, body, map[string]string{"Idempotency-Key": fmt.Sprintf("e2e-%d-%d", run, n)})
		if resp.StatusCode >= 300 {
			t.Fatalf("%s: status %d %v", path, resp.StatusCode, out["code"])
		}
		return out
	}
	resp, gate := p.do(http.MethodGet, base+"/gate", "", nil)
	if resp.StatusCode != http.StatusOK || gate["gate"] != "no_session" {
		t.Fatalf("gate: status %d %v", resp.StatusCode, gate)
	}
	day := gate["dayId"].(string)

	if g := write("/resume", ""); g["gate"] != "open" {
		t.Fatalf("resume: %v", g)
	}
	write("/orders", `{"items":[{"productId":"0000e2e0-0000-0000-00e1-00000000000a","quantity":2,"unitPrice":8000}]}`)
	write("/days/"+day+"/expenses", `{"type":"Ice","amount":1000}`)

	today := time.Now().In(time.FixedZone("WIB", 7*3600)).Format(time.DateOnly)
	for _, path := range []string{
		"/tenants/test-a/products",
		"/tenants/test-a/days/" + day,
		"/tenants/test-a/days/" + day + "/activity?big=true",
		"/tenants/test-a/days/" + day + "/sessions",
		"/tenants/test-a/orders?from=" + today + "&to=" + today + "&storeId=" + central,
		"/tenants/test-a/sales/hours?date=" + today + "&storeId=" + central,
		"/tenants/test-a/days?from=" + today + "&to=" + today + "&storeId=" + central,
		"/tenants/test-a/my/claim-types",
		"/tenants/test-a/my/claims?from=" + today + "&to=" + today,
		"/tenants/test-a/my/work-days?from=" + today + "&to=" + today,
	} {
		if resp, out := p.do(http.MethodGet, path, "", nil); resp.StatusCode != http.StatusOK {
			t.Errorf("%s: status %d %v", path, resp.StatusCode, out["code"])
		}
	}
	north := "/tenants/test-a/orders?from=" + today + "&to=" + today + "&storeId=0000e2e0-0000-0000-0011-00000000000a"
	if resp, _ := p.do(http.MethodGet, north, "", nil); resp.StatusCode != http.StatusForbidden {
		t.Errorf("a store not theirs: status %d", resp.StatusCode)
	}

	if g := write("/days/"+day+"/close", `{"actualCash":0}`); g["gate"] != "closed" {
		t.Fatalf("close: %v", g)
	}
	resp, pay := p.do(http.MethodGet, "/tenants/test-a/my/pay", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("my pay: status %d", resp.StatusCode)
	}
	payouts, _ := pay["payouts"].([]any)
	if len(payouts) == 0 {
		t.Fatal("closing the day made no payout")
	}
	first, _ := payouts[0].(map[string]any)
	if resp, _ := p.do(http.MethodGet, fmt.Sprintf("/tenants/test-a/my/payouts/%v", first["id"]), "", nil); resp.StatusCode != http.StatusOK {
		t.Errorf("my payslip: status %d", resp.StatusCode)
	}
}

// headers adds the forwarder's headers to the MCP client's requests, as phone.forward does.
type headers struct {
	p    *phone
	next http.RoundTripper
}

func (h headers) RoundTrip(req *http.Request) (*http.Response, error) {
	h.p.forward(req)
	return h.next.RoundTrip(req)
}

// TestMCP_ToolsAnswerAsThePerson: Claude Code's view of staging (task 131): a real MCP client lists
// the admin's tools and calls them; strangers and real tenants get nothing.
func TestMCP_ToolsAnswerAsThePerson(t *testing.T) {
	admin := newPhone(t, backoffice)
	mustSignIn(t, admin, "admin@test-a.test")
	ctx := context.Background()
	client := mcp.NewClient(&mcp.Implementation{Name: "e2e", Version: "1"}, nil)
	hc := &http.Client{Jar: admin.client.Jar, Transport: headers{admin, http.DefaultTransport}}
	cs, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: admin.url("/mcp/test-a"), HTTPClient: hc}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	list, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range list.Tools {
		names = append(names, tool.Name)
	}
	slices.Sort(names)
	if strings.Join(names, ",") != "approve,buy,change_chat,change_day,change_money,change_pay,change_people,change_products,change_recipe,change_stock,change_stores,change_tasks,chats,check,confirm,cost,day,finance,find,help,orders,pay,pay_settings,post,products,sales,supply,tasks,waiting,weather" {
		t.Fatalf("tools: %v", names)
	}
	// Each answers, within about 2,000 tokens (8,000 bytes) on the seed's data.
	for _, call := range []struct{ name, args string }{
		{"sales", `{"when":"this_month","byDay":true,"products":true}`}, {"orders", `{"limit":50}`}, {"pay", `{}`},
		{"day", `{"store":"Test A Central","when":"yesterday"}`}, {"find", `{"name":"test"}`}, {"waiting", `{"limit":50}`},
		{"help", `{"question":"how do I close a day?"}`}, {"finance", `{"lines":true,"year":true}`},
		{"tasks", `{"every":true}`}, {"chats", `{}`}, {"chats", `{"chat":"General","limit":40}`}, {"products", `{}`},
		{"pay_settings", `{"people":true}`}, {"weather", `{}`}, {"supply", `{"history":true,"recipe":true}`},
	} {
		var args map[string]any
		_ = json.Unmarshal([]byte(call.args), &args)
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: call.name, Arguments: args})
		if err != nil || res.IsError {
			t.Errorf("%s: %v %+v", call.name, err, res.Content[0])
			continue
		}
		if text := res.Content[0].(*mcp.TextContent).Text; len(text) > 8000 {
			t.Errorf("%s: %d bytes", call.name, len(text))
		}
	}
	// A bad input fails cleanly, as a tool error or a protocol one.
	if res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "sales", Arguments: map[string]any{"when": "someday"}}); err == nil && !res.IsError {
		t.Error("a bad when answered")
	}
	// approve previews (saving nothing, so staging's waiting rows stay); a changed preview is refused.
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "approve", Arguments: map[string]any{"decision": "reject", "when": "this_pay_period"}})
	if err != nil {
		t.Fatal(err)
	}
	text := res.Content[0].(*mcp.TextContent).Text
	if res.IsError && !strings.Contains(text, "nothing waiting") && !strings.Contains(text, "smaller groups") {
		t.Errorf("approve: %s", text)
	}
	var preview struct{ Preview string }
	if !res.IsError {
		if err := json.Unmarshal([]byte(text), &preview); err != nil || preview.Preview == "" {
			t.Fatalf("approve gave no preview: %s", text)
		}
		last := "A"
		if strings.HasSuffix(preview.Preview, "A") {
			last = "B"
		}
		changed := preview.Preview[:len(preview.Preview)-1] + last
		if res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "confirm", Arguments: map[string]any{"preview": changed}}); err == nil && !res.IsError {
			t.Error("a changed preview was confirmed")
		}
	}
	// post goes into the seed's own group, so staging's runs never fill a real chat; once per preview.
	res, err = cs.CallTool(ctx, &mcp.CallToolParams{Name: "post", Arguments: map[string]any{
		"channel": "Test Assistant", "message": "e2e check, please ignore", "tag": []string{"Test Seller A"}}})
	if err != nil || res.IsError {
		t.Fatalf("post: %v %+v", err, res)
	}
	text = res.Content[0].(*mcp.TextContent).Text
	if err := json.Unmarshal([]byte(text), &preview); err != nil || preview.Preview == "" || !strings.Contains(text, `"tagged":["Test Seller A"]`) {
		t.Fatalf("post gave no preview: %s", text)
	}
	for i, want := range []string{`"saved":true`, `"alreadySaved":true`} {
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "confirm", Arguments: map[string]any{"preview": preview.Preview}})
		if err != nil || res.IsError || !strings.Contains(res.Content[0].(*mcp.TextContent).Text, want) {
			t.Errorf("confirm %d: %v %+v", i+1, err, res)
		}
	}
}

func TestMCP_Refused(t *testing.T) {
	stranger := newPhone(t, backoffice)
	if resp, _ := stranger.do(http.MethodPost, "/mcp/test-a", `{}`, nil); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("signed out: status %d", resp.StatusCode)
	}
	admin := newPhone(t, backoffice)
	mustSignIn(t, admin, "admin@test-a.test")
	if resp, _ := admin.do(http.MethodPost, "/mcp/tenant-a", `{}`, nil); resp.StatusCode != http.StatusNotFound {
		t.Errorf("a real tenant: status %d", resp.StatusCode)
	}
}
