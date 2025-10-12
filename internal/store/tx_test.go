package store

import (
	"context"
	"testing"

	"kaamdar/internal/job"
)

func TestEnqueueTxFollowsTheTransaction(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	for _, commit := range []bool{false, true} {
		tx, err := s.db.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.EnqueueTx(ctx, tx, job.New{Kind: "ship"}); err != nil {
			t.Fatal(err)
		}
		if commit {
			err = tx.Commit(ctx)
		} else {
			err = tx.Rollback(ctx)
		}
		if err != nil {
			t.Fatal(err)
		}
		jobs, err := s.List(ctx, Filter{})
		if err != nil {
			t.Fatal(err)
		}
		want := 0
		if commit {
			want = 1
		}
		if len(jobs) != want {
			t.Errorf("commit %v: %d jobs", commit, len(jobs))
		}
	}
}
