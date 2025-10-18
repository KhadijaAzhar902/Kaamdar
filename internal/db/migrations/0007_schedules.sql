-- Jobs that are added again and again.
CREATE TABLE schedules (
    name     text PRIMARY KEY,
    cron     text NOT NULL,
    zone     text NOT NULL,
    queue    text NOT NULL,
    kind     text NOT NULL,
    payload  jsonb NOT NULL,
    next_at  timestamptz NOT NULL,
    last_at  timestamptz
);
