CREATE TABLE jobs (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    queue        text NOT NULL,
    kind         text NOT NULL,
    payload      jsonb NOT NULL,
    state        text NOT NULL DEFAULT 'ready'
                 CHECK (state IN ('ready', 'running', 'done', 'failed', 'cancelled')),
    attempts     int NOT NULL DEFAULT 0,
    max_attempts int NOT NULL CHECK (max_attempts > 0),
    run_at       timestamptz NOT NULL DEFAULT now(),
    created_at   timestamptz NOT NULL DEFAULT now(),
    finished_at  timestamptz,
    last_error   text NOT NULL DEFAULT ''
);

-- Workers look for the oldest ready job of a queue, again and again.
CREATE INDEX jobs_ready ON jobs (queue, run_at, id) WHERE state = 'ready';
