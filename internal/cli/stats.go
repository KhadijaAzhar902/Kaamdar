package cli

import (
	"context"
	"fmt"
	"strings"
	"text/tabwriter"
	"time"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

func (a app) stats(ctx context.Context, _ []string) error {
	return a.withStore(ctx, func(s *store.Store) error {
		queues, err := s.Stats(ctx)
		if err != nil {
			return err
		}
		table := tabwriter.NewWriter(a.stdout, 0, 8, 2, ' ', 0)
		fmt.Fprint(table, "QUEUE")
		for _, state := range job.States {
			fmt.Fprintf(table, "\t%s", strings.ToUpper(string(state)))
		}
		fmt.Fprintln(table, "\tWAITING")
		for _, q := range queues {
			fmt.Fprint(table, q.Queue)
			for _, state := range job.States {
				fmt.Fprintf(table, "\t%d", q.Counts[state])
			}
			fmt.Fprintf(table, "\t%s\n", q.Oldest.Round(time.Second))
		}
		return table.Flush()
	})
}
