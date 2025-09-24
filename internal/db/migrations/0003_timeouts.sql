-- How long one attempt may take, in milliseconds. 0 means no limit.
ALTER TABLE jobs ADD timeout_ms bigint NOT NULL DEFAULT 0 CHECK (timeout_ms >= 0);
