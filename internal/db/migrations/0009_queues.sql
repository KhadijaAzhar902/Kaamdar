-- Settings of a queue. A queue without a row has no limits.
CREATE TABLE queues (
    name        text PRIMARY KEY,
    paused      boolean NOT NULL DEFAULT false,
    max_running int CHECK (max_running > 0),
    interval_ms bigint NOT NULL DEFAULT 0 CHECK (interval_ms >= 0),
    next_start  timestamptz NOT NULL DEFAULT now()
);
