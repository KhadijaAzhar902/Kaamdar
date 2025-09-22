package cli

import (
	"context"
	"log/slog"
	"strings"

	"kaamdar/internal/demo"
	"kaamdar/internal/store"
	"kaamdar/internal/worker"
)

func (a app) worker(ctx context.Context, args []string) error {
	f := a.flags("worker")
	queues := f.String("queues", "default", "comma separated list of queues")
	concurrency := f.Int("concurrency", 4, "how many jobs to run at once")
	if err := f.Parse(args); err != nil {
		return err
	}
	log := slog.New(slog.NewTextHandler(a.stderr, nil))
	registry := &worker.Registry{}
	demo.Register(registry, log)
	return a.withStore(ctx, func(s *store.Store) error {
		w := &worker.Worker{Store: s, Registry: registry, Queues: strings.Split(*queues, ","), Logger: log,
			Concurrency: *concurrency}
		log.Info("worker started", "queues", *queues, "kinds", registry.Kinds())
		err := w.Run(ctx)
		log.Info("worker stopped")
		return err
	})
}
