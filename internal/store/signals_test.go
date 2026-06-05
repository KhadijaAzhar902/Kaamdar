package store

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"kaamdar/internal/job"
)

func TestASignalWakesASleepingJob(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	enqueue(t, s, job.New{})
	j, _ := claim(t, s)
	if err := s.Snooze(ctx, j, time.Now().Add(time.Hour), "approved"); err != nil {
		t.Fatal(err)
	}
	if fresh, err := s.Signal(ctx, j.ID, "approved", json.RawMessage(`{"by":"Sana"}`)); !fresh || err != nil {
		t.Fatal(fresh, err)
	}
	if again, err := s.Signal(ctx, j.ID, "approved", json.RawMessage(`{"by":"other"}`)); again || err != nil {
		t.Errorf("a repeat counted: %v %v", again, err)
	}
	if _, ok := claim(t, s); !ok {
		t.Fatal("the job was not woken")
	}
	payload, found, err := s.ReadSignal(ctx, j.ID, "approved")
	if err != nil || !found || string(payload) != `{"by": "Sana"}` {
		t.Errorf("%s %v %v", payload, found, err)
	}
}

func TestASignalThatArrivesWhileTheJobRunsIsNotMissed(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	enqueue(t, s, job.New{})
	j, _ := claim(t, s)
	// The handler looked, found nothing, and is about to sleep: now it arrives
	if _, err := s.Signal(ctx, j.ID, "approved", nil); err != nil {
		t.Fatal(err)
	}
	if err := s.Snooze(ctx, j, time.Now().Add(time.Hour), "approved"); err != nil {
		t.Fatal(err)
	}
	if _, ok := claim(t, s); !ok {
		t.Error("the job sleeps although its signal is there")
	}
}

func TestSignalsThatCannotBeDelivered(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	done := enqueue(t, s, job.New{})
	j, _ := claim(t, s)
	if err := s.Complete(ctx, j); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Signal(ctx, done.ID, "late", nil); !errors.Is(err, ErrState) {
		t.Errorf("to a done job: %v", err)
	}
	if _, err := s.Signal(ctx, 999, "lost", nil); !errors.Is(err, ErrNotFound) {
		t.Errorf("to no job: %v", err)
	}
	if _, err := s.Signal(ctx, done.ID, "Bad Name", nil); !errors.Is(err, job.ErrInvalid) {
		t.Errorf("bad name: %v", err)
	}
}
