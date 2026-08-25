# Running Kaamdar

## What you run

| Part | Command | How many |
|---|---|---|
| tables | `kaamdar migrate` | once before each new version |
| workers | `kaamdar worker`, or your own program with `client.NewWorker` | as many as the work needs |
| dashboard and API | `kaamdar serve` | usually one |

The `kaamdar worker` command only knows the example jobs. Your own jobs run in your program, see
[the library guide](library.md).

## Settings

| Variable | Meaning |
|---|---|
| `KAAMDAR_DATABASE_URL` | the PostgreSQL database (required) |
| `KAAMDAR_PASSWORD` | dashboard password, needed to listen beyond this computer |
| `KAAMDAR_TOKEN` | API token; without it the API is off |
| `KAAMDAR_LOG_FORMAT` | `text` (default) or `json` for log collectors |
| `KAAMDAR_LOG_LEVEL` | `debug`, `info` (default), `warn` or `error` |

## With Docker Compose

```
export KAAMDAR_PASSWORD="$(openssl rand -hex 24)"
export KAAMDAR_TOKEN="$(openssl rand -hex 24)"
docker compose --profile app up -d --build
```

The database password in `compose.yaml` is for trying it out. Change it before real use.

## Stopping and updating

On SIGTERM a worker takes no new jobs and gives running ones 30 seconds to finish. What is still
running then goes back to the queue without losing an attempt. Give the process a little longer than
that before it is killed. A worker that is killed outright is also safe: another takes over its jobs
when the lease ends.

To update, run `kaamdar migrate` with the new version, then restart the workers one at a time.

## The database

Everything is in PostgreSQL, so back that up. Each worker slot can use a connection, and each worker
keeps one more for notifications. `kaamdar worker` opens `--concurrency` plus 4 connections; set
`pool_max_conns` in the database address to choose yourself. Add up the connections of all workers
and servers and keep the sum below the server's `max_connections`, or put PgBouncer in session
mode in front.
