package jobs

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
)

// BackupSchedule is the nightly backup's, a service of its own (.railway/railway.ts), which writes its
// own runs (backup_runs).
const BackupSchedule = "backup"

// SystemSchedule is one the Office shows and nobody changes there.
type SystemSchedule struct {
	ID     string
	Timing domain.Timing
}

// SystemSchedules are env's.
func SystemSchedules(env string) []SystemSchedule {
	var out []SystemSchedule
	for _, s := range Schedules {
		if s.Shown {
			out = append(out, SystemSchedule{s.ID, s.timing(env)})
		}
	}
	if env == "prod" {
		out = append(out, SystemSchedule{BackupSchedule, domain.DailyAt(3, 0)})
	}
	return out
}

// runLog writes down each run of the system's shown schedules (their ID is their job's kind).
type runLog struct {
	river.MiddlewareDefaults
	queries *store.Queries
	shown   map[string]bool
}

func newRunLog(q *store.Queries, env string) *runLog {
	l := &runLog{queries: q, shown: map[string]bool{}}
	for _, s := range SystemSchedules(env) {
		l.shown[s.ID] = true
	}
	return l
}

func (l *runLog) Work(ctx context.Context, job *rivertype.JobRow, doInner func(context.Context) error) error {
	if !l.shown[job.Kind] {
		return doInner(ctx)
	}
	start := time.Now()
	err := doInner(ctx)
	// Put off until the apps are out (ReleaseWorker): not a run yet.
	var snoozed *rivertype.JobSnoozeError
	if errors.As(err, &snoozed) {
		return err
	}
	if save := l.queries.SaveSystemRun(context.WithoutCancel(ctx), store.SaveSystemRunParams{
		Schedule: job.Kind, StartedAt: stamp(start), FinishedAt: stamp(time.Now()), Ok: err == nil,
	}); save != nil {
		slog.ErrorContext(ctx, "schedule run not written", "schedule", job.Kind, "err", save)
	}
	return err
}
