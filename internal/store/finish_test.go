package store

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"kaamdar/internal/job"
)

func get(t *testing.T, s *Store, id int64) job.Job {
	t.Helper()
	j, err := s.Get(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func TestComplete(t *testing.T) {
	s := newStore(t)
	enqueue(t, s, job.New{})
	running, _ := claim(t, s)
	if err := s.Complete(context.Background(), running); err != nil {
		t.Fatal(err)
	}
	done := get(t, s, running.ID)
	if done.State != job.Done || done.FinishedAt == nil {
		t.Errorf("got %+v", done)
	}
	if err := s.Complete(context.Background(), running); !errors.Is(err, ErrLeaseLost) {
		t.Errorf("completing twice: err = %v", err)
	}
}

func TestFailKeepsTheReason(t *testing.T) {
	s := newStore(t)
	enqueue(t, s, job.New{})
	running, _ := claim(t, s)
	if err := s.Fail(context.Background(), running, "bank said no\x00"+strings.Repeat("é", maxError)); err != nil {
		t.Fatal(err)
	}
	failed := get(t, s, running.ID)
	if failed.State != job.Failed || !strings.HasPrefix(failed.LastError, "bank said noé") {
		t.Errorf("got %s %q", failed.State, failed.LastError[:30])
	}
	if len(failed.LastError) > maxError+3 {
		t.Errorf("error has %d bytes", len(failed.LastError))
	}
}

func TestAnOldTokenCannotWrite(t *testing.T) {
	s := newStore(t)
	enqueue(t, s, job.New{})
	running, _ := claim(t, s)
	stale := running
	stale.LeaseToken--
	if err := s.Complete(context.Background(), stale); !errors.Is(err, ErrLeaseLost) {
		t.Errorf("complete: %v", err)
	}
	if err := s.Fail(context.Background(), stale, "late"); !errors.Is(err, ErrLeaseLost) {
		t.Errorf("fail: %v", err)
	}
	if got := get(t, s, running.ID); got.State != job.Running {
		t.Errorf("state = %s", got.State)
	}
}

func TestRetryWaitsBeforeTheNextAttempt(t *testing.T) {
	s := newStore(t)
	enqueue(t, s, job.New{})
	running, _ := claim(t, s)
	if err := s.Retry(context.Background(), running, "busy", time.Hour); err != nil {
		t.Fatal(err)
	}
	got := get(t, s, running.ID)
	if got.State != job.Ready || got.LastError != "busy" || time.Until(got.RunAt) < 50*time.Minute {
		t.Errorf("got %+v", got)
	}
	if _, ok := claim(t, s); ok {
		t.Error("claimed before its time")
	}
}

func TestCompleteSavesTheResult(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	enqueue(t, s, job.New{})
	j, _ := claim(t, s)
	if err := s.CompleteWith(ctx, j, json.RawMessage("nope")); !errors.Is(err, job.ErrInvalid) {
		t.Errorf("not JSON: %v", err)
	}
	if err := s.CompleteWith(ctx, j, json.RawMessage(`{"rows":42}`)); err != nil {
		t.Fatal(err)
	}
	if got := get(t, s, j.ID); string(got.Result) != `{"rows": 42}` {
		t.Errorf("result %s", got.Result)
	}
}

func TestSnoozeDoesNotCountTheAttempt(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	enqueue(t, s, job.New{MaxAttempts: 1})
	j, _ := claim(t, s)
	if err := s.Snooze(ctx, j, time.Now().Add(time.Hour), ""); err != nil {
		t.Fatal(err)
	}
	got := get(t, s, j.ID)
	if got.State != job.Ready || got.Attempts != 0 || time.Until(got.RunAt) < 50*time.Minute {
		t.Errorf("%s, %d attempts, runs at %v", got.State, got.Attempts, got.RunAt)
	}
	if _, ok := claim(t, s); ok {
		t.Error("a snoozing job was claimed")
	}
}
