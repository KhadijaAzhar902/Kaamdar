package kaamdar

import (
	"context"

	"kaamdar/internal/store"
)

// WorkerInfo describes a running worker.
type WorkerInfo = store.WorkerInfo

// Workers returns the workers that showed a sign of life in the last minute.
func (c *Client) Workers(ctx context.Context) ([]WorkerInfo, error) {
	return c.store.Workers(ctx, store.Silent)
}
