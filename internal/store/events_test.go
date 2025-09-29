package store

import (
	"context"
	"slices"
	"testing"

	"kaamdar/internal/job"
)

func TestEveryStateChangeIsRecorded(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	enqueue(t, s, job.New{})
	running, _ := claim(t, s)
	if err := s.Heartbeat(ctx, running, DefaultLease); err != nil { // not a change of state
		t.Fatal(err)
	}
	if err := s.Fail(ctx, running, "no network"); err != nil {
		t.Fatal(err)
	}
	events, err := s.Events(ctx, running.ID)
	if err != nil {
		t.Fatal(err)
	}
	var states []job.State
	for _, e := range events {
		states = append(states, e.State)
	}
	if want := []job.State{job.Ready, job.Running, job.Failed}; !slices.Equal(states, want) {
		t.Fatalf("states = %v, want %v", states, want)
	}
	if events[2].Detail != "no network" || events[2].Attempt != 1 {
		t.Errorf("got %+v", events[2])
	}
}
