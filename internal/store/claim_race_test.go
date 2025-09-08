package store

import (
	"context"
	"sync"
	"testing"

	"kaamdar/internal/job"
)

func TestWorkersNeverClaimTheSameJob(t *testing.T) {
	s := newStore(t)
	const jobs, workers = 60, 8
	for range jobs {
		enqueue(t, s, job.New{})
	}
	var (
		mu    sync.Mutex
		taken = map[int64]int{}
		wg    sync.WaitGroup
	)
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				j, ok, err := s.Claim(context.Background(), defaultQueues)
				if err != nil {
					t.Error(err)
					return
				}
				if !ok {
					return
				}
				mu.Lock()
				taken[j.ID]++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if len(taken) != jobs {
		t.Errorf("claimed %d jobs, want %d", len(taken), jobs)
	}
	for id, times := range taken {
		if times != 1 {
			t.Errorf("job %d was claimed %d times", id, times)
		}
	}
}
