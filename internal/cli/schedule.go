package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"text/tabwriter"
	"time"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

const scheduleUsage = `usage:
  kaamdar schedule add [--zone Asia/Karachi] [--queue name] <name> <cron> <kind> [json]
  kaamdar schedule list
  kaamdar schedule run <name>
  kaamdar schedule remove <name>`

func (a app) schedule(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New(scheduleUsage)
	}
	switch action, rest := args[0], args[1:]; {
	case action == "add":
		return a.scheduleAdd(ctx, rest)
	case action == "list" && len(rest) == 0:
		return a.scheduleList(ctx)
	case (action == "run" || action == "remove") && len(rest) == 1:
		return a.withStore(ctx, func(s *store.Store) error {
			apply, done := s.DeleteSchedule, "removed"
			if action == "run" {
				apply, done = s.FireNow, "will run now"
			}
			if err := apply(ctx, rest[0]); err != nil {
				return fmt.Errorf("schedule %s: %w", rest[0], err)
			}
			a.record(ctx, s, action+" schedule", "schedule "+rest[0], "")
			fmt.Fprintf(a.stdout, "schedule %s %s\n", rest[0], done)
			return nil
		})
	}
	return errors.New(scheduleUsage)
}

func (a app) scheduleAdd(ctx context.Context, args []string) error {
	f := a.flags("schedule add")
	zone := f.String("zone", "UTC", "time zone of the times")
	queue := f.String("queue", job.DefaultQueue, "queue to add the jobs to")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() < 3 || f.NArg() > 4 {
		return errors.New(scheduleUsage)
	}
	sc := store.Schedule{Name: f.Arg(0), Cron: f.Arg(1), Kind: f.Arg(2), Payload: json.RawMessage(f.Arg(3)),
		Zone: *zone, Queue: *queue}
	return a.withStore(ctx, func(s *store.Store) error {
		saved, err := s.PutSchedule(ctx, sc)
		if err != nil {
			return err
		}
		a.record(ctx, s, "set schedule", "schedule "+saved.Name, saved.Cron+" "+saved.Zone+" "+saved.Kind)
		fmt.Fprintf(a.stdout, "schedule %s: next run %s\n", saved.Name, saved.NextAt.Format(time.RFC3339))
		return nil
	})
}

func (a app) scheduleList(ctx context.Context) error {
	return a.withStore(ctx, func(s *store.Store) error {
		all, err := s.Schedules(ctx)
		if err != nil {
			return err
		}
		table := tabwriter.NewWriter(a.stdout, 0, 8, 2, ' ', 0)
		fmt.Fprintln(table, "NAME\tCRON\tZONE\tKIND\tNEXT RUN")
		for _, sc := range all {
			fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\n", sc.Name, sc.Cron, sc.Zone, sc.Kind, sc.NextAt.Format(time.RFC3339))
		}
		return table.Flush()
	})
}
