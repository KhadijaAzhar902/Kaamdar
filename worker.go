package kaamdar

import (
	"context"
	"encoding/json"
	"time"

	"kaamdar/internal/retry"
	"kaamdar/internal/worker"
)

type (
	// Registry knows which handler runs which kind of job.
	Registry = worker.Registry
	// Handler does the work of one job. An error means the attempt failed.
	Handler = worker.Handler
	// Worker takes jobs and runs their handlers. Set its fields before Run.
	Worker = worker.Worker
	// Backoff sets the wait between attempts.
	Backoff = retry.Policy
	// Metrics counts the attempts of a worker; put one in Worker.Metrics and
	// serve it for Prometheus with any HTTP server.
	Metrics = worker.Metrics
)

// NewWorker returns a worker on this database.
func (c *Client) NewWorker(r *Registry) *Worker {
	return &Worker{Store: c.store, Registry: r}
}

// Step does one part of a job and remembers its result. When the job is tried
// again, the saved result is returned and fn is not called. fn can still run
// twice if the process dies before the result is saved.
func Step[T any](ctx context.Context, name string, fn func(context.Context) (T, error)) (T, error) {
	return worker.Step(ctx, name, fn)
}

// IdempotencyKey returns a name that stays the same when a step is repeated.
func IdempotencyKey(ctx context.Context, step string) string { return worker.IdempotencyKey(ctx, step) }

// Permanent marks an error that no further attempt can repair.
func Permanent(err error) error { return worker.Permanent(err) }

// RetryAfter asks for the next attempt after wait instead of the usual backoff.
func RetryAfter(err error, wait time.Duration) error { return worker.RetryAfter(err, wait) }

// SetResult keeps v as the result of the job, saved when the handler succeeds.
func SetResult(ctx context.Context, v any) error { return worker.SetResult(ctx, v) }

// DependencyResults returns the results of the jobs this job waited for.
func DependencyResults(ctx context.Context) (map[int64]json.RawMessage, error) {
	return worker.DependencyResults(ctx)
}
