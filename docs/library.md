# Using Kaamdar in your program

```go
client, err := kaamdar.Open(ctx, os.Getenv("DATABASE_URL"))
// handle err
defer client.Close()
if err := client.Migrate(ctx); err != nil {
	// handle err
}

var registry kaamdar.Registry
registry.Handle("welcome", func(ctx context.Context, job kaamdar.Job) error {
	_, err := kaamdar.Step(ctx, "mail", func(ctx context.Context) (bool, error) {
		return true, sendMail(ctx, job.Payload)
	})
	return err
})

worker := client.NewWorker(&registry)
worker.Concurrency = 8
go worker.Run(ctx)

client.Enqueue(ctx, kaamdar.NewJob{Kind: "welcome", Payload: payload})
```

Use `EnqueueTx` when the job belongs to data you are saving, so that both are saved or neither.
`client.Handler` serves the dashboard and the API from your own HTTP server.

## Worker settings

| Field | Default | Meaning |
|---|---|---|
| `Queues` | `default` | the queues this worker takes jobs from |
| `Concurrency` | 1 | jobs run at once |
| `Lease` | 30s | how long a job stays with a worker that stops answering |
| `Grace` | 30s | time for running jobs to finish when `Run`'s context ends |
| `Backoff` | 2s doubling to 1h | wait between attempts |
| `Keep` | forever | how long finished jobs stay |
| `Logger` | `slog.Default()` | where the worker writes what it does |
| `Metrics` | none | a `*kaamdar.Metrics` to count attempts, see [operations.md](operations.md) |
| `OnFailure` | none | called once a job has failed for good, with its last error |

```go
worker.OnFailure = func(ctx context.Context, job kaamdar.Job, err error) {
	alerts.Notify(ctx, fmt.Sprintf("job %d (%s) failed: %v", job.ID, job.Kind, err))
}
```

`OnFailure` runs after the failure is saved, so the job is never lost because of it. It is not
called for attempts that will be retried, and it is called at most once per job. If the process
stops right after saving the failure, the call is skipped; the failed jobs stay on the Jobs page
and raise `KaamdarJobsFailing`, so do not make it the only way failures are noticed.

## What you can count on

- An accepted job is in the database and is not lost when a process dies.
- A job can run more than once: after a crash, or when a worker loses contact for longer than its
  lease. Make outside actions safe to repeat with `IdempotencyKey`.
- A finished step is not repeated.

## The example shop

```
export KAAMDAR_DATABASE_URL="postgres://kaamdar:kaamdar@127.0.0.1:5432/kaamdar"
go run ./examples/shop
curl -d '{"email":"customer@example.com","rupees":500}' http://127.0.0.1:8090/orders
```
