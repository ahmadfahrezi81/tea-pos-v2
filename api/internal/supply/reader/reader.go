// Package reader has the model read what people should not have to type (task 158): a receipt's photo into a
// purchase to look over. Only the worker has it: the API never links the model.
package reader

import (
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/files"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/model"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/realtime"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

//go:embed receipt.md
var receiptWords string

// Model is one call to the model (model.Client, or a test's).
type Model interface {
	Chat(ctx context.Context, session string, messages []model.Message, tools []model.Tool) (model.Answer, error)
}

// Photos reads a receipt's photo (files.Storage, or a test's).
type Photos interface {
	Read(ctx context.Context, bucket, path string) ([]byte, error)
}

// Reader reads one thing at a time. Model is nil without an OpenRouter key: everything then fails at once, and
// the person fills it in by hand.
type Reader struct {
	Pool   *pgxpool.Pool
	Model  Model
	Photos Photos
}

// MaxOut is for the model's client here: it thinks longer over a list than over a chat's question, and stops
// halfway at the Assistant's cap.
const MaxOut = 8000

var errNoModel = errors.New("no model here")

var receiptTool = model.NewTool("receipt", "Everything on the receipt.", json.RawMessage(`{"type":"object","properties":{
	"date":{"type":"string","description":"the day on it as 2026-12-20; empty when it has none"},
	"total":{"type":"integer","description":"what was paid in all, whole Rupiah; 0 when it can't be read"},
	"lines":{"type":"array","items":{"type":"object","properties":{
		"name":{"type":"string","description":"as the receipt has it"},
		"item":{"type":"string","description":"the same thing's name on our list, exactly as it is there; empty when it is not on it"},
		"unit":{"type":"string","enum":["pack","bottle","box","sack","pcs","gram"],"description":"what is counted"},
		"amount":{"type":"integer","description":"how many of them, whole ones; for gram the whole weight"}},
		"required":["name","item","unit","amount"]}}},"required":["date","total","lines"]}`))

// ask makes the one call and reads the tool's answer into out. Words instead of the tool are a failure.
func (r *Reader) ask(ctx context.Context, session, rules, question string, images []string, tool model.Tool, out any) error {
	if r.Model == nil {
		return errNoModel
	}
	a, err := r.Model.Chat(ctx, session, []model.Message{{Role: "system", Content: rules}, {Role: "user", Content: question, Images: images}}, []model.Tool{tool})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "supply reading", "tool", tool.Function.Name, "model", a.Model, "cost", a.Usage.Cost)
	for _, c := range a.Message.ToolCalls {
		if c.Function.Name == tool.Function.Name {
			return json.Unmarshal([]byte(c.Function.Arguments), out)
		}
	}
	return fmt.Errorf("the model did not answer with the tool (%s, %d out): %.200s", a.Finish, a.Usage.Out, a.Message.Content)
}

// Receipt reads a photo once; whatever goes wrong ends it as failed.
func (r *Reader) Receipt(ctx context.Context, id pgtype.UUID) error {
	q := store.New(r.Pool)
	row, err := q.GetSupplyReceipt(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && row.Status != "reading" {
		return nil
	}
	if err != nil {
		return err
	}
	status, found := "done", contract.SupplyReceipt{}
	if found, err = r.receipt(ctx, q, row); err != nil {
		slog.WarnContext(ctx, "supply: a receipt was not read", "receipt", id.String(), "err", err)
		status = "failed"
	}
	raw, err := json.Marshal(found)
	if err != nil {
		return err
	}
	// Saved, and the phones told, also when the job's own time is up.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	return pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		if err := q.SupplyReceiptRead(ctx, store.SupplyReceiptReadParams{ID: id, Status: status, Found: raw}); err != nil {
			return err
		}
		return realtime.Announce(ctx, q, realtime.Event{Topic: realtime.TenantTopic(row.TenantID.String()), Kind: "supply"})
	})
}

func (r *Reader) receipt(ctx context.Context, q *store.Queries, row store.GetSupplyReceiptRow) (contract.SupplyReceipt, error) {
	var out contract.SupplyReceipt
	items, names, err := list(ctx, q, row.TenantID)
	if err != nil {
		return out, err
	}
	photo, err := r.Photos.Read(ctx, files.Purposes["reimbursement"].Bucket, row.Photo)
	if err != nil {
		return out, err
	}
	image := "data:" + http.DetectContentType(photo) + ";base64," + base64.StdEncoding.EncodeToString(photo)
	var said struct {
		Date  string
		Total int64
		Lines []struct {
			Name, Item, Unit string
			Amount           int
		}
	}
	now := time.Now().In(domain.WIB)
	question := "Today is " + now.Format(time.DateOnly) + ". Our list:\n" + names
	if err := r.ask(ctx, "supply-receipt-"+row.ID.String(), receiptWords, question, []string{image}, receiptTool, &said); err != nil {
		return out, err
	}
	// A wrong year is the usual misreading: a day in the future or long ago is left out.
	if d, err := time.ParseInLocation(time.DateOnly, said.Date, domain.WIB); err == nil && !d.After(now) && d.After(now.AddDate(0, -2, 0)) {
		out.Date = said.Date
	}
	out.Total = max(0, said.Total)
	out.Lines = []contract.SupplyReceiptLine{}
	for _, l := range said.Lines {
		line := contract.SupplyReceiptLine{Name: domain.SupplyName(l.Name), Unit: domain.SupplyUnit(l.Unit), Amount: l.Amount}
		// Two packs of what we weigh, and no weight on the receipt: the person fills it in.
		weightless := false
		if i := items.named(l.Item); i != nil {
			if i.Unit == domain.Gram && line.Unit != domain.Gram {
				weightless, line.Amount = true, 0
			}
			line.ItemID, line.Unit = i.ID.String(), i.Unit
		}
		if line.Name == "" || line.Unit == "" || line.Amount < 1 && !weightless || line.Amount > 9_999_999 {
			continue
		}
		// The same thing twice on a receipt is one line of ours.
		if n := slices.IndexFunc(out.Lines, func(o contract.SupplyReceiptLine) bool { return o.ItemID != "" && o.ItemID == line.ItemID }); n >= 0 {
			out.Lines[n].Amount += line.Amount
			continue
		}
		out.Lines = append(out.Lines, line)
	}
	return out, nil
}

func key(name string) string { return strings.ToLower(strings.Join(strings.Fields(name), " ")) }

type itemList map[string]*store.ListSupplyItemsRow

// named also finds "Sugar (pack)": the model often copies the unit that stands behind the name in its list.
func (l itemList) named(name string) *store.ListSupplyItemsRow {
	k := key(name)
	if i := l[k]; i != nil {
		return i
	}
	if n := strings.LastIndex(k, " ("); n > 0 {
		return l[k[:n]]
	}
	return nil
}

// list is the business's items by name, and as the model reads them.
func list(ctx context.Context, q *store.Queries, tenant pgtype.UUID) (itemList, string, error) {
	rows, err := q.ListSupplyItems(ctx, store.ListSupplyItemsParams{TenantID: tenant, Until: pgtype.Timestamptz{Time: time.Now(), Valid: true}})
	if err != nil {
		return nil, "", err
	}
	items := make(itemList, len(rows))
	var b strings.Builder
	for i, r := range rows {
		items[key(r.Name)] = &rows[i]
		fmt.Fprintf(&b, "- %s (%s)\n", r.Name, r.Unit)
	}
	if len(rows) == 0 {
		b.WriteString("(empty)\n")
	}
	return items, b.String(), nil
}
