//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/files"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/jobs"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/model"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// lastTool is the last tool answer the model was sent.
func lastTool(m *script) string {
	sent := m.sent[len(m.sent)-1]
	for i := len(sent) - 1; i >= 0; i-- {
		if sent[i].Role == "tool" {
			return sent[i].Content
		}
	}
	return ""
}

// TestAssistantTagged: of two people with one name, the tools use the one picked with an @, in the
// question after it too.
func TestAssistantTagged(t *testing.T) {
	k := newAssistantKit(t)
	const twin = "00000000-0000-0000-0009-00000000000a"
	if _, err := k.pool.Exec(context.Background(), `
		INSERT INTO auth.users (id, email) VALUES ('`+twin+`', 'seller2@a.test');
		INSERT INTO public.users (id, email, full_name, role, status) SELECT '`+twin+`', 'seller2@a.test', full_name, 'USER', 'active' FROM users WHERE id = '`+testkit.SellerA+`';
		INSERT INTO public.user_tenant_assignments (tenant_id, user_id) VALUES ('`+tenantA+`', '`+twin+`');`); err != nil {
		t.Fatal(err)
	}
	asks := func(body, tool string) string {
		t.Helper()
		m := &script{steps: []func(int) (model.Answer, error){use(tool), say("ok")}}
		k.turn(m, body)
		return lastTool(m)
	}
	if got := asks(`{"text":"What waits for Seller A?"}`, `waiting {"person":"Seller A"}`); !strings.Contains(got, "more than one") {
		t.Errorf("nobody tagged: %s", got)
	}
	tagged := `{"text":"What waits for @Seller A?","tagged":["` + twin + `"]}`
	if got := asks(tagged, `find {"name":"@Seller A","kind":"people"}`); !strings.Contains(got, twin) || strings.Contains(got, testkit.SellerA) {
		t.Errorf("tagged, find: %s", got)
	}
	if got := asks(`{"text":"and last week?"}`, `waiting {"person":"Seller A"}`); strings.HasPrefix(got, "error") {
		t.Errorf("the question after: %s", got)
	}
	// A part of the name may be anybody's.
	if got := asks(tagged, `waiting {"person":"Seller"}`); !strings.Contains(got, "more than one") {
		t.Errorf("tagged, half a name: %s", got)
	}
	// They have no payout: never the other one's.
	if got := asks(tagged, `pay {"person":"Seller A"}`); !strings.HasPrefix(got, "error: Seller A, tagged") {
		t.Errorf("tagged, not in the period: %s", got)
	}
	if items := k.list("").Items; len(items[1].Tagged) != 1 || items[1].Tagged[0].ID != twin {
		t.Errorf("the question shows whom it tags: %+v", items[:2])
	}
	if status, out := k.ask(`{"text":"@Seller B","tagged":["` + testkit.SellerB + `"]}`); status != http.StatusNotFound || out.Body.Turn != "person_not_found" {
		t.Errorf("another business's person: %d %s", status, out.Body.Turn)
	}
}

// TestAssistantPhotos: a question's photos reach the model as data, once, for that question alone;
// only the person's own uploads; removed from Storage with their message.
func TestAssistantPhotos(t *testing.T) {
	var deleted []string
	broken := false
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case broken:
			http.Error(w, "down", http.StatusInternalServerError)
		case r.Method == http.MethodGet:
			_, _ = w.Write([]byte("\xff\xd8\xff photo"))
		case r.Method == http.MethodDelete:
			var in struct{ Prefixes []string }
			_ = json.NewDecoder(r.Body).Decode(&in)
			deleted = append(deleted, in.Prefixes...)
			_, _ = w.Write([]byte("[]"))
		case strings.Contains(r.URL.Path, "/upload/sign/"):
			_ = json.NewEncoder(w).Encode(map[string]string{"url": "/x"})
		default:
			var in struct{ Paths []string }
			_ = json.NewDecoder(r.Body).Decode(&in)
			out := []map[string]string{}
			for _, p := range in.Paths {
				out = append(out, map[string]string{"path": p, "signedURL": "/signed/" + p})
			}
			_ = json.NewEncoder(w).Encode(out)
		}
	}))
	t.Cleanup(fake.Close)
	pool := testkit.DB(t)
	a := testkit.NewAPIWith(t, pool, testkit.Options{StorageURL: fake.URL})
	k := &assistantKit{t: t, pool: pool, a: a, cookie: testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))}
	storage := files.NewStorage(fake.URL, "test-secret-key")

	resp := a.Send(t, http.MethodPost, "/tenants/tenant-a/files", "backoffice", `{"purpose":"assistant_photo","contentType":"image/webp","size":1000}`, nil, k.cookie)
	var up struct{ Path string }
	if err := json.NewDecoder(resp.Body).Decode(&up); err != nil || !strings.HasPrefix(up.Path, tenantA+"/assistant/"+testkit.AdminA+"/") {
		t.Fatalf("upload path: %q %v", up.Path, err)
	}
	photo := func(path string) string {
		return `{"path":"` + path + `","previewPath":"` + path + `","width":10,"height":10}`
	}
	body := func(text string, photos ...string) string {
		return `{"text":"` + text + `","photos":[` + strings.Join(photos, ",") + `]}`
	}
	for name, path := range map[string]string{
		"another person's": tenantA + "/assistant/" + testkit.SellerA + "/1.webp",
		"a chat's":         tenantA + "/1.webp",
		"climbing out":     tenantA + "/assistant/" + testkit.AdminA + "/../1.webp",
	} {
		if status, out := k.ask(body("hi", photo(path))); status != http.StatusUnprocessableEntity {
			t.Errorf("%s photo: %d %s", name, status, out.Body.Turn)
		}
	}
	p := photo(up.Path)
	if status, _ := k.ask(body("hi", p, p, p, p)); status != http.StatusBadRequest {
		t.Errorf("four photos: %d", status)
	}
	if status, _ := k.ask(`{"text":" "}`); status != http.StatusUnprocessableEntity {
		t.Errorf("nothing asked: %d", status)
	}

	run := func(m *script, body string) turnRow {
		t.Helper()
		status, out := k.ask(body)
		if status != http.StatusOK {
			t.Fatalf("ask: %d %s", status, out.Body.Turn)
		}
		r := k.runner(m)
		r.Photos = storage
		if err := r.Run(context.Background(), uuid(t, out.Body.Turn)); err != nil {
			t.Fatal(err)
		}
		return k.row(out.Body.Turn)
	}
	images := func(m *script) (n int) {
		for _, x := range m.sent[len(m.sent)-1] {
			n += len(x.Images)
		}
		return n
	}
	m := &script{}
	run(m, body("", p))
	if images(m) != 1 {
		t.Errorf("%d photos sent, want 1", images(m))
	}
	sent := m.sent[0][len(m.sent[0])-1]
	raw, _ := json.Marshal(sent)
	if !strings.Contains(string(raw), `"image_url":{"url":"data:image/jpeg;base64,`) || strings.Contains(string(raw), fake.URL) || strings.Contains(string(raw), `"type":"text"`) {
		t.Errorf("as sent: %s", raw)
	}
	m = &script{}
	run(m, `{"text":"Cash"}`)
	if images(m) != 1 {
		t.Errorf("a word about the photo: %d sent, want 1", images(m))
	}
	// One that can't be read any more, or from another day, stops nothing.
	const gone = "a photo you can no longer see"
	last := func(m *script) string {
		raw, _ := json.Marshal(m.sent[len(m.sent)-1])
		return string(raw)
	}
	broken = true
	m = &script{}
	if r := run(m, `{"text":"thanks"}`); r.Status != "done" || images(m) != 0 || !strings.Contains(last(m), gone) {
		t.Errorf("an earlier photo that can't be read: %+v, %d sent", r, images(m))
	}
	broken = false
	execT(t, pool, `UPDATE assistant_messages SET created_at = created_at - interval '25 hours'`)
	m = &script{}
	if run(m, `{"text":"thanks"}`); images(m) != 0 || !strings.Contains(last(m), gone) {
		t.Errorf("yesterday's photo: %d sent", images(m))
	}
	if items := k.list("").Items; len(items) != 8 || len(items[7].Photos) != 1 || !strings.Contains(items[7].Photos[0].URL, "/signed/") {
		t.Errorf("the phone's list: %+v", items)
	}
	broken = true
	if r := run(&script{}, body("again", p)); r.Status != "failed" || r.Error != "assistant_failed" {
		t.Errorf("a photo that can't be read: %+v", r)
	}

	// Storage down: nothing is forgotten; back up: the photo goes, then its message.
	execT(t, pool, `UPDATE assistant_messages SET created_at = now() - interval '31 days'`)
	w := &jobs.CleanupWorker{Queries: store.New(pool), Files: storage}
	if err := w.Work(context.Background(), nil); err == nil || count(t, pool, `SELECT count(*) FROM assistant_messages`) == 0 {
		t.Errorf("Storage down: %v", err)
	}
	broken = false
	if err := w.Work(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if len(deleted) != 4 || deleted[0] != up.Path || count(t, pool, `SELECT count(*) FROM assistant_messages`) != 0 {
		t.Errorf("deleted %v", deleted)
	}
}
