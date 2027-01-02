//go:build integration

package integration

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/jobs"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/supply"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/tests/testkit"
)

type scheduleKit struct {
	supplyKit
	worker jobs.Messages
}

func newSchedules(t *testing.T) scheduleKit {
	k := newSupply(t)
	q := store.New(k.pool)
	return scheduleKit{k, jobs.Messages{Queries: q, Market: supply.Market{Queries: q}, Events: chatevent.Poster{Pool: k.pool}}}
}

func (k scheduleKit) run(when string) {
	k.t.Helper()
	if err := k.worker.Run(k.t.Context(), clockAt(when)); err != nil {
		k.t.Fatal(err)
	}
}

// runs are a business's of one message: how many, and the newest.
func (k scheduleKit) runs(tenant, schedule string) []store.ScheduleRun {
	k.t.Helper()
	got, err := store.New(k.pool).ListScheduleRuns(k.t.Context(), store.ListScheduleRunsParams{Schedule: schedule, TenantID: uuid(k.t, tenant)})
	if err != nil {
		k.t.Fatal(err)
	}
	return got
}

// set is a change made long before the test's days.
func (k scheduleKit) set(tenant, schedule string, on bool, minute int) {
	k.t.Helper()
	k.exec(`INSERT INTO schedule_settings (tenant_id, schedule, is_on, from_minute, until_minute, every_minutes, updated_by, updated_at)
		VALUES ($1, $2, $3, $4, $4, 0, $5, '2026-01-01') ON CONFLICT (tenant_id, schedule) DO UPDATE SET is_on = excluded.is_on, from_minute = excluded.from_minute, until_minute = excluded.until_minute`,
		tenant, schedule, on, minute, testkit.AdminA)
}

const dayRecaps = `SELECT count(*) FROM chat_messages WHERE event_type = 'day_summary'`

// TestMessagesRun: each message at its time, once, by each business's own settings.
func TestMessagesRun(t *testing.T) {
	k := newSchedules(t)
	oneDay(t, k.pool) // 1 Oct: two stores of A, one of B
	giveChat(t, k.pool, testkit.SellerA, "member")

	k.run("2026-10-01 23:29")
	if got := k.runs(tenantA, domain.DaySummaryMessage); len(got) != 0 {
		t.Fatalf("before its time: %+v", got)
	}
	k.run("2026-10-02 00:10") // the worker was down at 23:30: still the 1st's
	k.run("2026-10-02 00:15")
	got := k.runs(tenantA, domain.DaySummaryMessage)
	slices.Sort(got[0].Names)
	if len(got) != 1 || !got[0].Ok || got[0].Sent != 2 || !slices.Equal(got[0].Names, []string{"A Central", "A North"}) || !got[0].DueAt.Time.Equal(clockAt("2026-10-01 23:30")) {
		t.Errorf("A's: %+v", got)
	}
	if n := count(t, k.pool, dayRecaps); n != 3 {
		t.Errorf("sent %d, want 3: A's two and B's one", n)
	}
	if got := k.runs(supplyTenantB, domain.DaySummaryMessage); len(got) != 1 || !got[0].Ok || !slices.Equal(got[0].Names, []string{"B Central"}) {
		t.Errorf("B's: %+v", got)
	}

	// A off, B at 21:00.
	k.set(tenantA, domain.DaySummaryMessage, false, 1410)
	k.set(supplyTenantB, domain.DaySummaryMessage, true, 21*60)
	k.run("2026-10-02 21:05")
	k.run("2026-10-02 23:35")
	if a, b := k.runs(tenantA, domain.DaySummaryMessage), k.runs(supplyTenantB, domain.DaySummaryMessage); len(a) != 1 || len(b) != 2 || !b[0].Ok || b[0].Sent != 0 || !b[0].DueAt.Time.Equal(clockAt("2026-10-02 21:00")) {
		t.Errorf("off and moved: A %d runs, B %+v", len(a), b)
	}
	if got := k.runs(tenantA, domain.SupplyLowMessage); len(got) != 1 {
		t.Errorf("another message stopped too: %+v", got)
	}
}

// TestMessagesFail: tried again 3 times in all, one business never stopping another; then it works.
func TestMessagesFail(t *testing.T) {
	k := newSchedules(t)
	oneDay(t, k.pool)
	giveChat(t, k.pool, testkit.SellerA, "member")
	break_, mend := `ALTER TABLE chat_messages ADD CONSTRAINT broken CHECK (tenant_id <> '`+tenantA+`') NOT VALID`, `ALTER TABLE chat_messages DROP CONSTRAINT broken`

	k.exec(break_)
	k.run("2026-10-01 23:30")
	if a, b := k.runs(tenantA, domain.DaySummaryMessage), k.runs(supplyTenantB, domain.DaySummaryMessage); len(a) != 1 || a[0].Ok || !a[0].FinishedAt.Valid || len(b) != 1 || !b[0].Ok {
		t.Fatalf("A %+v, B %+v", a, b)
	}
	k.exec(mend)
	k.run("2026-10-01 23:35")
	if got := k.runs(tenantA, domain.DaySummaryMessage); len(got) != 1 || !got[0].Ok || got[0].Tries != 2 || got[0].Sent != 2 {
		t.Errorf("after it was mended: %+v", got)
	}

	k.exec(`DELETE FROM schedule_runs`)
	k.exec(`DELETE FROM chat_messages`)
	k.exec(break_)
	for _, when := range []string{"23:30", "23:35", "23:40"} {
		k.run("2026-10-01 " + when)
	}
	k.exec(mend)
	k.run("2026-10-01 23:45")
	if got := k.runs(tenantA, domain.DaySummaryMessage); len(got) != 1 || got[0].Ok || got[0].Tries != 3 {
		t.Errorf("a fourth try: %+v", got)
	}
}

// TestSchedules: everyone in the Office sees them, an admin changes a message, for their business only.
func TestSchedules(t *testing.T) {
	k := newSchedules(t)
	guest, seller := k.as(testkit.GuestA, "backoffice"), k.as(testkit.SellerA, "seller")
	admin := k.as(testkit.AdminA, "backoffice")
	var list contract.SchedulesOutput
	guest.must(http.MethodGet, "/schedules", "", &list.Body)
	var ids []string
	for _, s := range list.Body.Schedules {
		ids = append(ids, s.ID)
		if !s.On || s.Next == "" || s.System != (s.Earliest == "") {
			t.Errorf("%+v", s)
		}
	}
	if want := []string{"day_summary", "pay_total", "supply_warning", "supply_low", "supply_reminder", "balance_reminder", "push_reminder", "weather", "cleanup", "developer", "release"}; !slices.Equal(ids, want) {
		t.Errorf("%v, want %v", ids, want)
	}

	// What a change sends, with its last time in this business only.
	k.exec(`INSERT INTO chat_channels (tenant_id, kind) VALUES ($1, 'general'), ($2, 'general') ON CONFLICT DO NOTHING`, tenantA, supplyTenantB)
	k.exec(`INSERT INTO chat_messages (tenant_id, channel_id, author_type, event_type, created_at)
		SELECT c.tenant_id, c.id, 'system', e.type, e.at::timestamptz FROM chat_channels c JOIN (VALUES
			($1::uuid, 'payout_paid', '2026-10-01T01:00:00Z'), ($1, 'payout_paid', '2026-10-02T01:00:00Z'), ($2, 'day_fixed', '2026-10-03T01:00:00Z')
		) e (tenant, type, at) ON e.tenant = c.tenant_id WHERE c.kind = 'general'`, tenantA, supplyTenantB)
	guest.must(http.MethodGet, "/schedules", "", &list.Body)
	if got, want := list.Body.Triggers, []contract.Trigger{{ID: "payout_paid", Last: "2026-10-02T01:00:00Z"}, {ID: "day_fixed"}, {ID: "weather_line"}, {ID: "dev_join"}}; !slices.Equal(got, want) {
		t.Errorf("triggers %+v, want %+v", got, want)
	}

	low := `{"on":true,"from":"09:00","until":"18:00","every":180}`
	guest.refused("not_allowed", http.MethodPut, "/schedules/supply_low", low)
	seller.refused("not_allowed", http.MethodGet, "/schedules", "")
	admin.refused("schedule_times", http.MethodPut, "/schedules/day_summary", `{"on":true,"from":"12:00","until":"12:00","every":0}`)
	admin.refused("bad_request", http.MethodPut, "/schedules/supply_low", `{"on":true,"from":"09:10","until":"18:00","every":180}`)
	admin.refused("schedule_not_found", http.MethodPut, "/schedules/weather", low)
	admin.refused("schedule_not_found", http.MethodGet, "/schedules/backup", "") // production's

	var one contract.ScheduleOutput
	admin.must(http.MethodPut, "/schedules/supply_low", low, &one.Body)
	if s := one.Body; !s.On || s.From != "09:00" || s.Until != "18:00" || s.Every != 180 || s.Next == "" {
		t.Errorf("moved: %+v", s)
	}
	one = contract.ScheduleOutput{}
	admin.must(http.MethodPut, "/schedules/supply_low", `{"on":false,"from":"09:00","until":"18:00","every":180}`, &one.Body)
	if s := one.Body; s.On || s.Next != "" || s.From != "09:00" {
		t.Errorf("off: %+v", s)
	}
	if n := count(t, k.pool, `SELECT count(*) FROM schedule_settings WHERE tenant_id <> $1`, tenantA); n != 0 {
		t.Error("another business was changed")
	}

	k.run("2026-10-16 08:00")
	one = contract.ScheduleOutput{}
	guest.must(http.MethodGet, "/schedules/supply_warning", "", &one.Body)
	if s := one.Body; len(s.Runs) != 1 || s.Runs[0].State != "ok" || s.Runs[0].Sent != 0 || s.Runs[0].Ms == nil || s.Last == nil || s.Last.ID != s.Runs[0].ID {
		t.Errorf("its run: %+v", s)
	}
}

// TestSystemRuns: the worker writes down the system's runs, and only those shown.
func TestSystemRuns(t *testing.T) {
	pool := testkit.DB(t)
	ctx := context.Background()
	worker, err := jobs.NewWorker(pool, jobs.Deps{Queries: store.New(pool)}, "staging", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := worker.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = worker.Stop(ctx) }()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := jobs.Insert(ctx, worker, tx, jobs.MoveDeveloperArgs{}); err != nil {
		t.Fatal(err)
	}
	if err := jobs.Insert(ctx, worker, tx, jobs.CleanupArgs{}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	for range 100 {
		if count(t, pool, `SELECT count(*) FROM river.river_job WHERE state = 'completed'`) == 2 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if all, ok := count(t, pool, `SELECT count(*) FROM schedule_runs`), count(t, pool, `SELECT count(*) FROM schedule_runs WHERE schedule = 'cleanup' AND ok AND tenant_id IS NULL`); all != 1 || ok != 1 {
		t.Errorf("%d runs, %d of the cleanup, want 1 and 1", all, ok)
	}
}
