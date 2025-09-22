package worker

import (
	"context"
	"sync"
	"time"
)

const defaultPoll = time.Second

// Run works through the queue until ctx is cancelled. Jobs that have already
// started are finished before it returns.
func (w *Worker) Run(ctx context.Context) error {
	running := context.WithoutCancel(ctx)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		w.rescue(ctx)
	}()
	for range max(w.Concurrency, 1) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w.loop(ctx, running)
		}()
	}
	wg.Wait()
	return nil
}

// loop claims and runs jobs, one at a time.
func (w *Worker) loop(ctx, running context.Context) {
	poll := w.Poll
	if poll <= 0 {
		poll = defaultPoll
	}
	for ctx.Err() == nil {
		ran, err := w.RunOne(running)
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
}

// rescue looks for abandoned jobs. Every worker does it, so that no separate
// process is needed.
func (w *Worker) rescue(ctx context.Context) {
	for ctx.Err() == nil {
		if moved, err := w.Store.Rescue(ctx); err != nil && ctx.Err() == nil {
			w.log().Error("rescue", "error", err)
		} else if moved > 0 {
			w.log().Warn("took back abandoned jobs", "jobs", moved)
		}
		select {
		case <-ctx.Done():
		case <-time.After(w.lease() / 2):
		}
	}
}
