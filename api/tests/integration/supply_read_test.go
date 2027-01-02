//go:build integration

package integration

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/files"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/model"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/supply/reader"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

func (k supplyKit) reader(m reader.Model) *reader.Reader {
	k.t.Helper()
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("\xff\xd8\xff photo")) }))
	k.t.Cleanup(storage.Close)
	return &reader.Reader{Pool: k.pool, Model: m, Photos: files.NewStorage(storage.URL, "test-secret-key")}
}

// TestSupplyReceipt: a photo fills in a purchase and saves none; what is not on the list comes back too; the
// Tea-Center has no total; one that can't be read says so.
func TestSupplyReceipt(t *testing.T) {
	k := newSupply(t)
	setLevel(t, k.pool, testkit.SellerA, "center", "member")
	sugar := k.add(`{"name":"Sugar","unit":"pack"}`)
	photo := "https://x.test/storage/v1/object/public/reimbursements/" + tenantA + "/a/1.webp"
	k.refused("bad_receipt", http.MethodPost, "/supply/receipts", `{"photo":"https://x.test/storage/v1/object/public/reimbursements/other/1.webp"}`)

	read := func(who supplyKit, m reader.Model) contract.SupplyReceipt {
		t.Helper()
		var out contract.SupplyReceiptOutput
		who.must(http.MethodPost, "/supply/receipts", `{"photo":"`+photo+`"}`, &out.Body)
		if out.Body.Status != "reading" {
			t.Errorf("asked: %+v", out.Body)
		}
		id := out.Body.ID
		if err := k.reader(m).Receipt(t.Context(), uuid(t, id)); err != nil {
			t.Fatal(err)
		}
		out.Body = contract.SupplyReceipt{}
		who.must(http.MethodGet, "/supply/receipts/"+id, "", &out.Body)
		return out.Body
	}
	answer := use(`receipt {"date":"` + wibDay(1) + `","total":120000,"lines":[
		{"name":"Gulaku 1kg","item":"sugar","unit":"bottle","amount":4},{"name":"GULAKU","item":"Sugar","unit":"pack","amount":1},
		{"name":"Sabun","item":"","unit":"pcs","amount":2},{"name":"Kabur","item":"","unit":"kg","amount":2},{"name":"Nol","item":"","unit":"pcs","amount":0}]}`)
	m := &script{steps: []func(int) (model.Answer, error){answer, answer}}
	got := read(k, m)
	if got.Status != "done" || got.Date != wibDay(1) || got.Total != 120000 || len(got.Lines) != 2 {
		t.Fatalf("read: %+v", got)
	}
	if l := got.Lines[0]; l.ItemID != sugar || l.Unit != "pack" || l.Amount != 5 {
		t.Errorf("ours, twice on it: %+v", l)
	}
	if l := got.Lines[1]; l.ItemID != "" || l.Name != "Sabun" {
		t.Errorf("not on the list: %+v", l)
	}
	if q := m.sent[0][1]; len(q.Images) != 1 || !strings.Contains(q.Content, "- Sugar (pack)") {
		t.Errorf("asked the model %+v", q)
	}
	if n := count(t, k.pool, `SELECT count(*) FROM supply_entries`); n != 0 {
		t.Errorf("%d purchases saved by a photo", n)
	}
	center := k.as(testkit.SellerA, "center")
	if got := read(center, m); got.Total != 0 || len(got.Lines) != 2 {
		t.Errorf("in the Tea-Center: %+v", got)
	}
	// Something weighed: its grams, and no number when the receipt has no weight.
	k.add(`{"name":"Tea","unit":"gram"}`)
	k.add(`{"name":"Jasmine","unit":"gram"}`)
	weighed := use(`receipt {"date":"","total":0,"lines":[
		{"name":"TEH 250G","item":"Tea","unit":"gram","amount":500},{"name":"MELATI","item":"Jasmine","unit":"pcs","amount":2}]}`)
	if l := read(k, &script{steps: []func(int) (model.Answer, error){weighed}}).Lines; len(l) != 2 || l[0].Amount != 500 || l[1].Amount != 0 || l[1].Unit != "gram" {
		t.Errorf("weighed: %+v", l)
	}
	// Someone else's is not found.
	var id string
	if err := k.pool.QueryRow(t.Context(), `SELECT id::text FROM supply_receipts WHERE created_by = $1`, testkit.AdminA).Scan(&id); err != nil {
		t.Fatal(err)
	}
	center.refused("supply_receipt_not_found", http.MethodGet, "/supply/receipts/"+id, "")

	if got := read(k, nil); got.Status != "failed" || got.Lines == nil {
		t.Errorf("no model: %+v", got)
	}
	if got := read(k, &script{steps: []func(int) (model.Answer, error){say("Nice photo!")}}); got.Status != "failed" {
		t.Errorf("words in place of lines: %+v", got)
	}
}
