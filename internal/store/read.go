package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"kaamdar/internal/job"
)

// ErrNotFound is returned when there is no job with the given number.
var ErrNotFound = errors.New("job not found")

// Get returns one job.
func (s *Store) Get(ctx context.Context, id int64) (job.Job, error) {
	j, err := scan(s.db.QueryRow(ctx, `SELECT `+columns+` FROM jobs WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return job.Job{}, ErrNotFound
	}
	return j, err
}
