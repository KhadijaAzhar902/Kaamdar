package worker

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"kaamdar/internal/job"
)

func TestRunsSeveralJobsAtOnce(t *testing.T) {
	w, s := newWorker(t)
	w.Poll, w.Concurrency = 10*time.Millisecond, 4
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var inside, finished atomic.Int32
	all := make(chan struct{})
	w.Registry.Handle("meet", func(context.Context, job.Job) error {
		// Nobody leaves until four are here, which only works if four run together
		if inside.Add(1) == 4 {
			close(all)
		}
		select {
		case <-all:
		case <-ctx.Done():
			return ctx.Err()
		}
		if finished.Add(1) == 4 {
			cancel()
		}
		return nil
	})
	for range 4 {
		add(t, s, job.New{Kind: "meet"})
	}
	if err := w.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if finished.Load() != 4 {
		t.Errorf("finished = %d", finished.Load())
	}
}
