package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/supply"
)

// MessagesArgs sends what is due of domain.MessageSchedules, by each business's own times (task 173).
type MessagesArgs struct{}

func (MessagesArgs) Kind() string { return "messages" }

// InsertOpts: never tried again, the next one is 5 minutes away.
func (MessagesArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: 1} }

type MessagesWorker struct {
	river.WorkerDefaults[MessagesArgs]
	Messages Messages
}

func (w *MessagesWorker) Work(ctx context.Context, _ *river.Job[MessagesArgs]) error {
	return w.Messages.Run(ctx, time.Now())
}

// Messages sends chat's own messages at their times.
type Messages struct {
	Queries *store.Queries
	Market  supply.Market
	Events  chatevent.Poster
}

type settingKey struct {
	tenant pgtype.UUID
	id     string
}

// Run sends each business what is due at now, once; one that fails is logged and stops nothing else.
func (m Messages) Run(ctx context.Context, now time.Time) error {
	tenants, err := m.Queries.ListTenantIDs(ctx)
	if err != nil {
		return err
	}
	rows, err := m.Queries.ListScheduleSettings(ctx)
	if err != nil {
		return err
	}
	settings := make(map[settingKey]store.ScheduleSetting, len(rows))
	for _, r := range rows {
		settings[settingKey{r.TenantID, r.Schedule}] = r
	}
	marketRead := false
	for _, t := range tenants {
		news := MessageSetting(domain.MessageSchedule{ID: domain.SupplyNewsMessage}, settings[settingKey{t, domain.SupplyNewsMessage}])
		for _, s := range domain.MessageSchedules {
			set := MessageSetting(s, settings[settingKey{t, s.ID}])
			if !set.On {
				continue
			}
			due, ok := set.Timing.Due(now, set.Changed)
			if !ok {
				continue
			}
			run, err := m.Queries.StartScheduleRun(ctx, store.StartScheduleRunParams{TenantID: t, Schedule: s.ID, DueAt: stamp(due), Now: stamp(time.Now())})
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			if err != nil {
				return err
			}
			if s.ID == domain.SupplyNewsMessage && !marketRead {
				marketRead = true
				ReadMarket(ctx, m.Market, now)
			}
			said, err := m.say(ctx, t, s.ID, due, now, news.On)
			if err != nil {
				slog.ErrorContext(ctx, "message not sent", "schedule", s.ID, "tenant", t.String(), "err", err)
			}
			// Written even while the worker stops, or the run would look unfinished.
			if err := m.Queries.FinishScheduleRun(context.WithoutCancel(ctx), store.FinishScheduleRunParams{
				ID: run, Now: stamp(time.Now()), Ok: err == nil, Sent: int32(said.Sent), Names: append([]string{}, said.Names...),
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

// say sends one message. A day is summed up by the day it was due on, though it may be sent after midnight.
func (m Messages) say(ctx context.Context, tenant pgtype.UUID, id string, due, now time.Time, news bool) (chatevent.Said, error) {
	switch id {
	case domain.DaySummaryMessage:
		return m.Events.DaySummaries(ctx, tenant, due)
	case domain.PayTotalMessage:
		return m.Events.PayTotal(ctx, tenant, now)
	case domain.SupplyNewsMessage:
		return m.Events.SupplyWarning(ctx, tenant, now)
	case domain.SupplyLowMessage:
		return m.Events.SupplyGotLow(ctx, tenant, now, news)
	case domain.SupplyCheckMessage:
		return m.Events.SupplyReminder(ctx, tenant, now)
	case domain.BalanceCheckMessage:
		return m.Events.BalanceReminders(ctx, tenant, now)
	case domain.PushReminderMessage:
		return m.Events.PushReminders(ctx, tenant, now)
	}
	return chatevent.Said{}, fmt.Errorf("no such message: %s", id)
}

// ReadMarket reads the market's price before Supply's news; without it, everything else is still said.
func ReadMarket(ctx context.Context, m supply.Market, now time.Time) {
	if err := m.Read(ctx, now); err != nil {
		slog.WarnContext(ctx, "supply: the market price was not read", "err", err)
	}
	if now = now.In(domain.WIB); now.Weekday() == time.Monday && domain.HolidaysRunOut(now) {
		slog.ErrorContext(ctx, "supply: the list of holidays ends within 90 days, add the next year (internal/domain/holidays.go)")
	}
}

// Setting is a message as one business has it.
type Setting struct {
	On     bool
	Timing domain.Timing
	// Changed is when it was last changed; zero, never.
	Changed time.Time
}

// MessageSetting is s with what a business changed; the zero row is nothing changed. Times the code no
// longer allows fall back to the normal ones.
func MessageSetting(s domain.MessageSchedule, row store.ScheduleSetting) Setting {
	if !row.TenantID.Valid {
		return Setting{On: true, Timing: s.Normal}
	}
	out := Setting{On: row.IsOn, Timing: s.Normal, Changed: row.UpdatedAt.Time}
	if t, ok := s.Moved(int(row.FromMinute), int(row.UntilMinute), int(row.EveryMinutes)); ok {
		out.Timing = t
	}
	return out
}

func stamp(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
