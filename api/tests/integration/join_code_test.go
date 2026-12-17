//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// TestJoinCode: someone new signs in to an empty account, sees a code and nothing else; an admin
// types the code in UAC, sees who it is, and lets them in with seller access (task 111).
func TestJoinCode(t *testing.T) {
	pool := testkit.DB(t)
	ctx := context.Background()
	const newcomer = "00000000-0000-0000-0009-00000000000a"
	for _, sql := range []string{
		`INSERT INTO auth.users (id, email) VALUES ($1::uuid, $1::text || '@new.test')`,
		`INSERT INTO users (id, email, full_name, role, status) VALUES ($1::uuid, $1::text || '@new.test', 'New', 'USER', 'pending')`,
	} {
		if _, err := pool.Exec(ctx, sql, newcomer); err != nil {
			t.Fatal(err)
		}
	}
	a := testkit.NewAPI(t, pool, "")
	admin := testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))
	newSeller := testkit.Session(a.SignIn(t, newcomer, "seller"))
	n := 0
	send := func(who *http.Cookie, method, path, app, body string) (int, string) {
		n++
		resp := a.Send(t, method, path, app, body, []string{fmt.Sprintf("Idempotency-Key: join-test-%04d", n)}, who)
		return resp.StatusCode, code(t, resp)
	}
	me := func(who *http.Cookie, app string) contract.Me {
		resp := a.Request(t, http.MethodGet, "/me", app, who)
		var m contract.Me
		_ = json.NewDecoder(resp.Body).Decode(&m)
		if resp.StatusCode != 200 {
			t.Fatalf("/me: %d", resp.StatusCode)
		}
		return m
	}
	joinCode := func() contract.JoinCode {
		resp := a.Request(t, http.MethodGet, "/join-code", "seller", newSeller)
		var c contract.JoinCode
		_ = json.NewDecoder(resp.Body).Decode(&c)
		if resp.StatusCode != 200 {
			t.Fatalf("/join-code: %d", resp.StatusCode)
		}
		return c
	}

	// Signed in, but in nothing: /me says so, every tenant route refuses, the session stays.
	if m := me(newSeller, "seller"); len(m.Tenants) != 0 || m.Shut != "join" {
		t.Fatalf("empty account: %+v", m)
	}
	if s, _ := send(newSeller, http.MethodGet, "/tenants/tenant-a/weather", "seller", ""); s != 403 {
		t.Errorf("a newcomer on a tenant route: %d", s)
	}
	c := joinCode()
	if len(c.Code) != 6 || joinCode().Code != c.Code {
		t.Fatalf("code %q changed or wrong", c.Code)
	}

	// The admin finds them by the code; a code no one shows is not found.
	other := "000000"
	if c.Code == other {
		other = "000001"
	}
	if s, c := send(admin, http.MethodPost, "/tenants/tenant-a/uac/people/find", "backoffice", `{"code":"`+other+`"}`); s != 404 || c != "code_not_found" {
		t.Errorf("unknown code: %d %s", s, c)
	}
	resp := a.Send(t, http.MethodPost, "/tenants/tenant-a/uac/people/find", "backoffice", `{"code":"`+c.Code+`"}`, []string{"Idempotency-Key: join-find"}, admin)
	var found contract.JoinPerson
	_ = json.NewDecoder(resp.Body).Decode(&found)
	if resp.StatusCode != 200 || found.ID != newcomer {
		t.Fatalf("find: %d %+v", resp.StatusCode, found)
	}

	// Let in as a seller: a member, active, in v1 too; the code then finds a member.
	body := `{"code":"` + c.Code + `","access":{"seller":"member","backoffice":""},"storeIds":[],"active":true}`
	if s, c := send(admin, http.MethodPost, "/tenants/tenant-a/uac/people", "backoffice", body); s != 200 {
		t.Fatalf("add: %d %s", s, c)
	}
	if s, c := send(admin, http.MethodPost, "/tenants/tenant-a/uac/people", "backoffice", body); s != 409 || c != "already_member" {
		t.Errorf("add twice: %d %s", s, c)
	}
	var status string
	_ = pool.QueryRow(ctx, `SELECT status FROM users WHERE id = $1`, newcomer).Scan(&status)
	if status != "active" {
		t.Errorf("status %q, want active", status)
	}
	if m := me(newSeller, "seller"); len(m.Tenants) != 1 || m.Tenants[0].Access.Seller != "member" || m.Shut != "" {
		t.Errorf("after add: %+v", m)
	}
	if s, c := send(newSeller, http.MethodGet, "/tenants/tenant-a/weather", "seller", ""); s == 403 {
		t.Errorf("a new member still refused on a tenant route: %s", c)
	}

	// In the seller app but not the backoffice: signed in, told why, nothing else.
	office := testkit.Session(a.SignIn(t, newcomer, "backoffice"))
	if m := me(office, "backoffice"); m.Shut != "app" {
		t.Errorf("seller in backoffice: shut %q", m.Shut)
	}
}
