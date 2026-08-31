// Package cli implements the kaamdar command.
package cli

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"kaamdar/internal/config"
	"kaamdar/internal/db"
)

// Version is the version of this build.
const Version = "2.0.0"

const usage = `usage: kaamdar <command>

commands:
  audit     show who changed what
  bench     measure how fast this database runs jobs
  cancel    stop a job
  enqueue   add a job
  list      list jobs
  queue     pause, resume, limit or pace a queue
  schedule  add, list, run or remove repeating jobs
  serve     open the web dashboard
  show      show one job
  signal    send a signal to a job that waits for one
  stats     count the jobs of each queue
  token     create, list or revoke API tokens
  worker    run jobs until stopped
  workers   list the workers that are running
  migrate   create or update the tables
  retry     run a failed or cancelled job again
  version   print the version, -v for build details

Set KAAMDAR_DATABASE_URL to the address of the PostgreSQL database.
`

// app is what one command works with.
type app struct {
	stdout, stderr io.Writer
	getenv         func(string) string
}

// connect opens the database named in the settings.
func (a app) connect(ctx context.Context) (*pgxpool.Pool, error) {
	return a.connectFor(ctx, 0)
}

// connectFor opens a pool with at least need connections.
func (a app) connectFor(ctx context.Context, need int) (*pgxpool.Pool, error) {
	c, err := config.Load(a.getenv)
	if err != nil {
		return nil, err
	}
	return db.OpenFor(ctx, c.DatabaseURL, need)
}

// Run executes one command and returns the exit code of the process.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	return app{stdout: stdout, stderr: stderr, getenv: os.Getenv}.run(ctx, args)
}

func (a app) run(ctx context.Context, args []string) int {
	if len(args) == 0 {
		fmt.Fprint(a.stderr, usage)
		return 2
	}
	var command func(context.Context, []string) error
	switch args[0] {
	case "version":
		return a.version(args[1:])
	case "audit":
		command = a.audit
	case "bench":
		command = a.bench
	case "cancel":
		command = a.cancel
	case "retry":
		command = a.retry
	case "enqueue":
		command = a.enqueue
	case "list":
		command = a.list
	case "queue":
		command = a.queue
	case "schedule":
		command = a.schedule
	case "serve":
		command = a.serve
	case "show":
		command = a.show
	case "signal":
		command = a.signal
	case "stats":
		command = a.stats
	case "token":
		command = a.token
	case "worker":
		command = a.worker
	case "workers":
		command = a.workers
	case "migrate":
		command = a.migrate
	default:
		fmt.Fprintf(a.stderr, "kaamdar: unknown command %q\n%s", args[0], usage)
		return 2
	}
	if err := command(ctx, args[1:]); err != nil {
		fmt.Fprintln(a.stderr, "kaamdar:", err)
		return 1
	}
	return 0
}

func (a app) migrate(ctx context.Context, _ []string) error {
	pool, err := a.connect(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	applied, err := db.Migrate(ctx, pool)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.stdout, "applied %d migrations\n", applied)
	return nil
}
