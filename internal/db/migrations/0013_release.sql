-- When a job is done, every job waiting for it counts one less. The one whose
-- count reaches zero becomes ready, and idle workers are woken. A trigger does
-- it, so no way of finishing a job can forget it.
CREATE FUNCTION release_dependents() RETURNS trigger LANGUAGE plpgsql
SET search_path FROM CURRENT AS $$
DECLARE
    released record;
BEGIN
    FOR released IN
        UPDATE jobs SET pending_deps = pending_deps - 1,
            state = CASE WHEN pending_deps = 1 THEN 'ready' ELSE state END
        WHERE state = 'waiting' AND id IN (SELECT job_id FROM job_deps WHERE depends_on = NEW.id)
        RETURNING queue, state
    LOOP
        IF released.state = 'ready' THEN
            PERFORM pg_notify('kaamdar_jobs', released.queue);
        END IF;
    END LOOP;
    RETURN NULL;
END
$$;

CREATE TRIGGER jobs_done AFTER UPDATE OF state ON jobs
FOR EACH ROW WHEN (NEW.state = 'done' AND OLD.state <> 'done')
EXECUTE FUNCTION release_dependents();
