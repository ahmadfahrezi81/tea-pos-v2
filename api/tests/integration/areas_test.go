//go:build integration

package integration

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

func grantArea(t *testing.T, pool *pgxpool.Pool, user, area, level string) {
	t.Helper()
	execT(t, pool, `INSERT INTO user_app_access (tenant_id, user_id, app, access) VALUES ($1, $2, $3, $4)
		ON CONFLICT (tenant_id, user_id, app) DO UPDATE SET access = excluded.access`, tenantA, user, area, level)
}

// TestAreaAccess: Tasks and Finance open person by person, on top of a backoffice level (task 100).
func TestAreaAccess(t *testing.T) {
	pool := testkit.DB(t)
	a := testkit.NewAPI(t, pool, "")
	admin := testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))
	seller := testkit.Session(a.SignIn(t, testkit.SellerA, "seller"))
	n := 0
	status := func(who *http.Cookie, app, method, path, body string) int {
		t.Helper()
		n++
		resp := a.Send(t, method, "/tenants/tenant-a"+path, app, body, []string{fmt.Sprintf("Idempotency-Key: areas-%04d", n)}, who)
		resp.Body.Close()
		return resp.StatusCode
	}
	spend := `{"kind":"spending","placeId":"x","amount":1000,"note":"x"}`

	// A backoffice admin given neither: both refused, the sellers' own tasks untouched.
	for _, p := range []string{"/finance", "/tasks/all", "/tasks?view=everyone"} {
		if s := status(admin, "backoffice", http.MethodGet, p, ""); s != 403 {
			t.Errorf("%s without access: %d", p, s)
		}
	}
	if s := status(seller, "seller", http.MethodGet, "/tasks", ""); s != 200 {
		t.Errorf("a seller's own tasks: %d", s)
	}
	me := getMe(t, a, testkit.AdminA, "backoffice").Tenants[0].Access
	if me.Tasks != "" || me.Finance != "" || me.Backoffice != "admin" {
		t.Errorf("/me before: %+v", me)
	}

	// Guest reads, changes nothing; their backoffice level still comes from users.role.
	grantArea(t, pool, testkit.AdminA, "finance", "guest")
	grantArea(t, pool, testkit.AdminA, "tasks", "guest")
	if s := status(admin, "backoffice", http.MethodGet, "/finance", ""); s != 200 {
		t.Errorf("a Finance guest reading: %d", s)
	}
	if s := status(admin, "backoffice", http.MethodPost, "/finance/entries", spend); s != 403 {
		t.Errorf("a Finance guest writing: %d", s)
	}
	if s := status(admin, "backoffice", http.MethodGet, "/tasks/all", ""); s != 200 {
		t.Errorf("a Tasks guest reading: %d", s)
	}
	if s := status(admin, "backoffice", http.MethodPost, "/tasks", `{"title":"x","everyStore":true,"repeat":"daily","startsOn":"2026-12-09"}`); s != 403 {
		t.Errorf("a Tasks guest writing: %d", s)
	}
	me = getMe(t, a, testkit.AdminA, "backoffice").Tenants[0].Access
	if me.Tasks != "guest" || me.Finance != "guest" || me.Backoffice != "admin" || me.Seller != "member" {
		t.Errorf("/me with guest: %+v", me)
	}

	// Never from the seller app, whatever the area level.
	grantArea(t, pool, testkit.SellerA, "finance", "admin")
	if s := status(seller, "seller", http.MethodGet, "/finance", ""); s != 403 {
		t.Errorf("Finance from the seller app: %d", s)
	}

	// The owner has both without a row.
	execT(t, pool, `UPDATE tenants SET owner_id = $1 WHERE id = $2`, testkit.GuestA, tenantA)
	owner := testkit.Session(a.SignIn(t, testkit.GuestA, "backoffice"))
	if s := status(owner, "backoffice", http.MethodGet, "/tasks/all", ""); s != 200 {
		t.Errorf("the owner in Tasks: %d", s)
	}
	if o := getMe(t, a, testkit.GuestA, "backoffice").Tenants[0].Access; o.Tasks != "admin" || o.Finance != "admin" {
		t.Errorf("the owner's /me: %+v", o)
	}
}
