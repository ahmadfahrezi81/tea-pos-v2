//go:build integration && evals

package evals

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/supply/reader"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// TestReading: a receipt's photo on the real model, as the worker reads it (task 158).
func TestReading(t *testing.T) {
	key := os.Getenv("OPENROUTER_API_KEY")
	if key == "" {
		t.Skip("OPENROUTER_API_KEY is not set: run under infisical run --env=staging --path=/app")
	}
	id := func(s string) (u pgtype.UUID) {
		if err := u.Scan(s); err != nil {
			t.Fatal(err)
		}
		return u
	}
	start := func(t *testing.T) (*reader.Reader, *store.Queries) {
		t.Parallel()
		pool := testkit.DB(t)
		load(t, pool, time.Now())
		client := openRouter(key)
		client.MaxOut = reader.MaxOut
		return &reader.Reader{Pool: pool, Model: client, Photos: photoFolder{}}, store.New(pool)
	}
	name := func(t *testing.T, q *store.Queries, item string) string {
		rows, err := q.ListSupplyItems(t.Context(), store.ListSupplyItemsParams{TenantID: id(tenant), Until: pgtype.Timestamptz{Time: time.Now(), Valid: true}})
		if err != nil {
			t.Fatal(err)
		}
		if i := slices.IndexFunc(rows, func(r store.ListSupplyItemsRow) bool { return r.ID.String() == item }); i >= 0 {
			return rows[i].Name
		}
		return "?"
	}
	for _, c := range []struct {
		photo string
		total int64
		// Ours by its name on the list; what is not on it as "+".
		want []string
	}{
		{"shopping", 217500, []string{"Cup 16oz 4", "Gula 5", "Sirup Leci 2"}},
		{"mixed", 0, []string{"+", "+", "Gula 10"}},
		{"wrong-total", 0, []string{"Cup 16oz 3", "Gula 2"}},
		{"lunch", 74000, []string{"+", "+", "+"}},
	} {
		t.Run(c.photo, func(t *testing.T) {
			r, q := start(t)
			rid, err := q.CreateSupplyReceipt(t.Context(), store.CreateSupplyReceiptParams{TenantID: id(tenant), Photo: tenant + "/" + c.photo + ".webp", CreatedBy: id(owner)})
			if err != nil {
				t.Fatal(err)
			}
			if err := r.Receipt(t.Context(), rid); err != nil {
				t.Fatal(err)
			}
			row, err := q.GetSupplyReceipt(t.Context(), rid)
			if err != nil {
				t.Fatal(err)
			}
			var got contract.SupplyReceipt
			if err := json.Unmarshal(row.Found, &got); err != nil {
				t.Fatal(err)
			}
			var lines []string
			for _, l := range got.Lines {
				if l.ItemID == "" {
					lines = append(lines, "+")
				} else {
					lines = append(lines, fmt.Sprintf("%s %d", name(t, q, l.ItemID), l.Amount))
				}
			}
			slices.Sort(lines)
			if row.Status != "done" || !slices.Equal(lines, c.want) || c.total > 0 && got.Total != c.total {
				t.Errorf("%s: want %q, got %s", c.photo, c.want, row.Found)
			}
		})
	}
}
