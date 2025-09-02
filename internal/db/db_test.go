package db

import (
	"context"
	"testing"
)

func TestOpenRejectsABadAddress(t *testing.T) {
	if _, err := Open(context.Background(), "not a url"); err == nil {
		t.Fatal("want an error")
	}
}
