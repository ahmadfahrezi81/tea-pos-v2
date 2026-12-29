package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/files"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/httpx"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/idem"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/jobs"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

var errSupplyReading = httpx.NotFound("supply_receipt_not_found", "No such receipt")

// registerSupplyReading is what the model reads in the worker (task 158): a receipt's photo.
func registerSupplyReading(api huma.API, d Deps) {
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: "/tenants/{tenant}/supply" + path, Summary: summary, Tags: []string{"supply"}}
	}
	write := auth.App("backoffice", auth.Member).Or("center", auth.Member)

	route(api, op("readSupplyReceipt", http.MethodPost, "/receipts", "Read a receipt's photo, to fill in a purchase; saves no purchase"), write.Idempotent(),
		func(ctx context.Context, in *contract.SupplyReceiptInput) (*contract.SupplyReceiptOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			path := files.PathIn(files.Purposes["reimbursement"].Bucket, in.Body.Photo)
			if !strings.HasPrefix(path, caller.TenantID.String()+"/") {
				return nil, errBadReceipt
			}
			id, err := idem.Queries(ctx, d.Queries).CreateSupplyReceipt(ctx, store.CreateSupplyReceiptParams{TenantID: caller.TenantID, Photo: path, CreatedBy: caller.UserID})
			if err != nil {
				return nil, err
			}
			if tx, ok := idem.Tx(ctx); ok && d.Jobs != nil {
				if err := jobs.Insert(ctx, d.Jobs, tx, jobs.SupplyReceiptArgs{ReceiptID: id.String()}); err != nil {
					return nil, err
				}
			}
			return &contract.SupplyReceiptOutput{Body: contract.SupplyReceipt{ID: id.String(), Status: "reading", Lines: []contract.SupplyReceiptLine{}}}, nil
		})

	route(api, op("getSupplyReceipt", http.MethodGet, "/receipts/{id}", "What was read on your receipt"), write,
		func(ctx context.Context, in *contract.SupplyEntryInput) (*contract.SupplyReceiptOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			id, err := uuid(in.ID, errSupplyReading)
			if err != nil {
				return nil, err
			}
			r, err := d.Queries.GetSupplyReceipt(ctx, id)
			if errors.Is(err, pgx.ErrNoRows) || err == nil && (r.TenantID != caller.TenantID || r.CreatedBy != caller.UserID) {
				return nil, errSupplyReading
			}
			if err != nil {
				return nil, err
			}
			out := &contract.SupplyReceiptOutput{}
			if err := json.Unmarshal(r.Found, &out.Body); err != nil {
				return nil, err
			}
			out.Body.ID, out.Body.Status = r.ID.String(), r.Status
			if out.Body.Lines == nil {
				out.Body.Lines = []contract.SupplyReceiptLine{}
			}
			if !seesPrices(caller) {
				out.Body.Total = 0
			}
			return out, nil
		})
}
