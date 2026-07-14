package cli

import (
	"context"
	"fmt"
	"strings"
	"text/tabwriter"
	"time"

	"kaamdar/internal/store"
)

// actor names who runs the command, as far as the computer knows.
func (a app) actor() string {
	for _, key := range []string{"USER", "USERNAME"} {
		if name := a.getenv(key); name != "" {
			return "command line, " + name
		}
	}
	return "command line"
}

// record adds a change to the audit log. The change has happened already, so
// a failure to record it is reported but does not undo it.
func (a app) record(ctx context.Context, s *store.Store, action, target, detail string) {
	if err := s.Record(ctx, a.actor(), action, target, detail); err != nil {
		fmt.Fprintln(a.stderr, "kaamdar: the change is made, but the audit log could not record it:", err)
	}
}

func (a app) audit(ctx context.Context, args []string) error {
	f := a.flags("audit")
	limit := f.Int("limit", 30, "how many entries")
	if err := f.Parse(args); err != nil {
		return err
	}
	return a.withStore(ctx, func(s *store.Store) error {
		entries, err := s.Audit(ctx, 0, *limit)
		if err != nil {
			return err
		}
		table := tabwriter.NewWriter(a.stdout, 0, 8, 2, ' ', 0)
		fmt.Fprintln(table, "TIME\tWHO\tACTION\tON\tDETAIL")
		for _, e := range entries {
			detail := strings.ReplaceAll(e.Detail, "\n", " ")
			if len(detail) > 60 {
				detail = detail[:57] + "..."
			}
			fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\n", e.At.Format(time.DateTime), e.Actor, e.Action, e.Target, detail)
		}
		return table.Flush()
	})
}
