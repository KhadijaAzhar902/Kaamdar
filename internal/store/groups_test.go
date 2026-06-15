package store

import (
	"context"
	"sync"
	"testing"

	"kaamdar/internal/job"
)

func TestOneGroupCannotTakeEveryWorker(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	if err := s.LimitPerGroup(ctx, job.DefaultQueue, 1); err != nil {
		t.Fatal(err)
	}
	big1 := enqueue(t, s, job.New{Group: "big"})
	enqueue(t, s, job.New{Group: "big"})
	small := enqueue(t, s, job.New{Group: "small"})
	free := enqueue(t, s, job.New{})
	var order []int64
	for {
		j, ok := claim(t, s)
		if !ok {
			break
		}
		order = append(order, j.ID)
	}
	if len(order) != 3 || order[0] != big1.ID || order[1] != small.ID || order[2] != free.ID {
		t.Fatalf("claimed %v", order)
	}
	got := get(t, s, big1.ID)
	if err := s.Complete(ctx, got); err != nil {
		t.Fatal(err)
	}
	if _, ok := claim(t, s); !ok {
		t.Error("the second job of the group did not start after the first")
	}
	stats, _ := s.Stats(ctx)
	if stats[0].MaxPerGroup != 1 {
		t.Errorf("%+v", stats[0])
	}
}

func TestTheGroupLimitHoldsUnderConcurrentClaims(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	if err := s.LimitPerGroup(ctx, job.DefaultQueue, 2); err != nil {
		t.Fatal(err)
	}
	for range 30 {
		enqueue(t, s, job.New{Group: "only"})
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 5 {
				if _, _, err := s.Claim(ctx, anyKind); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	wg.Wait()
	if n := count(t, s, job.Running); n != 2 {
		t.Errorf("%d running, the limit is 2", n)
	}
}
