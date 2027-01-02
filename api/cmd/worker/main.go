// Background jobs and v2's cron (River): the job kinds and schedules are in internal/jobs.
// `worker -once weather` runs the weather once for every store area and exits (by hand);
// `worker -once developer` posts the morning's Developer cards now (task 123);
// `worker -once supply` posts Supply's messages now (task 151).
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/assistant"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/auth"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/config"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/files"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/handler"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/jobs"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/model"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/platform"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/push"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/store"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/supply"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/supply/reader"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/telemetry"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/version"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/weather"
)

func main() {
	once := flag.String("once", "", "run one job now and exit: weather, developer or supply")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}
	if *once == "weather" && cfg.TomorrowKey == "" {
		slog.Error("config", "err", errors.New("TOMORROW_IO_API_KEY is required for the weather"))
		os.Exit(1)
	}
	tel, err := telemetry.New(telemetry.Config{Key: cfg.PostHogKey, Host: cfg.PostHogHost})
	if err != nil {
		slog.Error("posthog", "err", err)
		os.Exit(1)
	}
	defer tel.Close()
	platform.SetupLog("worker", cfg.Env, cfg.LogLevel, tel.Enqueuer())

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := platform.OpenDB(ctx, cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		slog.Error("database", "err", err)
		os.Exit(1)
	}
	defer db.Close()
	q := store.New(db)
	fetcher := &weather.Fetcher{Key: cfg.TomorrowKey, Queries: q}

	switch *once {
	case "":
	case "weather":
		if err := fetcher.Run(ctx, time.Now(), true); err != nil {
			slog.Error("weather", "err", err)
			os.Exit(1)
		}
		return
	case "developer":
		events := chatevent.Poster{Pool: db}
		if err := events.Developer(ctx, time.Now(), cfg.Env == "prod"); err != nil {
			slog.Error("developer", "err", err)
			os.Exit(1)
		}
		return
	case "supply":
		events := chatevent.Poster{Pool: db}
		now := time.Now()
		jobs.ReadMarket(ctx, supply.Market{Queries: q}, now)
		tenants, err := q.ListSupplyTenants(ctx)
		for _, t := range tenants {
			_, warned := events.SupplyWarning(ctx, t, now)
			_, reminded := events.SupplyReminder(ctx, t, now)
			err = errors.Join(err, warned, reminded)
		}
		if err != nil {
			slog.Error("supply", "err", err)
			os.Exit(1)
		}
		return
	default:
		slog.Error("unknown job", "once", *once)
		os.Exit(1)
	}

	photos := files.NewStorage(cfg.SupabaseURL, cfg.SupabaseSecretKey)
	deps := jobs.Deps{Weather: fetcher, Queries: q, Files: photos, Push: push.New(cfg.VapidPublicKey, cfg.VapidPrivateKey, cfg.VapidSubject), Telemetry: tel}
	reads := &reader.Reader{Pool: db, Photos: photos}
	deps.SupplyReader = reads
	if cfg.OpenRouterKey != "" {
		reads.Model = &model.Client{Key: cfg.OpenRouterKey, Models: cfg.AssistantModels, Hosts: cfg.AssistantHosts, HTTP: &http.Client{}, MaxOut: reader.MaxOut}
		deps.Assistant = assistantRunner(cfg, db, q, tel, photos)
		slog.Info("assistant on", "models", cfg.AssistantModels, "hosts", cfg.AssistantHosts)
	}
	client, err := jobs.NewWorker(db, deps, cfg.Env, cfg.JobsSchedule)
	if err != nil {
		slog.Error("jobs", "err", err)
		os.Exit(1)
	}
	if err := client.Start(ctx); err != nil {
		slog.Error("jobs", "err", err)
		os.Exit(1)
	}
	slog.Info("started", "version", version.Version, "commit", version.Commit, "schedules", cfg.JobsSchedule)
	<-ctx.Done()

	// Lets running jobs finish, within Railway's grace period.
	stopCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := client.Stop(stopCtx); err != nil {
		slog.Error("jobs stop", "err", err)
	}
	slog.Info("stopped")
}

// assistantRunner runs the Assistant's turns here, calling the API's own routes in memory as the
// person (the router alone: no network, no edge secret), so access and errors are the apps' own.
func assistantRunner(cfg config.Config, db *pgxpool.Pool, q *store.Queries, tel *telemetry.Client, photos *files.Storage) *assistant.Runner {
	mux := http.NewServeMux()
	handler.NewAPI(mux, handler.Deps{
		DB:       db,
		Queries:  q,
		Sessions: auth.NewSessions(q),
		Supabase: auth.NewSupabase(cfg.SupabaseURL, cfg.SupabaseKey),
		Files:    photos,
	})
	return &assistant.Runner{
		Queries:    q,
		Model:      &model.Client{Key: cfg.OpenRouterKey, Models: cfg.AssistantModels, Hosts: cfg.AssistantHosts, HTTP: &http.Client{}},
		Handler:    mux,
		SigningKey: []byte(cfg.AssistantSigningKey),
		Telemetry:  tel,
		Photos:     photos,
		Pool:       db,
		ThreadQueue: func(ctx context.Context) chatevent.ThreadQueue {
			return jobs.ChatThreadPushQueue(river.ClientFromContext[pgx.Tx](ctx))
		},
	}
}
