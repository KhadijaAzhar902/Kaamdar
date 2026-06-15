package store

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"kaamdar/internal/job"
)

// QueueStats counts the jobs of one queue.
type QueueStats struct {
	Queue       string
	Counts      map[job.State]int
	Oldest      time.Duration // how long the oldest job that is due has been waiting
	Paused      bool
	MaxRunning  int           // 0 means no limit
	MaxPerGroup int           // for each group; 0 means no limit
	Interval    time.Duration // shortest time between two starts, 0 means none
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
	// Queues with settings are listed even when they have no jobs
	rows, err = s.db.Query(ctx, `SELECT name, paused, coalesce(max_running, 0), interval_ms, coalesce(max_per_group, 0) FROM queues`)
	if err != nil {
		return nil, err
	}
	var (
		paused     bool
		maxRunning int
		interval   int64
		perGroup   int
	)
	_, err = pgx.ForEachRow(rows, []any{&queue, &paused, &maxRunning, &interval, &perGroup}, func() error {
		i := slices.IndexFunc(out, func(q QueueStats) bool { return q.Queue == queue })
		if i < 0 {
			out = append(out, QueueStats{Queue: queue, Counts: map[job.State]int{}})
			i = len(out) - 1
		}
		out[i].Paused, out[i].MaxRunning, out[i].MaxPerGroup = paused, maxRunning, perGroup
		out[i].Interval = time.Duration(interval) * time.Millisecond
		return nil
	})
	slices.SortFunc(out, func(a, b QueueStats) int { return strings.Compare(a.Queue, b.Queue) })
	return out, err
}

// Ping reports whether the database answers.
func (s *Store) Ping(ctx context.Context) error { return s.db.Ping(ctx) }
