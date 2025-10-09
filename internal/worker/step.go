package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

// run is what Step needs to know about the job that is being worked on.
type run struct {
	store *store.Store
	job   job.Job
	saved map[string]json.RawMessage

	mu   sync.Mutex
	seen map[string]bool
}

type runKey struct{}

// Step does one part of a job and remembers its result. When the job is tried
// again, the saved result is returned and fn is not called.
//
// fn can still run twice: the process may die after fn and before the result is
// saved. Use IdempotencyKey for actions that must not happen twice.
func Step[T any](ctx context.Context, name string, fn func(context.Context) (T, error)) (T, error) {
	var result T
	r, ok := ctx.Value(runKey{}).(*run)
	if !ok {
		return result, errors.New("worker: Step can only be used inside a handler")
	}
	r.mu.Lock()
	repeated := r.seen[name]
	r.seen[name] = true
	saved, done := r.saved[name]
	r.mu.Unlock()
	if name == "" || repeated {
		return result, Permanent(fmt.Errorf("worker: step name %q must be used once", name))
	}
	if done {
		if err := json.Unmarshal(saved, &result); err != nil {
			return result, fmt.Errorf("step %s: read the saved result: %w", name, err)
		}
		return result, nil
	}
	result, err := fn(ctx)
	if err != nil {
		return result, fmt.Errorf("step %s: %w", name, err)
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return result, Permanent(fmt.Errorf("step %s: the result cannot be saved: %w", name, err))
	}
	// The work is done, so save it even if the worker is being stopped
	if err := r.store.SaveStep(context.WithoutCancel(ctx), r.job, name, encoded); err != nil {
		return result, fmt.Errorf("step %s: %w", name, err)
	}
	return result, nil
}
