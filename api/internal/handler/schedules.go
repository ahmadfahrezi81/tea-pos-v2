package handler

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/httpx"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/idem"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/jobs"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

var (
	errScheduleNotFound = httpx.NotFound("schedule_not_found", "No such schedule, or it is not one you can change")
	errScheduleTimes    = httpx.New(http.StatusBadRequest, "schedule_times", "Those times are outside what this message allows")
)

// registerSchedules: what the app does by itself, seen by everyone in the Office; an admin changes
// the messages sent at a time (task 173).
func registerSchedules(api huma.API, d Deps) {
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: "/tenants/{tenant}/schedules" + path, Summary: summary, Tags: []string{"schedules"}}
	}
	read := auth.App("backoffice", auth.Guest).InTenant()

	route(api, op("listSchedules", http.MethodGet, "", "What the app does by itself, and when"), read,
		func(ctx context.Context, _ *contract.TenantInput) (*contract.SchedulesOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			out := &contract.SchedulesOutput{}
			list, err := schedules(ctx, d, d.Queries, caller.TenantID)
			if err != nil {
				return nil, err
			}
			out.Body.Schedules = list
			out.Body.Triggers, err = triggers(ctx, d.Queries, caller.TenantID)
			return out, err
		})

	route(api, op("getSchedule", http.MethodGet, "/{id}", "One schedule and its last runs"), read,
		func(ctx context.Context, in *contract.ScheduleInput) (*contract.ScheduleOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			return schedule(ctx, d, d.Queries, caller.TenantID, in.ID)
		})

	route(api, op("updateSchedule", http.MethodPut, "/{id}", "Turn a message on or off, or move it"), auth.App("backoffice", auth.Admin).InTenant().Idempotent(),
		func(ctx context.Context, in *contract.UpdateScheduleInput) (*contract.ScheduleOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			q := idem.Queries(ctx, d.Queries)
			m, ok := domain.FindMessageSchedule(in.ID)
			if !ok {
				return nil, errScheduleNotFound
			}
			t, ok := m.Moved(minutes(in.Body.From), minutes(in.Body.Until), in.Body.Every)
			if !ok {
				return nil, errScheduleTimes
			}
			if err := q.SaveScheduleSettings(ctx, store.SaveScheduleSettingsParams{
				TenantID: caller.TenantID, Schedule: m.ID, IsOn: in.Body.On, UpdatedBy: caller.UserID,
				FromMinute: int16(t.From), UntilMinute: int16(t.Until), EveryMinutes: int16(t.Every),
			}); err != nil {
				return nil, err
			}
			if err := logActivity(ctx, q, caller, pgtype.UUID{}, "schedule_changed", caller.TenantID, "schedule_settings", map[string]any{
				"schedule": m.ID, "on": in.Body.On, "from": clock(t.From), "until": clock(t.Until), "every": t.Every,
			}); err != nil {
				return nil, err
			}
			return schedule(ctx, d, q, caller.TenantID, m.ID)
		})
}

// minutes of "08:30" from midnight; the contract has checked its shape.
func minutes(s string) int {
	var h, m int
	_, _ = fmt.Sscanf(s, "%d:%d", &h, &m)
	return h*60 + m
}

func clock(m int) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }

// schedules are a business's messages, then the system's, each with its newest run.
func schedules(ctx context.Context, d Deps, q *store.Queries, tenant pgtype.UUID) ([]contract.Schedule, error) {
	rows, err := q.TenantScheduleSettings(ctx, tenant)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	out := []contract.Schedule{}
	ids := []string{}
	add := func(id string, on bool, t domain.Timing) *contract.Schedule {
		s := contract.Schedule{ID: id, On: on, From: clock(t.From), Until: clock(t.Until), Every: t.Every, Days: make([]int, len(t.Days))}
		for i, day := range t.Days {
			s.Days[i] = int(day)
		}
		if on {
			s.Next = t.Next(now).UTC().Format(time.RFC3339)
		}
		out, ids = append(out, s), append(ids, id)
		return &out[len(out)-1]
	}
	for _, m := range domain.MessageSchedules {
		var row store.ScheduleSetting
		if i := slices.IndexFunc(rows, func(r store.ScheduleSetting) bool { return r.Schedule == m.ID }); i >= 0 {
			row = rows[i]
		}
		set := jobs.MessageSetting(m, row)
		s := add(m.ID, set.On, set.Timing)
		s.Earliest, s.Latest = clock(m.Earliest), clock(m.Latest)
	}
	for _, s := range jobs.SystemSchedules(d.Env) {
		add(s.ID, true, s.Timing).System = true
	}
	last, err := q.LastScheduleRuns(ctx, store.LastScheduleRunsParams{Schedules: ids, TenantID: tenant})
	if err != nil {
		return nil, err
	}
	for i := range out {
		if out[i].ID == jobs.BackupSchedule {
			runs, err := backupRuns(ctx, q)
			if err != nil {
				return nil, err
			}
			if len(runs) > 0 {
				out[i].Last = &runs[0]
			}
			continue
		}
		if n := slices.IndexFunc(last, func(r store.ScheduleRun) bool { return r.Schedule == out[i].ID }); n >= 0 {
			run := scheduleRun(last[n])
			out[i].Last = &run
		}
	}
	return out, nil
}

// triggers are the messages something that happens sends, each with its last time.
func triggers(ctx context.Context, q *store.Queries, tenant pgtype.UUID) ([]contract.Trigger, error) {
	last, err := q.LastChatEvents(ctx, store.LastChatEventsParams{Events: chatevent.Triggered, TenantID: tenant})
	if err != nil {
		return nil, err
	}
	out := make([]contract.Trigger, len(chatevent.Triggered))
	for i, id := range chatevent.Triggered {
		out[i].ID = id
		if n := slices.IndexFunc(last, func(r store.LastChatEventsRow) bool { return r.Event == id }); n >= 0 {
			out[i].Last = tsz(last[n].CreatedAt)
		}
	}
	return out, nil
}

func schedule(ctx context.Context, d Deps, q *store.Queries, tenant pgtype.UUID, id string) (*contract.ScheduleOutput, error) {
	list, err := schedules(ctx, d, q, tenant)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(list, func(s contract.Schedule) bool { return s.ID == id })
	if i < 0 {
		return nil, errScheduleNotFound
	}
	out := &contract.ScheduleOutput{}
	out.Body.Schedule = list[i]
	if id == jobs.BackupSchedule {
		out.Body.Runs, err = backupRuns(ctx, q)
		return out, err
	}
	rows, err := q.ListScheduleRuns(ctx, store.ListScheduleRunsParams{Schedule: id, TenantID: tenant})
	if err != nil {
		return nil, err
	}
	out.Body.Runs = make([]contract.ScheduleRun, len(rows))
	for n, r := range rows {
		out.Body.Runs[n] = scheduleRun(r)
	}
	return out, nil
}

// runLost: a run still unfinished after this lost its worker.
const runLost = 10 * time.Minute

func scheduleRun(r store.ScheduleRun) contract.ScheduleRun {
	out := contract.ScheduleRun{ID: r.ID.String(), At: tsz(r.StartedAt), State: "failed", Sent: int(r.Sent), Names: r.Names}
	switch {
	case r.Ok:
		out.State = "ok"
	case !r.FinishedAt.Valid && time.Since(r.StartedAt.Time) < runLost:
		out.State = "running"
	}
	if r.FinishedAt.Valid {
		ms := int(r.FinishedAt.Time.Sub(r.StartedAt.Time).Milliseconds())
		out.Ms = &ms
	}
	return out
}

// backupRuns are the nightly backup's, which writes only when it ended and how.
func backupRuns(ctx context.Context, q *store.Queries) ([]contract.ScheduleRun, error) {
	rows, err := q.ListBackupRuns(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]contract.ScheduleRun, len(rows))
	for i, r := range rows {
		out[i] = contract.ScheduleRun{ID: tsz(r.At), At: tsz(r.At), State: "failed", Names: []string{}}
		if r.Ok {
			out[i].State = "ok"
		}
	}
	return out, nil
}
