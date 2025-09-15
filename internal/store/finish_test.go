package store

import (
	"context"
	"errors"
	"strings"
	"testing"

	"kaamdar/internal/job"
)

func get(t *testing.T, s *Store, id int64) job.Job {
	t.Helper()
	j, err := s.Get(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func TestComplete(t *testing.T) {
	s := newStore(t)
	enqueue(t, s, job.New{})
	running, _ := claim(t, s)
	if err := s.Complete(context.Background(), running); err != nil {
		t.Fatal(err)
	}
	done := get(t, s, running.ID)
	if done.State != job.Done || done.FinishedAt == nil {
		t.Errorf("got %+v", done)
	}
	if err := s.Complete(context.Background(), running); !errors.Is(err, ErrLeaseLost) {
		t.Errorf("completing twice: err = %v", err)
	}
}

func TestFailKeepsTheReason(t *testing.T) {
	s := newStore(t)
	enqueue(t, s, job.New{})
	running, _ := claim(t, s)
	if err := s.Fail(context.Background(), running, "bank said no\x00"+strings.Repeat("é", maxError)); err != nil {
		t.Fatal(err)
	}
	failed := get(t, s, running.ID)
	if failed.State != job.Failed || !strings.HasPrefix(failed.LastError, "bank said noé") {
		t.Errorf("got %s %q", failed.State, failed.LastError[:30])
	}
	if len(failed.LastError) > maxError+3 {
		t.Errorf("error has %d bytes", len(failed.LastError))
	}
}

func TestAnOldTokenCannotWrite(t *testing.T) {
	s := newStore(t)
	enqueue(t, s, job.New{})
	running, _ := claim(t, s)
	stale := running
	stale.LeaseToken--
	if err := s.Complete(context.Background(), stale); !errors.Is(err, ErrLeaseLost) {
		t.Errorf("complete: %v", err)
	}
	if err := s.Fail(context.Background(), stale, "late"); !errors.Is(err, ErrLeaseLost) {
		t.Errorf("fail: %v", err)
	}
	if got := get(t, s, running.ID); got.State != job.Running {
		t.Errorf("state = %s", got.State)
	}
}
