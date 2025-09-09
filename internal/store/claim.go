package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"kaamdar/internal/job"
)

// ClaimOptions says which jobs a worker can take.
type ClaimOptions struct {
	Queues []string
	Kinds  []string // empty means every kind
}

// Claim takes the oldest ready job that fits and marks it as running.
// It reports false when there is nothing to do.
//
// SKIP LOCKED makes workers that ask at the same moment take different jobs
// instead of waiting for each other.
func (s *Store) Claim(ctx context.Context, o ClaimOptions) (job.Job, bool, error) {
	j, err := scan(s.db.QueryRow(ctx, `
		UPDATE jobs SET state = 'running', attempts = attempts + 1
		WHERE id = (
			SELECT id FROM jobs
WHERE state = 'ready' AND queue = ANY($1) AND run_at <= now()
  AND (cardinality($2::text[]) = 0 OR kind = ANY($2))
			ORDER BY run_at, id
			FOR UPDATE SKIP LOCKED
			LIMIT 1)
RETURNING `+columns, o.Queues, append([]string{}, o.Kinds...)))
	if errors.Is(err, pgx.ErrNoRows) {
		return job.Job{}, false, nil
	}
	return j, err == nil, err
}
