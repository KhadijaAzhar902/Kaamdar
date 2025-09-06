package store

import (
	"context"
	"testing"
	"time"

	"kaamdar/internal/job"
)

var defaultQueues = []string{job.DefaultQueue}

func claim(t *testing.T, s *Store) (job.Job, bool) {
	t.Helper()
	j, ok, err := s.Claim(context.Background(), defaultQueues)
	if err != nil {
		t.Fatal(err)
	}
	return j, ok
}

func TestClaimTakesTheOldestJob(t *testing.T) {
	s := newStore(t)
	first := enqueue(t, s, job.New{})
	enqueue(t, s, job.New{})
	got, ok := claim(t, s)
	if !ok || got.ID != first.ID || got.State != job.Running || got.Attempts != 1 {
		t.Errorf("got %+v, %v", got, ok)
	}
}

func TestClaimSkipsOtherQueuesAndTheFuture(t *testing.T) {
	s := newStore(t)
	enqueue(t, s, job.New{Queue: "mail"})
	enqueue(t, s, job.New{RunAt: time.Now().Add(time.Hour)})
	if j, ok := claim(t, s); ok {
		t.Errorf("claimed %+v", j)
	}
}
