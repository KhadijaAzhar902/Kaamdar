# Performance

Run the benchmarks against your own database:

```
go test -run '^$' -bench . ./internal/store
```

One run on a laptop (Intel i5-8250U, Windows, PostgreSQL 17 on the same machine, durable writes on,
other programs running):

| What | Time | Roughly |
|---|---|---|
| add a job, 8 at once | 1.2 ms | 800 jobs a second |
| claim and complete, 1,000 waiting | 12 ms | 80 a second for each worker slot |
| claim and complete, 100,000 waiting | 18 ms | 55 a second for each worker slot |

Treat these as a starting point, not a promise. Almost all of the time is PostgreSQL writing to
disk, so the disk and the distance to the database matter most.

## What keeps it fast

- A claim reads the first row of an index, one queue at a time, so a long backlog costs little.
  Asking several queues in one query made each claim sort every waiting job: 200 to 400 ms with
  100,000 waiting.
- Finished jobs are deleted after `--keep` (seven days by default), which keeps the table small.
- The overview page and `/metrics` count all jobs. With millions of finished jobs, lower `--keep`
  or ask less often.
