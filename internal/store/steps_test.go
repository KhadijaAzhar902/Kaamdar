package store

import (
	"context"
	"errors"
	"testing"

	"kaamdar/internal/job"
)

func TestSaveStep(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	enqueue(t, s, job.New{})
	running, _ := claim(t, s)
	for _, result := range []string{`"first"`, `"second"`} {
		if err := s.SaveStep(ctx, running, "charge", []byte(result)); err != nil {
			t.Fatal(err)
		}
	}
	steps, err := s.Steps(ctx, running.ID)
	if err != nil || string(steps["charge"]) != `"first"` || len(steps) != 1 {
		t.Errorf("steps = %s, %v", steps, err)
	}
	stale := running
	stale.LeaseToken--
	if err := s.SaveStep(ctx, stale, "receipt", []byte(`1`)); !errors.Is(err, ErrLeaseLost) {
		t.Errorf("stale worker: %v", err)
	}
}
