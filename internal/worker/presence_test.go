package worker

import (
	"context"
	"testing"
	"time"

	"kaamdar/internal/job"
)

func TestAWorkerShowsItselfWhileItRuns(t *testing.T) {
	w, s := newWorker(t)
	w.Poll, w.Concurrency = 10*time.Millisecond, 3
	w.Registry.Handle("greet", func(context.Context, job.Job) error { return nil })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- w.Run(ctx) }()
	var seen bool
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end) && !seen; time.Sleep(20 * time.Millisecond) {
		workers, err := s.Workers(context.Background(), time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		seen = len(workers) == 1 && workers[0].ID == w.ID && workers[0].Concurrency == 3 && workers[0].Kinds[0] == "greet"
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !seen {
		t.Fatal("the worker was never listed")
	}
	if workers, _ := s.Workers(context.Background(), time.Minute); len(workers) != 0 {
		t.Errorf("a stopped worker is still listed: %+v", workers)
	}
}
