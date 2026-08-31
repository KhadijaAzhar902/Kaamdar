# Changelog

## 2.0.0

Workflows, jobs that wait, and what a team needs to run it in production. Upgrading from 1.0 only adds
to the database, and programs written for 1.0 keep working: see [docs/upgrade.md](docs/upgrade.md).

Workflows
- A job can wait for other jobs, and starts when the last of them is done.
- Batches add many jobs and one that joins them, all or none.
- Jobs save a result, and a joining job reads the results of the jobs it waited for.
- Cancelling a job cancels the jobs waiting for it.

Jobs that wait
- A handler can sleep for hours or days without holding a worker or using up an attempt.
- Jobs can wait for a named signal, such as an approval, with a time limit.
- Signals can be sent from the library, the API, the command line and the job page.

Fairness
- Limits per group, such as per customer, so one customer cannot take every worker.

Operations
- Change many jobs at once: retry all failed, cancel all matching.
- A list of the running workers, on the dashboard, the API, the command line and the library.
- Metrics for every worker, Prometheus alert rules and a scrape setup.
- Logs as JSON, a log level, and worker settings for lease, grace time and polling.
- `OnFailure`, called when a job has failed for good.
- `kaamdar bench` to measure a database.

API and security
- A complete JSON API for jobs, batches, signals, queues, schedules, workers and the audit log,
  described in OpenAPI.
- API tokens with the roles read, write and admin, stored only as hashes.
- An audit log of every change made from the dashboard, the API and the command line.
- Addresses that guess wrong passwords or tokens are slowed down.

Speed and safety
- A claim takes one round trip instead of five.
- Workers open enough database connections for their concurrency.
- Tests that cut database connections, kill workers in the middle of workflows, and upgrade a
  database filled by 1.0.

## 1.0.0

Fit to be run and built on.

- Priorities, and queues that can be paused, limited or paced.
- A web dashboard with job history, errors, schedules and queue controls.
- An HTTP API with a token, a health check and Prometheus metrics.
- A Go package to use the engine inside your own program, and an example shop.
- Claiming stays fast with a long backlog.
- A container image, a Compose file and guides for running it.

## 0.1.0

The engine.

- Jobs in PostgreSQL with queues, delays, time limits and unique keys, also inside your transaction.
- Workers that run several jobs at once, send heartbeats and stop cleanly.
- Jobs of dead workers are taken over, and old workers cannot overwrite the result.
- Retries with backoff, permanent errors, cancel and run again.
- Multi-step jobs that resume after the last finished step.
- Cron schedules with time zones.
- A command line to add, inspect and manage jobs.
