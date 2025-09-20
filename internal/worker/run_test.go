package worker

import (
	"context"
	"testing"
	"time"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

func TestRunWorksThroughTheQueueAndStops(t *testing.T) {
	w, s := newWorker(t)
	w.Poll = 10 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ran := 0
	w.Registry.Handle("count", func(context.Context, job.Job) error {
		if ran++; ran == 3 {
			cancel() // stop while the last job is still running
		}
		return nil
	})
	var last job.Job
	for range 3 {
		last = add(t, s, job.New{Kind: "count"})
	}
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
	expect(t, s, last.ID, job.Done)
}

func TestRunPicksUpTheJobOfADeadWorker(t *testing.T) {
	w, s := newWorker(t)
	w.Poll, w.Lease = 10*time.Millisecond, 4*time.Second
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	added := add(t, s, job.New{Kind: "greet"})
	// A worker claims the job and is never heard of again
	if _, ok, err := s.Claim(ctx, store.ClaimOptions{Queues: []string{job.DefaultQueue}, Worker: "ghost", Lease: 100 * time.Millisecond}); !ok || err != nil {
		t.Fatal(ok, err)
	}
	w.Registry.Handle("greet", func(context.Context, job.Job) error {
		cancel()
		return nil
	})
	if err := w.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if j := expect(t, s, added.ID, job.Done); j.Attempts != 2 {
		t.Errorf("attempts = %d", j.Attempts)
	}
}
