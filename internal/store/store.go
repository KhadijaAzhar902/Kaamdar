// Package store keeps jobs in PostgreSQL. Every rule that must hold when many
// processes work at once is enforced here, inside the database.
package store

import (
	"context"
	"errors"
	"fmt"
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
lease_owner, lease_token, lease_until, timeout_ms, priority, pending_deps, result, coalesce(group_key, '')`

func scan(row pgx.Row) (job.Job, error) {
	var j job.Job
	var timeout int64
	err := row.Scan(&j.ID, &j.Queue, &j.Kind, &j.Payload, &j.State, &j.Attempts, &j.MaxAttempts,
		&j.RunAt, &j.CreatedAt, &j.FinishedAt, &j.LastError, &j.LeaseOwner, &j.LeaseToken, &j.LeaseUntil, &timeout, &j.Priority, &j.Pending, &j.Result, &j.Group)
	j.Timeout = time.Duration(timeout) * time.Millisecond
	return j, err
}

// ErrDuplicate comes with the job that already has the unique key.
var ErrDuplicate = errors.New("a job with this unique key exists")

// Enqueue adds a job and returns it. When the unique key is taken, it returns
// the existing job together with ErrDuplicate.
func (s *Store) Enqueue(ctx context.Context, n job.New) (job.Job, error) {
	if len(n.After) == 0 {
		return insert(ctx, s.db, n)
	}
	// The job and the list of jobs it waits for are saved together
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return job.Job{}, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	j, err := insert(ctx, tx, n)
	if err != nil && !errors.Is(err, ErrDuplicate) {
		return j, err
	}
	if commit := tx.Commit(ctx); commit != nil {
		return job.Job{}, commit
	}
	return j, err
}

func insert(ctx context.Context, db querier, n job.New) (job.Job, error) {
	if err := n.Normalize(); err != nil {
		return job.Job{}, err
	}
	pending, err := waitFor(ctx, db, n.After)
	if err != nil {
		return job.Job{}, err
	}
	state := job.Ready
	if pending > 0 {
		state = job.Waiting
	}
	var runAt any
	if !n.RunAt.IsZero() {
		runAt = n.RunAt
	}
	// The notification is only delivered once the job is committed
	added, err := scan(db.QueryRow(ctx, `
		WITH added AS (
			INSERT INTO jobs (queue, kind, payload, max_attempts, run_at, timeout_ms, unique_key, priority, state, pending_deps, group_key)
			VALUES ($1, $2, $3, $4, coalesce($5, now()), $6, nullif($8, ''), $9, $10, $11, nullif($12, ''))
			ON CONFLICT (queue, unique_key) DO NOTHING
			RETURNING `+columns+`)
		SELECT added.* FROM added, pg_notify($7, added.queue)`,
		n.Queue, n.Kind, n.Payload, n.MaxAttempts, runAt, n.Timeout.Milliseconds(), channel, n.UniqueKey, n.Priority,
		state, pending, n.Group))
	if err == nil && len(n.After) > 0 {
		_, err = db.Exec(ctx, `INSERT INTO job_deps (job_id, depends_on) SELECT $1, unnest($2::bigint[])`, added.ID, n.After)
	}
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

// waitFor counts the jobs in ids that are not done yet. It locks them until the
// transaction ends, so that none can finish unnoticed in between.
func waitFor(ctx context.Context, db querier, ids []int64) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	rows, err := db.Query(ctx, `SELECT id, state FROM jobs WHERE id = ANY($1) ORDER BY id FOR SHARE`, ids)
	if err != nil {
		return 0, err
	}
	states := map[int64]job.State{}
	var (
		id    int64
		state job.State
	)
	if _, err := pgx.ForEachRow(rows, []any{&id, &state}, func() error {
		states[id] = state
		return nil
	}); err != nil {
		return 0, err
	}
	pending := 0
	for _, id := range ids {
		switch states[id] {
		case "":
			return 0, fmt.Errorf("%w: job %d to wait for does not exist", job.ErrInvalid, id)
		case job.Cancelled:
			return 0, fmt.Errorf("%w: job %d to wait for was cancelled and will never be done", job.ErrInvalid, id)
		case job.Done:
		default:
			pending++
		}
	}
	return pending, nil
}
