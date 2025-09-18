package worker

import (
	"context"
	"errors"
	"time"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

// heartbeat keeps the lease of j alive until ctx ends. When the lease is lost,
// it cancels the handler so that no more work is done for nothing.
func (w *Worker) heartbeat(ctx context.Context, j job.Job, lost context.CancelCauseFunc) {
	ticker := time.NewTicker(w.lease() / 3)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		switch err := w.Store.Heartbeat(ctx, j, w.lease()); {
		case errors.Is(err, store.ErrLeaseLost):
			lost(store.ErrLeaseLost)
			return
		case err != nil && ctx.Err() == nil:
			w.log().Warn("heartbeat", "job", j.ID, "error", err)
		}
	}
}
