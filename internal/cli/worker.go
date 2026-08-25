package cli

import (
	"context"
	"errors"
	"strings"
	"time"

	"kaamdar/internal/config"
	"kaamdar/internal/demo"
	"kaamdar/internal/store"
	"kaamdar/internal/worker"
)

func (a app) worker(ctx context.Context, args []string) error {
	f := a.flags("worker")
	queues := f.String("queues", "default", "comma separated list of queues")
	concurrency := f.Int("concurrency", 4, "how many jobs to run at once")
	keep := f.Duration("keep", 7*24*time.Hour, "how long finished jobs stay, 0 for forever")
	lease := f.Duration("lease", store.DefaultLease, "how long a job stays with a worker that stops answering")
	grace := f.Duration("grace", 30*time.Second, "time for running jobs to finish when stopping")
	poll := f.Duration("poll", time.Second, "how often an idle worker looks for jobs, besides being woken")
	metricsAddr := f.String("metrics-addr", "", "serve this worker's numbers for Prometheus here, such as :9187")
	if err := f.Parse(args); err != nil {
		return err
	}
	if *lease < 3*time.Second || *grace <= 0 || *poll <= 0 || *concurrency < 1 {
		return errors.New("--lease must be at least 3s; --grace, --poll and --concurrency must be positive")
	}
	log, err := config.Logger(a.getenv, a.stderr)
	if err != nil {
		return err
	}
	worker.Version = Version
	registry := &worker.Registry{}
	demo.Register(registry, log)
	var metrics *worker.Metrics
	if *metricsAddr != "" {
		metrics = &worker.Metrics{}
		_, stop, err := serveMetrics(ctx, *metricsAddr, metrics, log)
		if err != nil {
			return err
		}
		defer stop()
	}
	return a.withStoreFor(ctx, *concurrency+4, func(s *store.Store) error {
		w := &worker.Worker{Metrics: metrics, Store: s, Registry: registry, Queues: strings.Split(*queues, ","), Logger: log,
			Concurrency: *concurrency, Keep: *keep, Lease: *lease, Grace: *grace, Poll: *poll}
		log.Info("worker started", "queues", *queues, "kinds", registry.Kinds())
		err := w.Run(ctx)
		log.Info("worker stopped")
		return err
	})
}
