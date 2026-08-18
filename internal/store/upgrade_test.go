package store

import (
	"context"
	"errors"
	"testing"

	"kaamdar/internal/db"
	"kaamdar/internal/job"
	"kaamdar/internal/testdb"
)

// v1Migrations is how many migrations Kaamdar 1.0 had.
const v1Migrations = 10

// TestUpgradeFromVersionOne fills a database the way version 1.0 left it,
// migrates it, and checks that the old jobs keep working with the new code.
func TestUpgradeFromVersionOne(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	all, err := db.Migrations()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Apply(ctx, pool, all[:v1Migrations]); err != nil {
		t.Fatal(err)
	}
	// Rows written with the columns of 1.0 only.
	var ready, running, failed, done int64
	insert := func(sql string, args ...any) int64 {
		t.Helper()
		var id int64
		if err := pool.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	ready = insert(`INSERT INTO jobs (queue, kind, payload, max_attempts, priority, unique_key)
		VALUES ('mail', 'welcome', '{"to":"a"}', 5, 10, 'welcome-a') RETURNING id`)
	running = insert(`INSERT INTO jobs (queue, kind, payload, max_attempts, state, attempts, lease_owner, lease_token, lease_until)
		VALUES ('mail', 'welcome', '{}', 5, 'running', 1, 'old-worker', 7, now() - interval '1 minute') RETURNING id`)
	failed = insert(`INSERT INTO jobs (queue, kind, payload, max_attempts, state, attempts, last_error, finished_at)
		VALUES ('default', 'report', '{}', 1, 'failed', 1, 'disk full', now()) RETURNING id`)
	done = insert(`INSERT INTO jobs (queue, kind, payload, max_attempts, state, attempts, finished_at)
		VALUES ('default', 'report', '{}', 1, 'done', 1, now()) RETURNING id`)
	if _, err := pool.Exec(ctx, `INSERT INTO job_steps (job_id, name, result) VALUES ($1, 'fetch', '"rows"')`, failed); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO queues (name, paused, max_running) VALUES ('mail', false, 3)`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO schedules (name, cron, zone, queue, kind, payload, next_at)
		VALUES ('nightly', '0 2 * * *', 'UTC', 'default', 'report', '{}', now() - interval '1 second')`); err != nil {
		t.Fatal(err)
	}

	applied, err := db.Migrate(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	if applied != len(all)-v1Migrations {
		t.Errorf("applied %d migrations", applied)
	}
	if err := db.Check(ctx, pool); err != nil {
		t.Fatal(err)
	}
	s := New(pool)

	// Old jobs read with the new columns at their neutral values.
	for _, id := range []int64{ready, running, failed, done} {
		j, err := s.Get(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if j.Pending != 0 || j.Group != "" || j.Result != nil {
			t.Errorf("job %d: pending %d, group %q, result %s", id, j.Pending, j.Group, j.Result)
		}
	}
	// The abandoned job is taken back, and both mail jobs run in priority order.
	if moved, err := s.Rescue(ctx); err != nil || moved != 1 {
		t.Fatalf("rescued %d, %v", moved, err)
	}
	first, ok, err := s.Claim(ctx, ClaimOptions{Queues: []string{"mail"}, Worker: "new"})
	if err != nil || !ok || first.ID != ready {
		t.Fatalf("claimed %d %v %v", first.ID, ok, err)
	}
	if err := s.CompleteWith(ctx, first, []byte(`{"sent":true}`)); err != nil {
		t.Fatal(err)
	}
	// The unique key of 1.0 still holds.
	again, err := s.Enqueue(ctx, job.New{Queue: "mail", Kind: "welcome", UniqueKey: "welcome-a"})
	if !errors.Is(err, ErrDuplicate) || again.ID != ready {
		t.Errorf("unique key: %d %v", again.ID, err)
	}
	// A failed job keeps its saved step when run again.
	if err := s.RunAgain(ctx, failed); err != nil {
		t.Fatal(err)
	}
	if steps, err := s.Steps(ctx, failed); err != nil || len(steps) != 1 {
		t.Errorf("steps %v %v", steps, err)
	}
	// New features work on old jobs: wait for a job made by 1.0.
	next, err := s.Enqueue(ctx, job.New{Kind: "publish", After: []int64{done}})
	if err != nil || next.State != job.Ready {
		t.Errorf("after an old job: %s %v", next.State, err)
	}
	// Old settings are kept, and the schedule still fires.
	stats, err := s.Stats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range stats {
		if q.Queue == "mail" && q.MaxRunning != 3 {
			t.Errorf("mail lost its limit: %d", q.MaxRunning)
		}
	}
	fired, err := s.FireDue(ctx)
	if err != nil || fired != 1 {
		t.Errorf("fired %d schedules, %v", fired, err)
	}
}
