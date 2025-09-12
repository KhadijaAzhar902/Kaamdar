package demo

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"kaamdar/internal/job"
	"kaamdar/internal/worker"
)

func TestGreetNeedsAName(t *testing.T) {
	var r worker.Registry
	Register(&r, slog.New(slog.NewTextHandler(io.Discard, nil)))
	greet, ok := r.Lookup("greet")
	if !ok {
		t.Fatal("greet is missing")
	}
	if err := greet(context.Background(), job.Job{Payload: []byte(`{"name":"Usman"}`)}); err != nil {
		t.Error(err)
	}
	if err := greet(context.Background(), job.Job{Payload: []byte(`{}`)}); err == nil {
		t.Error("want an error without a name")
	}
}
