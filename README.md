# Kaamdar

A durable job engine in Go and PostgreSQL. Work that has been accepted must not be lost, even when
the process doing it dies halfway.

- Jobs survive the death of the process that runs them.
- Multi-step jobs resume after the last finished step.
- Retries, schedules, priorities, queue limits, a dashboard and an HTTP API.

A job can run more than once after a failure, so actions outside the database must be safe to repeat.

## Try it

You need Go 1.25 or newer and a PostgreSQL database. `docker compose up -d` starts one.

```
export KAAMDAR_DATABASE_URL="postgres://kaamdar:kaamdar@127.0.0.1:5432/kaamdar"
go run ./cmd/kaamdar migrate
go run ./cmd/kaamdar enqueue greet '{"name":"Ayesha"}'
go run ./cmd/kaamdar worker
```

`list`, `show <id>` and `stats` tell you what happened. `cancel <id>` and `retry <id>` change a job.

Repeat a job every weekday at nine in Karachi:

```
go run ./cmd/kaamdar schedule add --zone Asia/Karachi standup '0 9 * * 1-5' greet '{"name":"team"}'
```

## Use it in your program

[Using the library](docs/library.md), with an [example shop](examples/shop). See also
[how it works](docs/architecture.md), [steps](docs/steps.md), [leases](docs/leases.md),
[queues](docs/queues.md), [workflows](docs/workflows.md), [jobs that wait](docs/waiting.md),
[bulk changes](docs/bulk.md) and [the HTTP API](docs/api.md).

To run it for real: [deployment](docs/deploy.md), [looking after it](docs/operations.md) and what
it does and does not protect: [security](docs/security.md). Coming from 1.0:
[upgrading](docs/upgrade.md).

## Test it

```
go test -p 1 ./...
```

Without `KAAMDAR_TEST_DATABASE_URL`, the tests download PostgreSQL once and start their own server. What the tests kill, cut and race on purpose: [how it is tested](docs/testing.md).
