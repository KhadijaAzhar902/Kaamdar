// Package store keeps jobs in PostgreSQL. Every rule that must hold when many
// processes work at once is enforced here, inside the database.
package store

import (
	"context"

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
	lease_owner, lease_token, lease_until`

func scan(row pgx.Row) (job.Job, error) {
	var j job.Job
	err := row.Scan(&j.ID, &j.Queue, &j.Kind, &j.Payload, &j.State, &j.Attempts, &j.MaxAttempts,
		&j.RunAt, &j.CreatedAt, &j.FinishedAt, &j.LastError, &j.LeaseOwner, &j.LeaseToken, &j.LeaseUntil)
	return j, err
}

// Enqueue adds a job and returns it.
func (s *Store) Enqueue(ctx context.Context, n job.New) (job.Job, error) {
	if err := n.Normalize(); err != nil {
		return job.Job{}, err
	}
	var runAt any
	if !n.RunAt.IsZero() {
		runAt = n.RunAt
	}
	return scan(s.db.QueryRow(ctx, `
		INSERT INTO jobs (queue, kind, payload, max_attempts, run_at)
		VALUES ($1, $2, $3, $4, coalesce($5, now()))
		RETURNING `+columns, n.Queue, n.Kind, n.Payload, n.MaxAttempts, runAt))
}
