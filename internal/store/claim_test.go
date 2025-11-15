package store

import (
	"context"
	"testing"
	"time"

	"kaamdar/internal/job"
)

var anyKind = ClaimOptions{Queues: []string{job.DefaultQueue}}

func claim(t *testing.T, s *Store) (job.Job, bool) {
	t.Helper()
	j, ok, err := s.Claim(context.Background(), anyKind)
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

func TestClaimOnlyKnownKinds(t *testing.T) {
	s := newStore(t)
	enqueue(t, s, job.New{Kind: "unknown"})
	known := enqueue(t, s, job.New{Kind: "known"})
	j, ok, err := s.Claim(context.Background(), ClaimOptions{Queues: []string{job.DefaultQueue}, Kinds: []string{"known"}})
	if err != nil || !ok || j.ID != known.ID {
		t.Errorf("got %+v, %v, %v", j, ok, err)
	}
}

func TestClaimGivesALease(t *testing.T) {
	s := newStore(t)
	added := enqueue(t, s, job.New{})
	j, _, err := s.Claim(context.Background(), ClaimOptions{Queues: []string{job.DefaultQueue}, Worker: "w1", Lease: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	if j.LeaseOwner != "w1" || j.LeaseToken != added.LeaseToken+1 || j.LeaseUntil == nil {
		t.Fatalf("got %+v", j)
	}
	if left := time.Until(*j.LeaseUntil); left < 50*time.Second || left > 70*time.Second {
		t.Errorf("lease ends in %v", left)
	}
}

func TestHigherPriorityRunsFirst(t *testing.T) {
	s := newStore(t)
	low := enqueue(t, s, job.New{Priority: -5})
	normal := enqueue(t, s, job.New{})
	urgent := enqueue(t, s, job.New{Priority: 10})
	for _, want := range []int64{urgent.ID, normal.ID, low.ID} {
		if j, _ := claim(t, s); j.ID != want {
			t.Errorf("claimed %d, want %d", j.ID, want)
		}
	}
}
