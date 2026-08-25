package db

import (
	"context"
	"testing"

	"kaamdar/internal/testdb"
)

func TestOpenForSizesThePool(t *testing.T) {
	url := testdb.URL(t)
	ctx := context.Background()
	pool, err := OpenFor(ctx, url, 50)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if n := pool.Config().MaxConns; n != 50 {
		t.Errorf("%d connections", n)
	}
	small, err := OpenFor(ctx, url+"&pool_max_conns=3", 50)
	if err != nil {
		t.Fatal(err)
	}
	defer small.Close()
	if n := small.Config().MaxConns; n != 3 {
		t.Errorf("the address asked for 3, got %d", n)
	}
}

func TestOpenRejectsABadAddress(t *testing.T) {
	if _, err := Open(context.Background(), "not a url"); err == nil {
		t.Fatal("want an error")
	}
}
