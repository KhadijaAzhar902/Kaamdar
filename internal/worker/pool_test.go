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

func TestShutdownGivesBackAJobThatTakesTooLong(t *testing.T) {
	w, s := newWorker(t)
	w.Poll, w.Grace = 10*time.Millisecond, 100*time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w.Registry.Handle("forever", func(work context.Context, _ job.Job) error {
		cancel()
		<-work.Done()
		return work.Err()
	})
	added := add(t, s, job.New{Kind: "forever"})
	done := make(chan error)
	go func() { done <- w.Run(ctx) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the worker did not stop")
	}
	if j := expect(t, s, added.ID, job.Ready); j.Attempts != 0 {
		t.Errorf("attempts = %d", j.Attempts)
	}
}
