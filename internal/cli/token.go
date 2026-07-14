package cli

import (
	"context"
	"errors"
	"fmt"
	"text/tabwriter"
	"time"

	"kaamdar/internal/store"
)

const tokenUsage = `usage:
  kaamdar token create <name> <read|write|admin>
  kaamdar token list
  kaamdar token revoke <name>`

func (a app) token(ctx context.Context, args []string) error {
	switch {
	case len(args) == 3 && args[0] == "create":
		return a.withStore(ctx, func(s *store.Store) error {
			secret, err := s.CreateToken(ctx, args[1], store.Role(args[2]))
			if err != nil {
				return err
			}
			a.record(ctx, s, "create token", "token "+args[1], args[2])
			fmt.Fprintf(a.stdout, "%s\n\nThis is the only time the token is shown. Keep it in a secret store.\n", secret)
			return nil
		})
	case len(args) == 1 && args[0] == "list":
		return a.withStore(ctx, func(s *store.Store) error {
			tokens, err := s.Tokens(ctx)
			if err != nil {
				return err
			}
			table := tabwriter.NewWriter(a.stdout, 0, 8, 2, ' ', 0)
			fmt.Fprintln(table, "NAME\tROLE\tCREATED\tLAST USED")
			for _, t := range tokens {
				used := "never"
				if t.LastUsedAt != nil {
					used = t.LastUsedAt.Format(time.DateTime)
				}
				fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", t.Name, t.Role, t.CreatedAt.Format(time.DateTime), used)
			}
			return table.Flush()
		})
	case len(args) == 2 && args[0] == "revoke":
		return a.withStore(ctx, func(s *store.Store) error {
			if err := s.RevokeToken(ctx, args[1]); err != nil {
				return err
			}
			a.record(ctx, s, "revoke token", "token "+args[1], "")
			fmt.Fprintf(a.stdout, "token %s revoked\n", args[1])
			return nil
		})
	}
	return errors.New(tokenUsage)
}
