// Package store keeps jobs in PostgreSQL. Every rule that must hold when many
// processes work at once is enforced here, inside the database.
package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kaamdar/internal/job"
)

// Store reads and writes jobs.
type Store struct {
	db *pgxpool.Pool
}

// New returns a store on a migrated database.
func New(db *pgxpool.Pool) *Store { return &Store{db: db} }

const columns = `id, queue, kind, payload, state, attempts, max_attempts, run_at, created_at, finished_at, last_error,
lease_owner, lease_token, lease_until, timeout_ms, priority`

func scan(row pgx.Row) (job.Job, error) {
	var j job.Job
	var timeout int64
	err := row.Scan(&j.ID, &j.Queue, &j.Kind, &j.Payload, &j.State, &j.Attempts, &j.MaxAttempts,
		&j.RunAt, &j.CreatedAt, &j.FinishedAt, &j.LastError, &j.LeaseOwner, &j.LeaseToken, &j.LeaseUntil, &timeout, &j.Priority)
	j.Timeout = time.Duration(timeout) * time.Millisecond
	return j, err
}

// ErrDuplicate comes with the job that already has the unique key.
var ErrDuplicate = errors.New("a job with this unique key exists")

// Enqueue adds a job and returns it. When the unique key is taken, it returns
// the existing job together with ErrDuplicate.
func (s *Store) Enqueue(ctx context.Context, n job.New) (job.Job, error) {
	return insert(ctx, s.db, n)
}

func insert(ctx context.Context, db querier, n job.New) (job.Job, error) {
	if err := n.Normalize(); err != nil {
		return job.Job{}, err
	}
	var runAt any
	if !n.RunAt.IsZero() {
		runAt = n.RunAt
	}
	// The notification is only delivered once the job is committed
	added, err := scan(db.QueryRow(ctx, `
		WITH added AS (
			INSERT INTO jobs (queue, kind, payload, max_attempts, run_at, timeout_ms, unique_key, priority)
			VALUES ($1, $2, $3, $4, coalesce($5, now()), $6, nullif($8, ''), $9)
			ON CONFLICT (queue, unique_key) DO NOTHING
			RETURNING `+columns+`)
		SELECT added.* FROM added, pg_notify($7, added.queue)`,
		n.Queue, n.Kind, n.Payload, n.MaxAttempts, runAt, n.Timeout.Milliseconds(), channel, n.UniqueKey, n.Priority))
	if !errors.Is(err, pgx.ErrNoRows) {
		return added, err
	}
	existing, err := scan(db.QueryRow(ctx,
		`SELECT `+columns+` FROM jobs WHERE queue = $1 AND unique_key = $2`, n.Queue, n.UniqueKey))
	if err != nil {
		return job.Job{}, err
	}
	return existing, ErrDuplicate
}
