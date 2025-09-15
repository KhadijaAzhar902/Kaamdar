-- A running job belongs to one worker until its lease ends. Every claim raises
-- lease_token, so that a worker which lost its lease cannot write a result.
ALTER TABLE jobs
    ADD lease_owner text NOT NULL DEFAULT '',
    ADD lease_token bigint NOT NULL DEFAULT 0,
    ADD lease_until timestamptz;

CREATE INDEX jobs_leases ON jobs (lease_until) WHERE state = 'running';
