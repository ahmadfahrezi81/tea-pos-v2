package handler

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/files"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/httpx"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/idem"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/realtime"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

var errProductNotFound = httpx.NotFound("product_not_found", "No such product")

// productChanged: a product was added or changed; the seller app reloads what it sells.
const productChanged = "product"

func registerCatalog(api huma.API, d Deps) {
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: "/tenants/{tenant}/catalog" + path, Summary: summary, Tags: []string{"catalog"}}
	}
	write := auth.App("backoffice", auth.Admin).Idempotent()

	route(api, op("listCatalog", http.MethodGet, "", "Every product, sold or not, with the supply that goes in it"), auth.App("backoffice", auth.Guest),
		func(ctx context.Context, _ *contract.TenantInput) (*contract.CatalogOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			products, err := catalog(ctx, d.Queries, caller.TenantID)
			if err != nil {
				return nil, err
			}
			out := &contract.CatalogOutput{}
			out.Body.Products = products
			return out, nil
		})

	route(api, op("createProduct", http.MethodPost, "", "Add a product; an open seller app shows it at once"), write,
		func(ctx context.Context, in *contract.CreateProductInput) (*contract.CatalogProductOutput, error) {
			return saveProduct(ctx, idem.Queries(ctx, d.Queries), "", in.Body)
		})

	route(api, op("updateProduct", http.MethodPut, "/{id}", "Change a product, or stop selling it; sold orders keep their price"), write,
		func(ctx context.Context, in *contract.UpdateProductInput) (*contract.CatalogProductOutput, error) {
			return saveProduct(ctx, idem.Queries(ctx, d.Queries), in.ID, in.Body)
		})
}

func catalog(ctx context.Context, q *store.Queries, tenant pgtype.UUID) ([]contract.CatalogProduct, error) {
	rows, err := q.ListCatalog(ctx, tenant)
	if err != nil {
		return nil, err
	}
	links, err := q.ListSupplyLinks(ctx, tenant)
	if err != nil {
		return nil, err
	}
	items := map[pgtype.UUID][]contract.CatalogItem{}
	for _, l := range links {
		items[l.ProductID] = append(items[l.ProductID], contract.CatalogItem{ID: l.ItemID.String(), Name: l.Item, Icon: l.Icon})
	}
	out := make([]contract.CatalogProduct, len(rows))
	for i, r := range rows {
		out[i] = contract.CatalogProduct{
			ID: r.ID.String(), Name: r.Name, Price: int64(r.Price), ImageURL: r.ImageUrl, Sold: r.Sold,
			Items: append([]contract.CatalogItem{}, items[r.ID]...),
		}
	}
	return out, nil
}

// saveProduct adds a product (no id) or changes one, with its supply.
func saveProduct(ctx context.Context, q *store.Queries, productID string, c contract.CatalogChange) (*contract.CatalogProductOutput, error) {
	caller, _ := auth.CallerFrom(ctx)
	if c.Name = strings.Join(strings.Fields(c.Name), " "); c.Name == "" {
		return nil, errBlankName
	}
	items, err := uuids(c.Items, errSupplyItem)
	if err != nil {
		return nil, err
	}
	if n, err := q.CountSupplyItems(ctx, store.CountSupplyItemsParams{TenantID: caller.TenantID, Ids: items}); err != nil {
		return nil, err
	} else if int(n) != len(items) {
		return nil, errSupplyItem
	}
	var id pgtype.UUID
	was := store.GetCatalogProductRow{}
	if productID != "" {
		if id, err = uuid(productID, errProductNotFound); err != nil {
			return nil, err
		}
		was, err = q.GetCatalogProduct(ctx, store.GetCatalogProductParams{ID: id, TenantID: caller.TenantID})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errProductNotFound
		}
		if err != nil {
			return nil, err
		}
	}
	photo := files.PathIn(files.Purposes["product_image"].Bucket, c.ImageURL)
	// The one it has may be of the old app's making.
	if c.ImageURL != "" && c.ImageURL != was.ImageUrl && !strings.HasPrefix(photo, caller.TenantID.String()+"/") {
		return nil, errBadPhoto
	}
	kind, meta := "product_changed", map[string]any{"name": c.Name, "price": c.Price, "sold": c.Sold}
	if productID == "" {
		kind = "product_added"
		id, err = q.CreateProduct(ctx, store.CreateProductParams{
			TenantID: caller.TenantID, Name: c.Name, Price: int32(c.Price), ImageUrl: text(c.ImageURL), ImagePath: text(photo), Sold: c.Sold,
		})
	} else {
		meta["before"] = map[string]any{"name": was.Name, "price": was.Price, "sold": was.Sold}
		err = q.UpdateProduct(ctx, store.UpdateProductParams{
			ID: id, TenantID: caller.TenantID, Name: c.Name, Price: int32(c.Price), ImageUrl: text(c.ImageURL), ImagePath: text(photo), Sold: c.Sold,
		})
	}
	if err != nil {
		return nil, err
	}
	if c.Items != nil {
		if err := q.UnlinkProduct(ctx, store.UnlinkProductParams{ProductID: id, TenantID: caller.TenantID, Items: items}); err != nil {
			return nil, err
		}
		if err := q.LinkProduct(ctx, store.LinkProductParams{ProductID: id, TenantID: caller.TenantID, Items: items}); err != nil {
			return nil, err
		}
	}
	if err := logActivity(ctx, q, caller, pgtype.UUID{}, kind, id, "tenant_products", meta); err != nil {
		return nil, err
	}
	if err := realtime.Announce(ctx, q, realtime.Event{Topic: realtime.TenantTopic(caller.TenantID.String()), Kind: productChanged}); err != nil {
		return nil, err
	}
	// What an item goes in decides how fast it runs out.
	if err := announceSupply(ctx, q, caller); err != nil {
		return nil, err
	}
	products, err := catalog(ctx, q, caller.TenantID)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(products, func(p contract.CatalogProduct) bool { return p.ID == id.String() })
	if i < 0 {
		return nil, errProductNotFound
	}
	return &contract.CatalogProductOutput{Body: products[i]}, nil
}

// uuids parses a list of ids, each once.
func uuids(ids []string, bad error) ([]pgtype.UUID, error) {
	out := make([]pgtype.UUID, 0, len(ids))
	for _, s := range ids {
		id, err := uuid(s, bad)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out, nil
}
