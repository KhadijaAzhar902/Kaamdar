package worker

import (
	"context"
	"slices"
	"testing"

	"kaamdar/internal/job"
)

func nothing(context.Context, job.Job) error { return nil }

func TestRegistry(t *testing.T) {
	var r Registry
	r.Handle("b", nothing)
	r.Handle("a", nothing)
	if _, ok := r.Lookup("a"); !ok {
		t.Error("a was not found")
	}
	if _, ok := r.Lookup("c"); ok {
		t.Error("c was found")
	}
	if !slices.Equal(r.Kinds(), []string{"a", "b"}) {
		t.Errorf("kinds = %v", r.Kinds())
	}
}

func TestHandlePanics(t *testing.T) {
	for name, kind := range map[string]string{"repeated": "a", "invalid": "Not Valid"} {
		t.Run(name, func(t *testing.T) {
			var r Registry
			r.Handle("a", nothing)
			defer func() {
				if recover() == nil {
					t.Error("want a panic")
				}
			}()
			r.Handle(kind, nothing)
		})
	}
}
