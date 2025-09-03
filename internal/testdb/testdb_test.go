package testdb

import (
	"context"
	"testing"
)

func TestMain(m *testing.M) { Main(m) }

func TestEverySchemaIsSeparate(t *testing.T) {
	ctx := context.Background()
	first, second := New(t), New(t)
	if _, err := first.Exec(ctx, "CREATE TABLE only_here (id int)"); err != nil {
		t.Fatal(err)
	}
	var found *string
	if err := second.QueryRow(ctx, "SELECT to_regclass('only_here')::text").Scan(&found); err != nil {
		t.Fatal(err)
	}
	if found != nil {
		t.Errorf("the second schema can see %s", *found)
	}
}
