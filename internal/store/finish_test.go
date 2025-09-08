package store

import (
	"context"
	"errors"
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
	if err := s.Complete(context.Background(), running); !errors.Is(err, ErrNotRunning) {
		t.Errorf("completing twice: err = %v", err)
	}
}
