package store

import (
	"context"
	"errors"
)

// ErrState is returned when a job is in a state that does not allow the change.
var ErrState = errors.New("the job is not in a state that allows this")

// Cancel stops a job. A running handler is told at its next heartbeat.
func (s *Store) Cancel(ctx context.Context, id int64) error {
	return s.change(ctx, id, `
		UPDATE jobs SET state = 'cancelled', finished_at = now(), lease_until = NULL,
			lease_token = lease_token + 1
		WHERE id = $1 AND state IN ('ready', 'running')`)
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
// attempts.
func (s *Store) RunAgain(ctx context.Context, id int64) error {
	return s.change(ctx, id, `
		UPDATE jobs SET state = 'ready', attempts = 0, run_at = now(), finished_at = NULL
		WHERE id = $1 AND state IN ('failed', 'cancelled')`)
}
