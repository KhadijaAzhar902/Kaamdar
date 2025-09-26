package db

import (
	"context"
	"embed"
	"errors"
	"io/fs"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var files embed.FS

// Migrations returns the migrations built into this program.
func Migrations() ([]Migration, error) {
	dir, err := fs.Sub(files, "migrations")
	if err != nil {
		return nil, err
	}
	return ReadMigrations(dir)
}

// ErrOutdated means that the database has not been migrated for this program.
var ErrOutdated = errors.New("the database is not up to date: run kaamdar migrate")

// Check reports ErrOutdated when a migration of this program is missing.
func Check(ctx context.Context, pool *pgxpool.Pool) error {
	migrations, err := Migrations()
	if err != nil {
		return err
	}
	var version int
	err = pool.QueryRow(ctx, "SELECT coalesce(max(version), 0) FROM schema_migrations").Scan(&version)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == undefinedTable {
		return ErrOutdated
	}
	if err != nil {
		return err
	}
	if version < len(migrations) {
		return ErrOutdated
	}
	return nil
}

const undefinedTable = "42P01"

// Migrate brings the database up to date.
func Migrate(ctx context.Context, pool *pgxpool.Pool) (int, error) {
	migrations, err := Migrations()
	if err != nil {
		return 0, err
	}
	return Apply(ctx, pool, migrations)
}
