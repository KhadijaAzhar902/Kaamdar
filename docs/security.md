# Security

## Network

- The dashboard and API listen on 127.0.0.1 by default. To listen wider, a password is required.
- Neither speaks HTTPS. Put a reverse proxy with TLS in front before using them over a network.
- Changing actions from the browser are refused when they come from another site.
- After 20 wrong passwords or tokens from one address within a minute, that address gets 429
  until the minute is over, even with the right one. Behind a reverse proxy every client has the
  proxy's address, so a guesser can lock others out for that minute; limit attempts per client
  at the proxy as well.

## Tokens and roles

The API accepts two kinds of token:

- `KAAMDAR_TOKEN`, set when the server starts. It has every right. Keep it for setting up and for
  emergencies.
- Named tokens, made with `kaamdar token create <name> <role>`. The secret is shown once; the
  database keeps only its SHA-256 hash. `kaamdar token list` shows when each was last used, and
  `kaamdar token revoke <name>` stops it at once.

Each named token has one role. A role includes the ones before it.

| Role | Allows |
|---|---|
| `read` | listing and reading jobs, events, signals, queues, workers and schedules |
| `write` | adding jobs and batches, sending signals, cancelling and retrying jobs, bulk changes |
| `admin` | pausing queues, setting limits, managing schedules, reading the audit log |

A request without a valid token gets 401; a token without the role gets 403. Give each program
its own token with the smallest role it needs, so one can be revoked without touching the others.

## Audit log

Every change made from the dashboard, the API or the command line is written to the audit log:
when, who, what, on which job, queue or schedule, and the request body. Adding jobs is not
recorded there, because every job has its own history.

| Who | Written as |
|---|---|
| the dashboard | `dashboard` |
| `KAAMDAR_TOKEN` | `KAAMDAR_TOKEN` |
| a named token | `token NAME` |
| the command line | `command line, USER`, from `USER` or `USERNAME` |

Read it on the Audit page, with `GET /api/audit` (admin) or with `kaamdar audit`. Only changes
that succeeded are recorded. The log is never trimmed by Kaamdar; delete old rows from
`audit_log` yourself if your rules allow it.

## Data

- Payloads, step results, signals and errors are stored as they are and shown on the dashboard.
  Do not put secrets or card numbers in them; store a reference instead.
- Anyone who can write to the database can add jobs and change the audit log. Give Kaamdar its
  own database user, and keep other people's access to reading.
