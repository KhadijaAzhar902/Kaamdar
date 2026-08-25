package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"strconv"
	"strings"
	"time"

	"kaamdar/internal/db"
	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

// flags returns a flag set that reports its errors instead of exiting.
func (a app) flags(name string) *flag.FlagSet {
	f := flag.NewFlagSet("kaamdar "+name, flag.ContinueOnError)
	f.SetOutput(a.stderr)
	return f
}

// withStore runs fn with a store on the configured database.
func (a app) withStore(ctx context.Context, fn func(*store.Store) error) error {
	return a.withStoreFor(ctx, 0, fn)
}

// withStoreFor is withStore with a pool of at least need connections.
func (a app) withStoreFor(ctx context.Context, need int, fn func(*store.Store) error) error {
	pool, err := a.connectFor(ctx, need)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.Check(ctx, pool); err != nil {
		return err
	}
	return fn(store.New(pool))
}

func (a app) enqueue(ctx context.Context, args []string) error {
	f := a.flags("enqueue")
	queue := f.String("queue", job.DefaultQueue, "queue to add the job to")
	attempts := f.Int("attempts", job.DefaultMaxAttempts, "how often to try")
	delay := f.Duration("delay", 0, "wait this long before the first attempt")
	timeout := f.Duration("timeout", 0, "limit of one attempt")
	key := f.String("key", "", "add the job only once for this key")
	priority := f.Int("priority", 0, "-100 to 100, higher runs first")
	group := f.String("group", "", "the group, such as a customer, for limits per group")
	var after []int64
	f.Func("after", "comma separated jobs that must be done first", func(v string) error {
		for part := range strings.SplitSeq(v, ",") {
			n, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
			if err != nil || n < 1 {
				return fmt.Errorf("%q is not a job number", part)
			}
			after = append(after, n)
		}
		return nil
	})
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() < 1 || f.NArg() > 2 {
		return errors.New("usage: kaamdar enqueue [flags] <kind> [json]")
	}
	n := job.New{Kind: f.Arg(0), Queue: *queue, MaxAttempts: *attempts, Payload: json.RawMessage(f.Arg(1)),
		Timeout: *timeout, UniqueKey: *key, Priority: *priority, After: after, Group: *group}
	if *delay > 0 {
		n.RunAt = time.Now().Add(*delay)
	}
	return a.withStore(ctx, func(s *store.Store) error {
		j, err := s.Enqueue(ctx, n)
		if errors.Is(err, store.ErrDuplicate) {
			fmt.Fprintf(a.stdout, "job %d already has this key\n", j.ID)
			return nil
		}
		if err != nil {
			return err
		}
		if j.State == job.Waiting {
			fmt.Fprintf(a.stdout, "added job %d, waiting for %d jobs\n", j.ID, j.Pending)
			return nil
		}
		fmt.Fprintf(a.stdout, "added job %d\n", j.ID)
		return nil
	})
}
