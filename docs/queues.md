# Controlling queues

Use separate queues for work with different needs, for example `mail` and `reports`.

| Command | Effect |
|---|---|
| `kaamdar queue pause mail` | No new job of the queue starts. Running jobs finish. |
| `kaamdar queue resume mail` | Jobs start again. |
| `kaamdar queue limit mail 5` | At most 5 jobs of the queue run at once, over all workers. |
| `kaamdar queue pace mail 200ms` | At least 200 ms between two starts, about 5 a second. |

Jobs of one queue start in order of priority (`--priority`, -100 to 100), then age.

Limits make the workers take turns at that queue. Leave a queue without limits when it needs the
highest throughput.

## Limits per group

Give jobs a group, usually the customer they belong to, and limit how many jobs of one group run at
once:

```
kaamdar queue limit-per-group reports 2
kaamdar enqueue --queue reports --group customer-7 report '{"month":"may"}'
```

In Go, set `Group` on `kaamdar.NewJob` and call `client.LimitPerGroup`. In the API, send `"group"`
with the job and `"max_per_group"` to `PUT /api/queues/{name}/limits`.

A customer who adds ten thousand jobs then gets two workers, and everyone else keeps the rest. Jobs
without a group are not limited. The limit holds across all workers.

