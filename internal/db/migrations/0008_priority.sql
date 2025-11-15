-- Higher numbers run first.
ALTER TABLE jobs ADD priority int NOT NULL DEFAULT 0 CHECK (priority BETWEEN -100 AND 100);

DROP INDEX jobs_ready;
CREATE INDEX jobs_ready ON jobs (queue, priority DESC, run_at, id) WHERE state = 'ready';
