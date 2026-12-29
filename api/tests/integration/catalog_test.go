//go:build integration

package integration

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

func (k supplyKit) product(name string) contract.CatalogProduct {
	k.t.Helper()
	var out contract.CatalogOutput
	k.must(http.MethodGet, "/catalog", "", &out.Body)
	for _, p := range out.Body.Products {
		if p.Name == name {
			return p
		}
	}
	k.t.Fatalf("no product %s in %+v", name, out.Body.Products)
	return contract.CatalogProduct{}
}

func (k supplyKit) addProduct(body string) contract.CatalogProduct {
	k.t.Helper()
	var out contract.CatalogProductOutput
	k.must(http.MethodPost, "/catalog", body, &out.Body)
	return out.Body
}

// TestCatalog: an admin adds and changes a product, the others only look; its supply says it back from the
// item's side; stopping to sell it keeps the row and what was sold.
func TestCatalog(t *testing.T) {
	k := newSupply(t)
	sugar, syrup := k.add(`{"name":"Sugar","unit":"pack"}`), k.add(`{"name":"Leci syrup","unit":"bottle","icon":"syrup"}`)
	leci := k.addProduct(fmt.Sprintf(`{"name":"  Leci ","price":6000,"sold":true,"items":[%q,%q]}`, sugar, syrup))
	tawar := k.addProduct(`{"name":"Tawar","price":4500,"sold":true,"items":[]}`)
	if leci.Name != "Leci" || leci.Price != 6000 || !leci.Sold || len(leci.Items) != 2 || leci.Items[0].Name != "Leci syrup" || leci.Items[0].Icon != "syrup" {
		t.Fatalf("added: %+v", leci)
	}
	if got := k.item("Leci syrup").Products; len(got) != 1 || got[0] != leci.ID {
		t.Errorf("the syrup's products: %v", got)
	}

	body := fmt.Sprintf(`{"name":"Leci","price":6500,"sold":true,"items":[%q]}`, syrup)
	guest := k.as(testkit.GuestA, "backoffice")
	guest.refused("not_allowed", http.MethodPost, "/catalog", body)
	guest.refused("not_allowed", http.MethodPut, "/catalog/"+leci.ID, body)
	guest.product("Leci")
	// A member does the daily work, not the prices.
	k.exec(`UPDATE user_app_access SET access = 'member' WHERE user_id = $1 AND app = 'backoffice'`, testkit.GuestA)
	guest.refused("not_allowed", http.MethodPut, "/catalog/"+leci.ID, body)
	k.as(testkit.SellerA, "seller").refused("not_allowed", http.MethodGet, "/catalog", "")

	k.refused("blank_name", http.MethodPost, "/catalog", `{"name":"  ","price":1,"sold":true,"items":[]}`)
	k.refused("bad_request", http.MethodPost, "/catalog", `{"name":"Free","price":0,"sold":true,"items":[]}`)
	k.refused("supply_item_not_found", http.MethodPost, "/catalog", `{"name":"X","price":1,"sold":true,"items":["`+leci.ID+`"]}`)
	k.refused("bad_photo", http.MethodPost, "/catalog", `{"name":"X","price":1,"sold":true,"items":[],"imageUrl":"https://elsewhere.test/x.jpg"}`)
	k.refused("product_not_found", http.MethodPut, "/catalog/"+sugar, body)

	// From the item's side: Sugar goes in both, and saying nothing about it leaves it.
	k.must(http.MethodPut, "/supply/items/"+sugar, fmt.Sprintf(`{"name":"Sugar","unit":"pack","products":[%q,%q]}`, leci.ID, tawar.ID), nil)
	k.must(http.MethodPut, "/supply/items/"+sugar, `{"name":"Sugar","unit":"pack"}`, nil)
	if got := k.product("Tawar").Items; len(got) != 1 || got[0].ID != sugar {
		t.Errorf("Tawar's supply: %+v", got)
	}
	k.must(http.MethodPut, "/supply/items/"+sugar, `{"name":"Sugar","unit":"pack","products":[]}`, nil)
	if got := k.product("Leci").Items; len(got) != 1 || got[0].ID != syrup {
		t.Errorf("Leci's supply: %+v", got)
	}
	// The same from the product's side: a change that says nothing of its supply leaves it.
	k.must(http.MethodPut, "/catalog/"+leci.ID, `{"name":"Leci","price":6000,"sold":true}`, nil)
	if got := k.product("Leci").Items; len(got) != 1 || got[0].ID != syrup {
		t.Errorf("Leci's supply, not said: %+v", got)
	}
	k.refused("product_not_found", http.MethodPut, "/supply/items/"+sugar, `{"name":"Sugar","unit":"pack","products":["`+sugar+`"]}`)

	// Stop selling: off the menu, inactive for v1, still there, and sold again on a word.
	var menu contract.ProductsOutput
	k.must(http.MethodPut, "/catalog/"+tawar.ID, `{"name":"Tawar","price":4500,"sold":false,"items":[]}`, nil)
	k.as(testkit.SellerA, "seller").must(http.MethodGet, "/products", "", &menu.Body)
	if len(menu.Body.Products) != 1 || menu.Body.Products[0].Name != "Leci" || k.product("Tawar").Sold {
		t.Errorf("after stopping: %+v", menu.Body.Products)
	}
	var status string
	if err := k.pool.QueryRow(t.Context(), `SELECT status FROM tenant_products WHERE id = $1`, tawar.ID).Scan(&status); err != nil || status != "inactive" {
		t.Errorf("status: %q %v", status, err)
	}
	k.must(http.MethodPut, "/catalog/"+tawar.ID, `{"name":"Tawar","price":4500,"sold":true,"items":[]}`, nil)
	if !k.product("Tawar").Sold {
		t.Error("not sold again")
	}
}

// TestCatalogPrice: a new price reaches an open phone, an order at the old one is refused, and what was
// sold keeps what it cost.
func TestCatalogPrice(t *testing.T) {
	k := newSupply(t)
	k.exec(`INSERT INTO user_store_assignments (user_id, store_id) SELECT $1, $2
		WHERE NOT EXISTS (SELECT 1 FROM user_store_assignments WHERE user_id = $1 AND store_id = $2)`, testkit.SellerA, storeACentral)
	leci := k.addProduct(`{"name":"Leci","price":6000,"sold":true,"items":[]}`)
	seller := k.as(testkit.SellerA, "seller")
	at := "/stores/" + storeACentral
	seller.must(http.MethodPost, at+"/open", `{"openingBalance":0}`, nil)
	order := func(price int) string {
		return fmt.Sprintf(`{"items":[{"productId":%q,"quantity":1,"unitPrice":%d}]}`, leci.ID, price)
	}
	seller.must(http.MethodPost, at+"/orders", order(6000), nil)

	phone, _, err := dial(t, testkit.NewRealtime(t, k.pool), "seller", k.a.SignIn(t, testkit.SellerA, "seller"))
	if err != nil {
		t.Fatal(err)
	}
	subscribe(t, phone, "tenant:"+tenantA)
	k.must(http.MethodPut, "/catalog/"+leci.ID, `{"name":"Leci","price":6500,"sold":true,"items":[]}`, nil)
	if e := next(t, phone, 3*time.Second); e["kind"] != "product" {
		t.Errorf("the phone heard %v", e)
	}
	seller.refused("product_changed", http.MethodPost, at+"/orders", order(6000))
	seller.must(http.MethodPost, at+"/orders", order(6500), nil)
	var paid []int32
	if err := k.pool.QueryRow(t.Context(), `SELECT array_agg(unit_price ORDER BY unit_price) FROM store_order_items WHERE product_id = $1`, leci.ID).Scan(&paid); err != nil || fmt.Sprint(paid) != "[6000 6500]" {
		t.Errorf("orders cost %v %v", paid, err)
	}
}
