package worker

import (
	"context"
	"errors"
	"testing"
	"time"

	"kaamdar/internal/job"
	"kaamdar/internal/retry"
)

func TestAFailedJobIsTriedAgainUntilItsLastAttempt(t *testing.T) {
	w, s := newWorker(t)
	w.Backoff = retry.Policy{Base: time.Millisecond, Max: time.Millisecond}
	calls := 0
	w.Registry.Handle("pay", func(context.Context, job.Job) error {
		calls++
		return errors.New("bank is closed")
	})
	added := add(t, s, job.New{Kind: "pay", MaxAttempts: 3})
	for range 2 {
		runOne(t, w)
		expect(t, s, added.ID, job.Ready)
		time.Sleep(10 * time.Millisecond)
	}
	runOne(t, w)
	if j := expect(t, s, added.ID, job.Failed); j.Attempts != 3 || calls != 3 {
		t.Errorf("attempts %d, calls %d", j.Attempts, calls)
	}
}
