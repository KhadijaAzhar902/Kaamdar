package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"kaamdar/internal/job"
)

// ErrLeaseLost is returned when a worker writes about a job that is no longer
// its own: the job is finished, was taken over, or was changed by a person.
var ErrLeaseLost = errors.New("the lease on the job is lost")

// held is the condition under which the worker that claimed $1 with token $2 may still write.
const held = `id = $1 AND lease_token = $2 AND state = 'running'`

// Fail gives up on a running job and records why.
func (s *Store) Fail(ctx context.Context, j job.Job, reason string) error {
	tag, err := s.db.Exec(ctx, `
		UPDATE jobs SET state = 'failed', finished_at = now(), last_error = $3, lease_until = NULL
		WHERE `+held, j.ID, j.LeaseToken, clip(reason))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrLeaseLost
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
	return s.CompleteWith(ctx, j, nil)
}

// MaxResult is the largest result a job may save.
const MaxResult = job.MaxPayload

// CompleteWith marks a running job as done and saves its result.
func (s *Store) CompleteWith(ctx context.Context, j job.Job, result json.RawMessage) error {
	if len(result) > MaxResult {
		return fmt.Errorf("%w: the result is larger than %d bytes", job.ErrInvalid, MaxResult)
	}
	if result != nil && !json.Valid(result) {
		return fmt.Errorf("%w: the result is not JSON", job.ErrInvalid)
	}
	tag, err := s.db.Exec(ctx, `
		UPDATE jobs SET state = 'done', finished_at = now(), last_error = '', lease_until = NULL, result = $3
		WHERE `+held, j.ID, j.LeaseToken, result)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrLeaseLost
	}
	return nil
}

// Retry puts a failed job back into the queue, to run again after the delay.
func (s *Store) Retry(ctx context.Context, j job.Job, reason string, delay time.Duration) error {
	tag, err := s.db.Exec(ctx, `
		UPDATE jobs SET state = 'ready', last_error = $3, lease_until = NULL,
			run_at = now() + make_interval(secs => $4)
		WHERE `+held, j.ID, j.LeaseToken, clip(reason), delay.Seconds())
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrLeaseLost
	}
	return nil
}

// Snooze puts a running job aside until a later time without counting the
// attempt, for a handler that has to wait. When it waits for a signal that has
// arrived in the meantime, the job is due at once instead.
func (s *Store) Snooze(ctx context.Context, j job.Job, until time.Time, signal string) error {
	tag, err := s.db.Exec(ctx, `
		UPDATE jobs SET state = 'ready', attempts = attempts - 1, lease_until = NULL,
			run_at = CASE WHEN $4 <> '' AND EXISTS (SELECT 1 FROM job_signals WHERE job_id = $1 AND name = $4)
				THEN now() ELSE $3 END
		WHERE `+held, j.ID, j.LeaseToken, until, signal)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrLeaseLost
	}
	return nil
}
