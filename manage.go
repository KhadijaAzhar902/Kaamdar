package kaamdar

import (
	"context"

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
