package store

import (
	"context"
	"time"

	"kaamdar/internal/job"
)

// Heartbeat extends the lease of a running job. ErrLeaseLost tells the worker to stop.
func (s *Store) Heartbeat(ctx context.Context, j job.Job, lease time.Duration) error {
	tag, err := s.db.Exec(ctx, `
		UPDATE jobs SET lease_until = now() + make_interval(secs => $3)
		WHERE `+held, j.ID, j.LeaseToken, lease.Seconds())
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrLeaseLost
	}
	return nil
}

// Rescue frees the jobs of workers that stopped sending heartbeats. A job with
// attempts left goes back to the queue, the others fail. It returns how many
// jobs it moved.
func (s *Store) Rescue(ctx context.Context) (int, error) {
	tag, err := s.db.Exec(ctx, `
		UPDATE jobs SET
			state = CASE WHEN attempts < max_attempts THEN 'ready' ELSE 'failed' END,
			finished_at = CASE WHEN attempts < max_attempts THEN NULL ELSE now() END,
			last_error = 'the worker ' || lease_owner || ' stopped responding',
			lease_token = lease_token + 1,
			lease_until = NULL
		WHERE id IN (
			SELECT id FROM jobs WHERE state = 'running' AND lease_until < now()
			FOR UPDATE SKIP LOCKED)`)
	return int(tag.RowsAffected()), err
}

// Release gives a job back to the queue without counting the attempt, for a
// worker that has to stop before the job is finished.
func (s *Store) Release(ctx context.Context, j job.Job) error {
	tag, err := s.db.Exec(ctx, `
		UPDATE jobs SET state = 'ready', attempts = attempts - 1, lease_until = NULL
		WHERE `+held, j.ID, j.LeaseToken)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrLeaseLost
	}
	return nil
}
