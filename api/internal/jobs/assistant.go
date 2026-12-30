package jobs

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

// AssistantQueue is the Assistant's own queue, so a slow model never holds chat's pushes back.
const AssistantQueue = "assistant"

// assistantTimeout is one turn's limit: 10 model calls of a few seconds each, with room (item 29).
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

// TurnRunner is internal/assistant's Runner, named here so the API, which only queues turns, never
// links the model or the tools (its image must not contain /mcp).
type TurnRunner interface {
	Run(ctx context.Context, turnID pgtype.UUID) error
	Fail(ctx context.Context, turnID pgtype.UUID) error
}

// ErrTurnWaits: the same person's earlier question in the thread is still being answered (task 152).
var ErrTurnWaits = errors.New("an earlier turn is running")

// turnWait is how soon a waiting turn is tried again.
const turnWait = 3 * time.Second

type AssistantTurnWorker struct {
	river.WorkerDefaults[AssistantTurnArgs]
	Runner TurnRunner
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
	if errors.Is(err, ErrTurnWaits) {
		return river.JobSnooze(turnWait)
	}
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
