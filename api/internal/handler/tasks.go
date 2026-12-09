package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/httpx"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/idem"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/realtime"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

var (
	errTaskNotFound = httpx.NotFound("task_not_found", "No such task")
	errBadTask      = httpx.New(http.StatusBadRequest, "bad_task", "A task needs a title and is for a person, a store or every store; weekly needs a day")
	errTaskNotDue   = httpx.New(http.StatusUnprocessableEntity, "task_not_due", "This task is not on today's list")
	errTickClosed   = httpx.New(http.StatusUnprocessableEntity, "tick_closed", "Only today's ticks can be undone")
	errBadDays      = httpx.New(http.StatusBadRequest, "bad_days", "Pick at most 62 days, from before to")
)

// tasksChanged: a task or a tick changed; the lists refetch.
const tasksChanged = "task"

func registerTasks(api huma.API, d Deps) {
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: "/tenants/{tenant}/tasks" + path, Summary: summary, Tags: []string{"tasks"}}
	}
	// Every app shows its own tasks; only the backoffice makes them, or lists everyone's.
	anyone := auth.SignedIn.InTenant()
	read, write := auth.Area("tasks", auth.Guest), auth.Area("tasks", auth.Admin)

	route(api, op("listDueTasks", http.MethodGet, "", "The tasks due on a day, with that day's ticks"), anyone,
		func(ctx context.Context, in *contract.DueTasksInput) (*contract.DueTasksOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			everyone := in.View == "everyone"
			if everyone && (caller.App != "backoffice" || caller.Areas["tasks"] == auth.None) {
				return nil, errNotAllowed
			}
			day := today()
			if in.Date != "" {
				t, err := time.Parse(time.DateOnly, in.Date)
				if err != nil {
					return nil, errBadTask
				}
				day = t
			}
			rows, err := d.Queries.ListTasksDue(ctx, store.ListTasksDueParams{
				TenantID: caller.TenantID, Day: date(day), Today: date(today()), Everyone: everyone, UserID: caller.UserID,
			})
			if err != nil {
				return nil, err
			}
			out := &contract.DueTasksOutput{}
			out.Body.Date = day.Format(time.DateOnly)
			out.Body.Tasks = make([]contract.DueTask, len(rows))
			for i, r := range rows {
				t := contract.DueTask{Task: task(store.ListTasksRow{
					ID: r.ID, Title: r.Title, Details: r.Details, AssigneeID: r.AssigneeID, AssigneeName: r.AssigneeName,
					AssigneeAvatar: r.AssigneeAvatar, StoreID: r.StoreID, StoreName: r.StoreName, EveryStore: r.EveryStore, At: r.At,
					Repeat: r.Repeat, Weekdays: r.Weekdays, StartsOn: r.StartsOn,
				})}
				if r.TickID.Valid {
					t.Tick = &contract.TaskTick{ID: r.TickID.String(), DoneAt: r.DoneAt.Time.Format(time.RFC3339), DoneBy: r.DoneByName}
				}
				out.Body.Tasks[i] = t
			}
			return out, nil
		})

	route(api, op("listTaskDays", http.MethodGet, "/days", "Per day, people's tasks due and done: the calendar"), read,
		func(ctx context.Context, in *contract.TaskDaysInput) (*contract.TaskDaysOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			from, err1 := time.Parse(time.DateOnly, in.From)
			to, err2 := time.Parse(time.DateOnly, in.To)
			if err1 != nil || err2 != nil || to.Before(from) || to.Sub(from) > 62*24*time.Hour {
				return nil, errBadDays
			}
			rows, err := d.Queries.CountTaskDays(ctx, store.CountTaskDaysParams{
				TenantID: caller.TenantID, FromDay: date(from), ToDay: date(to), Today: date(today()),
			})
			if err != nil {
				return nil, err
			}
			out := &contract.TaskDaysOutput{}
			out.Body.Days = make([]contract.TaskDay, len(rows))
			for i, r := range rows {
				out.Body.Days[i] = contract.TaskDay{Date: r.Day.Time.Format(time.DateOnly), Due: int(r.Due), Done: int(r.Done)}
			}
			return out, nil
		})

	route(api, op("listTasks", http.MethodGet, "/all", "Every task, to change them"), read,
		func(ctx context.Context, _ *contract.TenantInput) (*contract.TasksOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			rows, err := d.Queries.ListTasks(ctx, caller.TenantID)
			if err != nil {
				return nil, err
			}
			out := &contract.TasksOutput{}
			out.Body.Tasks = make([]contract.Task, len(rows))
			for i, r := range rows {
				out.Body.Tasks[i] = task(r)
			}
			return out, nil
		})

	route(api, op("createTask", http.MethodPost, "", "Make a task"), write.Idempotent(),
		func(ctx context.Context, in *contract.CreateTaskInput) (*contract.TaskOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			q := idem.Queries(ctx, d.Queries)
			p, err := checkTask(ctx, q, caller.TenantID, in.Body)
			if err != nil {
				return nil, err
			}
			id, err := q.CreateTask(ctx, store.CreateTaskParams{
				TenantID: caller.TenantID, Title: p.Title, Details: p.Details, AssigneeID: p.AssigneeID, StoreID: p.StoreID,
				EveryStore: p.EveryStore, StartsOn: p.StartsOn, At: p.At, Repeat: p.Repeat, Weekdays: p.Weekdays,
				CreatedBy: caller.UserID,
			})
			if err != nil {
				return nil, err
			}
			return taskChanged(ctx, q, caller, id)
		})

	route(api, op("updateTask", http.MethodPut, "/{id}", "Change a task's fields, at once"), write.Idempotent(),
		func(ctx context.Context, in *contract.UpdateTaskInput) (*contract.TaskOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			id, err := uuid(in.ID, errTaskNotFound)
			if err != nil {
				return nil, err
			}
			q := idem.Queries(ctx, d.Queries)
			p, err := checkTask(ctx, q, caller.TenantID, in.Body)
			if err != nil {
				return nil, err
			}
			n, err := q.UpdateTask(ctx, store.UpdateTaskParams{
				ID: id, TenantID: caller.TenantID, Title: p.Title, Details: p.Details, AssigneeID: p.AssigneeID, StoreID: p.StoreID,
				EveryStore: p.EveryStore, StartsOn: p.StartsOn, At: p.At, Repeat: p.Repeat, Weekdays: p.Weekdays,
			})
			if err != nil {
				return nil, err
			}
			if n == 0 {
				return nil, errTaskNotFound
			}
			return taskChanged(ctx, q, caller, id)
		})

	route(api, huma.Operation{
		OperationID: "deleteTask", Method: http.MethodDelete, Path: "/tenants/{tenant}/tasks/{id}",
		Summary: "Delete a task: off every list, its ticks kept (soft)", Tags: []string{"tasks"},
		DefaultStatus: http.StatusNoContent,
	}, write.Repeatable(),
		func(ctx context.Context, in *contract.TaskInput) (*struct{}, error) {
			caller, _ := auth.CallerFrom(ctx)
			id, err := uuid(in.ID, errTaskNotFound)
			if err != nil {
				return nil, err
			}
			n, err := d.Queries.DeleteTask(ctx, store.DeleteTaskParams{ID: id, TenantID: caller.TenantID})
			if err != nil {
				return nil, err
			}
			if n == 0 {
				return nil, errTaskNotFound
			}
			return nil, announceTasks(ctx, d.Queries, caller)
		})

	route(api, op("tickTask", http.MethodPost, "/{id}/ticks", "Tick a task done today; again keeps the first tick"), anyone.Idempotent(),
		func(ctx context.Context, in *contract.TickTaskInput) (*contract.TickTaskOutput, error) {
			caller, _ := auth.CallerFrom(ctx)
			id, err := uuid(in.ID, errTaskNotFound)
			if err != nil {
				return nil, err
			}
			var storeID pgtype.UUID
			if in.Body.StoreID != "" {
				if storeID, err = uuid(in.Body.StoreID, errStoreNotFound); err != nil {
					return nil, err
				}
			}
			day := date(today())
			tickStore, err := mayTick(ctx, d.Queries, caller, id, storeID, day)
			if err != nil {
				return nil, err
			}
			q := idem.Queries(ctx, d.Queries)
			tick, err := q.TickTask(ctx, store.TickTaskParams{
				TenantID: caller.TenantID, TaskID: id, StoreID: tickStore, OnDate: day, DoneBy: caller.UserID,
			})
			if err != nil {
				return nil, err
			}
			if err := announceTasks(ctx, q, caller); err != nil {
				return nil, err
			}
			out := &contract.TickTaskOutput{}
			out.Body.ID = tick.String()
			return out, nil
		})

	route(api, huma.Operation{
		OperationID: "untickTask", Method: http.MethodDelete, Path: "/tenants/{tenant}/tasks/{id}/ticks/{tick}",
		Summary: "Undo today's tick", Tags: []string{"tasks"}, DefaultStatus: http.StatusNoContent,
	}, anyone.Repeatable(),
		func(ctx context.Context, in *contract.UntickTaskInput) (*struct{}, error) {
			caller, _ := auth.CallerFrom(ctx)
			id, err := uuid(in.ID, errTaskNotFound)
			if err != nil {
				return nil, err
			}
			tickID, err := uuid(in.Tick, errTaskNotFound)
			if err != nil {
				return nil, err
			}
			k, err := d.Queries.GetTick(ctx, store.GetTickParams{ID: tickID, TenantID: caller.TenantID})
			if errors.Is(err, pgx.ErrNoRows) {
				// Already undone: the same answer.
				return nil, nil
			}
			if err != nil {
				return nil, err
			}
			day := date(today())
			if k.TaskID != id {
				return nil, errTaskNotFound
			}
			if !k.OnDate.Time.Equal(day.Time) {
				return nil, errTickClosed
			}
			if _, err := mayTick(ctx, d.Queries, caller, id, k.StoreID, day); err != nil {
				return nil, err
			}
			if _, err := d.Queries.DeleteTick(ctx, store.DeleteTickParams{ID: tickID, TenantID: caller.TenantID}); err != nil {
				return nil, err
			}
			return nil, announceTasks(ctx, d.Queries, caller)
		})
}

// mayTick checks the caller may tick task on day: theirs, or a store's they work at, or as a
// Tasks admin in the backoffice; it returns the store the tick is saved on (none for a person's task).
func mayTick(ctx context.Context, q *store.Queries, caller auth.Caller, task, storeID pgtype.UUID, day pgtype.Date) (pgtype.UUID, error) {
	r, err := q.GetTaskForTick(ctx, store.GetTaskForTickParams{
		ID: task, TenantID: caller.TenantID, StoreID: storeID, UserID: caller.UserID, Day: day,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, errTaskNotFound
	}
	if err != nil {
		return pgtype.UUID{}, err
	}
	if !r.Due {
		return pgtype.UUID{}, errTaskNotDue
	}
	admin := caller.App == "backoffice" && caller.Areas["tasks"] == auth.Admin
	if r.AssigneeID.Valid {
		if r.AssigneeID != caller.UserID && !admin {
			return pgtype.UUID{}, errNotAllowed
		}
		return pgtype.UUID{}, nil
	}
	if !r.OnStore {
		return pgtype.UUID{}, errTaskNotDue
	}
	if !r.WorksThere && !admin {
		return pgtype.UUID{}, errNotAllowed
	}
	return storeID, nil
}

// checkTask trims and checks what the contract cannot: who it is for, its days, its time.
func checkTask(ctx context.Context, q *store.Queries, tenant pgtype.UUID, c contract.TaskChange) (store.CreateTaskParams, error) {
	p := store.CreateTaskParams{
		Title:      strings.TrimSpace(c.Title),
		Details:    strings.TrimSpace(c.Details),
		EveryStore: c.EveryStore, Repeat: c.Repeat, Weekdays: int16(c.Weekdays),
	}
	if p.Title == "" {
		return p, errBadTask
	}
	var err error
	if c.AssigneeID != "" {
		if p.AssigneeID, err = uuid(c.AssigneeID, errBadTask); err != nil {
			return p, err
		}
	}
	if c.StoreID != "" {
		if p.StoreID, err = uuid(c.StoreID, errBadTask); err != nil {
			return p, err
		}
	}
	// Exactly one: a person, a store, or every store.
	targets := 0
	for _, on := range []bool{p.AssigneeID.Valid, p.StoreID.Valid, p.EveryStore} {
		if on {
			targets++
		}
	}
	if targets != 1 || (p.Repeat == "weekly") != (p.Weekdays > 0) {
		return p, errBadTask
	}
	starts, err := time.Parse(time.DateOnly, c.StartsOn)
	if err != nil {
		return p, errBadTask
	}
	p.StartsOn = date(starts)
	if c.At != "" {
		at, err := time.Parse("15:04", c.At)
		if err != nil {
			return p, errBadTask
		}
		p.At = pgtype.Time{Microseconds: int64(at.Hour()*3600+at.Minute()*60) * 1e6, Valid: true}
	}
	ok, err := q.TaskTargetsOK(ctx, store.TaskTargetsOKParams{TenantID: tenant, AssigneeID: p.AssigneeID, StoreID: p.StoreID})
	if err != nil {
		return p, err
	}
	if !ok {
		return p, errBadTask
	}
	return p, nil
}

// taskChanged tells the lists and answers with the task as saved.
func taskChanged(ctx context.Context, q *store.Queries, caller auth.Caller, id pgtype.UUID) (*contract.TaskOutput, error) {
	if err := announceTasks(ctx, q, caller); err != nil {
		return nil, err
	}
	r, err := q.GetTask(ctx, store.GetTaskParams{ID: id, TenantID: caller.TenantID})
	if err != nil {
		return nil, err
	}
	return &contract.TaskOutput{Body: task(store.ListTasksRow(r))}, nil
}

func task(r store.ListTasksRow) contract.Task {
	t := contract.Task{
		ID: r.ID.String(), Title: r.Title, Details: r.Details, AssigneeName: r.AssigneeName, AssigneeAvatar: r.AssigneeAvatar, StoreName: r.StoreName,
		EveryStore: r.EveryStore, Repeat: r.Repeat, Weekdays: int(r.Weekdays), StartsOn: r.StartsOn.Time.Format(time.DateOnly),
	}
	if r.AssigneeID.Valid {
		t.AssigneeID = r.AssigneeID.String()
	}
	if r.StoreID.Valid {
		t.StoreID = r.StoreID.String()
	}
	if r.At.Valid {
		m := r.At.Microseconds / 6e7
		t.At = time.Date(0, 1, 1, int(m/60), int(m%60), 0, 0, time.UTC).Format("15:04")
	}
	return t
}

func today() time.Time {
	y, m, d := time.Now().In(domain.WIB).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func announceTasks(ctx context.Context, q *store.Queries, caller auth.Caller) error {
	return realtime.Announce(ctx, q, realtime.Event{Topic: realtime.TenantTopic(caller.TenantID.String()), Kind: tasksChanged})
}
