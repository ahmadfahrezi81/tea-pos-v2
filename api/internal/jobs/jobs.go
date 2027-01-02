// Package jobs is v2's background work and its cron (River, in Postgres): the job kinds,
// the one way to queue a job (inside the change's own transaction), and the worker's
// schedules. A new kind is its Args, its Worker in Workers, and a schedule if it has one.
package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/contract"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/domain"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/files"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/push"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/supply"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/weather"
)

// Schema holds River's tables (supabase/migrations/…_river_queue.sql).
const Schema = "river"

// Client is River's client over pgx.
type Client = river.Client[pgx.Tx]

// dueNow leaves a new job's time to the database's now(), which the worker fetches by. River stamps
// our clock instead: a few ms ahead, the job is not due yet when the worker looks, and waits for its poll.
var dueNow = []rivertype.Hook{river.HookInsertBeginFunc(func(_ context.Context, p *rivertype.JobInsertParams) error {
	if p.State == rivertype.JobStateAvailable {
		p.ScheduledAt = &time.Time{}
	}
	return nil
})}

// NewInserter is the API's client: it queues jobs, never runs them.
func NewInserter(pool *pgxpool.Pool) (*Client, error) {
	return river.NewClient(riverpgxv5.New(pool), &river.Config{Schema: Schema, Logger: slog.Default(), Hooks: dueNow})
}

// Insert queues a job inside tx, the transaction of the change that needs it: the change
// and its job are saved together, or neither is. There is no way to queue outside one.
func Insert(ctx context.Context, c *Client, tx pgx.Tx, args river.JobArgs) error {
	res, err := c.InsertTx(ctx, tx, args, nil)
	if err != nil {
		return err
	}
	// River announces a queue once in 100 ms and drops the rest, which then wait for the worker's
	// poll (a minute): announce every job. The same notice twice in one transaction is sent once.
	_, err = tx.Exec(ctx, "SELECT pg_notify($1, $2)", Schema+".river_insert", fmt.Sprintf(`{"queue": %q}`, res.Job.Queue))
	return err
}

// ChatPushQueue queues a channel's push with c, in the change's transaction (chatevent.Post).
func ChatPushQueue(c *Client) chatevent.Queue {
	if c == nil {
		return nil
	}
	return func(ctx context.Context, tx pgx.Tx, channelID string) error {
		return Insert(ctx, c, tx, ChatPushArgs{ChannelID: channelID})
	}
}

// ChatThreadPushQueue queues a thread line's push with c, in the change's transaction (task 081).
func ChatThreadPushQueue(c *Client) chatevent.ThreadQueue {
	if c == nil {
		return nil
	}
	return func(ctx context.Context, tx pgx.Tx, messageID string) error {
		return Insert(ctx, c, tx, ChatThreadPushArgs{MessageID: messageID})
	}
}

// Deps is what the jobs use.
type Deps struct {
	Weather *weather.Fetcher
	Queries *store.Queries
	// Files is Storage: the cleanup removes the Assistant's old photos there.
	Files *files.Storage
	// Push sends chat's notifications; nil (no VAPID keys) sends none.
	Push *push.Sender
	// Assistant runs the Assistant's turns; nil (no OpenRouter key) runs none.
	Assistant TurnRunner
	// SupplyReader reads Supply's receipts; nil runs none.
	SupplyReader SupplyReader
}

// Schedule is one job on v2's cron, with when it runs in each environment; nil is never.
type Schedule struct {
	ID                  string
	Production, Staging river.PeriodicSchedule
	Args                func(env string) river.JobArgs
	// OnStart also runs it as the worker starts (after each deploy).
	OnStart bool
}

// Schedules is v2's whole cron, in one place: a new one is a line here. Railway runs them
// (JOBS_SCHEDULE); a laptop's worker runs only what is queued.
var Schedules = []Schedule{
	{ID: "cleanup", Production: Every(time.Hour), Staging: DailyAt(4),
		Args: func(string) river.JobArgs { return CleanupArgs{} }},
	// Every 20 minutes around store hours; it also fills v1's weather_hourly, so the old cron
	// website is turned off once this runs (task 076). Staging: once a day, every area.
	{ID: "weather", Production: Every(20 * time.Minute), Staging: DailyAt(21),
		Args: func(env string) river.JobArgs { return WeatherArgs{All: env != "prod"} }},
	// What chat says by itself (Step 74).
	{ID: "day_summary", Production: At{23, 30}, Staging: At{23, 30},
		Args: func(string) river.JobArgs { return DaySummaryArgs{} }},
	{ID: "pay_total", Production: At{8, 0}, Staging: At{8, 0},
		Args: func(string) river.JobArgs { return PayTotalArgs{} }},
	// Supply in VIP (tasks 151, 158, 171): what runs out soon, what got low since, and Mondays the stock check.
	{ID: "supply_warning", Production: At{8, 0}, Staging: At{8, 0},
		Args: func(string) river.JobArgs { return SupplyWarningArgs{} }},
	{ID: "supply_low", Production: Hours{10, 20, 2}, Staging: Hours{10, 20, 2},
		Args: func(string) river.JobArgs { return SupplyWarningArgs{LowOnly: true} }},
	{ID: "supply_reminder", Production: At{8, 0}, Staging: At{8, 0},
		Args: func(string) river.JobArgs { return SupplyReminderArgs{} }},
	// The owner's Developer cards (task 123): the morning's checks, Mondays the usage.
	{ID: "developer", Production: At{8, 0}, Staging: At{8, 0},
		Args: func(env string) river.JobArgs { return DeveloperArgs{Backups: env == "prod"} }},
	// The old Developer channel into the owner's Inbox (task 138). Gone once production ran it.
	{ID: "move_developer", Production: At{8, 0}, Staging: At{8, 0}, OnStart: true,
		Args: func(string) river.JobArgs { return MoveDeveloperArgs{} }},
	{ID: "release", Production: At{9, 0}, Staging: At{9, 0}, OnStart: true,
		Args: func(string) river.JobArgs { return ReleaseArgs{} }},
}

// NewWorker is the worker's client: it runs every kind, and env's schedules when schedule is
// set ("prod" or "staging", as config.Env).
func NewWorker(pool *pgxpool.Pool, d Deps, env string, schedule bool) (*Client, error) {
	workers := river.NewWorkers()
	events := chatevent.Poster{Pool: pool, Queue: func(ctx context.Context) chatevent.Queue {
		return ChatPushQueue(river.ClientFromContext[pgx.Tx](ctx))
	}, ThreadQueue: func(ctx context.Context) chatevent.ThreadQueue {
		return ChatThreadPushQueue(river.ClientFromContext[pgx.Tx](ctx))
	}}
	river.AddWorker(workers, &WeatherWorker{Fetcher: d.Weather, Events: events})
	river.AddWorker(workers, &DaySummaryWorker{Events: events})
	river.AddWorker(workers, &PayTotalWorker{Events: events})
	river.AddWorker(workers, &SupplyWarningWorker{Market: supply.Market{Queries: d.Queries}, Events: events})
	river.AddWorker(workers, &SupplyReminderWorker{Events: events})
	river.AddWorker(workers, &DeveloperWorker{Events: events})
	river.AddWorker(workers, &MoveDeveloperWorker{Events: events})
	release := &ReleaseWorker{Events: events}
	if env == "prod" {
		release.Apps = prodApps
	}
	river.AddWorker(workers, release)
	river.AddWorker(workers, &CleanupWorker{Queries: d.Queries, Files: d.Files})
	river.AddWorker(workers, &ChatPushWorker{Queries: d.Queries, Push: d.Push})
	river.AddWorker(workers, &ChatThreadPushWorker{Queries: d.Queries, Push: d.Push})
	queues := map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 5}}
	if d.Assistant != nil {
		river.AddWorker(workers, &AssistantTurnWorker{Runner: d.Assistant})
		// Ten at once: each waits on the model, not on the database. Someone is watching for the
		// answer, so a missed notice or a retry waits 5 s at most, not the minute below.
		queues[AssistantQueue] = river.QueueConfig{MaxWorkers: 10, FetchPollInterval: 5 * time.Second}
	}

	if d.SupplyReader != nil {
		river.AddWorker(workers, &SupplyReceiptWorker{Reader: d.SupplyReader})
	}

	var periodic []*river.PeriodicJob
	for _, s := range Schedules {
		when := s.Staging
		if env == "prod" {
			when = s.Production
		}
		if !schedule || when == nil {
			continue
		}
		periodic = append(periodic, river.NewPeriodicJob(when,
			func() (river.JobArgs, *river.InsertOpts) { return s.Args(env), nil },
			&river.PeriodicJobOpts{ID: s.ID, RunOnStart: s.OnStart}))
	}
	return river.NewClient(riverpgxv5.New(pool), &river.Config{
		Schema:       Schema,
		Hooks:        dueNow,
		Queues:       queues,
		Workers:      workers,
		PeriodicJobs: periodic,
		JobTimeout:   5 * time.Minute,
		// New jobs arrive by LISTEN at once; this is only the fallback for a missed notice. Each
		// poll is a query, all day in both environments: most of the worker's CPU and traffic.
		FetchPollInterval: time.Minute,
		Logger:            slog.Default(),
	})
}

// WeatherArgs fetches the weather of every store area open now, or of every area (All:
// staging's once a day).
type WeatherArgs struct {
	All bool `json:"all,omitempty"`
}

func (WeatherArgs) Kind() string { return "weather" }

// InsertOpts: one try more at most, since a run calls Tomorrow.io once per cell and the
// next run is 20 minutes away anyway.
func (WeatherArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: 2} }

type WeatherWorker struct {
	river.WorkerDefaults[WeatherArgs]
	Fetcher *weather.Fetcher
	Events  chatevent.Poster
}

// Work fetches, then keeps each store's weather card for today from what came back, even when
// a cell failed (the others' forecasts are new).
func (w *WeatherWorker) Work(ctx context.Context, j *river.Job[WeatherArgs]) error {
	now := time.Now()
	err := w.Fetcher.Run(ctx, now, j.Args.All)
	if card := w.Events.Weather(ctx, now); card != nil {
		slog.ErrorContext(ctx, "weather card", "err", card)
	}
	return err
}

// DaySummaryArgs posts each store's day to its chat, at night.
type DaySummaryArgs struct{}

func (DaySummaryArgs) Kind() string { return "day_summary" }

type DaySummaryWorker struct {
	river.WorkerDefaults[DaySummaryArgs]
	Events chatevent.Poster
}

func (w *DaySummaryWorker) Work(ctx context.Context, _ *river.Job[DaySummaryArgs]) error {
	return w.Events.DaySummaries(ctx, time.Now().In(domain.WIB))
}

// PayTotalArgs posts a pay period's total to VIP the morning after it ends.
type PayTotalArgs struct{}

func (PayTotalArgs) Kind() string { return "pay_total" }

type PayTotalWorker struct {
	river.WorkerDefaults[PayTotalArgs]
	Events chatevent.Poster
}

func (w *PayTotalWorker) Work(ctx context.Context, _ *river.Job[PayTotalArgs]) error {
	return w.Events.PayTotals(ctx, time.Now())
}

// DeveloperArgs posts the morning's checks to the owner's Inbox; Backups where there is one (prod).
type DeveloperArgs struct {
	Backups bool `json:"backups"`
}

func (DeveloperArgs) Kind() string { return "developer" }

type DeveloperWorker struct {
	river.WorkerDefaults[DeveloperArgs]
	Events chatevent.Poster
}

func (w *DeveloperWorker) Work(ctx context.Context, j *river.Job[DeveloperArgs]) error {
	return w.Events.Developer(ctx, time.Now(), j.Args.Backups)
}

// MoveDeveloperArgs empties the old Developer channel into the owner's Inbox.
type MoveDeveloperArgs struct{}

func (MoveDeveloperArgs) Kind() string { return "move_developer" }

type MoveDeveloperWorker struct {
	river.WorkerDefaults[MoveDeveloperArgs]
	Events chatevent.Poster
}

func (w *MoveDeveloperWorker) Work(ctx context.Context, _ *river.Job[MoveDeveloperArgs]) error {
	return w.Events.MoveDeveloper(ctx)
}

// CleanupArgs drops what is only kept for a while: Idempotency-Keys after 24 hours (017e), the
// Assistant's chats after 30 days (135), what was read on a receipt (158).
type CleanupArgs struct{}

func (CleanupArgs) Kind() string { return "cleanup" }

type CleanupWorker struct {
	river.WorkerDefaults[CleanupArgs]
	Queries *store.Queries
	Files   *files.Storage
}

func (w *CleanupWorker) Work(ctx context.Context, _ *river.Job[CleanupArgs]) error {
	n, err := w.Queries.DeleteOldIdempotencyKeys(ctx)
	if err == nil && n > 0 {
		slog.InfoContext(ctx, "cleanup", "idempotency_keys", n)
	}
	if err != nil {
		return err
	}
	// The Assistant's messages are logs: each is removed 30 days after it was written (tasks 135, 137).
	// Their photos first: should Storage fail, the rows stay and the next run tries again.
	if err := w.deleteOldPhotos(ctx); err != nil {
		return err
	}
	if _, err := w.Queries.DeleteOldSupplyReceipts(ctx); err != nil {
		return err
	}
	if _, err := w.Queries.DeleteOldAssistantDictations(ctx); err != nil {
		return err
	}
	messages, err := w.Queries.DeleteOldAssistantMessages(ctx)
	if err != nil {
		return err
	}
	turns, err := w.Queries.DeleteOldAssistantTurns(ctx)
	if err != nil {
		return err
	}
	chats, err := w.Queries.DeleteOldAssistantChats(ctx)
	if err == nil && chats > 0 {
		slog.InfoContext(ctx, "cleanup", "assistant_chats", chats, "turns", turns, "messages", messages)
	}
	return err
}

func (w *CleanupWorker) deleteOldPhotos(ctx context.Context) error {
	rows, err := w.Queries.OldAssistantPhotos(ctx)
	if err != nil {
		return err
	}
	var paths []string
	for _, row := range rows {
		var photos []contract.ChatPhotoInput
		if err := json.Unmarshal(row, &photos); err != nil {
			return err
		}
		for _, p := range photos {
			paths = append(paths, p.Path, p.PreviewPath)
		}
	}
	return w.Files.Delete(ctx, files.Purposes["assistant_photo"].Bucket, paths)
}

// Every runs on the clock's own multiples (every 20 minutes: :00, :20, :40 WIB), not
// counted from whenever the worker started.
type Every time.Duration

func (e Every) Next(now time.Time) time.Time {
	d := time.Duration(e)
	return now.In(domain.WIB).Truncate(d).Add(d)
}

// At runs once a day at Hour:Minute (WIB).
type At struct{ Hour, Minute int }

func (a At) Next(now time.Time) time.Time {
	now = now.In(domain.WIB)
	next := time.Date(now.Year(), now.Month(), now.Day(), a.Hour, a.Minute, 0, 0, domain.WIB)
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

// DailyAt runs once a day at hour (WIB).
type DailyAt int

func (h DailyAt) Next(now time.Time) time.Time {
	now = now.In(domain.WIB)
	next := time.Date(now.Year(), now.Month(), now.Day(), int(h), 0, 0, 0, domain.WIB)
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

// Hours runs from From to To o'clock (WIB), every Step hours.
type Hours struct{ From, To, Step int }

func (h Hours) Next(now time.Time) time.Time {
	next := now.In(domain.WIB).Truncate(time.Hour).Add(time.Hour)
	for next.Hour() < h.From || next.Hour() > h.To || (next.Hour()-h.From)%h.Step != 0 {
		next = next.Add(time.Hour)
	}
	return next
}
