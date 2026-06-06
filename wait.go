package kaamdar

import (
	"context"
	"encoding/json"
	"time"

	"kaamdar/internal/store"
	"kaamdar/internal/worker"
)

// SignalInfo is a message that a job received.
type SignalInfo = store.SignalInfo

// Sleep pauses a job for d without holding a worker. Return its error as it
// is; the job runs again after d and Sleep then returns nil.
func Sleep(ctx context.Context, name string, d time.Duration) error {
	return worker.Sleep(ctx, name, d)
}

// WaitForSignal waits up to timeout for the signal of this name, without
// holding a worker. It reports false when the time ran out. Return its error
// as it is.
func WaitForSignal[T any](ctx context.Context, name string, timeout time.Duration) (T, bool, error) {
	return worker.WaitForSignal[T](ctx, name, timeout)
}

// Signal sends a message to a job and wakes it if it waits. It reports false
// when the job already had a message of this name: the first one counts.
func (c *Client) Signal(ctx context.Context, id int64, name string, payload any) (bool, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return false, err
	}
	return c.store.Signal(ctx, id, name, encoded)
}

// Signals returns the messages a job received, oldest first.
func (c *Client) Signals(ctx context.Context, id int64) ([]SignalInfo, error) {
	return c.store.Signals(ctx, id)
}
