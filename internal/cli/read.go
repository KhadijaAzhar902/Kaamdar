package cli

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

func (a app) list(ctx context.Context, args []string) error {
	f := a.flags("list")
	var filter store.Filter
	f.Func("state", "only jobs in this state", func(v string) error {
		filter.State = job.State(v)
		for _, s := range job.States {
			if s == filter.State {
				return nil
			}
		}
		return fmt.Errorf("unknown state %q", v)
	})
	f.StringVar(&filter.Queue, "queue", "", "only jobs of this queue")
	f.StringVar(&filter.Kind, "kind", "", "only jobs of this kind")
	f.IntVar(&filter.Limit, "limit", 20, "how many jobs")
	if err := f.Parse(args); err != nil {
		return err
	}
	return a.withStore(ctx, func(s *store.Store) error {
		jobs, err := s.List(ctx, filter)
		if err != nil {
			return err
		}
		table := tabwriter.NewWriter(a.stdout, 0, 8, 2, ' ', 0)
		fmt.Fprintln(table, "ID\tSTATE\tQUEUE\tKIND\tATTEMPTS\tCREATED")
		for _, j := range jobs {
			fmt.Fprintf(table, "%d\t%s\t%s\t%s\t%d/%d\t%s\n",
				j.ID, j.State, j.Queue, j.Kind, j.Attempts, j.MaxAttempts, j.CreatedAt.Format(time.RFC3339))
		}
		return table.Flush()
	})
}

// id reads the job number that a command was given.
func id(args []string, usage string) (int64, error) {
	if len(args) == 1 {
		if n, err := strconv.ParseInt(args[0], 10, 64); err == nil && n > 0 {
			return n, nil
		}
	}
	return 0, errors.New("usage: kaamdar " + usage)
}

func (a app) show(ctx context.Context, args []string) error {
	n, err := id(args, "show <id>")
	if err != nil {
		return err
	}
	return a.withStore(ctx, func(s *store.Store) error {
		j, err := s.Get(ctx, n)
		if err != nil {
			return err
		}
		fmt.Fprintf(a.stdout, "job %d: %s\nkind:     %s\nqueue:    %s\nattempts: %d of %d\npayload:  %s\n",
			j.ID, j.State, j.Kind, j.Queue, j.Attempts, j.MaxAttempts, j.Payload)
		if j.LastError != "" {
			fmt.Fprintf(a.stdout, "error:    %s\n", j.LastError)
		}
		if j.Result != nil {
			fmt.Fprintf(a.stdout, "result:   %s\n", j.Result)
		}
		waitsFor, neededBy, err := s.Links(ctx, j.ID)
		if err != nil {
			return err
		}
		for _, l := range []struct {
			name  string
			links []store.Link
		}{{"waits for", waitsFor}, {"needed by", neededBy}} {
			if len(l.links) == 0 {
				continue
			}
			parts := make([]string, len(l.links))
			for i, x := range l.links {
				parts[i] = fmt.Sprintf("%d (%s)", x.ID, x.State)
			}
			fmt.Fprintf(a.stdout, "%-9s %s\n", l.name+":", strings.Join(parts, ", "))
		}
		signals, err := s.Signals(ctx, j.ID)
		if err != nil {
			return err
		}
		for _, x := range signals {
			fmt.Fprintf(a.stdout, "signal:   %s %s\n", x.Name, x.Payload)
		}
		events, err := s.Events(ctx, j.ID)
		if err != nil {
			return err
		}
		fmt.Fprintln(a.stdout, "\nhistory:")
		for _, e := range events {
			line := fmt.Sprintf("  %s  %-9s attempt %d  %s", e.At.Format(time.TimeOnly), e.State, e.Attempt, e.Worker)
			fmt.Fprintln(a.stdout, strings.TrimRight(line, " "))
		}
		return nil
	})
}
