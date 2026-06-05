package worker

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// snooze is returned by Sleep to tell the worker to put the job aside.
type snooze struct {
	until  time.Time
	signal string // the signal it waits for, if any
}

func (s snooze) Error() string { return "sleeping until " + s.until.UTC().Format(time.RFC3339) }

// MaxSleep is the longest a job may sleep in one go.
const MaxSleep = 366 * 24 * time.Hour

// Sleep pauses a job for d without holding a worker. The handler returns at
// once with an error that the worker understands: return it as it is. The job
// is run again after d, and then Sleep with the same name returns nil, so that
// the handler goes on past it. Put the work before Sleep into steps, so that
// it is not done twice.
//
// The wake-up time comes from the clock of the worker, so clocks that differ
// between machines make the sleep shorter or longer by that much.
func Sleep(ctx context.Context, name string, d time.Duration) error {
	if name == "" || d < 0 || d > MaxSleep {
		return Permanent(fmt.Errorf("worker: Sleep needs a name and a duration up to %v", MaxSleep))
	}
	wake, err := Step(ctx, "sleep:"+name, func(context.Context) (time.Time, error) {
		return time.Now().Add(d), nil
	})
	if err != nil {
		return err
	}
	if time.Now().Before(wake) {
		return snooze{until: wake}
	}
	return nil
}

func asSnooze(err error) (snooze, bool) {
	var s snooze
	return s, errors.As(err, &s)
}

func isSnooze(err error) bool {
	_, ok := asSnooze(err)
	return ok
}
