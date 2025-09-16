package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"kaamdar/internal/job"
)

func TestHeartbeatExtendsTheLease(t *testing.T) {
	s := newStore(t)
	enqueue(t, s, job.New{})
	running, _ := claim(t, s)
	if err := s.Heartbeat(context.Background(), running, time.Hour); err != nil {
		t.Fatal(err)
	}
	if got := get(t, s, running.ID); time.Until(*got.LeaseUntil) < 50*time.Minute {
		t.Errorf("lease until %v", got.LeaseUntil)
	}
	if err := s.Complete(context.Background(), running); err != nil {
		t.Fatal(err)
	}
	if err := s.Heartbeat(context.Background(), running, time.Hour); !errors.Is(err, ErrLeaseLost) {
		t.Errorf("heartbeat after the end: %v", err)
	}
}
