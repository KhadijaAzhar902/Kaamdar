-- Workers that are running, or were until recently. Each one updates its row
-- while it lives and removes it when it stops cleanly.
CREATE TABLE workers (
    id          text PRIMARY KEY,
    queues      text[] NOT NULL,
    kinds       text[] NOT NULL,
    concurrency int NOT NULL,
    version     text NOT NULL,
    started_at  timestamptz NOT NULL DEFAULT now(),
    seen_at     timestamptz NOT NULL DEFAULT now()
);
