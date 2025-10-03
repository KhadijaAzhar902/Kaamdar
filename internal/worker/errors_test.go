package worker

import (
	"context"
	"errors"
	"testing"
	"time"

	"kaamdar/internal/job"
)

func TestAPermanentErrorIsNotRetried(t *testing.T) {
	w, s := newWorker(t)
	w.Registry.Handle("parse", func(context.Context, job.Job) error {
		return Permanent(errors.New("not a phone number"))
	})
	added := add(t, s, job.New{Kind: "parse"})
	runOne(t, w)
	if j := expect(t, s, added.ID, job.Failed); j.Attempts != 1 || j.LastError != "not a phone number" {
		t.Errorf("got %+v", j)
	}
}

func TestRetryAfterSetsTheWait(t *testing.T) {
	w, s := newWorker(t)
	w.Registry.Handle("sms", func(context.Context, job.Job) error {
		return RetryAfter(errors.New("too many messages"), time.Hour)
	})
	added := add(t, s, job.New{Kind: "sms"})
	runOne(t, w)
	if j := expect(t, s, added.ID, job.Ready); time.Until(j.RunAt) < 50*time.Minute {
		t.Errorf("runs at %v", j.RunAt)
	}
}

func TestWrappingNothingIsStillNothing(t *testing.T) {
	if Permanent(nil) != nil || RetryAfter(nil, time.Second) != nil {
		t.Error("want nil")
	}
}
