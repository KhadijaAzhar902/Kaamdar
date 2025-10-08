-- The saved result of each finished step of a job. A later attempt reads it
-- instead of doing the step again.
CREATE TABLE job_steps (
    job_id bigint NOT NULL REFERENCES jobs (id) ON DELETE CASCADE,
    name   text NOT NULL,
    result jsonb NOT NULL,
    at     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (job_id, name)
);
