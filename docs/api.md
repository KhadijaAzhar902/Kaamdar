# The HTTP API

Start it with `KAAMDAR_TOKEN` set. Every request needs `Authorization: Bearer <token>`, either that
token or one made with `kaamdar token create`. Use HTTPS in front of it when the network is not
your own. Roles are explained in [security.md](security.md).

```
curl -H "Authorization: Bearer $KAAMDAR_TOKEN" -d '{"kind":"greet","payload":{"name":"Zoya"}}' \
  http://127.0.0.1:8080/api/jobs

curl -H "Authorization: Bearer $KAAMDAR_TOKEN" http://127.0.0.1:8080/api/jobs/1
```

| Field | Meaning |
|---|---|
| `kind` | which handler runs the job (required) |
| `queue` | default `default` |
| `payload` | any JSON, up to 256 KiB |
| `priority` | -100 to 100 |
| `max_attempts` | default 5 |
| `delay_seconds` | wait before the first attempt |
| `timeout_seconds` | limit of one attempt |
| `unique_key` | a second request with the same key returns the first job with status 200 |

## Endpoints

The full description is served at `/api/openapi.json`, for tools that generate clients.

| Endpoint | What it does | Role |
|---|---|---|
| `POST /api/jobs` | add a job | write |
| `GET /api/jobs?state=&queue=&kind=&limit=&before=` | list jobs, newest first; `next` is the `before` of the next page | read |
| `GET /api/jobs/{id}` | read a job | read |
| `GET /api/jobs/{id}/events` | the history of a job | read |
| `POST /api/jobs/{id}/cancel`, `/retry` | change one job; 409 when its state does not allow it | write |
| `POST /api/batches` | `{"jobs": [...], "then": {...}}`: many jobs and one that joins them, all or none | write |
| `POST /api/jobs/{id}/signals/{name}` | send a signal with any JSON body; `GET /api/jobs/{id}/signals` lists them | write (reading: read) |
| `POST /api/jobs/bulk/retry-failed`, `/bulk/cancel` | change all jobs that match `{"queue", "kind"}`; without both, `{"all": true}` is required | write |
| `GET /api/queues` | numbers and settings of every queue | read |
| `POST /api/queues/{name}/pause`, `/resume` | stop or restart starting jobs of a queue | admin |
| `PUT /api/queues/{name}/limits` | `{"max_running": 2, "interval_ms": 500, "max_per_group": 1}`; a field left out stays, 0 removes it | admin |
| `GET /api/workers` | workers that showed a sign of life in the last minute | read |
| `GET /api/audit?limit=&before=` | the audit log, newest first | admin |
| `GET /api/schedules`, `PUT` or `DELETE /api/schedules/{name}`, `POST /api/schedules/{name}/run` | manage schedules | read (changing: admin) |

Errors are JSON too: `{"error": "..."}`.

`/healthz` needs no login. `/metrics` uses the dashboard password.
