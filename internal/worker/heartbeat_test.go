package worker

import (
	"context"
	"testing"
	"time"

	"kaamdar/internal/job"
)

func TestALongJobKeepsItsLease(t *testing.T) {
	w, s := newWorker(t)
	w.Lease = 3 * time.Second // long enough to survive a stalled machine
	w.Registry.Handle("slow", func(ctx context.Context, _ job.Job) error {
		time.Sleep(4 * time.Second)
		if moved, err := s.Rescue(context.Background()); err != nil || moved != 0 {
			t.Errorf("rescue moved %d jobs, %v", moved, err)
		}
		return ctx.Err()
	})
	added := add(t, s, job.New{Kind: "slow"})
	runOne(t, w)
	expect(t, s, added.ID, job.Done)
}

func TestAHandlerIsStoppedWhenItsJobIsTakenAway(t *testing.T) {
	w, s := newWorker(t)
	w.Lease = 150 * time.Millisecond
	started := make(chan job.Job)
	var cancelled bool
	w.Registry.Handle("slow", func(ctx context.Context, j job.Job) error {
		started <- j
		select {
		case <-ctx.Done():
			cancelled = true
		case <-time.After(5 * time.Second):
		}
		return nil
	})
	added := add(t, s, job.New{Kind: "slow"})
	go func() {
		j := <-started
		if err := s.Complete(context.Background(), j); err != nil {
			t.Error(err)
		}
	}()
	runOne(t, w)
	if !cancelled {
		t.Error("the handler was not cancelled")
	}
	expect(t, s, added.ID, job.Done)
}
