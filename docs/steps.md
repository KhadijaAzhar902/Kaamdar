# Steps and doing things only once

`worker.Step` saves the result of each part of a job. When a job is retried, or another worker takes
it over, finished steps are skipped and their saved results are returned.

```go
payment, err := worker.Step(ctx, "charge", func(ctx context.Context) (string, error) {
    return gateway.Charge(ctx, amount, worker.IdempotencyKey(ctx, "charge"))
})
```

## The gap that remains

A process can die after the gateway charged and before the result was saved. The step then runs
again. No job engine can close this gap alone: the other service has to recognise the repeated
request, which is what the idempotency key is for. Without such a service, decide whether doing the
action twice or not at all is worse.

## Rules for steps

- Each name is used once per job. A loop needs names such as `"mail-1"`, `"mail-2"`.
- Do not rename steps while jobs that use them are unfinished.
- Results must be JSON.
