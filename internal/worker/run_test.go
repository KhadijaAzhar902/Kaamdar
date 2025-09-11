package worker

import (
	"context"
	"testing"
	"time"

	"kaamdar/internal/job"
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
