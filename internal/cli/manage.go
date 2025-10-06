package cli

import (
	"context"
	"fmt"

	"kaamdar/internal/store"
)

func (a app) cancel(ctx context.Context, args []string) error {
	return a.change(ctx, args, "cancel", "cancelled", (*store.Store).Cancel)
}

func (a app) retry(ctx context.Context, args []string) error {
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
		fmt.Fprintf(a.stdout, "job %d %s\n", n, done)
		return nil
	})
}
