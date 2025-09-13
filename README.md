# Kaamdar

A durable job engine in Go and PostgreSQL. Work that has been accepted must not be lost, even when
the process doing it dies halfway.

Under construction.

## Try it

You need Go 1.25 or newer and a PostgreSQL database. `docker compose up -d` starts one.

```
export KAAMDAR_DATABASE_URL="postgres://kaamdar:kaamdar@127.0.0.1:5432/kaamdar"
go run ./cmd/kaamdar migrate
go run ./cmd/kaamdar enqueue greet '{"name":"Ayesha"}'
go run ./cmd/kaamdar worker
```

`list` and `show <id>` tell you what happened to a job.

## Test it

```
go test -p 1 ./...
```

Without `KAAMDAR_TEST_DATABASE_URL`, the tests download PostgreSQL once and start their own server.
