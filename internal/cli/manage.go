package cli

import (
	"context"
	"fmt"
	"strings"

	"kaamdar/internal/store"
)

func (a app) cancel(ctx context.Context, args []string) error {
	if len(args) > 0 && strings.HasPrefix(args[0], "-") {
		return a.bulk(ctx, "cancel", "cancelled", args, (*store.Store).CancelMatching)
	}
	return a.change(ctx, args, "cancel", "cancelled", (*store.Store).Cancel)
}

func (a app) retry(ctx context.Context, args []string) error {
	if len(args) > 0 && strings.HasPrefix(args[0], "-") {
		return a.bulk(ctx, "retry", "queued again", args, (*store.Store).RetryFailed)
	}
	return a.change(ctx, args, "retry", "queued again", (*store.Store).RunAgain)
}

// change applies one operation to the job named on the command line.
func (a app) change(ctx context.Context, args []string, name, done string,
	apply func(*store.Store, context.Context, int64) error) error {
	n, err := id(args, name+" <id>")
	if err != nil {
		return err
	}
	return a.withStore(ctx, func(s *store.Store) error {
		if err := apply(s, ctx, n); err != nil {
			return err
		}
		a.record(ctx, s, name, fmt.Sprintf("job %d", n), "")
		fmt.Fprintf(a.stdout, "job %d %s\n", n, done)
		return nil
	})
}
