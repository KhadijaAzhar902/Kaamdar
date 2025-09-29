-- The history of every job. A trigger writes it, so no code path can forget to.
CREATE TABLE job_events (
    id      bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    job_id  bigint NOT NULL REFERENCES jobs (id) ON DELETE CASCADE,
    state   text NOT NULL,
    attempt int NOT NULL,
    worker  text NOT NULL,
    detail  text NOT NULL,
    at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX job_events_job ON job_events (job_id, id);

CREATE FUNCTION record_job_event() RETURNS trigger LANGUAGE plpgsql
SET search_path FROM CURRENT AS $$
BEGIN
    INSERT INTO job_events (job_id, state, attempt, worker, detail)
    VALUES (NEW.id, NEW.state, NEW.attempts, NEW.lease_owner, NEW.last_error);
    RETURN NULL;
END
$$;

CREATE TRIGGER jobs_added AFTER INSERT ON jobs
FOR EACH ROW EXECUTE FUNCTION record_job_event();

CREATE TRIGGER jobs_changed AFTER UPDATE ON jobs
FOR EACH ROW WHEN (OLD.state IS DISTINCT FROM NEW.state)
EXECUTE FUNCTION record_job_event();
