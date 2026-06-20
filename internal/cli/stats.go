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
		fmt.Fprintln(table, "\tWAITED\tSETTINGS")
		for _, q := range queues {
			fmt.Fprint(table, q.Queue)
			for _, state := range job.States {
				fmt.Fprintf(table, "\t%d", q.Counts[state])
			}
			fmt.Fprintf(table, "\t%s\t%s\n", q.Oldest.Round(time.Second), settings(q))
		}
		return table.Flush()
	})
}

// settings describes the limits of a queue in a few words.
func settings(q store.QueueStats) string {
	var parts []string
	if q.Paused {
		parts = append(parts, "paused")
	}
	if q.MaxRunning > 0 {
		parts = append(parts, fmt.Sprintf("limit %d", q.MaxRunning))
	}
	if q.MaxPerGroup > 0 {
		parts = append(parts, fmt.Sprintf("%d per group", q.MaxPerGroup))
	}
	if q.Interval > 0 {
		parts = append(parts, "pace "+q.Interval.String())
	}
	if len(parts) == 0 {
		return "-"
	}
	return strings.Join(parts, ", ")
}
