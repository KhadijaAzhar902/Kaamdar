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
	"kaamdar/internal/retry"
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

	Backoff     retry.Policy  // wait between attempts; defaults to retry.Default
	Concurrency int           // how many jobs to run at once, at least 1
	Grace       time.Duration // time for running jobs to finish at shutdown; defaults to 30 seconds
	Keep        time.Duration // how long finished jobs stay; 0 keeps them forever
	Logger      *slog.Logger  // defaults to slog.Default()
	Metrics     *Metrics      // counts attempts when set

	// OnFailure is called after a job failed for good, once its state is saved:
	// to page someone, or to undo what the job started. It runs on the worker's
	// goroutine, so keep it short. A panic in it is logged and ignored.
	OnFailure func(ctx context.Context, j job.Job, err error)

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
	save := context.WithoutCancel(ctx) // results are written even during a shutdown
	saved, err := w.Store.Steps(save, j.ID)
	if err != nil {
		return err // the lease ends by itself and the job is tried again
	}
	current := &run{store: w.Store, job: j, saved: saved, seen: map[string]bool{}}
	work, lost := context.WithCancelCause(context.WithValue(ctx, runKey{}, current))
	beating, stop := context.WithCancel(save)
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		w.heartbeat(beating, j, lost)
	}()
	limited, cancel := work, context.CancelFunc(func() {})
	if j.Timeout > 0 {
		limited, cancel = context.WithTimeout(work, j.Timeout)
	}
	began := time.Now()
	w.Metrics.started(j.Queue, began.Sub(j.RunAt))
	outcome := outcomeDone
	defer func() { w.Metrics.finished(j.Kind, outcome, time.Since(began)) }()
	err = call(limited, handler, j)
	// Compare the clock too: a busy machine may not have run the timer yet
	if deadline, ok := limited.Deadline(); ok && err == nil && !time.Now().Before(deadline) {
		err = fmt.Errorf("the attempt took longer than %v", j.Timeout)
	}
	cancel()
	stop()
	<-stopped
	cause := context.Cause(work)
	lost(nil)

	switch {
	case errors.Is(cause, store.ErrLeaseLost):
		log.Warn("job was taken away, result dropped")
		outcome = outcomeLost
		return nil
	case err != nil && errors.Is(cause, errShutdown):
		log.Warn("job interrupted by shutdown, back in the queue")
		outcome = outcomeReleased
		err = w.Store.Release(save, j)
	case isSnooze(err):
		until, _ := asSnooze(err)
		log.Info("job sleeps", "until", until.until)
		outcome = outcomeSleep
		err = w.Store.Snooze(save, j, until.until, until.signal)
	case err != nil && j.Attempts < j.MaxAttempts && !isPermanent(err):
		delay := w.delay(err, j.Attempts)
		log.Warn("attempt failed, will retry", "error", err, "delay", delay)
		outcome = outcomeRetry
		err = w.Store.Retry(save, j, err.Error(), delay)
	case err != nil:
		log.Warn("job failed", "error", err)
		outcome = outcomeFailed
		final := err
		if err = w.Store.Fail(save, j, err.Error()); err == nil {
			w.failed(save, log, j, final)
		}
	default:
		log.Info("job done")
		err = w.Store.CompleteWith(save, j, current.output())
	}
	if errors.Is(err, store.ErrLeaseLost) {
		log.Warn("job was taken away, result dropped")
		outcome = outcomeLost
		return nil
	}
	return err
}

// failed tells OnFailure, protecting the worker from a panic in it.
func (w *Worker) failed(ctx context.Context, log *slog.Logger, j job.Job, err error) {
	if w.OnFailure == nil {
		return
	}
	defer func() {
		if p := recover(); p != nil {
			log.Error("OnFailure panicked", "panic", p)
		}
	}()
	j.State = job.Failed
	w.OnFailure(ctx, j, err)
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
