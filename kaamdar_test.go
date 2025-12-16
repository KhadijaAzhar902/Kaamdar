package kaamdar_test

import (
	"context"
	"errors"
	"testing"

	"kaamdar"
	"kaamdar/internal/testdb"
)

func TestMain(m *testing.M) { testdb.Main(m) }

// newClient uses only what a program outside this module can use, apart from
// the test database.
func newClient(t *testing.T) *kaamdar.Client {
	t.Helper()
	ctx := context.Background()
	client, err := kaamdar.Open(ctx, testdb.URL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(client.Close)
	if err := client.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	return client
}

func TestAddAndReadAJob(t *testing.T) {
	ctx := context.Background()
	client := newClient(t)
	added, err := client.Enqueue(ctx, kaamdar.NewJob{Kind: "greet"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := client.Get(ctx, added.ID)
	if err != nil || got.State != kaamdar.Ready {
		t.Errorf("%+v, %v", got, err)
	}
	if _, err := client.Get(ctx, added.ID+1); !errors.Is(err, kaamdar.ErrNotFound) {
		t.Error(err)
	}
}
