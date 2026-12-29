//go:build integration

package integration

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

func setLevel(t *testing.T, pool *pgxpool.Pool, user, app, level string) {
	t.Helper()
	execT(t, pool, `INSERT INTO user_app_access (tenant_id, user_id, app, access) VALUES ($1, $2, $3, $4)
		ON CONFLICT (tenant_id, user_id, app) DO UPDATE SET access = excluded.access`, tenantA, user, app, level)
}

// TestOfficeLevels: a guest looks, a member also does the daily work, an admin also manages (task 147).
// Past the access check a made-up id answers 404 or 422, so only 403 means refused.
func TestOfficeLevels(t *testing.T) {
	pool := testkit.DB(t)
	a := testkit.NewAPI(t, pool, "")
	setLevel(t, pool, testkit.SellerA, "backoffice", "member")
	execT(t, pool, `UPDATE tenants SET owner_id = $1 WHERE id = $2`, testkit.DriverA, tenantA)
	setLevel(t, pool, testkit.DriverA, "backoffice", "admin")
	who := []struct {
		name, user  string
		work, admin bool
	}{
		{"guest", testkit.GuestA, false, false},
		{"member", testkit.SellerA, true, false},
		{"admin", testkit.AdminA, true, true},
		{"owner", testkit.DriverA, true, true},
	}
	const none = "00000000-0000-0000-0000-000000000099"
	look := []string{"/finance", "/tasks/all", "/tasks?view=everyone", "/pay/pending", "/store-settings", "/uac"}
	work := []struct{ method, path, body string }{
		{http.MethodPost, "/finance/entries", `{"kind":"spending","placeId":"` + none + `","amount":1000,"type":"supply"}`},
		{http.MethodPut, "/tasks/" + none, `{"title":"x","everyStore":true,"repeat":"daily","startsOn":"2026-12-09"}`},
		{http.MethodPatch, "/days/" + none, `{"field":"opening","amount":1000,"note":"x"}`},
		{http.MethodDelete, "/orders/" + none, `{"note":"x"}`},
	}
	manage := []struct{ method, path, body string }{
		{http.MethodPut, "/pay/claims/" + none, `{"status":"approved"}`},
		{http.MethodDelete, "/store-settings/" + none, ""},
		{http.MethodPut, "/uac/people/" + none + "/details", `{"fullName":"X","phone":""}`},
	}
	n := 0
	for _, w := range who {
		c := testkit.Session(a.SignIn(t, w.user, "backoffice"))
		refused := func(method, path, body string) bool {
			n++
			resp := a.Send(t, method, "/tenants/tenant-a"+path, "backoffice", body, []string{fmt.Sprintf("Idempotency-Key: levels-%05d", n)}, c)
			resp.Body.Close()
			if resp.StatusCode == 404 && resp.Header.Get("Content-Type") == "" {
				t.Errorf("%s %s: no such route", method, path)
			}
			return resp.StatusCode == 403
		}
		for _, p := range look {
			if refused(http.MethodGet, p, "") {
				t.Errorf("%s may not see %s", w.name, p)
			}
		}
		for _, x := range work {
			if refused(x.method, x.path, x.body) == w.work {
				t.Errorf("%s on %s %s: allowed is not %v", w.name, x.method, x.path, w.work)
			}
		}
		for _, x := range manage {
			if refused(x.method, x.path, x.body) == w.admin {
				t.Errorf("%s on %s %s: allowed is not %v", w.name, x.method, x.path, w.admin)
			}
		}
	}

	// Phones on the old build still read the two old levels, in its words.
	for user, want := range map[string][2]string{
		testkit.GuestA: {"guest", "guest"}, testkit.SellerA: {"member", "admin"}, testkit.AdminA: {"admin", "admin"}, testkit.DriverA: {"admin", "admin"},
	} {
		if m := getMe(t, a, user, "backoffice").Tenants[0].Access; m.Backoffice != want[0] || m.Tasks != want[1] || m.Finance != want[1] {
			t.Errorf("/me: %+v, want %v", m, want)
		}
	}
}

// TestOnlyTheOwnerMakesAdmins: another admin can't make one, change one, or let one in.
func TestOnlyTheOwnerMakesAdmins(t *testing.T) {
	pool := testkit.DB(t)
	a := testkit.NewAPI(t, pool, "")
	execT(t, pool, `UPDATE tenants SET owner_id = $1 WHERE id = $2`, testkit.DriverA, tenantA)
	setLevel(t, pool, testkit.DriverA, "backoffice", "admin")
	setLevel(t, pool, testkit.SellerA, "chat", "admin")
	admin := testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))
	owner := testkit.Session(a.SignIn(t, testkit.DriverA, "backoffice"))
	n := 0
	send := func(who *http.Cookie, method, path, body string) (int, string) {
		n++
		resp := a.Send(t, method, "/tenants/tenant-a/uac/people"+path, "backoffice", body, []string{fmt.Sprintf("Idempotency-Key: admins-%05d", n)}, who)
		return resp.StatusCode, code(t, resp)
	}
	set := func(access string) string { return `{"access":{` + access + `},"storeIds":[],"active":true}` }
	kept := func(what string, s int, c string) {
		t.Helper()
		if s != 422 || c != "admin_kept" {
			t.Errorf("%s: %d %s, want admin_kept", what, s, c)
		}
	}

	s, c := send(admin, http.MethodPut, "/"+testkit.GuestA, set(`"seller":"member","backoffice":"admin"`))
	kept("making an Office admin", s, c)
	s, c = send(admin, http.MethodPut, "/"+testkit.GuestA, set(`"seller":"member","backoffice":"guest","chat":"admin"`))
	kept("making a chat admin", s, c)
	// Seller A runs the chats: an admin, whose page only the owner changes.
	s, c = send(admin, http.MethodPut, "/"+testkit.SellerA, set(`"seller":"member","backoffice":"","chat":"member"`))
	kept("lowering a chat admin", s, c)
	s, c = send(admin, http.MethodPut, "/"+testkit.SellerA, `{"access":{"seller":"","backoffice":""},"storeIds":[],"active":false}`)
	kept("turning one off", s, c)
	s, c = send(admin, http.MethodPut, "/"+testkit.SellerA+"/details", `{"fullName":"X","phone":""}`)
	kept("renaming one", s, c)
	s, c = send(admin, http.MethodPut, "/"+testkit.SellerA+"/push/seller", `{"off":true}`)
	kept("muting one", s, c)
	s, c = send(admin, http.MethodPost, "/"+testkit.SellerA+"/logout", "")
	kept("signing one out", s, c)
	s, c = send(admin, http.MethodDelete, "/"+testkit.SellerA+"/sessions/00000000-0000-0000-0000-000000000099", "")
	kept("ending one's session", s, c)
	if s, c = send(admin, http.MethodPut, "/"+testkit.DriverA+"/details", `{"fullName":"X","phone":""}`); c != "owner_kept" {
		t.Errorf("renaming the owner: %d %s", s, c)
	}
	// Through letting someone in.
	execT(t, pool, `INSERT INTO user_join_codes (user_id, code, expires_at) VALUES ($1, '123456', now() + interval '1 hour')`, testkit.SellerB)
	s, c = send(admin, http.MethodPost, "", `{"code":"123456","access":{"seller":"","backoffice":"admin"},"storeIds":[],"active":true}`)
	kept("letting an admin in", s, c)

	// Themselves: a name and a level as it is, but no way down or up.
	if s, c = send(admin, http.MethodPut, "/"+testkit.AdminA, set(`"seller":"member","backoffice":"admin"`)); s != 200 {
		t.Errorf("an admin saving themselves unchanged: %d %s", s, c)
	}
	s, c = send(admin, http.MethodPut, "/"+testkit.AdminA, set(`"seller":"member","backoffice":"admin","chat":"admin"`))
	kept("an admin taking more", s, c)
	// Anything below admin is theirs to give; an old build still sends the two old levels.
	if s, c = send(admin, http.MethodPut, "/"+testkit.GuestA, set(`"seller":"member","backoffice":"member","chat":"vip","tasks":"","finance":"guest"`)); s != 200 {
		t.Errorf("an admin making a member: %d %s", s, c)
	}
	var old string
	if err := pool.QueryRow(t.Context(), `SELECT string_agg(app || ' ' || access, ',' ORDER BY app) FROM user_app_access WHERE user_id = $1 AND app IN ('tasks', 'finance')`, testkit.GuestA).Scan(&old); err != nil || old != "finance admin,tasks admin" {
		t.Errorf("the old rows follow the Office level: %q %v", old, err)
	}

	for _, body := range []string{set(`"seller":"member","backoffice":"admin","chat":"admin"`), set(`"seller":"member","backoffice":"guest","chat":""`)} {
		if s, c = send(owner, http.MethodPut, "/"+testkit.SellerA, body); s != 200 {
			t.Errorf("the owner making and lowering an admin: %d %s", s, c)
		}
	}
	if s, c = send(owner, http.MethodPost, "", `{"code":"123456","access":{"seller":"","backoffice":"admin"},"storeIds":[],"active":true}`); s != 200 {
		t.Errorf("the owner letting an admin in: %d %s", s, c)
	}
}

// TestOfficeMemberBackfill: a guest who could change Finance or Tasks becomes a member; twice is harmless.
func TestOfficeMemberBackfill(t *testing.T) {
	pool := testkit.DB(t)
	setLevel(t, pool, testkit.GuestA, "finance", "admin")
	setLevel(t, pool, testkit.SellerA, "backoffice", "guest")
	setLevel(t, pool, testkit.SellerA, "tasks", "guest")
	sql, err := os.ReadFile("../../../supabase/migrations/20261224085359_office_member.sql")
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		execT(t, pool, string(sql))
		var got string
		if err := pool.QueryRow(t.Context(), `SELECT string_agg(access, ',' ORDER BY user_id) FROM user_app_access WHERE app = 'backoffice' AND user_id IN ($1, $2)`,
			testkit.SellerA, testkit.GuestA).Scan(&got); err != nil || got != "guest,member" {
			t.Errorf("after the backfill: %q %v", got, err)
		}
	}
}
