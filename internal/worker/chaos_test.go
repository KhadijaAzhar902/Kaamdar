package worker

import (
	"context"
	"io"
	"log/slog"
	"math/rand/v2"
	"testing"
	"time"

	"kaamdar/internal/job"
	"kaamdar/internal/retry"
	"kaamdar/internal/store"
)

// TestNothingIsLostWhileWorkersKeepDying runs many jobs of three steps while
// workers are stopped without warning and replaced, and handlers fail at random.
// Afterwards every job must be done and every step saved exactly once.
func TestNothingIsLostWhileWorkersKeepDying(t *testing.T) {
	if testing.Short() {
		t.Skip("takes a while")
	}
	base, s := newWorker(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	const jobs = 80
	registry := &Registry{}
	registry.Handle("three-steps", func(ctx context.Context, _ job.Job) error {
		for _, name := range []string{"one", "two", "three"} {
			_, err := Step(ctx, name, func(context.Context) (string, error) {
				time.Sleep(time.Duration(rand.IntN(10)) * time.Millisecond)
				if rand.IntN(20) == 0 {
					return "", context.DeadlineExceeded // some service did not answer
				}
				return name, nil
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
	for range jobs {
		add(t, s, job.New{Kind: "three-steps", MaxAttempts: 100})
	}

	finished := func() int {
		stats, err := s.Stats(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return stats[0].Counts[job.Done]
	}
	kills := 0
	for finished() < jobs {
		if ctx.Err() != nil {
			t.Fatalf("only %d of %d jobs finished", finished(), jobs)
		}
		// Grace of a nanosecond: the worker is torn down in the middle of its jobs
		w := &Worker{Store: base.Store, Registry: registry, Concurrency: 4, Grace: time.Nanosecond,
			Poll: 10 * time.Millisecond, Lease: 500 * time.Millisecond,
			Backoff: retry.Policy{Base: time.Millisecond, Max: 5 * time.Millisecond},
			Logger:  slog.New(slog.NewTextHandler(io.Discard, nil))}
		life, end := context.WithTimeout(ctx, time.Duration(50+rand.IntN(150))*time.Millisecond)
		if err := w.Run(life); err != nil {
			t.Fatal(err)
		}
		end()
		kills++
	}

	all, err := s.List(ctx, listAll)
	if err != nil || len(all) != jobs {
		t.Fatalf("%d jobs, %v", len(all), err)
	}
	for _, j := range all {
		steps, err := s.Steps(ctx, j.ID)
		if err != nil {
			t.Fatal(err)
		}
		if j.State != job.Done || len(steps) != 3 {
			t.Errorf("job %d: %s with %d steps", j.ID, j.State, len(steps))
		}
	}
	t.Logf("%d jobs survived %d workers", jobs, kills)
}

var listAll = store.Filter{Limit: 200}
