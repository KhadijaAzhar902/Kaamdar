package store

import (
	"context"

	"github.com/jackc/pgx/v5"

	"kaamdar/internal/job"
)

// Link names another job and its state.
type Link struct {
	ID    int64
	Kind  string
	State job.State
}

// Links returns the jobs that job id waits for, and the jobs that wait for it.
func (s *Store) Links(ctx context.Context, id int64) (waitsFor, neededBy []Link, err error) {
	read := func(query string) ([]Link, error) {
		rows, err := s.db.Query(ctx, query, id)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, pgx.RowToStructByPos[Link])
	}
	waitsFor, err = read(`
		SELECT j.id, j.kind, j.state FROM job_deps d JOIN jobs j ON j.id = d.depends_on
		WHERE d.job_id = $1 ORDER BY j.id LIMIT 1000`)
	if err != nil {
		return nil, nil, err
	}
	neededBy, err = read(`
		SELECT j.id, j.kind, j.state FROM job_deps d JOIN jobs j ON j.id = d.job_id
		WHERE d.depends_on = $1 ORDER BY j.id LIMIT 1000`)
	return waitsFor, neededBy, err
}
