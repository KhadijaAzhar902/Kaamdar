package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"kaamdar/internal/job"
)

// ClaimOptions says which jobs a worker can take.
type ClaimOptions struct {
	Queues []string
	Kinds  []string // empty means every kind
	Worker string
	Lease  time.Duration // how long the job stays with the worker; defaults to 30 seconds
}

// DefaultLease is the lease of a claim that does not ask for another.
const DefaultLease = 30 * time.Second

// Claim takes the ready job with the highest priority, the oldest among equals,
// and marks it as running.
// It reports false when there is nothing to do.
//
// SKIP LOCKED makes workers that ask at the same moment take different jobs
// instead of waiting for each other.
func (s *Store) Claim(ctx context.Context, o ClaimOptions) (job.Job, bool, error) {
	if o.Lease <= 0 {
		o.Lease = DefaultLease
	}
	queues, err := dueQueues(ctx, s.db, o)
	if err != nil {
		return job.Job{}, false, err
	}
	// The first queue can still turn out to be paused, full or taken
	for _, queue := range queues {
		j, ok, err := s.claimFrom(ctx, queue, o)
		if err != nil || ok {
			return j, ok, err
		}
	}
	return job.Job{}, false, nil
}

// claimFrom takes a job from one queue in a single round trip. The statements
// of a batch run in one implicit transaction, so the lock taken by the first
// is held until the second has claimed.
func (s *Store) claimFrom(ctx context.Context, queue string, o ClaimOptions) (job.Job, bool, error) {
	var batch pgx.Batch
	// Workers that claim from a limited queue take turns, so that two of them
	// cannot both take the last free place. Queues without settings cost nothing.
	batch.Queue(`
		SELECT 1 FROM queues WHERE name = $1
		  AND (max_running IS NOT NULL OR interval_ms > 0 OR max_per_group IS NOT NULL)
		FOR UPDATE`, queue)
	batch.Queue(claimSQL, queue, append([]string{}, o.Kinds...), o.Worker, o.Lease.Seconds())
	results := s.db.SendBatch(ctx, &batch)
	defer results.Close()
	if _, err := results.Exec(); err != nil {
		return job.Job{}, false, err
	}
	j, err := scan(results.QueryRow())
	if errors.Is(err, pgx.ErrNoRows) {
		return job.Job{}, false, nil
	}
	if err != nil {
		return job.Job{}, false, err
	}
	return j, true, results.Close()
}

// claimSQL takes from one queue. With one queue the index already has the jobs
// in the right order, so the first row is found without reading the backlog.
//
// A paced queue gets its next start in the same statement.
const claimSQL = `
	WITH claimed AS (
	UPDATE jobs SET state = 'running', attempts = attempts + 1,
		lease_owner = $3, lease_token = lease_token + 1,
		lease_until = now() + make_interval(secs => $4)
	WHERE id = (
		SELECT id FROM jobs
		WHERE state = 'ready' AND queue = $1 AND run_at <= now()
		  AND (cardinality($2::text[]) = 0 OR kind = ANY($2))
		  AND NOT EXISTS (SELECT 1 FROM queues q WHERE q.name = $1 AND (q.paused
				OR (q.interval_ms > 0 AND q.next_start > clock_timestamp())
				OR q.max_running <= (SELECT count(*) FROM jobs r WHERE r.queue = q.name AND r.state = 'running')))
		  -- The groups at their limit are found once and kept in a hash table
		  AND (jobs.group_key IS NULL OR jobs.group_key NOT IN (
				SELECT r.group_key FROM jobs r JOIN queues q ON q.name = r.queue
				WHERE r.queue = $1 AND r.state = 'running' AND r.group_key IS NOT NULL AND q.max_per_group IS NOT NULL
				GROUP BY r.group_key, q.max_per_group HAVING count(*) >= q.max_per_group))
		ORDER BY priority DESC, run_at, id
		FOR UPDATE SKIP LOCKED
		LIMIT 1)
	RETURNING ` + columns + `),
	paced AS (
		UPDATE queues SET next_start = clock_timestamp() + interval_ms * interval '1 millisecond'
		WHERE name = $1 AND interval_ms > 0 AND EXISTS (SELECT 1 FROM claimed))
	SELECT * FROM claimed`

// dueQueues puts the queues in the order of their most urgent due job, and
// leaves out those that have none.
func dueQueues(ctx context.Context, tx querier, o ClaimOptions) ([]string, error) {
	if len(o.Queues) == 1 {
		return o.Queues, nil
	}
	rows, err := tx.Query(ctx, `
		SELECT q.name FROM (SELECT DISTINCT unnest($1::text[]) AS name) q
		CROSS JOIN LATERAL (
			SELECT priority, run_at, id FROM jobs
			WHERE state = 'ready' AND queue = q.name AND run_at <= now()
			  AND (cardinality($2::text[]) = 0 OR kind = ANY($2))
			ORDER BY priority DESC, run_at, id LIMIT 1) head
		ORDER BY head.priority DESC, head.run_at, head.id`, o.Queues, append([]string{}, o.Kinds...))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
