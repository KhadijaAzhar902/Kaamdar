-- Messages from outside to a job, such as an approval. The first message of a
-- name counts; repeats are ignored, so that a sender can safely try again.
CREATE TABLE job_signals (
    job_id  bigint NOT NULL REFERENCES jobs (id) ON DELETE CASCADE,
    name    text NOT NULL,
    payload jsonb NOT NULL,
    at      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (job_id, name)
);
