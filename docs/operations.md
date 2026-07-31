# Looking after it

## What to watch

`/healthz` answers 200 while the database is reachable. `/metrics` gives Prometheus:

| Metric | Worry when |
|---|---|
| `kaamdar_oldest_waiting_seconds` | it keeps growing: add workers or find the stuck queue |
| `kaamdar_jobs{state="failed"}` | it rises |
| `kaamdar_jobs{state="ready"}` | it grows and does not come back down |

Those numbers come from the database, so they are the same whichever server is asked. Each
worker can also give its own numbers: start it with `--metrics-addr :9187` and scrape
`/metrics` on that port. Library users put a `kaamdar.Metrics` in `Worker.Metrics` and serve it
with their own HTTP server.

| Metric | Meaning |
|---|---|
| `kaamdar_worker_attempts_total{kind, outcome}` | attempts finished; outcome is `done`, `retry`, `failed`, `sleep`, `released` (shutdown) or `lost` (the lease was taken) |
| `kaamdar_worker_attempt_seconds{kind}` | histogram of how long attempts took |
| `kaamdar_worker_lag_seconds{queue}` | histogram of the time from a job being due to being claimed |
| `kaamdar_worker_running` | attempts running now |

These counters start from zero when the worker starts, as Prometheus expects; use `rate()`.
Many `lost` attempts mean the lease is too short for the work or the worker is overloaded.

## Alerts

[deploy/prometheus/alerts.yaml](../deploy/prometheus/alerts.yaml) holds ready rules, and
[prometheus.yml](../deploy/prometheus/prometheus.yml) a scrape setup to start from. The dashboard
asks for its password on `/metrics` too; any user name works.

| Alert | Fires when |
|---|---|
| `KaamdarDown` | the dashboard cannot be scraped for 5 minutes |
| `KaamdarNoWorkers` | jobs are ready and no worker has been alive for 5 minutes |
| `KaamdarQueueFallingBehind` | a queue has had a job due for over 10 minutes, for 10 minutes |
| `KaamdarJobsFailing` | more than 10 jobs of a queue failed in half an hour |
| `KaamdarAttemptsFailing` | over a fifth of the attempts of a kind fail, for 15 minutes |
| `KaamdarLeasesLost` | a worker keeps losing jobs to others, for 15 minutes |
| `KaamdarSlowToStart` | most jobs of a queue start over a minute late, for 15 minutes |

The thresholds suit a busy system. A test checks that every metric the rules name exists, but
not the thresholds: tune them to your traffic.

## When something is wrong

**Jobs stay ready.** Is a worker running for that queue (`--queues`) with a handler for that kind?
Is the queue paused or limited? The overview page shows paused queues.

**A job failed.** `kaamdar show <id>` or its page lists every attempt with its error. Repair the
cause, then `kaamdar retry <id>`. Finished steps are not repeated.

**A job ran twice.** That can happen after a crash or a long stall. Actions outside the database
need the idempotency key of their step.

**The database grows.** Lower `--keep`. Failed jobs are never deleted by the clean-up.

**A bad release is filling queues with failures.** `kaamdar queue pause <name>`, roll back, then
`kaamdar queue resume <name>`.
