package store

import (
	"context"
	"errors"
	"testing"

	"kaamdar/internal/job"
)

func TestAPausedQueueKeepsItsJobs(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	added := enqueue(t, s, job.New{})
	if err := s.Pause(ctx, job.DefaultQueue); err != nil {
		t.Fatal(err)
	}
	if j, ok := claim(t, s); ok {
		t.Fatalf("claimed %d from a paused queue", j.ID)
	}
	if err := s.Resume(ctx, job.DefaultQueue); err != nil {
		t.Fatal(err)
	}
	if j, ok := claim(t, s); !ok || j.ID != added.ID {
		t.Errorf("after resume: %v %v", j.ID, ok)
	}
	if err := s.Pause(ctx, "No Such"); !errors.Is(err, job.ErrInvalid) {
		t.Errorf("bad name: %v", err)
	}
}
