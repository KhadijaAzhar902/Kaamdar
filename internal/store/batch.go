package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"kaamdar/internal/job"
)

// Batch is many jobs added together, and optionally one more job that starts
// when they are all done, to join their results.
type Batch struct {
	Jobs []job.New
	Then *job.New
}

// MaxBatch is the largest number of jobs in one batch.
const MaxBatch = job.MaxAfter

// EnqueueBatch adds all jobs of a batch, or none. It returns their numbers in
// the order given, and the joining job if there is one. A job whose unique key
// is taken counts with the number of the job that has the key.
func (s *Store) EnqueueBatch(ctx context.Context, b Batch) ([]int64, *job.Job, error) {
	if len(b.Jobs) == 0 || len(b.Jobs) > MaxBatch {
		return nil, nil, fmt.Errorf("%w: a batch has 1 to %d jobs", job.ErrInvalid, MaxBatch)
	}
	queues := map[string]bool{}
	for i := range b.Jobs {
		if err := b.Jobs[i].Normalize(); err != nil {
			return nil, nil, fmt.Errorf("job %d of the batch: %w", i+1, err)
		}
		if len(b.Jobs[i].After) > 0 {
			return nil, nil, fmt.Errorf("%w: job %d of the batch waits for others; use Then", job.ErrInvalid, i+1)
		}
		queues[b.Jobs[i].Queue] = true
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	// One round trip for all jobs; the answers come back in the same order
	var batch pgx.Batch
	for _, n := range b.Jobs {
		var runAt any
		if !n.RunAt.IsZero() {
			runAt = n.RunAt
		}
		batch.Queue(`
			WITH added AS (
				INSERT INTO jobs (queue, kind, payload, max_attempts, run_at, timeout_ms, unique_key, priority, group_key)
				VALUES ($1, $2, $3, $4, coalesce($5, now()), $6, nullif($7, ''), $8, nullif($9, ''))
				ON CONFLICT (queue, unique_key) DO NOTHING
				RETURNING id)
			SELECT id FROM added
			UNION ALL
			SELECT id FROM jobs WHERE queue = $1 AND unique_key = nullif($7, '') AND NOT EXISTS (SELECT 1 FROM added)`,
			n.Queue, n.Kind, n.Payload, n.MaxAttempts, runAt, n.Timeout.Milliseconds(), n.UniqueKey, n.Priority, n.Group)
	}
	results := tx.SendBatch(ctx, &batch)
	ids := make([]int64, len(b.Jobs))
	for i := range ids {
		if err := results.QueryRow().Scan(&ids[i]); err != nil {
			_ = results.Close()
			if errors.Is(err, pgx.ErrNoRows) {
				err = errors.New("a job with the same unique key is being added at this moment; try again")
			}
			return nil, nil, fmt.Errorf("job %d of the batch: %w", i+1, err)
		}
	}
	if err := results.Close(); err != nil {
		return nil, nil, err
	}
	for queue := range queues {
		if _, err := tx.Exec(ctx, `SELECT pg_notify($1, $2)`, channel, queue); err != nil {
			return nil, nil, err
		}
	}
	var then *job.Job
	if b.Then != nil {
		n := *b.Then
		n.After = append(append([]int64{}, n.After...), ids...)
		j, err := insert(ctx, tx, n)
		if err != nil {
			return nil, nil, fmt.Errorf("the joining job: %w", err)
		}
		then = &j
	}
	return ids, then, tx.Commit(ctx)
}
