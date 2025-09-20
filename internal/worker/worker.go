package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

// Worker takes jobs from the store and runs their handlers.
type Worker struct {
	Store    *store.Store
	Registry *Registry
	Queues   []string      // defaults to the default queue
	Poll     time.Duration // how long to wait when there is nothing to do
	ID       string        // defaults to host, process and a random part
	Lease    time.Duration // defaults to store.DefaultLease
	Logger   *slog.Logger  // defaults to slog.Default()

	once sync.Once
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

const defaultPoll = time.Second

// Run takes one job after another until ctx is cancelled. A job that has
// already started is finished first.
func (w *Worker) Run(ctx context.Context) error {
	poll := w.Poll
	if poll <= 0 {
		poll = defaultPoll
	}
	var rescued time.Time
	for ctx.Err() == nil {
		// Every worker looks for abandoned jobs, so no separate process is needed
		if time.Since(rescued) >= w.lease()/2 {
			rescued = time.Now()
			if moved, err := w.Store.Rescue(ctx); err != nil {
				w.log().Error("rescue", "error", err)
			} else if moved > 0 {
				w.log().Warn("took back abandoned jobs", "jobs", moved)
			}
		}
		ran, err := w.RunOne(context.WithoutCancel(ctx))
		if err != nil {
			// The database may be restarting. Try again instead of giving up.
			w.log().Error("work", "error", err)
		}
		if ran && err == nil {
			continue
		}
		select {
		case <-ctx.Done():
		case <-time.After(poll):
		}
	}
	return nil
}

// RunOne claims one job and runs it. It reports false when there was no job.
func (w *Worker) RunOne(ctx context.Context) (bool, error) {
	kinds := w.Registry.Kinds()
	if len(kinds) == 0 {
		return false, nil
	}
	j, ok, err := w.Store.Claim(ctx, store.ClaimOptions{
		Queues: w.queues(), Kinds: kinds, Worker: w.id(), Lease: w.lease(),
	})
	if err != nil || !ok {
		return false, err
	}
	return true, w.run(ctx, j)
}

func (w *Worker) run(ctx context.Context, j job.Job) error {
	handler, _ := w.Registry.Lookup(j.Kind)
	log := w.log().With("job", j.ID, "kind", j.Kind, "attempt", j.Attempts)
	work, lost := context.WithCancelCause(ctx)
	beating, stop := context.WithCancel(ctx)
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		w.heartbeat(beating, j, lost)
	}()
	err := call(work, handler, j)
	stop()
	<-stopped
	cause := context.Cause(work)
	lost(nil)

	switch {
	case errors.Is(cause, store.ErrLeaseLost):
		log.Warn("job was taken away, result dropped")
		return nil
	case err != nil:
		log.Warn("job failed", "error", err)
		err = w.Store.Fail(ctx, j, err.Error())
	default:
		log.Info("job done")
		err = w.Store.Complete(ctx, j)
	}
	if errors.Is(err, store.ErrLeaseLost) {
		log.Warn("job was taken away, result dropped")
		return nil
	}
	return err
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
