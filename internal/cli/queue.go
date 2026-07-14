package cli

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"kaamdar/internal/store"
)

const queueUsage = `usage:
  kaamdar queue pause <name>
  kaamdar queue resume <name>
  kaamdar queue limit <name> <jobs at once, 0 for no limit>
  kaamdar queue limit-per-group <name> <jobs of one group at once, 0 for no limit>
  kaamdar queue pace <name> <time between starts, such as 200ms, 0 for none>`

func (a app) queue(ctx context.Context, args []string) error {
	if len(args) < 2 {
		return errors.New(queueUsage)
	}
	action, name := args[0], args[1]
	var apply func(*store.Store) error
	switch {
	case action == "pause" && len(args) == 2:
		apply = func(s *store.Store) error { return s.Pause(ctx, name) }
	case action == "resume" && len(args) == 2:
		apply = func(s *store.Store) error { return s.Resume(ctx, name) }
	case action == "limit" && len(args) == 3:
		n, err := strconv.Atoi(args[2])
		if err != nil {
			return errors.New(queueUsage)
		}
		apply = func(s *store.Store) error { return s.Limit(ctx, name, n) }
	case action == "limit-per-group" && len(args) == 3:
		n, err := strconv.Atoi(args[2])
		if err != nil {
			return errors.New(queueUsage)
		}
		apply = func(s *store.Store) error { return s.LimitPerGroup(ctx, name, n) }
	case action == "pace" && len(args) == 3:
		every, err := time.ParseDuration(args[2])
		if err != nil {
			return errors.New(queueUsage)
		}
		apply = func(s *store.Store) error { return s.Pace(ctx, name, every) }
	default:
		return errors.New(queueUsage)
	}
	return a.withStore(ctx, func(s *store.Store) error {
		if err := apply(s); err != nil {
			return err
		}
		a.record(ctx, s, action, "queue "+name, strings.Join(args[2:], " "))
		fmt.Fprintf(a.stdout, "queue %s: %s done\n", name, action)
		return nil
	})
}
