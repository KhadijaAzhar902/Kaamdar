package store

import (
	"context"
	"errors"
	"testing"

	"kaamdar/internal/job"
)

func TestCancel(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	waiting := enqueue(t, s, job.New{Queue: "later"})
	enqueue(t, s, job.New{})
	running, _ := claim(t, s)
	for _, id := range []int64{waiting.ID, running.ID} {
		if err := s.Cancel(ctx, id); err != nil {
			t.Fatal(err)
		}
		if got := get(t, s, id); got.State != job.Cancelled {
			t.Errorf("state = %s", got.State)
		}
	}
	if err := s.Complete(ctx, running); !errors.Is(err, ErrLeaseLost) {
		t.Errorf("a cancelled job could be completed: %v", err)
	}
	if err := s.Cancel(ctx, waiting.ID); !errors.Is(err, ErrState) {
		t.Errorf("cancel twice: %v", err)
	}
	if err := s.Cancel(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown job: %v", err)
	}
}

func TestRunAgain(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	added := enqueue(t, s, job.New{})
	if err := s.RunAgain(ctx, added.ID); !errors.Is(err, ErrState) {
		t.Errorf("a waiting job: %v", err)
	}
	running, _ := claim(t, s)
	if err := s.Fail(ctx, running, "no"); err != nil {
		t.Fatal(err)
	}
	if err := s.RunAgain(ctx, added.ID); err != nil {
		t.Fatal(err)
	}
	if got := get(t, s, added.ID); got.State != job.Ready || got.Attempts != 0 || got.FinishedAt != nil {
		t.Errorf("got %+v", got)
	}
}
