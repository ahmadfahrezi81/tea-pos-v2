package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/chatevent"
	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/supply"
)

// SupplyWarningArgs tells VIP in the morning what runs out soon (task 151), and through the day only what got
// low since (task 171).
type SupplyWarningArgs struct {
	LowOnly bool `json:"low_only,omitempty"`
}

func (SupplyWarningArgs) Kind() string { return "supply_warning" }

type SupplyWarningWorker struct {
	river.WorkerDefaults[SupplyWarningArgs]
	Market supply.Market
	Events chatevent.Poster
}

func (w *SupplyWarningWorker) Work(ctx context.Context, j *river.Job[SupplyWarningArgs]) error {
	if j.Args.LowOnly {
		return w.Events.SupplyGotLow(ctx, time.Now())
	}
	return SupplyWarning(ctx, w.Market, w.Events, time.Now())
}

// SupplyWarning reads the market's price first; without it, everything else is still said.
func SupplyWarning(ctx context.Context, m supply.Market, events chatevent.Poster, now time.Time) error {
	if err := m.Read(ctx, now); err != nil {
		slog.WarnContext(ctx, "supply: the market price was not read", "err", err)
	}
	return events.SupplyWarning(ctx, now)
}

// SupplyReminderArgs tells VIP on Monday morning that the stock check is today, and once more on Tuesday.
type SupplyReminderArgs struct{}

func (SupplyReminderArgs) Kind() string { return "supply_reminder" }

type SupplyReminderWorker struct {
	river.WorkerDefaults[SupplyReminderArgs]
	Events chatevent.Poster
}

func (w *SupplyReminderWorker) Work(ctx context.Context, _ *river.Job[SupplyReminderArgs]) error {
	return w.Events.SupplyReminder(ctx, time.Now())
}

// SupplyReader is internal/supply/reader's, named here so the API never links the model.
type SupplyReader interface {
	Receipt(ctx context.Context, id pgtype.UUID) error
}

// readingTimeout is one call to the model and its retry.
const readingTimeout = 90 * time.Second

// SupplyReceiptArgs reads a receipt's photo, to fill in a purchase (task 158); someone waits for it.
type SupplyReceiptArgs struct {
	ReceiptID string `json:"receipt_id"`
}

func (SupplyReceiptArgs) Kind() string { return "supply_receipt" }

// InsertOpts: the reading ends itself, done or failed; again only when the database failed.
func (SupplyReceiptArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: 3} }

type SupplyReceiptWorker struct {
	river.WorkerDefaults[SupplyReceiptArgs]
	Reader SupplyReader
}

func (*SupplyReceiptWorker) Timeout(*river.Job[SupplyReceiptArgs]) time.Duration {
	return readingTimeout
}

func (w *SupplyReceiptWorker) Work(ctx context.Context, j *river.Job[SupplyReceiptArgs]) error {
	var id pgtype.UUID
	if err := id.Scan(j.Args.ReceiptID); err != nil {
		return river.JobCancel(err)
	}
	return w.Reader.Receipt(ctx, id)
}
