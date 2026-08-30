# Kaamdar

A durable job engine in Go and PostgreSQL. Work that has been accepted must not be lost, even when
the process doing it dies halfway.

- Jobs survive the death of the process that runs them, and of its database connections.
- Multi-step jobs resume after the last finished step.
- Workflows: jobs that wait for other jobs, fan out and join, and pass results along.
- Jobs that sleep for days or wait for a signal, such as an approval, without holding a worker.
- Retries, schedules, priorities, queue limits and fair limits per customer.
- A dashboard, a complete HTTP API with OpenAPI, tokens with roles and an audit log.
- Prometheus metrics for the database and every worker, with ready alert rules.

Everything lives in PostgreSQL: no second system to run, and a job can be added in the same
transaction as the data it belongs to.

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

Greet the team only after two slow jobs are done:

```
go run ./cmd/kaamdar enqueue sleep '{"milliseconds":2000}'    # added job 2
go run ./cmd/kaamdar enqueue sleep '{"milliseconds":3000}'    # added job 3
go run ./cmd/kaamdar enqueue --after 2,3 greet '{"name":"team"}'
go run ./cmd/kaamdar show 4
```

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
