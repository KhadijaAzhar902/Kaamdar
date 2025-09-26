package db

import (
	"context"
	"errors"
	"testing"

	"kaamdar/internal/testdb"
)

func TestMigrateAnEmptyDatabase(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	if _, err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM jobs").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Errorf("count = %d", count)
	}
}

func TestCheckWantsAMigratedDatabase(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	if err := Check(ctx, pool); !errors.Is(err, ErrOutdated) {
		t.Errorf("empty database: %v", err)
	}
	if _, err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := Check(ctx, pool); err != nil {
		t.Errorf("migrated database: %v", err)
	}
}
