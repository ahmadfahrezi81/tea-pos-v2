//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// TestCenterApp: Tea-Center is only for people given it, and giving it changes nothing else (task 101).
func TestCenterApp(t *testing.T) {
	pool := testkit.DB(t)
	a := testkit.NewAPI(t, pool, "")
	status := func(user, path string) int {
		t.Helper()
		resp := a.Request(t, http.MethodGet, path, "center", testkit.Session(a.SignIn(t, user, "center")))
		resp.Body.Close()
		return resp.StatusCode
	}

	// Nobody has it by users.role.
	if s := status(testkit.AdminA, "/tenants/tenant-a/tasks"); s != http.StatusForbidden {
		t.Errorf("an ADMIN without Center: %d", s)
	}
	if s := status(testkit.SellerA, "/tenants/tenant-a/tasks"); s != http.StatusForbidden {
		t.Errorf("a seller without Center: %d", s)
	}

	// Given Member: in, with their own tasks; seller and backoffice still from users.role.
	grantArea(t, pool, testkit.SellerA, "center", "member")
	if s := status(testkit.SellerA, "/tenants/tenant-a/tasks"); s != http.StatusOK {
		t.Errorf("a Center member's tasks: %d", s)
	}
	if s := status(testkit.SellerA, "/tenants/tenant-a/tasks?view=everyone"); s != http.StatusForbidden {
		t.Errorf("everyone's tasks from Center: %d", s)
	}
	me := getMe(t, a, testkit.SellerA, "center").Tenants[0].Access
	if me.Center != "member" || me.Seller != "member" || me.Backoffice != "" {
		t.Errorf("/me in Center: %+v", me)
	}
	if me := getMe(t, a, testkit.SellerA, "seller").Tenants[0].Access; me.Seller != "member" || me.Center != "member" {
		t.Errorf("/me in seller after Center: %+v", me)
	}
	grantArea(t, pool, testkit.AdminA, "center", "admin")
	if me := getMe(t, a, testkit.AdminA, "backoffice").Tenants[0].Access; me.Backoffice != "admin" || me.Center != "admin" {
		t.Errorf("/me in backoffice after Center: %+v", me)
	}

	// The owner always has it, as admin.
	execT(t, pool, `UPDATE tenants SET owner_id = $1 WHERE id = $2`, testkit.GuestA, tenantA)
	if me := getMe(t, a, testkit.GuestA, "center").Tenants[0].Access; me.Center != "admin" {
		t.Errorf("the owner in Center: %+v", me)
	}
}
