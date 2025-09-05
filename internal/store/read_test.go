package store

import (
	"context"
	"errors"
	"testing"

	"kaamdar/internal/job"
)

func TestGet(t *testing.T) {
	s := newStore(t)
	added := enqueue(t, s, job.New{})
	got, err := s.Get(context.Background(), added.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != added.ID || got.Kind != "test" {
		t.Errorf("got %+v", got)
	}
	if _, err := s.Get(context.Background(), added.ID+1); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}
