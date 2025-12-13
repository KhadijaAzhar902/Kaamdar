# The HTTP API

Start it with `KAAMDAR_TOKEN` set. Every request needs `Authorization: Bearer <token>`. Use HTTPS in
front of it when the network is not your own.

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

`/healthz` needs no login. `/metrics` uses the dashboard password.
