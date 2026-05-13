// Package kaamdar runs background jobs that must not be lost. All state is in
// PostgreSQL, so a job survives the death of the program that was working on it.
package kaamdar

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kaamdar/internal/db"
	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

type (
	// Job is one piece of work.
	Job = job.Job
	// NewJob describes a job to be added. Only Kind is required.
	NewJob = job.New
	// State says where a job is in its life.
	State = job.State
)

// The states a job can be in.
const (
	Waiting   = job.Waiting
	Ready     = job.Ready
	Running   = job.Running
	Done      = job.Done
	Failed    = job.Failed
	Cancelled = job.Cancelled
)

// Errors that callers may want to tell apart.
var (
	ErrInvalid   = job.ErrInvalid     // the new job is not acceptable
	ErrDuplicate = store.ErrDuplicate // the unique key is taken
	ErrNotFound  = store.ErrNotFound  // there is no such job or schedule
)

// Client is a connection to the jobs of one database.
type Client struct {
	pool  *pgxpool.Pool
	store *store.Store
}

// Open connects to the database. Call Migrate once before using a new one.
func Open(ctx context.Context, databaseURL string) (*Client, error) {
	pool, err := db.Open(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	return &Client{pool: pool, store: store.New(pool)}, nil
}

// Close ends the connections. Stop the workers first.
func (c *Client) Close() { c.pool.Close() }

// Pool is the connection pool, for the program's own queries and transactions.
func (c *Client) Pool() *pgxpool.Pool { return c.pool }

// Migrate creates or updates the tables.
func (c *Client) Migrate(ctx context.Context) error {
	_, err := db.Migrate(ctx, c.pool)
	return err
}

// Enqueue adds a job.
func (c *Client) Enqueue(ctx context.Context, n NewJob) (Job, error) { return c.store.Enqueue(ctx, n) }

// Get returns one job.
func (c *Client) Get(ctx context.Context, id int64) (Job, error) { return c.store.Get(ctx, id) }

// EnqueueTx adds a job inside a transaction of the program. The job exists if
// and only if the transaction commits.
func (c *Client) EnqueueTx(ctx context.Context, tx pgx.Tx, n NewJob) (Job, error) {
	return c.store.EnqueueTx(ctx, tx, n)
}
