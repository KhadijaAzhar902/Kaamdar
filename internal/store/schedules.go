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
