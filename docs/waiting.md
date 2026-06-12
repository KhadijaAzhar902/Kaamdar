# Jobs that wait

A job can wait for hours or days without holding a worker: for a time, or for a message from
outside, such as an approval.

```go
registry.Handle("trial", func(ctx context.Context, job kaamdar.Job) error {
	if _, err := kaamdar.Step(ctx, "welcome", sendWelcomeMail); err != nil {
		return err
	}
	if err := kaamdar.Sleep(ctx, "trial-period", 14*24*time.Hour); err != nil {
		return err // return it as it is
	}
	_, err := kaamdar.Step(ctx, "ask-to-pay", sendPaymentMail)
	return err
})

registry.Handle("refund", func(ctx context.Context, job kaamdar.Job) error {
	decision, ok, err := kaamdar.WaitForSignal[Decision](ctx, "approved", 72*time.Hour)
	if err != nil {
		return err // return it as it is
	}
	if !ok {
		return kaamdar.Permanent(errors.New("nobody decided within three days"))
	}
	return pay(ctx, decision)
})
```

Send the signal from your program with `client.Signal(ctx, id, "approved", decision)`, from the
command line with `kaamdar signal 42 approved '{"by":"Sana"}'`, through the API with
`POST /api/jobs/42/signals/approved`, or with the form on the job page of the dashboard.

## How it works

`Sleep` and `WaitForSignal` save their deadline like a step and return a special error. The worker
puts the job aside as `ready` with that time as its next run, without counting an attempt. When the
time comes, or the signal arrives, the job runs again from the start: finished steps are skipped,
and `Sleep` or `WaitForSignal` now let it go on. That is why the work before them belongs in steps.

## The rules

- The first signal of a name counts. Repeats are ignored and answered with `delivered: false`, so a
  sender can retry safely.
- A signal that arrives before the job waits for it is kept and found at once.
- Done and cancelled jobs take no signals.
- Signal names use a-z, 0-9, `_`, `.` and `-`. A payload is JSON up to 256 KiB.
- The longest single wait is a year. The wake-up time comes from the clock of the worker.
