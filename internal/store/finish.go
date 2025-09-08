package store

import (
	"context"
	"errors"

	"kaamdar/internal/job"
)

// ErrNotRunning is returned when a result arrives for a job that is not running.
var ErrNotRunning = errors.New("job is not running")

// Complete marks a running job as done.
func (s *Store) Complete(ctx context.Context, j job.Job) error {
	tag, err := s.db.Exec(ctx, `
		UPDATE jobs SET state = 'done', finished_at = now(), last_error = ''
		WHERE id = $1 AND state = 'running'`, j.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotRunning
	}
	return nil
}
