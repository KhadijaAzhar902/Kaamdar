package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// AuditEntry is one change made by a person or a program.
type AuditEntry struct {
	ID     int64
	At     time.Time
	Actor  string // such as "dashboard" or "token ci"
	Action string // such as "cancel"
	Target string // such as "job 12" or "queue mail"
	Detail string
}

// Record adds an entry to the audit log.
func (s *Store) Record(ctx context.Context, actor, action, target, detail string) error {
	_, err := s.db.Exec(ctx, `INSERT INTO audit_log (actor, action, target, detail) VALUES ($1, $2, $3, $4)`,
		clip(actor), clip(action), clip(target), clip(detail))
	return err
}

// Audit returns the newest entries first. before is the id of the last entry of
// the previous page, or 0.
func (s *Store) Audit(ctx context.Context, before int64, limit int) ([]AuditEntry, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.db.Query(ctx, `
		SELECT id, at, actor, action, target, detail FROM audit_log
		WHERE $1 = 0 OR id < $1 ORDER BY id DESC LIMIT $2`, before, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AuditEntry])
}
