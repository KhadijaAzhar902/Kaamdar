package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"kaamdar/internal/job"
)

// Claim takes the oldest ready job of the given queues and marks it as running.
// It reports false when there is nothing to do.
//
// SKIP LOCKED makes workers that ask at the same moment take different jobs
// instead of waiting for each other.
func (s *Store) Claim(ctx context.Context, queues []string) (job.Job, bool, error) {
	j, err := scan(s.db.QueryRow(ctx, `
		UPDATE jobs SET state = 'running', attempts = attempts + 1
		WHERE id = (
			SELECT id FROM jobs
			WHERE state = 'ready' AND queue = ANY($1) AND run_at <= now()
			ORDER BY run_at, id
			FOR UPDATE SKIP LOCKED
			LIMIT 1)
		RETURNING `+columns, queues))
	if errors.Is(err, pgx.ErrNoRows) {
		return job.Job{}, false, nil
	}
	return j, err == nil, err
}
