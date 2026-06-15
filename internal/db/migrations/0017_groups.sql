-- A job can belong to a group, such as a customer. A queue can limit how many
-- jobs of one group run at once, so that one busy customer cannot take every
-- worker from the others.
ALTER TABLE jobs ADD group_key text;
ALTER TABLE queues ADD max_per_group int CHECK (max_per_group > 0);

CREATE INDEX jobs_group_running ON jobs (queue, group_key) WHERE state = 'running';
