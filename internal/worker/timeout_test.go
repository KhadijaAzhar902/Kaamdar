package worker

import (
	"context"
	"strings"
	"testing"
	"time"

	"kaamdar/internal/job"
)

func TestAnAttemptThatTakesTooLongFails(t *testing.T) {
	w, s := newWorker(t)
	w.Registry.Handle("slow", func(ctx context.Context, _ job.Job) error {
		<-ctx.Done()
		return ctx.Err()
	})
	// A handler that ignores the cancellation must not count as a success either
	w.Registry.Handle("deaf", func(context.Context, job.Job) error {
		time.Sleep(100 * time.Millisecond)
		return nil
	})
	slow := add(t, s, job.New{Kind: "slow", Timeout: 50 * time.Millisecond, MaxAttempts: 1})
	deaf := add(t, s, job.New{Kind: "deaf", Timeout: 50 * time.Millisecond, MaxAttempts: 1})
	runOne(t, w)
	runOne(t, w)
	expect(t, s, slow.ID, job.Failed)
	if j := expect(t, s, deaf.ID, job.Failed); !strings.Contains(j.LastError, "took longer than 50ms") {
		t.Errorf("error = %q", j.LastError)
	}
}
