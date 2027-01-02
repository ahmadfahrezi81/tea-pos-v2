package jobs

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
)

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
