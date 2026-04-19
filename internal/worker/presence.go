package worker

import (
	"context"
	"time"

	"kaamdar/internal/store"
)

// Version is written into the list of workers, so that an operator can see
// which processes still run an old build during an update.
var Version = "dev"

// presence keeps the row of this worker up to date until ctx ends, then
// removes it.
func (w *Worker) presence(ctx context.Context) {
	info := store.WorkerInfo{ID: w.id(), Queues: w.queues(), Kinds: w.Registry.Kinds(),
		Concurrency: max(w.Concurrency, 1), Version: Version}
	for {
		if err := w.Store.SeeWorker(ctx, info); err != nil && ctx.Err() == nil {
			w.log().Warn("update the list of workers", "error", err)
		}
		select {
		case <-ctx.Done():
			gone, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			if err := w.Store.ForgetWorker(gone, info.ID); err != nil {
				w.log().Warn("leave the list of workers", "error", err)
			}
			return
		case <-time.After(w.lease() / 3):
		}
	}
}
