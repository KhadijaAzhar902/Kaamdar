package worker

import (
	"context"
	"errors"
	"testing"
	"time"

	"kaamdar/internal/job"
	"kaamdar/internal/retry"
)

func TestOnFailureHearsOnlyTheLastAttempt(t *testing.T) {
	w, s := newWorker(t)
	var heard []string
	w.OnFailure = func(_ context.Context, j job.Job, err error) {
		heard = append(heard, j.Kind+": "+err.Error())
	}
	w.Registry.Handle("bad", func(context.Context, job.Job) error { return errors.New("no") })
	w.Registry.Handle("panics", func(context.Context, job.Job) error { panic("boom") })
	w.Backoff = retry.Policy{Base: time.Millisecond, Max: time.Millisecond}
	added := add(t, s, job.New{Kind: "bad", MaxAttempts: 2})
	runOne(t, w)
	time.Sleep(10 * time.Millisecond)
	if len(heard) != 0 {
		t.Fatalf("heard a retry: %v", heard)
	}
	runOne(t, w)
	expect(t, s, added.ID, job.Failed)
	if len(heard) != 1 || heard[0] != "bad: no" {
		t.Fatalf("heard %v", heard)
	}
	w.OnFailure = func(context.Context, job.Job, error) { panic("the hook itself") }
	add(t, s, job.New{Kind: "panics", MaxAttempts: 1})
	runOne(t, w) // a panicking hook must not take the worker down
}
