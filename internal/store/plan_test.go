package store

import (
	"context"
	"strings"
	"testing"
	"time"
)

// A claim must not read the whole backlog, however long it is.
func TestClaimUsesTheIndexOrder(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	_, err := s.db.Exec(ctx, `
		INSERT INTO jobs (queue, kind, payload, max_attempts)
		SELECT CASE WHEN g % 2 = 0 THEN 'default' ELSE 'mail' END, 'greet', '{}', 5
		FROM generate_series(1, 20000) g`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(ctx, "ANALYZE jobs"); err != nil {
		t.Fatal(err)
	}
	rows, err := s.db.Query(ctx, "EXPLAIN "+claimSQL, "default", []string{"greet"}, "w", time.Minute.Seconds())
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var plan strings.Builder
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		plan.WriteString(line + "\n")
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	got := plan.String()
	// Sorting the waiting jobs by priority would mean reading all of them
	if !strings.Contains(got, "jobs_ready") || strings.Contains(got, "priority DESC, jobs_1.run_at") || strings.Contains(got, "Sort Key: jobs_1.priority") {
		t.Errorf("the claim does not follow the index:\n%s", got)
	}
}

// The groups at their limit must be looked up once, not once for every job.
func TestClaimLooksUpFullGroupsOnce(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	if err := s.LimitPerGroup(ctx, "default", 1); err != nil {
		t.Fatal(err)
	}
	rows, err := s.db.Query(ctx, "EXPLAIN "+claimSQL, "default", []string{"greet"}, "w", time.Minute.Seconds())
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var plan strings.Builder
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		plan.WriteString(line + "\n")
	}
	if got := plan.String(); !strings.Contains(got, "hashed SubPlan") {
		t.Errorf("the full groups are not hashed:\n%s", got)
	}
}
