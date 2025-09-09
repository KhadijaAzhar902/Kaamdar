package store

import (
	"context"
	"errors"
	"strings"

	"kaamdar/internal/job"
)

// ErrNotRunning is returned when a result arrives for a job that is not running.
var ErrNotRunning = errors.New("job is not running")

// Fail gives up on a running job and records why.
func (s *Store) Fail(ctx context.Context, j job.Job, reason string) error {
	tag, err := s.db.Exec(ctx, `
		UPDATE jobs SET state = 'failed', finished_at = now(), last_error = $2
		WHERE id = $1 AND state = 'running'`, j.ID, clip(reason))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotRunning
	}
	return nil
}

// maxError keeps a chatty error from filling the database.
const maxError = 4000

func clip(s string) string {
	s = strings.ToValidUTF8(strings.ReplaceAll(s, "\x00", ""), "?")
	if len(s) <= maxError {
		return s
	}
	return strings.ToValidUTF8(s[:maxError], "") + "..."
}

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
