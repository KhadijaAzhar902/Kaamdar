-- A key makes adding a job safe to repeat: the second attempt finds the first.
ALTER TABLE jobs ADD unique_key text;

CREATE UNIQUE INDEX jobs_unique_key ON jobs (queue, unique_key);
