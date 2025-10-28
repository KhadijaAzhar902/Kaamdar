# How Kaamdar works

PostgreSQL holds all the state. Workers are stateless: any number of them can start, stop or crash.

```
your program ──enqueue──> PostgreSQL <──claim, heartbeat, result── workers
```

## The life of a job

| State | Meaning | Leaves it when |
|---|---|---|
| `ready` | waiting, possibly until `run_at` | a worker claims it, or a person cancels it |
| `running` | leased to one worker | it succeeds, fails, or the lease ends |
| `done` | finished | it is purged after the retention time |
| `failed` | no attempts left, or a permanent error | a person runs it again |
| `cancelled` | stopped by a person | a person runs it again, or it is purged |

## The rules the database enforces

- **One claim per job:** `FOR UPDATE SKIP LOCKED` gives concurrent workers different jobs.
- **Only the holder writes:** results and steps need the current lease token.
- **One job per key:** a unique index on queue and key.
- **A complete history:** triggers record every change of state.

## Background work without a leader

Every worker also takes back expired leases, fires due schedules and purges old jobs. Each of these
is safe to run many times at once, so there is no leader to elect and no extra process to deploy.

## What it does not do

It does not make outside actions happen exactly once. See [steps](steps.md) and [leases](leases.md).
