package store

import "context"

// Match selects jobs for a change to many at once. Empty fields match everything.
type Match struct {
	Queue string
	Kind  string
}

// batch is how many jobs one transaction changes, so that a large change never
// holds its locks for long.
const batch = 1000

// RetryFailed gives every matching failed job another round of attempts and
// returns how many there were.
func (s *Store) RetryFailed(ctx context.Context, m Match) (int, error) {
	return s.inBatches(ctx, `
		UPDATE jobs SET state = 'ready', attempts = 0, run_at = now(), finished_at = NULL
		WHERE id IN (
			SELECT id FROM jobs
			WHERE state = 'failed' AND ($1 = '' OR queue = $1) AND ($2 = '' OR kind = $2)
			ORDER BY id LIMIT $3 FOR UPDATE SKIP LOCKED)`, m)
}

// inBatches repeats an update until it finds nothing more to change.
func (s *Store) inBatches(ctx context.Context, update string, m Match) (int, error) {
	total := 0
	for {
		tag, err := s.db.Exec(ctx, update, m.Queue, m.Kind, batch)
		if err != nil {
			return total, err
		}
		total += int(tag.RowsAffected())
		if tag.RowsAffected() < batch {
			return total, nil
		}
	}
}

// CancelMatching stops every matching job that is waiting or running and
// returns how many there were.
func (s *Store) CancelMatching(ctx context.Context, m Match) (int, error) {
	return s.inBatches(ctx, `
		UPDATE jobs SET state = 'cancelled', finished_at = now(), lease_until = NULL,
			lease_token = lease_token + 1
		WHERE id IN (
			SELECT id FROM jobs
			WHERE state IN ('waiting', 'ready', 'running') AND ($1 = '' OR queue = $1) AND ($2 = '' OR kind = $2)
			ORDER BY id LIMIT $3 FOR UPDATE)`, m)
}

// DeleteQueueJobs deletes every job of a queue, whatever its state, with its
// history. It is meant for queues used for tests and measurements.
func (s *Store) DeleteQueueJobs(ctx context.Context, queue string) (int, error) {
	total := 0
	for {
		tag, err := s.db.Exec(ctx, `DELETE FROM jobs WHERE id IN (SELECT id FROM jobs WHERE queue = $1 LIMIT 1000)`, queue)
		if err != nil {
			return total, err
		}
		total += int(tag.RowsAffected())
		if tag.RowsAffected() == 0 {
			return total, nil
		}
	}
}
