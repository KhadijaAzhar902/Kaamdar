package store

import (
	"context"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"kaamdar/internal/job"
)

// QueueStats counts the jobs of one queue.
type QueueStats struct {
	Paused bool
	Queue  string
	Counts map[job.State]int
	Oldest time.Duration // how long the oldest job that is due has been waiting
}

// Stats returns the numbers of every queue, by name.
func (s *Store) Stats(ctx context.Context) ([]QueueStats, error) {
	rows, err := s.db.Query(ctx, `
		SELECT queue, state, count(*),
			coalesce(extract(epoch FROM now() - min(run_at) FILTER (WHERE state = 'ready' AND run_at <= now())), 0)::float8
		FROM jobs GROUP BY queue, state ORDER BY queue, state`)
	if err != nil {
		return nil, err
	}
	var (
		out    []QueueStats
		queue  string
		state  job.State
		count  int
		waited float64
	)
	_, err = pgx.ForEachRow(rows, []any{&queue, &state, &count, &waited}, func() error {
		if len(out) == 0 || out[len(out)-1].Queue != queue {
			out = append(out, QueueStats{Queue: queue, Counts: map[job.State]int{}})
		}
		last := &out[len(out)-1]
		last.Counts[state] = count
		if waited > 0 {
			last.Oldest = time.Duration(waited * float64(time.Second))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	rows, err = s.db.Query(ctx, `SELECT name FROM queues WHERE paused`)
	if err != nil {
		return nil, err
	}
	paused, err := pgx.CollectRows(rows, pgx.RowTo[string])
	for i := range out {
		out[i].Paused = slices.Contains(paused, out[i].Queue)
	}
	return out, err
}

// Ping reports whether the database answers.
func (s *Store) Ping(ctx context.Context) error { return s.db.Ping(ctx) }
