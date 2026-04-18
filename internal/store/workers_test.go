package store

import (
	"context"
	"testing"
	"time"

	"kaamdar/internal/job"
)

func TestWorkersAreListedWhileTheyLive(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	info := WorkerInfo{ID: "w1", Queues: []string{"default"}, Concurrency: 4, Version: "test"}
	if err := s.SeeWorker(ctx, info); err != nil {
		t.Fatal(err)
	}
	enqueue(t, s, job.New{})
	if _, ok, err := s.Claim(ctx, ClaimOptions{Queues: []string{job.DefaultQueue}, Worker: "w1"}); !ok || err != nil {
		t.Fatal(ok, err)
	}
	workers, err := s.Workers(ctx, time.Minute)
	if err != nil || len(workers) != 1 || workers[0].Running != 1 || workers[0].Concurrency != 4 {
		t.Fatalf("%+v, %v", workers, err)
	}
	if _, err := s.db.Exec(ctx, `UPDATE workers SET seen_at = now() - interval '2 minutes'`); err != nil {
		t.Fatal(err)
	}
	if workers, _ := s.Workers(ctx, time.Minute); len(workers) != 0 {
		t.Errorf("a silent worker is still listed: %+v", workers)
	}
	if err := s.ForgetWorker(ctx, "w1"); err != nil {
		t.Error(err)
	}
}
