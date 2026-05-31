# Workflows

A job can wait for other jobs. Use it to split work into many jobs and bring their results
together in one more job.

```go
var registry kaamdar.Registry
registry.Handle("resize", func(ctx context.Context, job kaamdar.Job) error {
	url, err := resize(ctx, job.Payload)
	if err != nil {
		return err
	}
	return kaamdar.SetResult(ctx, url)
})
registry.Handle("publish", func(ctx context.Context, job kaamdar.Job) error {
	results, err := kaamdar.DependencyResults(ctx) // job number -> result
	if err != nil {
		return err
	}
	return publishAlbum(ctx, results)
})

ids, publish, err := client.EnqueueBatch(ctx, kaamdar.Batch{
	Jobs: []kaamdar.NewJob{{Kind: "resize", Payload: a}, {Kind: "resize", Payload: b}},
	Then: &kaamdar.NewJob{Kind: "publish"},
})
```

A single job can wait too: `kaamdar.NewJob{Kind: "mail", After: []int64{12, 13}}`, or
`kaamdar enqueue --after 12,13 mail` on the command line, or `"after"` in the API.

## The rules

- A job that waits is in the state `waiting`. It becomes `ready` when the last job it waits for is
  `done`.
- When a job it waits for **fails**, it keeps waiting. Repair the cause and run the failed job again;
  the rest of the workflow then goes on.
- When a job it waits for is **cancelled**, it is cancelled too, and so is everything behind it. To
  start again, run the cancelled jobs again in order; the first one you run will say if another must
  come first.
- A job cannot wait for a job that does not exist or is already cancelled.
- A batch is added completely or not at all, up to 10,000 jobs. `Then` waits for all of them.
- A result is JSON up to 256 KiB. Results stay as long as the job does: after the `--keep` time
  of the worker, finished jobs and their results are deleted.
