package cli

import (
	"context"
	"fmt"
	"strings"
	"text/tabwriter"
	"time"

	"kaamdar/internal/store"
)

func (a app) workers(ctx context.Context, _ []string) error {
	return a.withStore(ctx, func(s *store.Store) error {
		workers, err := s.Workers(ctx, store.Silent)
		if err != nil {
			return err
		}
		if len(workers) == 0 {
			fmt.Fprintln(a.stdout, "no workers are running")
			return nil
		}
		table := tabwriter.NewWriter(a.stdout, 0, 8, 2, ' ', 0)
		fmt.Fprintln(table, "WORKER\tQUEUES\tRUNNING\tVERSION\tUP")
		for _, w := range workers {
			fmt.Fprintf(table, "%s\t%s\t%d/%d\t%s\t%s\n", w.ID, strings.Join(w.Queues, ","), w.Running,
				w.Concurrency, w.Version, time.Since(w.StartedAt).Round(time.Second))
		}
		return table.Flush()
	})
}
