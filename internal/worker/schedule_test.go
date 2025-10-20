package worker

import (
	"context"
	"testing"
	"time"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

func TestAWorkerRunsScheduledJobs(t *testing.T) {
	w, s := newWorker(t)
	w.Poll = 20 * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	ran := false
	w.Registry.Handle("tick", func(context.Context, job.Job) error {
		ran = true
		cancel()
		return nil
	})
	if _, err := s.PutSchedule(ctx, store.Schedule{Name: "every-minute", Cron: "* * * * *", Kind: "tick"}); err != nil {
		t.Fatal(err)
	}
	// Make it due now instead of waiting for the next minute
	if err := s.FireNow(ctx, "every-minute"); err != nil {
		t.Fatal(err)
	}
	if err := w.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if !ran {
		t.Error("the scheduled job did not run")
	}
}
