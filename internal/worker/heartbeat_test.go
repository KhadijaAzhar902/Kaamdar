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
