package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// WorkerInfo describes a running worker.
type WorkerInfo struct {
	ID          string
	Queues      []string
	Kinds       []string
	Concurrency int
	Version     string
	StartedAt   time.Time
	SeenAt      time.Time
	Running     int // jobs it holds right now
}

// SeeWorker records that a worker is alive, and creates its row the first time.
func (s *Store) SeeWorker(ctx context.Context, w WorkerInfo) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO workers (id, queues, kinds, concurrency, version) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET seen_at = now(), queues = $2, kinds = $3, concurrency = $4`,
		w.ID, w.Queues, append([]string{}, w.Kinds...), w.Concurrency, w.Version)
	return err
}

// ForgetWorker removes the row of a worker that stops.
func (s *Store) ForgetWorker(ctx context.Context, id string) error {
	_, err := s.db.Exec(ctx, `DELETE FROM workers WHERE id = $1`, id)
	return err
}

// Workers returns the workers seen within the last stale, newest first.
// Rows older than a day are deleted on the way: those workers are gone.
func (s *Store) Workers(ctx context.Context, stale time.Duration) ([]WorkerInfo, error) {
	if _, err := s.db.Exec(ctx, `DELETE FROM workers WHERE seen_at < now() - interval '1 day'`); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, `
		SELECT w.id, w.queues, w.kinds, w.concurrency, w.version, w.started_at, w.seen_at,
			(SELECT count(*) FROM jobs j WHERE j.state = 'running' AND j.lease_owner = w.id)::int
		FROM workers w WHERE w.seen_at >= now() - make_interval(secs => $1)
		ORDER BY w.started_at DESC, w.id`, stale.Seconds())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[WorkerInfo])
}

// Silent is how long a worker may go without a sign of life before it is no
// longer listed. A worker reports a third of its lease, every ten seconds by
// default.
const Silent = 2 * DefaultLease
