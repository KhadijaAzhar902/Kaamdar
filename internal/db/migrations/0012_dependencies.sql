-- A job can wait for other jobs. Until they are all done it is 'waiting', and
-- pending_deps counts the ones still to finish, so that releasing it costs the
-- same however many jobs it waits for.
ALTER TABLE jobs DROP CONSTRAINT jobs_state_check;
ALTER TABLE jobs ADD CONSTRAINT jobs_state_check
    CHECK (state IN ('waiting', 'ready', 'running', 'done', 'failed', 'cancelled'));
ALTER TABLE jobs ADD pending_deps int NOT NULL DEFAULT 0 CHECK (pending_deps >= 0);

CREATE TABLE job_deps (
    job_id     bigint NOT NULL REFERENCES jobs (id) ON DELETE CASCADE,
    depends_on bigint NOT NULL REFERENCES jobs (id) ON DELETE CASCADE,
    PRIMARY KEY (job_id, depends_on)
);

CREATE INDEX job_deps_depends_on ON job_deps (depends_on);
