package store

import (
	"context"
	"encoding/json"

	"kaamdar/internal/job"
)

// SaveStep remembers the result of one step. Only the worker that holds the job
// may write it. The first result of a step wins.
func (s *Store) SaveStep(ctx context.Context, j job.Job, name string, result json.RawMessage) error {
	// Locking the job row first means the lease cannot change hands in between
	tag, err := s.db.Exec(ctx, `
		WITH mine AS (SELECT id FROM jobs WHERE `+held+` FOR UPDATE)
		INSERT INTO job_steps (job_id, name, result)
		SELECT id, $3, $4 FROM mine
		ON CONFLICT (job_id, name) DO UPDATE SET result = job_steps.result`,
		j.ID, j.LeaseToken, name, result)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrLeaseLost
	}
	return nil
}

// Steps returns the saved results of a job by name.
func (s *Store) Steps(ctx context.Context, id int64) (map[string]json.RawMessage, error) {
	rows, err := s.db.Query(ctx, `SELECT name, result FROM job_steps WHERE job_id = $1`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	steps := map[string]json.RawMessage{}
	for rows.Next() {
		var name string
		var result json.RawMessage
		if err := rows.Scan(&name, &result); err != nil {
			return nil, err
		}
		steps[name] = result
	}
	return steps, rows.Err()
}

// Results returns the results of the jobs that job id waited for, by number.
// A job that saved no result has none in the map.
func (s *Store) Results(ctx context.Context, id int64) (map[int64]json.RawMessage, error) {
	rows, err := s.db.Query(ctx, `
		SELECT p.id, p.result FROM job_deps d JOIN jobs p ON p.id = d.depends_on
		WHERE d.job_id = $1 AND p.result IS NOT NULL`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	results := map[int64]json.RawMessage{}
	for rows.Next() {
		var parent int64
		var result json.RawMessage
		if err := rows.Scan(&parent, &result); err != nil {
			return nil, err
		}
		results[parent] = result
	}
	return results, rows.Err()
}
