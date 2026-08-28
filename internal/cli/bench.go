package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
	"kaamdar/internal/worker"
)

const benchKind = "kaamdar-bench"

// bench measures how fast this database adds and runs jobs that do nothing,
// so that what remains is the cost of Kaamdar itself.
func (a app) bench(ctx context.Context, args []string) error {
	f := a.flags("bench")
	jobs := f.Int("jobs", 10000, "how many jobs to add and run")
	concurrency := f.Int("concurrency", 16, "jobs run at once")
	queue := f.String("queue", "kaamdar-bench", "an empty queue to use; its jobs are deleted afterwards")
	if err := f.Parse(args); err != nil {
		return err
	}
	if *jobs < 1 || *jobs > 1_000_000 || *concurrency < 1 {
		return errors.New("--jobs must be between 1 and 1000000 and --concurrency positive")
	}
	return a.withStoreFor(ctx, *concurrency+4, func(s *store.Store) error {
		if n, err := queueSize(ctx, s, *queue); err != nil {
			return err
		} else if n > 0 {
			return fmt.Errorf("queue %s has %d jobs; bench needs an empty queue, because it deletes them afterwards", *queue, n)
		}
		defer func() {
			if _, err := s.DeleteQueueJobs(context.WithoutCancel(ctx), *queue); err != nil {
				fmt.Fprintln(a.stderr, "kaamdar: could not delete the bench jobs:", err)
			}
		}()

		began := time.Now()
		for added := 0; added < *jobs; {
			b := store.Batch{}
			for ; added < *jobs && len(b.Jobs) < 1000; added++ {
				b.Jobs = append(b.Jobs, job.New{Queue: *queue, Kind: benchKind, MaxAttempts: 1})
			}
			if _, _, err := s.EnqueueBatch(ctx, b); err != nil {
				return err
			}
		}
		addTook := time.Since(began)
		fmt.Fprintf(a.stdout, "added %d jobs in %v: %.0f per second\n", *jobs, addTook.Round(time.Millisecond), float64(*jobs)/addTook.Seconds())

		registry := &worker.Registry{}
		registry.Handle(benchKind, func(context.Context, job.Job) error { return nil })
		metrics := &worker.Metrics{}
		w := &worker.Worker{Store: s, Registry: registry, Queues: []string{*queue}, Concurrency: *concurrency,
			Poll: 10 * time.Millisecond, Metrics: metrics, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
		running, stop := context.WithCancel(ctx)
		stopped := make(chan struct{})
		began = time.Now()
		go func() {
			defer close(stopped)
			_ = w.Run(running)
		}()
		defer func() { stop(); <-stopped }()
		for metrics.Count(benchKind, "done") < uint64(*jobs) {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(20 * time.Millisecond):
			}
		}
		runTook := time.Since(began)
		fmt.Fprintf(a.stdout, "ran %d jobs with %d at once in %v: %.0f per second\n", *jobs, *concurrency,
			runTook.Round(time.Millisecond), float64(*jobs)/runTook.Seconds())
		return nil
	})
}

func queueSize(ctx context.Context, s *store.Store, queue string) (int, error) {
	stats, err := s.Stats(ctx)
	if err != nil {
		return 0, err
	}
	for _, q := range stats {
		if q.Queue == queue {
			total := 0
			for _, n := range q.Counts {
				total += n
			}
			return total, nil
		}
	}
	return 0, nil
}
