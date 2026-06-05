package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"kaamdar/internal/job"
)

// SignalInfo is a message that a job received.
type SignalInfo struct {
	Name    string
	Payload json.RawMessage
	At      time.Time
}

// Signal delivers a message to a job and wakes it if it sleeps. It reports
// false when the job already had a message of this name: the first one counts.
// A done or cancelled job takes no more messages.
func (s *Store) Signal(ctx context.Context, id int64, name string, payload json.RawMessage) (bool, error) {
	if len(payload) == 0 {
		payload = json.RawMessage("{}")
	}
	switch {
	case !job.ValidName(name):
		return false, fmt.Errorf("%w: signal name %q must be 1 to 64 of a-z 0-9 _ . -", job.ErrInvalid, name)
	case len(payload) > job.MaxPayload:
		return false, fmt.Errorf("%w: the signal is larger than %d bytes", job.ErrInvalid, job.MaxPayload)
	case !json.Valid(payload):
		return false, fmt.Errorf("%w: the signal is not JSON", job.ErrInvalid)
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	var state job.State
	err = tx.QueryRow(ctx, `SELECT state FROM jobs WHERE id = $1 FOR KEY SHARE`, id).Scan(&state)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, ErrNotFound
	}
	if err != nil {
		return false, err
	}
	if state == job.Done || state == job.Cancelled {
		return false, fmt.Errorf("%w: the job is %s", ErrState, state)
	}
	tag, err := tx.Exec(ctx, `
		INSERT INTO job_signals (job_id, name, payload) VALUES ($1, $2, $3)
		ON CONFLICT (job_id, name) DO NOTHING`, id, name, payload)
	if err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, `
		WITH woken AS (
			UPDATE jobs SET run_at = now() WHERE id = $1 AND state = 'ready' AND run_at > now() RETURNING queue)
		SELECT pg_notify($2, queue) FROM woken`, id, channel); err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, tx.Commit(ctx)
}

// ReadSignal returns the message of a name that a job received, if any.
func (s *Store) ReadSignal(ctx context.Context, id int64, name string) (json.RawMessage, bool, error) {
	var payload json.RawMessage
	err := s.db.QueryRow(ctx, `SELECT payload FROM job_signals WHERE job_id = $1 AND name = $2`, id, name).Scan(&payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	return payload, err == nil, err
}

// Signals returns every message a job received, oldest first.
func (s *Store) Signals(ctx context.Context, id int64) ([]SignalInfo, error) {
	rows, err := s.db.Query(ctx, `SELECT name, payload, at FROM job_signals WHERE job_id = $1 ORDER BY at, name`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[SignalInfo])
}
