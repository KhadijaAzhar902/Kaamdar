# Changing many jobs at once

After an outage there are often hundreds of failed jobs with one cause. Repair the cause, then:

```
kaamdar retry --all --kind receipt
kaamdar cancel --all --queue mail
```

Both take `--queue` and `--kind`; without them every job matches. Cancelled jobs are not retried:
they were stopped on purpose. The same is on the job list of the dashboard and in the Go library
(`RetryFailed`, `CancelMatching`). The work is done in batches of 1000.
