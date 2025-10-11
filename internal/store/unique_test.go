package store

import (
	"context"
	"errors"
	"sync"
	"testing"

	"kaamdar/internal/job"
)

func TestAUniqueKeyAddsOneJob(t *testing.T) {
	s := newStore(t)
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		ids   = map[int64]bool{}
		added int
	)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			j, err := s.Enqueue(context.Background(), job.New{Kind: "pay", UniqueKey: "order-42"})
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				added++
			case !errors.Is(err, ErrDuplicate):
				t.Error(err)
			}
			ids[j.ID] = true
		}()
	}
	wg.Wait()
	if added != 1 || len(ids) != 1 {
		t.Errorf("added %d jobs, saw %v", added, ids)
	}
}

func TestTheSameKeyInAnotherQueueIsAnotherJob(t *testing.T) {
	s := newStore(t)
	enqueue(t, s, job.New{UniqueKey: "k"})
	enqueue(t, s, job.New{UniqueKey: "k", Queue: "other"})
	enqueue(t, s, job.New{})
	enqueue(t, s, job.New{}) // no key never collides
}
