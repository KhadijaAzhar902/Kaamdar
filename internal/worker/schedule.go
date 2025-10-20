package worker

import (
	"context"
	"time"
)

// schedule adds the jobs of due schedules. Every worker does it, so there is no
// scheduler process that could be forgotten or could fail alone.
func (w *Worker) schedule(ctx context.Context) {
	poll := w.Poll
	if poll <= 0 {
		poll = defaultPoll
	}
	for ctx.Err() == nil {
		if _, err := w.Store.FireDue(ctx); err != nil && ctx.Err() == nil {
			w.log().Error("schedule", "error", err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(poll):
		}
	}
}
