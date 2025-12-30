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
