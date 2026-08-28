# Performance

Measure your own setup with jobs that do nothing, so that what is left is the cost of Kaamdar and
your database:

```
kaamdar bench --jobs 10000 --concurrency 16
```

It uses the queue `kaamdar-bench`, refuses to start if that queue has jobs, and deletes its jobs
afterwards. Run it against a copy or at a quiet time: it does load the database. The benchmarks
of single operations run with:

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

Workflows, measured later on the same laptop with durable writes off, so compare them with each
other rather than with the table above:

| What | Time |
|---|---|
| add a batch of 1,000 jobs with a joining job | 0.5 s, about 1,900 jobs a second |
| finish one part of a join with thousands of parts | 4.5 ms |

Each finished part counts its join down by one, so a part costs the same however big the join is.
All parts of one join update the same row; with very many workers finishing parts of one join at the
same moment, they take turns on it.

With a limit per group, a claim passes over the waiting jobs of groups that are at their limit.
With 20,000 such jobs in front, one claim took 28 ms; the time grows with that number. Give a
customer with a huge backlog its own queue if that matters.

Treat these as a starting point, not a promise. Almost all of the time is PostgreSQL writing to
disk, so the disk and the distance to the database matter most.

## What keeps it fast

- A claim reads the first row of an index, one queue at a time, so a long backlog costs little.
  Asking several queues in one query made each claim sort every waiting job: 200 to 400 ms with
  100,000 waiting.
- A claim is sent as one batch of two statements, the queue lock and the claim itself, which
  also moves the next start of a paced queue. It used to take five round trips. Running empty jobs
  with 8 at once on the laptop, alternating old and new builds five times each, the median went
  from 938 to 1,167 jobs a second; single runs varied from 389 to 1,296, so expect noise.
- Finished jobs are deleted after `--keep` (seven days by default), which keeps the table small.
- The overview page and `/metrics` count all jobs. With millions of finished jobs, lower `--keep`
  or ask less often.
