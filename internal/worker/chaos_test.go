package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"strconv"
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

	kills := keepKilling(ctx, t, base.Store, registry, jobs)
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

// keepKilling starts workers and stops them without warning after a short and
// random life, until want jobs are done. It returns how many workers it used.
func keepKilling(ctx context.Context, t *testing.T, s *store.Store, registry *Registry, want int) int {
	t.Helper()
	finished := func() int {
		stats, err := s.Stats(ctx)
		if err != nil {
			t.Fatal(err)
		}
		done := 0
		for _, q := range stats {
			done += q.Counts[job.Done]
		}
		return done
	}
	kills := 0
	for finished() < want {
		if ctx.Err() != nil {
			t.Fatalf("only %d of %d jobs finished", finished(), want)
		}
		// Grace of a nanosecond: the worker is torn down in the middle of its jobs
		w := &Worker{Store: s, Registry: registry, Concurrency: 4, Grace: time.Nanosecond,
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
	return kills
}

// TestWorkflowsSurviveDyingWorkers runs fan-out and join workflows while
// workers keep dying. Every join must start only after all of its parts, and
// see every part's result.
func TestWorkflowsSurviveDyingWorkers(t *testing.T) {
	if testing.Short() {
		t.Skip("takes a while")
	}
	_, s := newWorker(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	const workflows, parts = 6, 8
	registry := &Registry{}
	registry.Handle("part", func(ctx context.Context, j job.Job) error {
		time.Sleep(time.Duration(rand.IntN(10)) * time.Millisecond)
		if rand.IntN(10) == 0 {
			return errors.New("bad luck")
		}
		var n int
		if err := json.Unmarshal(j.Payload, &n); err != nil {
			return Permanent(err)
		}
		return SetResult(ctx, n)
	})
	registry.Handle("join", func(ctx context.Context, _ job.Job) error {
		results, err := DependencyResults(ctx)
		if err != nil {
			return err
		}
		if len(results) != parts {
			return Permanent(fmt.Errorf("started with %d of %d results", len(results), parts))
		}
		sum := 0
		for _, r := range results {
			var n int
			if err := json.Unmarshal(r, &n); err != nil {
				return Permanent(err)
			}
			sum += n
		}
		return SetResult(ctx, sum)
	})
	var joins []int64
	for range workflows {
		b := store.Batch{Then: &job.New{Kind: "join", MaxAttempts: 100}}
		for i := 1; i <= parts; i++ {
			b.Jobs = append(b.Jobs, job.New{Kind: "part", Payload: json.RawMessage(strconv.Itoa(i)), MaxAttempts: 100})
		}
		_, then, err := s.EnqueueBatch(ctx, b)
		if err != nil {
			t.Fatal(err)
		}
		joins = append(joins, then.ID)
	}
	kills := keepKilling(ctx, t, s, registry, workflows*(parts+1))
	for _, id := range joins {
		j, err := s.Get(ctx, id)
		if err != nil || j.State != job.Done || string(j.Result) != "36" {
			t.Errorf("join %d: %s %s %v", id, j.State, j.Result, err)
		}
	}
	t.Logf("%d workflows survived %d workers", workflows, kills)
}
