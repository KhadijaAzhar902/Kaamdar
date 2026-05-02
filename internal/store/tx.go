package store

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"kaamdar/internal/job"
)

// querier is what adding a job needs: a pool or a transaction.
type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// EnqueueTx adds a job inside a transaction of the caller. The job exists if
// and only if the transaction commits, so an order and the job that handles it
// cannot get out of step.
func (s *Store) EnqueueTx(ctx context.Context, tx pgx.Tx, n job.New) (job.Job, error) {
	return insert(ctx, tx, n)
}
