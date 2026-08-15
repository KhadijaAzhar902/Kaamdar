package worker

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"kaamdar/internal/db"
	"kaamdar/internal/job"
	"kaamdar/internal/retry"
	"kaamdar/internal/store"
	"kaamdar/internal/testdb"
)

// TestNothingIsLostWhenTheDatabaseDropsConnections cuts every connection of a
// running worker again and again, as a database failover or a restarting
// proxy would. Afterwards every job must be done and every step saved once.
func TestNothingIsLostWhenTheDatabaseDropsConnections(t *testing.T) {
	if testing.Short() {
		t.Skip("takes a while")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	url := testdb.URL(t)
	// Only this test's connections are cut: other tests share the server.
	name := fmt.Sprintf("kaamdar-chaos-%d", rand.Int64())
	victim, err := pgxpool.New(ctx, url+"&application_name="+name)
	if err != nil {
		t.Fatal(err)
	}
	defer victim.Close()
	if _, err := db.Migrate(ctx, victim); err != nil {
		t.Fatal(err)
	}
	observer, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer observer.Close()
	watch := store.New(observer)

	const jobs = 60
	registry := &Registry{}
	registry.Handle("three-steps", func(ctx context.Context, _ job.Job) error {
		for _, step := range []string{"one", "two", "three"} {
			if _, err := Step(ctx, step, func(context.Context) (string, error) {
				time.Sleep(time.Duration(rand.IntN(20)) * time.Millisecond)
				return step, nil
			}); err != nil {
				return err
			}
		}
		return nil
	})
	for range jobs {
		if _, err := watch.Enqueue(ctx, job.New{Kind: "three-steps", MaxAttempts: 100}); err != nil {
			t.Fatal(err)
		}
	}

	var cuts atomic.Int64
	stopCutting := make(chan struct{})
	cutting := make(chan struct{})
	go func() {
		defer close(cutting)
		for {
			select {
			case <-stopCutting:
				return
			case <-time.After(time.Duration(150+rand.IntN(250)) * time.Millisecond):
			}
			var n int64
			err := observer.QueryRow(ctx, `SELECT count(pg_terminate_backend(pid)) FROM pg_stat_activity WHERE application_name = $1`, name).Scan(&n)
			if err == nil {
				cuts.Add(n)
			}
		}
	}()
	w := &Worker{Store: store.New(victim), Registry: registry, Concurrency: 4, Lease: 2 * time.Second,
		Poll: 50 * time.Millisecond, Backoff: retry.Policy{Base: time.Millisecond, Max: 10 * time.Millisecond},
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	running, stop := context.WithCancel(ctx)
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		_ = w.Run(running)
	}()

	for {
		stats, err := watch.Stats(ctx)
		if err != nil {
			t.Fatal(err)
		}
		done := 0
		for _, q := range stats {
			done += q.Counts[job.Done]
		}
		if done == jobs {
			break
		}
		if ctx.Err() != nil {
			t.Fatalf("only %d of %d jobs finished after %d cut connections", done, jobs, cuts.Load())
		}
		time.Sleep(100 * time.Millisecond)
	}
	close(stopCutting)
	<-cutting
	stop()
	<-stopped

	all, err := watch.List(ctx, listAll)
	if err != nil || len(all) != jobs {
		t.Fatalf("%d jobs, %v", len(all), err)
	}
	for _, j := range all {
		steps, err := watch.Steps(ctx, j.ID)
		if err != nil {
			t.Fatal(err)
		}
		if j.State != job.Done || len(steps) != 3 {
			t.Errorf("job %d: %s with %d steps", j.ID, j.State, len(steps))
		}
	}
	if cuts.Load() == 0 {
		t.Error("no connection was cut; the test proved nothing")
	}
	t.Logf("%d jobs survived %d cut connections", jobs, cuts.Load())
}
