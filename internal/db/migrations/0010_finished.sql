-- The clean-up looks for old finished jobs. Without this it reads every job.
CREATE INDEX jobs_finished ON jobs (finished_at) WHERE state IN ('done', 'cancelled');
