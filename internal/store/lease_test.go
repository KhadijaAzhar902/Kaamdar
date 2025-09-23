package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"kaamdar/internal/job"
)

func TestHeartbeatExtendsTheLease(t *testing.T) {
	s := newStore(t)
	enqueue(t, s, job.New{})
	running, _ := claim(t, s)
	if err := s.Heartbeat(context.Background(), running, time.Hour); err != nil {
		t.Fatal(err)
	}
	if got := get(t, s, running.ID); time.Until(*got.LeaseUntil) < 50*time.Minute {
		t.Errorf("lease until %v", got.LeaseUntil)
	}
	if err := s.Complete(context.Background(), running); err != nil {
		t.Fatal(err)
	}
	if err := s.Heartbeat(context.Background(), running, time.Hour); !errors.Is(err, ErrLeaseLost) {
		t.Errorf("heartbeat after the end: %v", err)
	}
}

// expire makes the lease of a job end in the past, as if its worker had been silent.
func expire(t *testing.T, s *Store, id int64) {
	t.Helper()
	if _, err := s.db.Exec(context.Background(), `UPDATE jobs SET lease_until = now() - interval '1 second' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
}

func TestRescue(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	enqueue(t, s, job.New{MaxAttempts: 2})
	enqueue(t, s, job.New{MaxAttempts: 1})
	enqueue(t, s, job.New{})
	retried, _ := claim(t, s)
	spent, _ := claim(t, s)
	healthy, _ := claim(t, s)
	expire(t, s, retried.ID)
	expire(t, s, spent.ID)

	moved, err := s.Rescue(ctx)
	if err != nil || moved != 2 {
		t.Fatalf("moved %d, %v", moved, err)
	}
	for id, want := range map[int64]job.State{retried.ID: job.Ready, spent.ID: job.Failed, healthy.ID: job.Running} {
		if got := get(t, s, id); got.State != want {
			t.Errorf("job %d: %s, want %s", id, got.State, want)
		}
	}
	if err := s.Complete(ctx, retried); !errors.Is(err, ErrLeaseLost) {
		t.Errorf("the silent worker could still complete: %v", err)
	}
}

func TestReleaseDoesNotCountTheAttempt(t *testing.T) {
	s := newStore(t)
	enqueue(t, s, job.New{})
	running, _ := claim(t, s)
	if err := s.Release(context.Background(), running); err != nil {
		t.Fatal(err)
	}
	if got := get(t, s, running.ID); got.State != job.Ready || got.Attempts != 0 {
		t.Errorf("got %s after %d attempts", got.State, got.Attempts)
	}
}
