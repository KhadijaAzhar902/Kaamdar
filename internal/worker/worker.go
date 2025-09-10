package worker

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

// Worker takes jobs from the store and runs their handlers.
type Worker struct {
	Store    *store.Store
	Registry *Registry
	Queues   []string     // defaults to the default queue
	Logger   *slog.Logger // defaults to slog.Default()
}

func (w *Worker) queues() []string {
	if len(w.Queues) == 0 {
		return []string{job.DefaultQueue}
	}
	return w.Queues
}

func (w *Worker) log() *slog.Logger {
	if w.Logger == nil {
		return slog.Default()
	}
	return w.Logger
}

// RunOne claims one job and runs it. It reports false when there was no job.
func (w *Worker) RunOne(ctx context.Context) (bool, error) {
	kinds := w.Registry.Kinds()
	if len(kinds) == 0 {
		return false, nil
	}
	j, ok, err := w.Store.Claim(ctx, store.ClaimOptions{Queues: w.queues(), Kinds: kinds})
	if err != nil || !ok {
		return false, err
	}
	return true, w.run(ctx, j)
}

func (w *Worker) run(ctx context.Context, j job.Job) error {
	handler, _ := w.Registry.Lookup(j.Kind)
	log := w.log().With("job", j.ID, "kind", j.Kind, "attempt", j.Attempts)
	if err := call(ctx, handler, j); err != nil {
		log.Warn("job failed", "error", err)
		return w.Store.Fail(ctx, j, err.Error())
	}
	log.Info("job done")
	return w.Store.Complete(ctx, j)
}

// call runs a handler and turns a panic into an ordinary failure, so that one
// broken job cannot take down the worker and every other job with it.
func call(ctx context.Context, h Handler, j job.Job) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("handler panicked: %v\n%s", p, debug.Stack())
		}
	}()
	return h(ctx, j)
}
