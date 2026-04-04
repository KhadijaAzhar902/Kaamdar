package kaamdar

import (
	"context"

	"kaamdar/internal/store"
)

type (
	// Match selects jobs for a change to many at once.
	Match = store.Match
	// Filter selects jobs for List.
	Filter = store.Filter
)

// List returns the newest matching jobs first. Set Before to the number of the
// last job of one page to read the next.
func (c *Client) List(ctx context.Context, f Filter) ([]Job, error) { return c.store.List(ctx, f) }

// RetryFailed gives every matching failed job another round of attempts.
func (c *Client) RetryFailed(ctx context.Context, m Match) (int, error) {
	return c.store.RetryFailed(ctx, m)
}

// CancelMatching stops every matching job that is waiting or running.
func (c *Client) CancelMatching(ctx context.Context, m Match) (int, error) {
	return c.store.CancelMatching(ctx, m)
}
