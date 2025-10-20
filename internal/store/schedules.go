package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"kaamdar/internal/cron"
	"kaamdar/internal/job"
)

// Schedule adds the same job again at the times of a cron expression.
type Schedule struct {
	Name    string
	Cron    string
	Zone    string // such as Asia/Karachi; empty means UTC
	Queue   string
	Kind    string
	Payload json.RawMessage
	NextAt  time.Time
	LastAt  *time.Time
}

// next finds the first run after t.
func (s Schedule) next(t time.Time) (time.Time, error) {
	parsed, err := cron.Parse(s.Cron)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: %w", job.ErrInvalid, err)
	}
	zone, err := time.LoadLocation(s.Zone)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: unknown time zone %q", job.ErrInvalid, s.Zone)
	}
	next := parsed.Next(t.In(zone))
	if next.IsZero() {
		return time.Time{}, fmt.Errorf("%w: %q never happens", job.ErrInvalid, s.Cron)
	}
	return next, nil
}

// PutSchedule creates a schedule or replaces the one with the same name.
func (s *Store) PutSchedule(ctx context.Context, sc Schedule) (Schedule, error) {
	n := job.New{Kind: sc.Kind, Queue: sc.Queue, Payload: sc.Payload}
	if err := n.Normalize(); err != nil {
		return Schedule{}, err
	}
	if !job.ValidName(sc.Name) {
		return Schedule{}, fmt.Errorf("%w: bad schedule name %q", job.ErrInvalid, sc.Name)
	}
	if sc.Zone == "" {
		sc.Zone = "UTC"
	}
	sc.Queue, sc.Payload = n.Queue, n.Payload
	next, err := sc.next(time.Now())
	if err != nil {
		return Schedule{}, err
	}
	sc.NextAt = next
	_, err = s.db.Exec(ctx, `
		INSERT INTO schedules (name, cron, zone, queue, kind, payload, next_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (name) DO UPDATE SET cron = $2, zone = $3, queue = $4, kind = $5, payload = $6, next_at = $7`,
		sc.Name, sc.Cron, sc.Zone, sc.Queue, sc.Kind, sc.Payload, sc.NextAt)
	return sc, err
}

const scheduleColumns = `name, cron, zone, queue, kind, payload, next_at, last_at`

// Schedules returns all schedules by name.
func (s *Store) Schedules(ctx context.Context) ([]Schedule, error) {
	rows, err := s.db.Query(ctx, `SELECT `+scheduleColumns+` FROM schedules ORDER BY name`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Schedule])
}

// DeleteSchedule removes a schedule. Jobs it already added stay.
func (s *Store) DeleteSchedule(ctx context.Context, name string) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM schedules WHERE name = $1`, name)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// FireDue adds the job of every schedule whose time has come and returns how
// many it added. Any number of processes may call it: each due time is handled
// by one of them. After a pause, a schedule runs once, not once for every time
// that was missed.
func (s *Store) FireDue(ctx context.Context) (int, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	rows, err := tx.Query(ctx, `
		SELECT `+scheduleColumns+` FROM schedules WHERE next_at <= now() FOR UPDATE SKIP LOCKED`)
	if err != nil {
		return 0, err
	}
	due, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Schedule])
	if err != nil {
		return 0, err
	}
	for _, sc := range due {
		if _, err := s.EnqueueTx(ctx, tx, job.New{Kind: sc.Kind, Queue: sc.Queue, Payload: sc.Payload}); err != nil {
			return 0, fmt.Errorf("schedule %s: %w", sc.Name, err)
		}
		next, err := sc.next(time.Now())
		if err != nil {
			return 0, fmt.Errorf("schedule %s: %w", sc.Name, err)
		}
		if _, err := tx.Exec(ctx, `UPDATE schedules SET next_at = $2, last_at = now() WHERE name = $1`,
			sc.Name, next); err != nil {
			return 0, err
		}
	}
	return len(due), tx.Commit(ctx)
}

// FireNow makes a schedule due at once, for a run outside its times.
func (s *Store) FireNow(ctx context.Context, name string) error {
	tag, err := s.db.Exec(ctx, `UPDATE schedules SET next_at = now() WHERE name = $1`, name)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}
