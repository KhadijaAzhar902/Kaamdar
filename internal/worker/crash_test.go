package worker

import (
	"context"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"testing"
	"time"

	"kaamdar/internal/db"
	"kaamdar/internal/job"
	"kaamdar/internal/store"
	"kaamdar/internal/testdb"
)

const victimURL = "KAAMDAR_VICTIM_URL"

// TestVictim is not a test of its own. TestAKilledWorkerLosesNothing runs it in
// a separate process and kills that process in the middle of the job.
func TestVictim(t *testing.T) {
	url := os.Getenv(victimURL)
	if url == "" {
		t.Skip("only runs as a helper process")
	}
	pool, err := db.Open(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	w := &Worker{Store: store.New(pool), Registry: &Registry{}, Lease: time.Second,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	w.Registry.Handle("work", func(context.Context, job.Job) error {
		time.Sleep(time.Minute)
		return nil
	})
	_, _ = w.RunOne(context.Background())
}

func TestAKilledWorkerLosesNothing(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	url := testdb.URL(t)
	pool, err := db.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	s := store.New(pool)
	added := add(t, s, job.New{Kind: "work"})

	victim := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestVictim$")
	victim.Env = append(os.Environ(), victimURL+"="+url)
	if err := victim.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = victim.Process.Kill() }()
	for {
		j, err := s.Get(ctx, added.ID)
		if err != nil {
			t.Fatal(err)
		}
		if j.State == job.Running {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := victim.Process.Kill(); err != nil { // no chance to clean up
		t.Fatal(err)
	}
	_ = victim.Wait()

	survivor := &Worker{Store: s, Registry: &Registry{}, Poll: 50 * time.Millisecond, Lease: time.Second,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	run, stop := context.WithCancel(ctx)
	defer stop()
	survivor.Registry.Handle("work", func(context.Context, job.Job) error {
		stop()
		return nil
	})
	if err := survivor.Run(run); err != nil {
		t.Fatal(err)
	}
	if j := expect(t, s, added.ID, job.Done); j.Attempts != 2 {
		t.Errorf("attempts = %d, want 2", j.Attempts)
	}
}
