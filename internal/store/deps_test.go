package store

import (
	"context"
	"errors"
	"testing"

	"kaamdar/internal/job"
)

func TestAJobWaitsForTheJobsItNeeds(t *testing.T) {
	s := newStore(t)
	first := enqueue(t, s, job.New{})
	second := enqueue(t, s, job.New{})
	after := enqueue(t, s, job.New{After: []int64{second.ID, first.ID, first.ID}})
	if after.State != job.Waiting || after.Pending != 2 {
		t.Fatalf("state %s, waiting for %d", after.State, after.Pending)
	}
	// Only the two it waits for can be claimed
	for range 2 {
		if j, ok := claim(t, s); !ok || j.ID == after.ID {
			t.Fatalf("claimed %d, %v", j.ID, ok)
		}
	}
	if _, ok := claim(t, s); ok {
		t.Error("a waiting job was claimed")
	}
}

func TestAJobAfterFinishedJobsIsReadyAtOnce(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	enqueue(t, s, job.New{})
	done, _ := claim(t, s)
	if err := s.Complete(ctx, done); err != nil {
		t.Fatal(err)
	}
	if j := enqueue(t, s, job.New{After: []int64{done.ID}}); j.State != job.Ready || j.Pending != 0 {
		t.Errorf("state %s, waiting for %d", j.State, j.Pending)
	}
}

func TestWaitingForAMissingOrCancelledJobIsRefused(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	cancelled := enqueue(t, s, job.New{})
	if err := s.Cancel(ctx, cancelled.ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{cancelled.ID, 999} {
		if _, err := s.Enqueue(ctx, job.New{Kind: "test", After: []int64{id}}); !errors.Is(err, job.ErrInvalid) {
			t.Errorf("after %d: %v", id, err)
		}
	}
}

func TestTheLastFinishedJobReleasesTheWaitingOne(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	first := enqueue(t, s, job.New{})
	second := enqueue(t, s, job.New{})
	after := enqueue(t, s, job.New{After: []int64{first.ID, second.ID}})
	for i := range 2 {
		j, _ := claim(t, s)
		if err := s.Complete(ctx, j); err != nil {
			t.Fatal(err)
		}
		got := get(t, s, after.ID)
		if want := []job.State{job.Waiting, job.Ready}[i]; got.State != want || got.Pending != 1-i {
			t.Errorf("after %d done: %s, waiting for %d", i+1, got.State, got.Pending)
		}
	}
}

func TestAFailedJobKeepsTheOthersWaiting(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	first := enqueue(t, s, job.New{MaxAttempts: 1})
	after := enqueue(t, s, job.New{After: []int64{first.ID}})
	j, _ := claim(t, s)
	if err := s.Fail(ctx, j, "broken"); err != nil {
		t.Fatal(err)
	}
	if got := get(t, s, after.ID); got.State != job.Waiting {
		t.Fatalf("state %s", got.State)
	}
	// Once repaired and run again, the waiting job goes on
	if err := s.RunAgain(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	j, _ = claim(t, s)
	if err := s.Complete(ctx, j); err != nil {
		t.Fatal(err)
	}
	if got := get(t, s, after.ID); got.State != job.Ready {
		t.Errorf("state %s", got.State)
	}
}

func TestCancellingAJobCancelsTheChainBehindIt(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	first := enqueue(t, s, job.New{})
	second := enqueue(t, s, job.New{After: []int64{first.ID}})
	third := enqueue(t, s, job.New{After: []int64{second.ID}})
	if err := s.Cancel(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{second.ID, third.ID} {
		if got := get(t, s, id); got.State != job.Cancelled || got.LastError == "" {
			t.Errorf("job %d: %s %q", id, got.State, got.LastError)
		}
	}
}

func TestRunningACancelledJobAgainWaitsAgain(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	first := enqueue(t, s, job.New{})
	after := enqueue(t, s, job.New{After: []int64{first.ID}})
	if err := s.Cancel(ctx, after.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.RunAgain(ctx, after.ID); err != nil {
		t.Fatal(err)
	}
	if got := get(t, s, after.ID); got.State != job.Waiting || got.Pending != 1 {
		t.Errorf("%s, waiting for %d", got.State, got.Pending)
	}
}

func TestRunAgainExplainsACancelledJobToWaitFor(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	first := enqueue(t, s, job.New{})
	after := enqueue(t, s, job.New{After: []int64{first.ID}})
	if err := s.Cancel(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.RunAgain(ctx, after.ID); !errors.Is(err, ErrState) {
		t.Fatalf("got %v", err)
	}
	// In the right order both run again
	for _, id := range []int64{first.ID, after.ID} {
		if err := s.RunAgain(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLinksGoBothWays(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	first := enqueue(t, s, job.New{Kind: "a"})
	after := enqueue(t, s, job.New{Kind: "b", After: []int64{first.ID}})
	waits, needed, err := s.Links(ctx, after.ID)
	if err != nil || len(waits) != 1 || waits[0].ID != first.ID || waits[0].State != job.Ready || len(needed) != 0 {
		t.Errorf("%+v %+v %v", waits, needed, err)
	}
	if _, needed, _ := s.Links(ctx, first.ID); len(needed) != 1 || needed[0].Kind != "b" {
		t.Errorf("%+v", needed)
	}
}
