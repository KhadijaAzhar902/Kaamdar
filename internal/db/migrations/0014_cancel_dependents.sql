-- A cancelled job will never be done, so the jobs waiting for it are cancelled
-- too, and theirs in turn.
CREATE FUNCTION cancel_dependents() RETURNS trigger LANGUAGE plpgsql
SET search_path FROM CURRENT AS $$
BEGIN
    UPDATE jobs SET state = 'cancelled', finished_at = now(),
        last_error = 'job ' || NEW.id || ' that it waited for was cancelled'
    WHERE state = 'waiting' AND id IN (SELECT job_id FROM job_deps WHERE depends_on = NEW.id);
    RETURN NULL;
END
$$;

CREATE TRIGGER jobs_cancelled AFTER UPDATE OF state ON jobs
FOR EACH ROW WHEN (NEW.state = 'cancelled' AND OLD.state <> 'cancelled')
EXECUTE FUNCTION cancel_dependents();
