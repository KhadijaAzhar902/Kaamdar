package worker

import (
	"errors"
	"time"
)

type permanent struct{ error }

func (p permanent) Unwrap() error { return p.error }

// Permanent marks an error that no further attempt can repair, such as a
// payload that makes no sense. The job fails at once.
func Permanent(err error) error {
	if err == nil {
		return nil
	}
	return permanent{err}
}

func isPermanent(err error) bool {
	var p permanent
	return errors.As(err, &p)
}

type later struct {
	error
	wait time.Duration
}

func (l later) Unwrap() error { return l.error }

// RetryAfter asks for the next attempt after wait instead of the usual backoff,
// for example when a service says when it will answer again.
func RetryAfter(err error, wait time.Duration) error {
	if err == nil {
		return nil
	}
	return later{err, wait}
}

func (w *Worker) delay(err error, attempt int) time.Duration {
	var l later
	if errors.As(err, &l) {
		return l.wait
	}
	return w.Backoff.Delay(attempt)
}
