package jobs

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/ahmadfahrezi81/tea-pos-v2/api/internal/assistant"
)

// AssistantQueue is the Assistant's own queue, so a slow model never holds chat's pushes back.
const AssistantQueue = "assistant"

// assistantTimeout is one turn's limit: 6 model calls of a few seconds each, with room (item 29).
const assistantTimeout = 3 * time.Minute

// AssistantTurnArgs answers one question (task 135). Queued with the question, run at once.
type AssistantTurnArgs struct {
	TurnID string `json:"turn_id" river:"unique"`
}

func (AssistantTurnArgs) Kind() string { return "assistant_turn" }

// InsertOpts: one try more at most; the turn carries on from its last saved step, so nothing is
// paid twice (item 65).
func (AssistantTurnArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue:       AssistantQueue,
		MaxAttempts: 2,
		UniqueOpts: river.UniqueOpts{ByArgs: true, ByState: []rivertype.JobState{
			rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRunning,
			rivertype.JobStateScheduled, rivertype.JobStateRetryable,
		}},
	}
}

type AssistantTurnWorker struct {
	river.WorkerDefaults[AssistantTurnArgs]
	Runner *assistant.Runner
}

func (*AssistantTurnWorker) Timeout(*river.Job[AssistantTurnArgs]) time.Duration {
	return assistantTimeout
}

func (w *AssistantTurnWorker) Work(ctx context.Context, j *river.Job[AssistantTurnArgs]) error {
	var id pgtype.UUID
	if err := id.Scan(j.Args.TurnID); err != nil {
		return river.JobCancel(err)
	}
	err := w.Runner.Run(ctx, id)
	if err != nil && j.Attempt >= j.MaxAttempts {
		// The last try: end the turn so the chat takes the next question.
		stop, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		if ferr := w.Runner.Fail(stop, id); ferr != nil {
			return ferr
		}
	}
	return err
}
