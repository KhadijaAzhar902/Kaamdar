package store

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ErrState is returned when a job is in a state that does not allow the change.
var ErrState = errors.New("the job is not in a state that allows this")

// Cancel stops a job. A running handler is told at its next heartbeat. Jobs
// that wait for it are cancelled too.
func (s *Store) Cancel(ctx context.Context, id int64) error {
	return s.change(ctx, id, `
		UPDATE jobs SET state = 'cancelled', finished_at = now(), lease_until = NULL,
			lease_token = lease_token + 1
		WHERE id = $1 AND state IN ('waiting', 'ready', 'running')`)
}

// change runs an update of one job and explains why it did not happen.
func (s *Store) change(ctx context.Context, id int64, update string) error {
	tag, err := s.db.Exec(ctx, update, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		if _, err := s.Get(ctx, id); errors.Is(err, ErrNotFound) {
			return ErrNotFound
		}
		return ErrState
	}
	return nil
}

// RunAgain puts a failed or cancelled job back into the queue with all its
// attempts. A job that still has unfinished jobs to wait for waits again.
func (s *Store) RunAgain(ctx context.Context, id int64) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	// Lock what it waits for, so that none of them finishes unnoticed
	var pending int
	var cancelled *int64
	err = tx.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE state <> 'done'), min(id) FILTER (WHERE state = 'cancelled') FROM (
			SELECT p.id, p.state FROM job_deps d JOIN jobs p ON p.id = d.depends_on
			WHERE d.job_id = $1 FOR SHARE OF p) deps`, id).Scan(&pending, &cancelled)
	if err != nil {
		return err
	}
	if cancelled != nil {
		return fmt.Errorf("%w: job %d that it waits for is cancelled; run that one again first", ErrState, *cancelled)
	}
	tag, err := tx.Exec(ctx, `
		UPDATE jobs SET attempts = 0, run_at = now(), finished_at = NULL, pending_deps = $2,
			state = CASE WHEN $2 > 0 THEN 'waiting' ELSE 'ready' END
		WHERE id = $1 AND state IN ('failed', 'cancelled')`, id, pending)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		if _, err := s.Get(ctx, id); errors.Is(err, ErrNotFound) {
			return ErrNotFound
		}
		return ErrState
	}
	return tx.Commit(ctx)
}

// Purge deletes finished jobs that ended longer ago than keep, with their
// history and steps. Failed jobs are kept: a person has to look at them.
// It deletes at most 1000 at a time, so that it never blocks for long.
func (s *Store) Purge(ctx context.Context, keep time.Duration) (int, error) {
	tag, err := s.db.Exec(ctx, `
		DELETE FROM jobs WHERE id IN (
			SELECT id FROM jobs
			WHERE state IN ('done', 'cancelled') AND finished_at < now() - make_interval(secs => $1)
			LIMIT 1000 FOR UPDATE SKIP LOCKED)`, keep.Seconds())
	return int(tag.RowsAffected()), err
}
