package kaamdar

import (
	"context"

	"kaamdar/internal/store"
)

// Event is one change of the state of a job.
type Event = store.Event

// History returns the changes of a job, oldest first.
func (c *Client) History(ctx context.Context, id int64) ([]Event, error) {
	return c.store.Events(ctx, id)
}
