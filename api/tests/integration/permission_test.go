//go:build integration

package integration

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// TestPermission_EveryRoute walks every route in the contract, the same list openapi.yaml is
// generated from: each must declare who may call it, and each protected one must refuse
// a caller without a session, with the wrong role and from another tenant.
func TestPermission_EveryRoute(t *testing.T) {
	api := testkit.NewAPI(t, testkit.DB(t), "")
	spec := api.Huma.OpenAPI()
	admin := api.SignIn(t, testkit.AdminA, "seller")
	sellerB := api.SignIn(t, testkit.SellerB, "seller")
	guest := api.SignIn(t, testkit.GuestA, "backoffice")
	// What the Office's members write (task 147): the daily work. Every other write there is its admins'.
	adminOnly := []string{"/tenants/{tenant}/supply/low", "/tenants/{tenant}/supply/recipe"}
	memberWrites := []string{"/tenants/{tenant}/finance", "/tenants/{tenant}/supply", "/tenants/{tenant}/tasks", "/tenants/{tenant}/days/{id}", "/tenants/{tenant}/expenses/{id}", "/tenants/{tenant}/orders/{id}"}

	checked := 0
	for path, item := range spec.Paths {
		for method, op := range map[string]*huma.Operation{
			http.MethodGet: item.Get, http.MethodPost: item.Post, http.MethodPut: item.Put,
			http.MethodPatch: item.Patch, http.MethodDelete: item.Delete,
		} {
			if op == nil {
				continue
			}
			checked++
			name := method + " " + path
			access, ok := op.Extensions["x-access"].(auth.Access)
			if !ok {
				t.Errorf("%s declares no access: register it with handler.route", name)
				continue
			}
			// A write is saved once per Idempotency-Key, or declared harmless to repeat.
			if method != http.MethodGet && !access.SavedOnce && !access.SafeToRepeat {
				t.Errorf("%s is a write without .Idempotent() or .Repeatable()", name)
			}
			if access.Public {
				continue
			}
			url := strings.ReplaceAll(path, "{tenant}", "tenant-a")
			if resp := api.Request(t, method, url, "seller"); resp.StatusCode != http.StatusUnauthorized {
				t.Errorf("%s without a session: status %d, want 401", name, resp.StatusCode)
			}
			// A route for one app refuses the other app's sessions; one for admins refuses a guest.
			if access.App == "backoffice" {
				if resp := api.Request(t, method, url, "seller", testkit.Session(admin)); resp.StatusCode != http.StatusForbidden {
					t.Errorf("%s from the seller app: status %d, want 403", name, resp.StatusCode)
				}
				if access.Level.AtLeast(auth.Member) {
					if resp := api.Request(t, method, url, "backoffice", testkit.Session(guest)); resp.StatusCode != http.StatusForbidden {
						t.Errorf("%s as a backoffice guest: status %d, want 403", name, resp.StatusCode)
					}
				}
			}
			// A second app is let in only where it is said, and only the Tea-Center so far (Supply).
			if access.AltApp != "" && (access.AltApp != "center" || !strings.HasPrefix(path, "/tenants/{tenant}/supply") || access.AltLevel != auth.Member) {
				t.Errorf("%s is open to a second app: %q at %q", name, access.AltApp, access.AltLevel)
			}
			if access.App == "seller" {
				if resp := api.Request(t, method, url, "backoffice", testkit.Session(admin)); resp.StatusCode != http.StatusForbidden {
					t.Errorf("%s from the backoffice: status %d, want 403", name, resp.StatusCode)
				}
			}
			if access.App == "backoffice" && method != http.MethodGet {
				want := auth.Admin
				if slices.ContainsFunc(memberWrites, func(p string) bool { return strings.HasPrefix(path, p) }) && !slices.Contains(adminOnly, path) {
					want = auth.Member
				}
				if access.Level != want {
					t.Errorf("%s is a backoffice write open to %q: want %q", name, access.Level, want)
				}
			}
			if access.Tenant {
				if resp := api.Request(t, method, url, "seller", testkit.Session(sellerB)); resp.StatusCode != http.StatusForbidden {
					t.Errorf("%s from another tenant: status %d, want 403", name, resp.StatusCode)
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no routes found")
	}
}
