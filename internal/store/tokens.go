package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"kaamdar/internal/job"
)

// Role says what a token may do. Each role may do everything the ones before it may.
type Role string

// The roles, from the least to the most.
const (
	RoleRead  Role = "read"  // look at jobs, queues, schedules and workers
	RoleWrite Role = "write" // also add, cancel and retry jobs and send signals
	RoleAdmin Role = "admin" // also change queues and schedules
)

var rank = map[Role]int{RoleRead: 1, RoleWrite: 2, RoleAdmin: 3}

// Allows reports whether this role may do what needs the other.
func (r Role) Allows(need Role) bool { return rank[r] >= rank[need] && rank[need] > 0 }

// Token describes an API token. The secret itself is never stored.
type Token struct {
	Name       string
	Role       Role
	CreatedAt  time.Time
	LastUsedAt *time.Time
}

func hash(secret string) []byte {
	sum := sha256.Sum256([]byte(secret))
	return sum[:]
}

// CreateToken makes a token and returns its secret. The secret is shown only
// this once.
func (s *Store) CreateToken(ctx context.Context, name string, role Role) (string, error) {
	if !job.ValidName(name) {
		return "", fmt.Errorf("%w: token name %q must be 1 to 64 of a-z 0-9 _ . -", job.ErrInvalid, name)
	}
	if rank[role] == 0 {
		return "", fmt.Errorf("%w: role must be read, write or admin", job.ErrInvalid)
	}
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	secret := "kd_" + base64.RawURLEncoding.EncodeToString(random)
	_, err := s.db.Exec(ctx, `INSERT INTO api_tokens (name, hash, role) VALUES ($1, $2, $3)`, name, hash(secret), role)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return "", fmt.Errorf("%w: a token named %s exists", job.ErrInvalid, name)
	}
	return secret, err
}

// Authenticate returns the token with this secret, or ErrNotFound.
func (s *Store) Authenticate(ctx context.Context, secret string) (Token, error) {
	var t Token
	err := s.db.QueryRow(ctx, `SELECT name, role, created_at, last_used_at FROM api_tokens WHERE hash = $1`,
		hash(secret)).Scan(&t.Name, &t.Role, &t.CreatedAt, &t.LastUsedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Token{}, ErrNotFound
	}
	if err != nil {
		return Token{}, err
	}
	// Once a minute is enough to see which tokens are still in use
	if t.LastUsedAt == nil || time.Since(*t.LastUsedAt) > time.Minute {
		if _, err := s.db.Exec(ctx, `UPDATE api_tokens SET last_used_at = now() WHERE name = $1`, t.Name); err != nil {
			return Token{}, err
		}
	}
	return t, nil
}

// Tokens lists all tokens by name.
func (s *Store) Tokens(ctx context.Context) ([]Token, error) {
	rows, err := s.db.Query(ctx, `SELECT name, role, created_at, last_used_at FROM api_tokens ORDER BY name`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Token])
}

// RevokeToken deletes a token. Requests with it fail from then on.
func (s *Store) RevokeToken(ctx context.Context, name string) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM api_tokens WHERE name = $1`, name)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}
