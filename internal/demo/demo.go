// Package demo has a few example jobs to try Kaamdar with.
package demo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"time"

	"kaamdar/internal/job"
	"kaamdar/internal/worker"
)

// Register adds the example kinds: greet, order, sleep and flaky.
func Register(r *worker.Registry, log *slog.Logger) {
	r.Handle("greet", func(_ context.Context, j job.Job) error {
		var p struct{ Name string }
		if err := json.Unmarshal(j.Payload, &p); err != nil {
			return worker.Permanent(err)
		}
		if p.Name == "" {
			return worker.Permanent(errors.New("name is missing"))
		}
		log.Info(fmt.Sprintf("Assalam-o-alaikum, %s!", p.Name))
		return nil
	})
	r.Handle("order", orderHandler(log))
	r.Handle("sleep", func(ctx context.Context, j job.Job) error {
		var p struct{ Milliseconds int }
		if err := json.Unmarshal(j.Payload, &p); err != nil {
			return err
		}
		select {
		case <-time.After(time.Duration(p.Milliseconds) * time.Millisecond):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
	r.Handle("flaky", func(context.Context, job.Job) error {
		if rand.IntN(2) == 0 {
			return errors.New("bad luck, try again")
		}
		return nil
	})
}
