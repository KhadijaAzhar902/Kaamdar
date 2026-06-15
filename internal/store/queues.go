package store

import (
	"context"
	"fmt"
	"time"

	"kaamdar/internal/job"
)

// setQueue creates or changes the settings row of a queue.
func (s *Store) setQueue(ctx context.Context, queue, column string, value any) error {
	if !job.ValidName(queue) {
		return fmt.Errorf("%w: bad queue name %q", job.ErrInvalid, queue)
	}
	// column is always one of the names written in this file
	_, err := s.db.Exec(ctx, fmt.Sprintf(`
		INSERT INTO queues (name, %[1]s) VALUES ($1, $2)
		ON CONFLICT (name) DO UPDATE SET %[1]s = $2`, column), queue, value)
	return err
}

// Pause stops workers from starting jobs of a queue. Running jobs finish.
func (s *Store) Pause(ctx context.Context, queue string) error {
	return s.setQueue(ctx, queue, "paused", true)
}

// Resume lets the jobs of a paused queue start again.
func (s *Store) Resume(ctx context.Context, queue string) error {
	return s.setQueue(ctx, queue, "paused", false)
}

// Limit sets how many jobs of a queue may run at once, over all workers.
// 0 removes the limit.
func (s *Store) Limit(ctx context.Context, queue string, maxRunning int) error {
	if maxRunning < 0 {
		return fmt.Errorf("%w: the limit cannot be negative", job.ErrInvalid)
	}
	var value any
	if maxRunning > 0 {
		value = maxRunning
	}
	return s.setQueue(ctx, queue, "max_running", value)
}

// Pace sets the shortest time between two job starts of a queue, for services
// that accept only so many requests. 0 removes it.
func (s *Store) Pace(ctx context.Context, queue string, interval time.Duration) error {
	if interval < 0 {
		return fmt.Errorf("%w: the interval cannot be negative", job.ErrInvalid)
	}
	return s.setQueue(ctx, queue, "interval_ms", interval.Milliseconds())
}

// LimitPerGroup sets how many jobs of one group may run at once in a queue,
// over all workers. 0 removes the limit.
func (s *Store) LimitPerGroup(ctx context.Context, queue string, maxRunning int) error {
	if maxRunning < 0 {
		return fmt.Errorf("%w: the limit cannot be negative", job.ErrInvalid)
	}
	var value any
	if maxRunning > 0 {
		value = maxRunning
	}
	return s.setQueue(ctx, queue, "max_per_group", value)
}
