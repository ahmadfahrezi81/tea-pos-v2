//go:build integration

package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

// TestTasks: the backoffice makes tasks; each app lists the ones due today for the caller; a
// person ticks theirs, a store's is ticked by whoever works there; a one-off carries until ticked.
func TestTasks(t *testing.T) {
	pool := testkit.DB(t)
	a := testkit.NewAPI(t, pool, "")
	grantArea(t, pool, testkit.AdminA, "tasks", "admin")
	grantArea(t, pool, testkit.GuestA, "tasks", "guest")
	admin := testkit.Session(a.SignIn(t, testkit.AdminA, "backoffice"))
	guest := testkit.Session(a.SignIn(t, testkit.GuestA, "backoffice"))
	seller := testkit.Session(a.SignIn(t, testkit.SellerA, "seller"))
	n := 0
	send := func(who *http.Cookie, app, method, path, body string, out any) (int, string) {
		n++
		resp := a.Send(t, method, "/tenants/tenant-a/tasks"+path, app, body,
			[]string{fmt.Sprintf("Idempotency-Key: tasks-%04d", n)}, who)
		defer resp.Body.Close()
		var e struct{ Code string }
		if out != nil && resp.StatusCode < 300 {
			_ = json.NewDecoder(resp.Body).Decode(out)
		} else {
			_ = json.NewDecoder(resp.Body).Decode(&e)
		}
		return resp.StatusCode, e.Code
	}
	now := time.Now().In(domain.WIB)
	today, yesterday := now.Format(time.DateOnly), now.AddDate(0, 0, -1).Format(time.DateOnly)
	tomorrow := now.AddDate(0, 0, 1).Format(time.DateOnly)
	todayBit, otherBit := 1<<(int(now.Weekday()+6)%7), 1<<(int(now.Weekday()+7)%7)
	add := func(body string) contract.Task {
		t.Helper()
		var out contract.Task
		if s, c := send(admin, "backoffice", http.MethodPost, "", body, &out); s != 200 {
			t.Fatalf("add %s: %d %s", body, s, c)
		}
		return out
	}

	if _, err := pool.Exec(t.Context(), `INSERT INTO stores (id, tenant_id, name, status)
		VALUES ('00000000-0000-0000-0012-0000000000de', '00000000-0000-0000-0000-00000000000a', 'A Demo', 'fake')`); err != nil {
		t.Fatal(err)
	}
	mine := add(`{"title":" Cook 40 L ","details":" 2 pots ","assigneeId":"` + testkit.SellerA + `","repeat":"daily","startsOn":"` + today + `","at":"07:00"}`)
	central := add(`{"title":"Clean store","storeId":"` + storeACentral + `","repeat":"weekly","weekdays":` + fmt.Sprint(todayBit) + `,"startsOn":"` + yesterday + `"}`)
	every := add(`{"title":"Open store","everyStore":true,"repeat":"daily","startsOn":"` + today + `"}`)
	carried := add(`{"title":"Fix freezer","assigneeId":"` + testkit.SellerA + `","repeat":"none","startsOn":"` + yesterday + `"}`)
	adminOnly := add(`{"title":"Approve salary","assigneeId":"` + testkit.AdminA + `","repeat":"daily","startsOn":"` + today + `"}`)
	add(`{"title":"Not today","storeId":"` + storeACentral + `","repeat":"weekly","weekdays":` + fmt.Sprint(otherBit) + `,"startsOn":"` + yesterday + `"}`)
	if mine.Title != "Cook 40 L" || mine.At != "07:00" || mine.Details != "2 pots" || mine.AssigneeName != "Seller A" {
		t.Errorf("as saved: %+v", mine)
	}

	for _, bad := range []string{
		`{"title":"Nobody","repeat":"daily","startsOn":"` + today + `"}`,
		`{"title":"No day","everyStore":true,"repeat":"weekly","startsOn":"` + today + `"}`,
		`{"title":"Both","everyStore":true,"storeId":"` + storeACentral + `","repeat":"daily","startsOn":"` + today + `"}`,
		`{"title":"Person and store","assigneeId":"` + testkit.SellerA + `","storeId":"` + storeACentral + `","repeat":"daily","startsOn":"` + today + `"}`,
		`{"title":"Elsewhere","assigneeId":"` + testkit.SellerB + `","repeat":"daily","startsOn":"` + today + `"}`,
		`{"title":"   ","everyStore":true,"repeat":"daily","startsOn":"` + today + `"}`,
	} {
		if s, c := send(admin, "backoffice", http.MethodPost, "", bad, nil); s != 400 || c != "bad_task" {
			t.Errorf("%s: %d %s", bad, s, c)
		}
	}
	if s, _ := send(guest, "backoffice", http.MethodPost, "", `{"title":"x","everyStore":true,"repeat":"daily","startsOn":"`+today+`"}`, nil); s != 403 {
		t.Errorf("a guest making one: %d", s)
	}

	due := func(who *http.Cookie, app, query string) []contract.DueTask {
		t.Helper()
		var out struct{ Tasks []contract.DueTask }
		if s, c := send(who, app, http.MethodGet, query, "", &out); s != 200 {
			t.Fatalf("list %s: %d %s", query, s, c)
		}
		return out.Tasks
	}
	key := func(ts []contract.DueTask) map[string]*contract.TaskTick {
		m := map[string]*contract.TaskTick{}
		for _, x := range ts {
			m[x.Title+"@"+x.StoreName] = x.Tick
		}
		return m
	}

	// Seller A: theirs, and Central's and North's (works at both); never the admin's, nor the other weekday.
	got := key(due(seller, "seller", ""))
	for _, want := range []string{"Cook 40 L@", "Clean store@A Central", "Open store@A Central", "Open store@A North", "Fix freezer@"} {
		if _, ok := got[want]; !ok {
			t.Errorf("seller's list lacks %s: %v", want, got)
		}
	}
	if len(got) != 5 {
		t.Errorf("seller's list: %v", got)
	}
	if s, _ := send(seller, "seller", http.MethodGet, "?view=everyone", "", nil); s != 403 {
		t.Errorf("everyone from the seller app: %d", s)
	}
	// Everyone: every store's on each open store, never a closed or demo one.
	everyone := key(due(guest, "backoffice", "?view=everyone"))
	_, closed := everyone["Open store@A Closed"]
	_, demo := everyone["Open store@A Demo"]
	if closed || demo || len(everyone) != 6 {
		t.Errorf("everyone: %v", everyone)
	}

	// Ticks: a store's needs a store the task is on, and someone who works there.
	if s, c := send(seller, "seller", http.MethodPost, "/"+central.ID+"/ticks", `{"storeId":"`+storeANorth+`"}`, nil); s != 422 || c != "task_not_due" {
		t.Errorf("Central's task on North's list: %d %s", s, c)
	}
	if s, _ := send(seller, "seller", http.MethodPost, "/"+adminOnly.ID+"/ticks", `{}`, nil); s != 403 {
		t.Errorf("ticking someone else's: %d", s)
	}
	var tick struct{ ID string }
	if s, c := send(seller, "seller", http.MethodPost, "/"+every.ID+"/ticks", `{"storeId":"`+storeACentral+`"}`, &tick); s != 200 {
		t.Fatalf("tick: %d %s", s, c)
	}
	var again struct{ ID string }
	if s, _ := send(seller, "seller", http.MethodPost, "/"+every.ID+"/ticks", `{"storeId":"`+storeACentral+`"}`, &again); s != 200 || again.ID != tick.ID {
		t.Errorf("ticking again keeps the first: %d %s %s", s, again.ID, tick.ID)
	}
	if s, c := send(seller, "seller", http.MethodPost, "/"+carried.ID+"/ticks", `{}`, nil); s != 200 {
		t.Errorf("the carried one-off: %d %s", s, c)
	}
	got = key(due(seller, "seller", ""))
	if x := got["Open store@A Central"]; x == nil || x.DoneBy != "Seller A" {
		t.Errorf("Central ticked: %+v", x)
	}
	if got["Open store@A North"] != nil {
		t.Error("North's list ticked too")
	}
	if _, ok := key(due(seller, "seller", "?date="+tomorrow))["Fix freezer@"]; ok {
		t.Error("a ticked one-off still due tomorrow")
	}

	// The calendar: people's tasks per day; a one-off on its day and today, never ahead.
	var days struct{ Days []contract.TaskDay }
	if s, c := send(guest, "backoffice", http.MethodGet, "/days?from="+yesterday+"&to="+tomorrow, "", &days); s != 200 {
		t.Fatalf("days: %d %s", s, c)
	}
	want := []contract.TaskDay{{Date: yesterday, Due: 1}, {Date: today, Due: 3, Done: 1}, {Date: tomorrow, Due: 2}}
	if fmt.Sprint(days.Days) != fmt.Sprint(want) {
		t.Errorf("days: %+v, want %+v", days.Days, want)
	}
	if s, c := send(guest, "backoffice", http.MethodGet, "/days?from="+tomorrow+"&to="+yesterday, "", nil); s != 400 || c != "bad_days" {
		t.Errorf("days backwards: %d %s", s, c)
	}

	// Undo, then delete.
	if s, _ := send(seller, "seller", http.MethodDelete, "/"+every.ID+"/ticks/"+tick.ID, "", nil); s != 204 {
		t.Errorf("untick: %d", s)
	}
	if key(due(seller, "seller", ""))["Open store@A Central"] != nil {
		t.Error("still ticked")
	}
	if s, _ := send(guest, "backoffice", http.MethodDelete, "/"+central.ID, "", nil); s != 403 {
		t.Errorf("a guest deleting: %d", s)
	}
	if s, _ := send(admin, "backoffice", http.MethodDelete, "/"+central.ID, "", nil); s != 204 {
		t.Errorf("delete: %d", s)
	}
	if _, ok := key(due(seller, "seller", ""))["Clean store@A Central"]; ok {
		t.Error("a deleted task still listed")
	}
	var deleted bool
	if err := pool.QueryRow(t.Context(), `SELECT deleted_at IS NOT NULL FROM tasks WHERE id = $1`, central.ID).Scan(&deleted); err != nil || !deleted {
		t.Errorf("soft delete: %v %v", deleted, err)
	}
}
