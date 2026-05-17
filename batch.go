package kaamdar

import (
	"context"

	"kaamdar/internal/store"
)

// Batch is many jobs added together, and optionally one more job, Then, that
// starts when they are all done.
type Batch = store.Batch

// EnqueueBatch adds all jobs of a batch, or none. It returns their numbers in
// the order given, and the joining job if there is one.
func (c *Client) EnqueueBatch(ctx context.Context, b Batch) ([]int64, *Job, error) {
	return c.store.EnqueueBatch(ctx, b)
}
