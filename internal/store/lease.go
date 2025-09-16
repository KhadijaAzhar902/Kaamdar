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
