package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"kaamdar/internal/store"
)

func (a app) signal(ctx context.Context, args []string) error {
	if len(args) < 2 || len(args) > 3 {
		return errors.New("usage: kaamdar signal <id> <name> [json]")
	}
	n, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil || n < 1 {
		return errors.New("usage: kaamdar signal <id> <name> [json]")
	}
	var payload json.RawMessage
	if len(args) == 3 {
		payload = json.RawMessage(args[2])
	}
	return a.withStore(ctx, func(s *store.Store) error {
		delivered, err := s.Signal(ctx, n, args[1], payload)
		if err != nil {
			return err
		}
		if !delivered {
			fmt.Fprintf(a.stdout, "job %d already had signal %s; the first one counts\n", n, args[1])
			return nil
		}
		a.record(ctx, s, "signal", fmt.Sprintf("job %d", n), strings.TrimSpace(args[1]+" "+string(payload)))
		fmt.Fprintf(a.stdout, "signal %s sent to job %d\n", args[1], n)
		return nil
	})
}
