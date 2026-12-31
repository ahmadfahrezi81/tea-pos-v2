//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// TestUac: everyone with their levels; one PUT sets levels, stores and status together, writes
// users.role for v1, keeps the owner and refuses levels an app does not offer; a guest only looks.
func TestUac(t *testing.T) {
	pool := testkit.DB(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE tenants SET owner_id = $1 WHERE slug = 'tenant-a'`, testkit.AdminA); err != nil {
		t.Fatal(err)
	}
	a := testkit.NewAPI(t, pool, "")
	admin := testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))
	guest := testkit.Session(a.SignIn(t, testkit.GuestA, "backoffice"))
	n := 0
	put := func(who *http.Cookie, user, body string) (int, string) {
		n++
		resp := a.Send(t, http.MethodPut, "/tenants/tenant-a/uac/people/"+user, "backoffice", body,
			[]string{fmt.Sprintf("Idempotency-Key: uac-test-%04d", n)}, who)
		return resp.StatusCode, code(t, resp)
	}

	resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/uac", "backoffice", guest)
	var uac contract.UacOutput
	_ = json.NewDecoder(resp.Body).Decode(&uac.Body)
	if resp.StatusCode != 200 || len(uac.Body.People) != 7 {
		t.Fatalf("list: %d, %d people", resp.StatusCode, len(uac.Body.People))
	}
	for _, p := range uac.Body.People {
		if p.ID == testkit.AdminA && (!p.Owner || p.Access.Backoffice != "admin") {
			t.Errorf("owner: %+v", p)
		}
		if p.ID == testkit.OffA && p.Active {
			t.Errorf("turned off shows active: %+v", p)
		}
	}

	// Seller A becomes a backoffice guest at North only.
	body := fmt.Sprintf(`{"access":{"seller":"member","backoffice":"guest"},"storeIds":[%q],"active":true}`, storeANorth)
	if s, c := put(guest, testkit.SellerA, body); s != 403 {
		t.Errorf("a guest saving: %d %s", s, c)
	}
	if s, c := put(admin, testkit.SellerA, body); s != 200 {
		t.Fatalf("save: %d %s", s, c)
	}
	var role string
	var stores int
	_ = pool.QueryRow(ctx, `SELECT role, (SELECT count(*) FROM user_store_assignments WHERE user_id = $1) FROM users WHERE id = $1`, testkit.SellerA).Scan(&role, &stores)
	if role != "USER" || stores != 1 {
		t.Errorf("after: role %s, %d stores; want USER, 1", role, stores)
	}
	// Admin in the backoffice: v1 sees ADMIN.
	if s, _ := put(admin, testkit.SellerA, `{"access":{"seller":"member","backoffice":"admin"},"storeIds":[],"active":true}`); s != 200 {
		t.Fatal(s)
	}
	_ = pool.QueryRow(ctx, `SELECT role FROM users WHERE id = $1`, testkit.SellerA).Scan(&role)
	if role != "ADMIN" {
		t.Errorf("role %s, want ADMIN", role)
	}
	// Turned off: no stores (v1 shows nothing), signed out at once (task 140).
	seller := testkit.Session(a.SignIn(t, testkit.SellerA, "seller"))
	// Used once first, so Go holds the session in memory: turning off must still apply at once.
	if r := a.Request(t, http.MethodGet, "/me", "seller", seller); r.StatusCode != 200 {
		t.Fatalf("before: %d", r.StatusCode)
	}
	if s, _ := put(admin, testkit.SellerA, fmt.Sprintf(`{"access":{"seller":"member","backoffice":""},"storeIds":[%q],"active":false}`, storeANorth)); s != 200 {
		t.Fatal(s)
	}
	_ = pool.QueryRow(ctx, `SELECT role, (SELECT count(*) FROM user_store_assignments WHERE user_id = $1) FROM users WHERE id = $1`, testkit.SellerA).Scan(&role, &stores)
	if role != "USER" || stores != 0 {
		t.Errorf("off: role %s, %d stores; want USER, 0", role, stores)
	}
	if r := a.Request(t, http.MethodGet, "/tenants/tenant-a/weather", "seller", seller); r.StatusCode != 401 {
		t.Errorf("turned off, next request: %d, want 401", r.StatusCode)
	}
	// Signing in again shows them the turned-off page.
	if m := getMeWith(t, a, a.SignIn(t, testkit.SellerA, "seller"), "seller"); m.Shut != "off" {
		t.Errorf("turned off: shut %q, want off", m.Shut)
	}
	// v1's seller app reads users.status, and turning back on restores it.
	var status string
	_ = pool.QueryRow(ctx, `SELECT status FROM users WHERE id = $1`, testkit.SellerA).Scan(&status)
	if status != "inactive" {
		t.Errorf("off: users.status %s", status)
	}
	if s, _ := put(admin, testkit.SellerA, fmt.Sprintf(`{"access":{"seller":"member","backoffice":""},"storeIds":[%q],"active":true}`, storeANorth)); s != 200 {
		t.Fatal(s)
	}
	_ = pool.QueryRow(ctx, `SELECT status FROM users WHERE id = $1`, testkit.SellerA).Scan(&status)
	if status != "active" {
		t.Errorf("back on: users.status %s", status)
	}

	for _, tc := range []struct{ name, user, body, code string }{
		{"the owner lowered", testkit.AdminA, `{"access":{"seller":"member","backoffice":"guest"},"storeIds":[],"active":true}`, "owner_kept"},
		{"a level the app lacks", testkit.GuestA, `{"access":{"seller":"admin","backoffice":"guest"},"storeIds":[],"active":true}`, "bad_level"},
		{"another tenant's store", testkit.GuestA, `{"access":{"seller":"member","backoffice":""},"storeIds":["00000000-0000-0000-0010-00000000000b"],"active":true}`, "store_not_found"},
		{"someone in no tenant of ours", testkit.SellerB, `{"access":{"seller":"member","backoffice":""},"storeIds":[],"active":true}`, "person_not_found"},
	} {
		if s, c := put(admin, tc.user, tc.body); c != tc.code {
			t.Errorf("%s: %d %s, want %s", tc.name, s, c, tc.code)
		}
	}
}

// TestUacOffAndNone: off clears levels and stores and stays None when turned back on; None
// everywhere does not fall back to users.role; an admin changes a name and phone, and a guest cannot.
func TestUacOffAndNone(t *testing.T) {
	pool := testkit.DB(t)
	ctx := context.Background()
	a := testkit.NewAPI(t, pool, "")
	admin := testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))
	guest := testkit.Session(a.SignIn(t, testkit.GuestA, "backoffice"))
	n := 0
	send := func(who *http.Cookie, path, body string) (int, string) {
		n++
		resp := a.Send(t, http.MethodPut, "/tenants/tenant-a/uac/people/"+testkit.SellerA+path, "backoffice", body,
			[]string{fmt.Sprintf("Idempotency-Key: uac-off-%04d", n)}, who)
		return resp.StatusCode, code(t, resp)
	}
	get := func() contract.UacPerson {
		var p contract.UacPerson
		resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/uac/people/"+testkit.SellerA, "backoffice", admin)
		_ = json.NewDecoder(resp.Body).Decode(&p)
		return p
	}

	body := fmt.Sprintf(`{"access":{"seller":"member","backoffice":""},"storeIds":[%q],"active":false}`, storeANorth)
	if s, c := send(admin, "", body); s != 200 {
		t.Fatalf("off: %d %s", s, c)
	}
	if p := get(); p.Active || p.Access.Seller != "" || p.Access.Backoffice != "" || len(p.StoreIDs) != 0 {
		t.Errorf("off keeps access: %+v", p)
	}
	if s, c := send(admin, "", `{"access":{"seller":"","backoffice":""},"storeIds":[],"active":true}`); s != 200 {
		t.Fatalf("on: %d %s", s, c)
	}
	if p := get(); !p.Active || p.Access.Seller != "" || p.Access.Backoffice != "" {
		t.Errorf("None fell back to the role: %+v", p)
	}

	if s, c := send(guest, "/details", `{"fullName":"X","phone":""}`); s != 403 {
		t.Errorf("a guest renaming: %d %s", s, c)
	}
	if s, c := send(admin, "/details", `{"fullName":"  ","phone":""}`); s != 400 || c != "blank_name" {
		t.Errorf("blank name: %d %s", s, c)
	}
	if s, c := send(admin, "/details", `{"fullName":"`+strings.Repeat("a", 41)+`","phone":""}`); s != 400 || c != "bad_request" {
		t.Errorf("41 letters: %d %s", s, c)
	}
	if s, c := send(admin, "/details", `{"fullName":" New\n  Name ","phone":" 0812 "}`); s != 200 {
		t.Fatalf("details: %d %s", s, c)
	}
	if p := get(); p.Name != "New Name" || p.Phone != "0812" {
		t.Errorf("details: %+v", p)
	}

	// Claims per person: exactly the listed enabled types; a disabled one stays; another tenant's refused.
	var on, off string
	seed := `INSERT INTO payroll_claim_configs (tenant_id, name, slug, frequency, amount, claim_source, is_enabled)
		SELECT id, $1, $1, 'daily', 1000, 'manual', $2 FROM tenants WHERE slug = 'tenant-a' RETURNING id::text`
	if err := pool.QueryRow(ctx, seed, "on-type", true).Scan(&on); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, seed, "off-type", false).Scan(&off); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO payroll_user_claim_assignments (tenant_id, user_id, claim_config_id)
		SELECT id, $1, $2 FROM tenants WHERE slug = 'tenant-a'`, testkit.SellerA, off); err != nil {
		t.Fatal(err)
	}
	claims := func(body string) (int, string) {
		n++
		resp := a.Send(t, http.MethodPut, "/tenants/tenant-a/pay/staff/"+testkit.SellerA+"/claim-types", "backoffice", body,
			[]string{fmt.Sprintf("Idempotency-Key: uac-off-%04d", n)}, admin)
		return resp.StatusCode, code(t, resp)
	}
	if s, c := claims(fmt.Sprintf(`{"claimTypeIds":[%q]}`, on)); s >= 300 {
		t.Fatalf("claims: %d %s", s, c)
	}
	if p := get(); len(p.ClaimTypeIDs) != 1 || p.ClaimTypeIDs[0] != on {
		t.Errorf("claims shown: %+v", p.ClaimTypeIDs)
	}
	var kept int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM payroll_user_claim_assignments WHERE user_id = $1 AND claim_config_id = $2`, testkit.SellerA, off).Scan(&kept)
	if kept != 1 {
		t.Errorf("a disabled claim type was dropped")
	}
	if s, c := claims(`{"claimTypeIds":["00000000-0000-0000-0000-000000000099"]}`); s != 404 {
		t.Errorf("unknown claim type: %d %s", s, c)
	}
}

// TestUacOwnerStores: the owner picks their own stores, sending back the levels the page shows them;
// another admin cannot change them.
func TestUacOwnerStores(t *testing.T) {
	pool := testkit.DB(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE tenants SET owner_id = $1 WHERE slug = 'tenant-a'`, testkit.AdminA); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO user_app_access (tenant_id, user_id, app, access)
		SELECT id, $1, 'backoffice', 'admin' FROM tenants WHERE slug = 'tenant-a'
		ON CONFLICT (tenant_id, user_id, app) DO UPDATE SET access = 'admin'`, testkit.SellerA); err != nil {
		t.Fatal(err)
	}
	a := testkit.NewAPI(t, pool, "")
	owner := testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))
	other := testkit.Session(a.SignIn(t, testkit.SellerA, "backoffice"))
	put := func(who *http.Cookie, key, stores string) (int, string) {
		resp := a.Send(t, http.MethodPut, "/tenants/tenant-a/uac/people/"+testkit.AdminA, "backoffice",
			`{"access":{"seller":"admin","backoffice":"admin"},"storeIds":[`+stores+`],"active":true}`,
			[]string{"Idempotency-Key: owner-stores-" + key}, who)
		return resp.StatusCode, code(t, resp)
	}
	if s, c := put(owner, "1", fmt.Sprintf("%q", storeANorth)); s != 200 {
		t.Fatalf("the owner's stores: %d %s", s, c)
	}
	var seller string
	if err := pool.QueryRow(ctx, `SELECT access FROM user_app_access WHERE user_id = $1 AND app = 'seller'`, testkit.AdminA).Scan(&seller); err != nil || seller != "member" {
		t.Errorf("seller level stored: %q %v", seller, err)
	}
	if s, c := put(other, "2", ""); s != 422 || c != "owner_kept" {
		t.Errorf("another admin changing them: %d %s", s, c)
	}
}

// TestUacLogout: an admin signs someone out everywhere; a guest cannot, nor can an admin sign out the owner.
func TestUacLogout(t *testing.T) {
	pool := testkit.DB(t)
	if _, err := pool.Exec(context.Background(), `UPDATE tenants SET owner_id = $1 WHERE slug = 'tenant-a'`, testkit.AdminA); err != nil {
		t.Fatal(err)
	}
	a := testkit.NewAPI(t, pool, "")
	admin := testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))
	guest := testkit.Session(a.SignIn(t, testkit.GuestA, "backoffice"))
	seller := testkit.Session(a.SignIn(t, testkit.SellerA, "seller"))
	logout := func(who *http.Cookie, user, key string) int {
		resp := a.Send(t, http.MethodPost, "/tenants/tenant-a/uac/people/"+user+"/logout", "backoffice", "",
			[]string{"Idempotency-Key: uac-logout-" + key}, who)
		defer resp.Body.Close()
		return resp.StatusCode
	}
	if s := logout(guest, testkit.SellerA, "1"); s != 403 {
		t.Errorf("a guest: %d", s)
	}
	if s := a.Request(t, http.MethodGet, "/me", "seller", seller).StatusCode; s != 200 {
		t.Fatalf("still signed in: %d", s)
	}
	if s := logout(admin, testkit.SellerA, "2"); s != 204 {
		t.Fatalf("logout: %d", s)
	}
	if s := a.Request(t, http.MethodGet, "/me", "seller", seller).StatusCode; s != 401 {
		t.Errorf("after logout /me: %d", s)
	}
}

// TestUacOffSignsOut: turned off with no other business, someone is signed out of every app; turned
// on again they can sign in; active elsewhere, they stay signed in.
func TestUacOffSignsOut(t *testing.T) {
	pool := testkit.DB(t)
	a := testkit.NewAPI(t, pool, "")
	admin := testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))
	n := 0
	set := func(active bool) {
		t.Helper()
		n++
		resp := a.Send(t, http.MethodPut, "/tenants/tenant-a/uac/people/"+testkit.GuestA, "backoffice",
			fmt.Sprintf(`{"access":{"seller":"member","backoffice":"guest"},"storeIds":[],"active":%v}`, active),
			[]string{fmt.Sprintf("Idempotency-Key: uac-signout-%04d", n)}, admin)
		if resp.StatusCode != 200 {
			t.Fatalf("active %v: %d %s", active, resp.StatusCode, code(t, resp))
		}
	}
	me := func(app string, c *http.Cookie) int {
		return a.Request(t, http.MethodGet, "/me", app, c).StatusCode
	}
	set(true)
	seller := testkit.Session(a.SignIn(t, testkit.GuestA, "seller"))
	office := testkit.Session(a.SignIn(t, testkit.GuestA, "backoffice"))
	if s, o := me("seller", seller), me("backoffice", office); s != 200 || o != 200 {
		t.Fatalf("signed in: %d %d", s, o)
	}
	set(false)
	if s, o := me("seller", seller), me("backoffice", office); s != 401 || o != 401 {
		t.Errorf("turned off: %d %d, want 401 in both apps", s, o)
	}
	if s := me("backoffice", admin); s != 200 {
		t.Errorf("the admin who did it: %d", s)
	}
	set(true)
	seller = testkit.Session(a.SignIn(t, testkit.GuestA, "seller"))
	if s := me("seller", seller); s != 200 {
		t.Errorf("turned on again: %d", s)
	}
	execT(t, pool, `INSERT INTO user_tenant_assignments (user_id, tenant_id) SELECT $1, id FROM tenants WHERE slug = 'tenant-b'`, testkit.GuestA)
	set(false)
	if s := me("seller", seller); s != 200 {
		t.Errorf("active in another business: %d", s)
	}
}

// TestUacSessions: an admin sees where someone is signed in and ends one session, leaving the
// others; a guest sees none of it, and an admin cannot end the owner's.
func TestUacSessions(t *testing.T) {
	pool := testkit.DB(t)
	if _, err := pool.Exec(context.Background(), `UPDATE tenants SET owner_id = $1 WHERE slug = 'tenant-a'`, testkit.DriverA); err != nil {
		t.Fatal(err)
	}
	a := testkit.NewAPI(t, pool, "")
	admin := testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))
	guest := testkit.Session(a.SignIn(t, testkit.GuestA, "backoffice"))
	phone := testkit.Session(a.SignIn(t, testkit.SellerA, "seller"))
	laptop := testkit.Session(a.SignIn(t, testkit.SellerA, "seller"))
	list := func(who *http.Cookie, user string) (int, []contract.UacSession) {
		resp := a.Request(t, http.MethodGet, "/tenants/tenant-a/uac/people/"+user+"/sessions", "backoffice", who)
		defer resp.Body.Close()
		var out struct{ Sessions []contract.UacSession }
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out.Sessions
	}
	end := func(user, id string) (int, string) {
		resp := a.Send(t, http.MethodDelete, "/tenants/tenant-a/uac/people/"+user+"/sessions/"+id, "backoffice", "", nil, admin)
		return resp.StatusCode, code(t, resp)
	}

	if s, _ := list(guest, testkit.SellerA); s != 403 {
		t.Errorf("a guest: %d", s)
	}
	s, sessions := list(admin, testkit.SellerA)
	if s != 200 || len(sessions) != 2 || sessions[0].App != "seller" || sessions[0].Current {
		t.Fatalf("list: %d %+v", s, sessions)
	}
	if _, mine := list(admin, testkit.AdminA); len(mine) != 1 || !mine[0].Current {
		t.Errorf("the caller's own: %+v", mine)
	}

	if s, c := end(testkit.SellerA, sessions[0].ID); s != 204 {
		t.Fatalf("end: %d %s", s, c)
	}
	still := 0
	for _, c := range []*http.Cookie{phone, laptop} {
		if a.Request(t, http.MethodGet, "/me", "seller", c).StatusCode == 200 {
			still++
		}
	}
	if still != 1 {
		t.Errorf("signed in after ending one of two: %d", still)
	}
	if s, c := end(testkit.SellerA, sessions[0].ID); s != 404 || c != "session_not_found" {
		t.Errorf("ended twice: %d %s", s, c)
	}
	if s, c := end(testkit.SellerB, sessions[1].ID); s != 404 {
		t.Errorf("another tenant's person: %d %s", s, c)
	}

	a.SignIn(t, testkit.DriverA, "seller")
	_, theirs := list(admin, testkit.DriverA)
	if len(theirs) != 1 {
		t.Fatalf("the owner's: %+v", theirs)
	}
	if s, c := end(testkit.DriverA, theirs[0].ID); s != 422 || c != "owner_kept" {
		t.Errorf("an admin ending the owner's: %d %s", s, c)
	}
}

// TestUacOtherTenant: an admin reaches nobody outside their tenant, on any write about a person.
func TestUacOtherTenant(t *testing.T) {
	pool := testkit.DB(t)
	a := testkit.NewAPI(t, pool, "")
	admin := testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))
	writes := []struct{ method, path, body string }{
		{http.MethodPut, "/uac/people/" + testkit.SellerB, `{"access":{"seller":"","backoffice":""},"storeIds":[],"active":false}`},
		{http.MethodPut, "/uac/people/" + testkit.SellerB + "/details", `{"fullName":"X","phone":""}`},
		{http.MethodPost, "/uac/people/" + testkit.SellerB + "/logout", ""},
		{http.MethodPut, "/pay/staff/" + testkit.SellerB + "/claim-types", `{"claimTypeIds":[]}`},
		{http.MethodPut, "/pay/staff/" + testkit.SellerB + "/commission-type", `{"commissionTypeId":null}`},
	}
	for i, w := range writes {
		resp := a.Send(t, w.method, "/tenants/tenant-a"+w.path, "backoffice", w.body,
			[]string{fmt.Sprintf("Idempotency-Key: uac-other-%04d", i)}, admin)
		if s, c := resp.StatusCode, code(t, resp); s != 404 {
			t.Errorf("%s %s: %d %s", w.method, w.path, s, c)
		}
	}
	seller := testkit.Session(a.SignIn(t, testkit.SellerB, "seller"))
	if s := a.Request(t, http.MethodGet, "/me", "seller", seller).StatusCode; s != 200 {
		t.Errorf("Seller B was signed out: %d", s)
	}
}

// TestUacBankOnOnePerson: the bank comes with one person, never with the list.
func TestUacBankOnOnePerson(t *testing.T) {
	pool := testkit.DB(t)
	if _, err := pool.Exec(context.Background(), `INSERT INTO payroll_user_info (tenant_id, user_id, bank_name)
		SELECT id, $1, 'BCA' FROM tenants WHERE slug = 'tenant-a'
		ON CONFLICT (tenant_id, user_id) DO UPDATE SET bank_name = 'BCA'`, testkit.SellerA); err != nil {
		t.Fatal(err)
	}
	a := testkit.NewAPI(t, pool, "")
	admin := testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))
	var one contract.UacPerson
	_ = json.NewDecoder(a.Request(t, http.MethodGet, "/tenants/tenant-a/uac/people/"+testkit.SellerA, "backoffice", admin).Body).Decode(&one)
	if one.Bank == nil || one.Bank.Name != "BCA" {
		t.Errorf("one person: %+v", one.Bank)
	}
	var list contract.UacOutput
	_ = json.NewDecoder(a.Request(t, http.MethodGet, "/tenants/tenant-a/uac", "backoffice", admin).Body).Decode(&list.Body)
	for _, p := range list.Body.People {
		if p.Bank != nil {
			t.Errorf("the list shows %s's bank", p.Name)
		}
	}
}
