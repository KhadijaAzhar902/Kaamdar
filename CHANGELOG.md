# Changelog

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
