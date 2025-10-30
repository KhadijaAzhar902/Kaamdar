# Changelog

## 0.1.0

The engine.

- Jobs in PostgreSQL with queues, delays, time limits and unique keys, also inside your transaction.
- Workers that run several jobs at once, send heartbeats and stop cleanly.
- Jobs of dead workers are taken over, and old workers cannot overwrite the result.
- Retries with backoff, permanent errors, cancel and run again.
- Multi-step jobs that resume after the last finished step.
- Cron schedules with time zones.
- A command line to add, inspect and manage jobs.
