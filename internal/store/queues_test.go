package store

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"kaamdar/internal/job"
)

func TestAPausedQueueKeepsItsJobs(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	added := enqueue(t, s, job.New{})
	if err := s.Pause(ctx, job.DefaultQueue); err != nil {
		t.Fatal(err)
	}
	if j, ok := claim(t, s); ok {
		t.Fatalf("claimed %d from a paused queue", j.ID)
	}
	if err := s.Resume(ctx, job.DefaultQueue); err != nil {
		t.Fatal(err)
	}
	if j, ok := claim(t, s); !ok || j.ID != added.ID {
		t.Errorf("after resume: %v %v", j.ID, ok)
	}
	if err := s.Pause(ctx, "No Such"); !errors.Is(err, job.ErrInvalid) {
		t.Errorf("bad name: %v", err)
	}
}

func TestAQueueLimitHoldsForAllWorkers(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	for range 20 {
		enqueue(t, s, job.New{})
	}
	if err := s.Limit(ctx, job.DefaultQueue, 3); err != nil {
		t.Fatal(err)
	}
	var (
		wg      sync.WaitGroup
		claimed atomic.Int32
	)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, ok, err := s.Claim(ctx, anyKind)
			if err != nil {
				t.Error(err)
			}
			if ok {
				claimed.Add(1)
			}
		}()
	}
	wg.Wait()
	if claimed.Load() != 3 {
		t.Errorf("%d jobs are running, the limit is 3", claimed.Load())
	}
	if err := s.Limit(ctx, job.DefaultQueue, 0); err != nil {
		t.Fatal(err)
	}
	if _, ok := claim(t, s); !ok {
		t.Error("nothing claimed after the limit was removed")
	}
}

func TestAPacedQueueWaitsBetweenStarts(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	enqueue(t, s, job.New{})
	enqueue(t, s, job.New{})
	if err := s.Pace(ctx, job.DefaultQueue, 500*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if _, ok := claim(t, s); !ok {
		t.Fatal("the first start")
	}
	if _, ok := claim(t, s); ok {
		t.Error("the second start came too early")
	}
	time.Sleep(600 * time.Millisecond)
	if _, ok := claim(t, s); !ok {
		t.Error("the second start never came")
	}
}
