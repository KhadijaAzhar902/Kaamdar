package db

import (
	"context"
	"testing"
	"testing/fstest"

	"kaamdar/internal/testdb"
)

func TestMain(m *testing.M) { testdb.Main(m) }

func TestReadMigrationsWantsNoGaps(t *testing.T) {
	_, err := ReadMigrations(fstest.MapFS{"0001_a.sql": {}, "0003_c.sql": {}})
	if err == nil {
		t.Fatal("want an error for the missing number 2")
	}
}

func TestApplyRunsEachMigrationOnce(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	migrations, err := ReadMigrations(fstest.MapFS{
		"0001_things.sql": {Data: []byte("CREATE TABLE things (id int)")},
		"0002_names.sql":  {Data: []byte("ALTER TABLE things ADD name text")},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []int{2, 0} {
		applied, err := Apply(ctx, pool, migrations)
		if err != nil {
			t.Fatal(err)
		}
		if applied != want {
			t.Errorf("applied = %d, want %d", applied, want)
		}
	}
}

func TestApplyRollsBackABrokenMigration(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	broken := []Migration{{Version: 1, Name: "0001_broken.sql", SQL: "CREATE TABLE half (id int); SELECT nonsense"}}
	if _, err := Apply(ctx, pool, broken); err == nil {
		t.Fatal("want an error")
	}
	var found *string
	if err := pool.QueryRow(ctx, "SELECT to_regclass('half')::text").Scan(&found); err != nil {
		t.Fatal(err)
	}
	if found != nil {
		t.Error("the table of the broken migration was kept")
	}
}
