package store

import (
	"context"
	"errors"
	"testing"
	"time"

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

func TestPurgeKeepsWhatStillMatters(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	for range 3 {
		enqueue(t, s, job.New{})
	}
	done, _ := claim(t, s)
	failed, _ := claim(t, s)
	if err := s.Complete(ctx, done); err != nil {
		t.Fatal(err)
	}
	if err := s.Fail(ctx, failed, "look at me"); err != nil {
		t.Fatal(err)
	}
	if n, err := s.Purge(ctx, time.Hour); n != 0 || err != nil {
		t.Fatalf("too new: %d, %v", n, err)
	}
	if _, err := s.db.Exec(ctx, `UPDATE jobs SET finished_at = now() - interval '2 days'`); err != nil {
		t.Fatal(err)
	}
	if n, err := s.Purge(ctx, time.Hour); n != 1 || err != nil {
		t.Fatalf("purged %d, %v", n, err)
	}
	if _, err := s.Get(ctx, done.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("the done job: %v", err)
	}
	if get(t, s, failed.ID).State != job.Failed {
		t.Error("the failed job is gone")
	}
}
