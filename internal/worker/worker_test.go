package worker

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	"kaamdar/internal/db"
	"kaamdar/internal/job"
	"kaamdar/internal/store"
	"kaamdar/internal/testdb"
)

func TestMain(m *testing.M) { testdb.Main(m) }

func newWorker(t *testing.T) (*Worker, *store.Store) {
	t.Helper()
	pool := testdb.New(t)
	if _, err := db.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	s := store.New(pool)
	return &Worker{Store: s, Registry: &Registry{}, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}, s
}

func add(t *testing.T, s *store.Store, n job.New) job.Job {
	t.Helper()
	j, err := s.Enqueue(context.Background(), n)
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func runOne(t *testing.T, w *Worker) bool {
	t.Helper()
	ran, err := w.RunOne(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return ran
}

func expect(t *testing.T, s *store.Store, id int64, state job.State) job.Job {
	t.Helper()
	j, err := s.Get(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if j.State != state {
		t.Fatalf("state = %s (%s), want %s", j.State, j.LastError, state)
	}
	return j
}

func TestRunOne(t *testing.T) {
	w, s := newWorker(t)
	var got string
	w.Registry.Handle("greet", func(_ context.Context, j job.Job) error {
		got = string(j.Payload)
		return nil
	})
	added := add(t, s, job.New{Kind: "greet", Payload: []byte(`"salaam"`)})
	if !runOne(t, w) {
		t.Fatal("no job ran")
	}
	expect(t, s, added.ID, job.Done)
	if got != `"salaam"` {
		t.Errorf("payload = %s", got)
	}
	if runOne(t, w) {
		t.Error("ran a second job")
	}
}

func TestRunOneRecordsAFailure(t *testing.T) {
	w, s := newWorker(t)
	w.Registry.Handle("pay", func(context.Context, job.Job) error { return errors.New("card declined") })
	added := add(t, s, job.New{Kind: "pay", MaxAttempts: 1})
	runOne(t, w)
	if j := expect(t, s, added.ID, job.Failed); j.LastError != "card declined" {
		t.Errorf("error = %q", j.LastError)
	}
}

func TestWorkerWithoutHandlersTakesNothing(t *testing.T) {
	w, s := newWorker(t)
	added := add(t, s, job.New{Kind: "greet"})
	if runOne(t, w) {
		t.Error("ran a job")
	}
	expect(t, s, added.ID, job.Ready)
}

func TestAPanicFailsOnlyItsJob(t *testing.T) {
	w, s := newWorker(t)
	w.Registry.Handle("boom", func(context.Context, job.Job) error { panic("out of cheese") })
	added := add(t, s, job.New{Kind: "boom", MaxAttempts: 1})
	runOne(t, w)
	if j := expect(t, s, added.ID, job.Failed); !strings.HasPrefix(j.LastError, "handler panicked: out of cheese") {
		t.Errorf("error = %q", j.LastError)
	}
}
