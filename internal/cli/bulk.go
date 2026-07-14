package cli

import (
	"context"
	"errors"
	"fmt"

	"kaamdar/internal/store"
)

// bulk handles "retry --all" and "cancel --all".
func (a app) bulk(ctx context.Context, name, done string, args []string,
	apply func(*store.Store, context.Context, store.Match) (int, error)) error {
	f := a.flags(name)
	all := f.Bool("all", false, "change every matching job")
	queue := f.String("queue", "", "only this queue")
	kind := f.String("kind", "", "only this kind")
	if err := f.Parse(args); err != nil {
		return err
	}
	if !*all || f.NArg() != 0 {
		return errors.New("usage: kaamdar " + name + " <id> | --all [--queue q] [--kind k]")
	}
	return a.withStore(ctx, func(s *store.Store) error {
		n, err := apply(s, ctx, store.Match{Queue: *queue, Kind: *kind})
		if err != nil {
			return err
		}
		a.record(ctx, s, name+" all", "jobs", fmt.Sprintf("queue=%q kind=%q, %d jobs", *queue, *kind, n))
		fmt.Fprintf(a.stdout, "%d jobs %s\n", n, done)
		return nil
	})
}
