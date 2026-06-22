package kaamdar

import (
	"context"
	"time"

	"kaamdar/internal/store"
)

// Schedule adds a job again and again, at the times of a cron expression.
type Schedule = store.Schedule

// Cancel stops a job, also one that is running.
func (c *Client) Cancel(ctx context.Context, id int64) error { return c.store.Cancel(ctx, id) }

// RunAgain gives a failed or cancelled job another round of attempts.
func (c *Client) RunAgain(ctx context.Context, id int64) error { return c.store.RunAgain(ctx, id) }

// PutSchedule creates a schedule or replaces the one with the same name.
func (c *Client) PutSchedule(ctx context.Context, s Schedule) error {
	_, err := c.store.PutSchedule(ctx, s)
	return err
}

// DeleteSchedule removes a schedule. Jobs it has added stay.
func (c *Client) DeleteSchedule(ctx context.Context, name string) error {
	return c.store.DeleteSchedule(ctx, name)
}

// QueueStats holds the numbers and settings of one queue.
type QueueStats = store.QueueStats

// Queues returns the numbers and settings of every queue, by name.
func (c *Client) Queues(ctx context.Context) ([]QueueStats, error) { return c.store.Stats(ctx) }

// Pause stops workers from starting jobs of a queue. Running jobs finish.
func (c *Client) Pause(ctx context.Context, queue string) error { return c.store.Pause(ctx, queue) }

// Resume lets the jobs of a paused queue start again.
func (c *Client) Resume(ctx context.Context, queue string) error { return c.store.Resume(ctx, queue) }

// Limit sets how many jobs of a queue may run at once; 0 removes the limit.
func (c *Client) Limit(ctx context.Context, queue string, n int) error {
	return c.store.Limit(ctx, queue, n)
}

// LimitPerGroup sets how many jobs of one group may run at once in a queue;
// 0 removes the limit.
func (c *Client) LimitPerGroup(ctx context.Context, queue string, n int) error {
	return c.store.LimitPerGroup(ctx, queue, n)
}

// Pace sets the shortest time between two job starts of a queue; 0 removes it.
func (c *Client) Pace(ctx context.Context, queue string, interval time.Duration) error {
	return c.store.Pace(ctx, queue, interval)
}
