package store

import (
	"context"

	"kaamdar/internal/job"
)

// Filter selects jobs for List. Empty fields match everything.
type Filter struct {
	State  job.State
	Queue  string
	Kind   string
	Before int64 // only jobs with a smaller number, to read the next page
	Limit  int
}

// List returns the newest matching jobs first.
func (s *Store) List(ctx context.Context, f Filter) ([]job.Job, error) {
	if f.Limit <= 0 || f.Limit > 200 {
		f.Limit = 50
	}
	rows, err := s.db.Query(ctx, `
		SELECT `+columns+` FROM jobs
		WHERE ($1 = '' OR state = $1) AND ($2 = '' OR queue = $2) AND ($3 = '' OR kind = $3)
		  AND ($4 = 0 OR id < $4)
		ORDER BY id DESC LIMIT $5`, string(f.State), f.Queue, f.Kind, f.Before, f.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var jobs []job.Job
	for rows.Next() {
		j, err := scan(rows)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
	}
	return jobs, rows.Err()
}
