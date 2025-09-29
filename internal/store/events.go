package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"kaamdar/internal/job"
)

// Event is one change of the state of a job.
type Event struct {
	State   job.State
	Attempt int
	Worker  string
	Detail  string // the error, when there was one
	At      time.Time
}

// Events returns the history of a job, oldest first.
func (s *Store) Events(ctx context.Context, id int64) ([]Event, error) {
	rows, err := s.db.Query(ctx, `
		SELECT state, attempt, worker, detail, at FROM job_events WHERE job_id = $1 ORDER BY id`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Event])
}
