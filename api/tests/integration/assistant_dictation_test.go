//go:build integration

package integration

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/dictation"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/jobs"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// Dictation (task 170), both services faked.
func TestAssistantDictation(t *testing.T) {
	pool := testkit.DB(t)
	ctx := context.Background()
	down, clean := false, ""
	var sent []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		sent = append(sent, r.Header.Get("Authorization")+" "+string(raw))
		switch {
		case down:
			http.Error(w, `{"error_type":"organization_balance_exhausted"}`, http.StatusPaymentRequired)
		case r.URL.Path == "/key":
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"api_key":"snx_temp_1","expires_at":"2027-01-02T00:00:00Z"}`)
		case r.URL.Path == "/chat":
			_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"`+clean+`"},"finish_reason":"stop"}],"usage":{"cost":0.0001}}`)
		default:
			_, _ = io.WriteString(w, `{"text":" \"Berapa cups kemarin?\" ","usage":{"cost":0.0003}}`)
		}
	}))
	defer srv.Close()
	d := dictation.New("soniox", "openrouter", []string{"some/model"}, []string{"some/host"})
	d.SonioxURL, d.WriteURL, d.ChatURL = srv.URL+"/key", srv.URL+"/write", srv.URL+"/chat"
	a := testkit.NewAPIWith(t, pool, testkit.Options{Dictation: d, AssistantDailyCap: 0.005})
	admin, seller := testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice")), testkit.Session(a.SignIn(t, testkit.SellerA, "seller"))
	call := func(app, path, body string, cookie *http.Cookie, out any) (int, string) {
		t.Helper()
		resp := a.Send(t, http.MethodPost, "/tenants/tenant-a/assistant/dictation"+path, app, body, nil, cookie)
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		var e struct{ Code string }
		_ = json.Unmarshal(raw, &e)
		_ = json.Unmarshal(raw, out)
		return resp.StatusCode, e.Code
	}
	names := func(q string, args ...any) (out []string) {
		t.Helper()
		rows, err := pool.Query(ctx, q, args...)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				t.Fatal(err)
			}
			out = append(out, s)
		}
		return out
	}

	var list struct{ Dictation bool }
	decode(t, a.Request(t, http.MethodGet, "/tenants/tenant-a/assistant/messages", "backoffice", admin), &list)
	if !list.Dictation {
		t.Error("the box has no mic")
	}

	// The seller is rostered at one store fewer than there are.
	if _, err := pool.Exec(ctx, `INSERT INTO stores (tenant_id, name, status) VALUES ($1, 'Toko Lain', 'active')`, tenantA); err != nil {
		t.Fatal(err)
	}
	// Live: the phone's own key, never ours, with the names this person may see.
	all := names(`SELECT name FROM stores WHERE tenant_id = $1 AND status = 'active' AND deleted_at IS NULL`, tenantA)
	own := names(`SELECT s.name FROM stores s JOIN user_store_assignments u ON u.store_id = s.id WHERE u.user_id = $1 AND s.status = 'active'`, testkit.SellerA)
	if len(all) <= len(own) {
		t.Fatalf("fixtures: %d stores, the seller's %d", len(all), len(own))
	}
	var office, shop contract.AssistantDictationOutput
	if status, code := call("backoffice", "", "", admin, &office.Body); status != http.StatusOK || office.Body.Key != "snx_temp_1" {
		t.Fatalf("start: %d %s %+v", status, code, office.Body)
	}
	if status, code := call("seller", "", "", seller, &shop.Body); status != http.StatusOK {
		t.Fatalf("seller's start: %d %s", status, code)
	}
	for _, s := range all {
		if !slices.Contains(office.Body.Words, s) {
			t.Errorf("the Office's words lack %s", s)
		}
		if got := slices.Contains(shop.Body.Words, s); got != slices.Contains(own, s) {
			t.Errorf("the seller's words: %s is %v", s, got)
		}
	}
	if !slices.Contains(shop.Body.Words, "stock check") || !strings.HasPrefix(sent[0], "Bearer soniox ") || !strings.Contains(sent[0], `"single_use":true`) {
		t.Errorf("words %v, sent %s", shop.Body.Words, sent[0])
	}

	// A whole recording, written down the other way.
	sound := base64.StdEncoding.EncodeToString([]byte("sound"))
	var wrote contract.AssistantRecordingOutput
	if status, code := call("backoffice", "/recording", `{"audio":"`+sound+`","format":"webm","why":"closed"}`, admin, &wrote.Body); status != http.StatusOK || wrote.Body.Text != "Berapa cups kemarin?" {
		t.Errorf("recording: %d %s %+v", status, code, wrote.Body)
	}
	if last := sent[len(sent)-1]; !strings.HasPrefix(last, "Bearer openrouter ") || !strings.Contains(last, sound) || !strings.Contains(last, `"zdr":true`) || !strings.Contains(last, `"stock","check"`) {
		t.Errorf("sent %s", last)
	}

	// Tidied up; with a number nobody said, what was said stays.
	said := `{"text":"um 3 cups, eh, 5 cups di Toko Lain"}`
	for _, c := range []struct{ clean, want string }{{"5 cups di Toko Lain.", "5 cups di Toko Lain."}, {"8 cups di Toko Lain.", "um 3 cups, eh, 5 cups di Toko Lain"}} {
		clean = c.clean
		var got contract.AssistantRecapOutput
		if status, code := call("backoffice", "/recap", said, admin, &got.Body); status != http.StatusOK || got.Body.Text != c.want {
			t.Errorf("recap %q: %d %s %+v", c.clean, status, code, got.Body)
		}
	}
	if last := sent[len(sent)-1]; !strings.HasPrefix(last, "Bearer openrouter ") || !strings.Contains(last, `"zdr":true`) || !strings.Contains(last, "Toko Lain, ") || strings.Contains(last, "{words}") {
		t.Errorf("sent %s", last)
	}

	// No money there, or it is down: the phone hears so, and nothing is counted.
	down = true
	if status, code := call("backoffice", "", "", admin, nil); status != http.StatusServiceUnavailable || code != "dictation_unavailable" {
		t.Errorf("down: %d %s", status, code)
	}
	if status, code := call("backoffice", "/recap", said, admin, nil); status != http.StatusServiceUnavailable || code != "dictation_unavailable" {
		t.Errorf("recap down: %d %s", status, code)
	}
	down = false
	if n := count(t, pool, `SELECT count(*) FROM assistant_dictations`); n != 5 {
		t.Errorf("%d counted, want 5", n)
	}

	// 0.002 + 0.002 + 0.0003 + 2 × 0.0001, then one more: the day's limit closes dictation and questions.
	if status, code := call("backoffice", "", "", admin, nil); status != http.StatusOK {
		t.Errorf("last start: %d %s", status, code)
	}
	if status, code := call("backoffice", "", "", admin, nil); status != http.StatusTooManyRequests || code != "assistant_daily_limit" {
		t.Errorf("past the limit: %d %s", status, code)
	}

	// The cleanup removes old ones.
	if _, err := pool.Exec(ctx, `UPDATE assistant_dictations SET created_at = now() - interval '31 days' WHERE user_id = $1`, testkit.SellerA); err != nil {
		t.Fatal(err)
	}
	if err := (&jobs.CleanupWorker{Queries: store.New(pool)}).Work(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if n := count(t, pool, `SELECT count(*) FROM assistant_dictations`); n != 5 {
		t.Errorf("%d left after the cleanup, want 5", n)
	}

	// Without a key there is no mic, and no route.
	off := testkit.NewAPIWith(t, pool, testkit.Options{})
	resp := off.Send(t, http.MethodPost, "/tenants/tenant-a/assistant/dictation", "backoffice", "", nil, testkit.Session(off.SignIn(t, testkit.AdminA, "backoffice")))
	resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("without a key: %d", resp.StatusCode)
	}
}
