package store

import (
	"context"
	"testing"

	"kaamdar/internal/job"
)

// failed adds n jobs to a queue and lets every one of them fail.
func failed(t *testing.T, s *Store, queue string, n int) {
	t.Helper()
	_, err := s.db.Exec(context.Background(), `
		INSERT INTO jobs (queue, kind, payload, max_attempts, state, attempts, finished_at)
		SELECT $1, 'test', '{}', 1, 'failed', 1, now() FROM generate_series(1, $2::int)`, queue, n)
	if err != nil {
		t.Fatal(err)
	}
}

func count(t *testing.T, s *Store, state job.State) (n int) {
	t.Helper()
	err := s.db.QueryRow(context.Background(), `SELECT count(*) FROM jobs WHERE state = $1`, state).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestRetryFailedTakesOnlyMatchingJobs(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	failed(t, s, "mail", batch+5)
	failed(t, s, "other", 2)
	if n, err := s.RetryFailed(ctx, Match{Queue: "mail"}); err != nil || n != batch+5 {
		t.Fatal(n, err)
	}
	if ready, still := count(t, s, job.Ready), count(t, s, job.Failed); ready != batch+5 || still != 2 {
		t.Errorf("%d ready, %d failed", ready, still)
	}
}

func TestCancelMatchingAlsoStopsRunningJobs(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	enqueue(t, s, job.New{Kind: "report"})
	enqueue(t, s, job.New{Kind: "report"})
	enqueue(t, s, job.New{Kind: "mail"})
	running, _ := claim(t, s)
	if n, err := s.CancelMatching(ctx, Match{Kind: "report"}); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	if err := s.Complete(ctx, running); err == nil {
		t.Error("a cancelled job could be completed")
	}
	if n := count(t, s, job.Ready); n != 1 {
		t.Errorf("%d left", n)
	}
}
