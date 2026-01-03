package store

import (
	"context"
	"errors"
	"testing"
	_ "time/tzdata"

	"kaamdar/internal/db"
	"kaamdar/internal/job"
	"kaamdar/internal/testdb"
)

func TestMain(m *testing.M) { testdb.Main(m) }

func newStore(t testing.TB) *Store {
	t.Helper()
	pool := testdb.New(t)
	if _, err := db.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	return New(pool)
}

func enqueue(t *testing.T, s *Store, n job.New) job.Job {
	t.Helper()
	if n.Kind == "" {
		n.Kind = "test"
	}
	j, err := s.Enqueue(context.Background(), n)
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func TestEnqueue(t *testing.T) {
	s := newStore(t)
	j := enqueue(t, s, job.New{Kind: "greet", Payload: []byte(`{"name":"Ayesha"}`)})
	if j.ID == 0 || j.State != job.Ready || j.Attempts != 0 || j.Queue != job.DefaultQueue {
		t.Errorf("got %+v", j)
	}
	if string(j.Payload) != `{"name": "Ayesha"}` {
		t.Errorf("payload = %s", j.Payload)
	}
}

func TestEnqueueRefusesAnInvalidJob(t *testing.T) {
	s := newStore(t)
	if _, err := s.Enqueue(context.Background(), job.New{}); !errors.Is(err, job.ErrInvalid) {
		t.Errorf("err = %v", err)
	}
}
