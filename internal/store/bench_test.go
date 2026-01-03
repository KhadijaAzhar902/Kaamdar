package store

import (
	"context"
	"fmt"
	"testing"

	"kaamdar/internal/job"
)

// go test -run '^$' -bench . ./internal/store

func BenchmarkEnqueue(b *testing.B) {
	ctx := context.Background()
	s := newStore(b)
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if _, err := s.Enqueue(ctx, job.New{Kind: "greet"}); err != nil {
				b.Error(err)
				return
			}
		}
	})
}

// BenchmarkClaimAndComplete measures the work of one job apart from its
// handler, with different numbers of jobs waiting behind it.
func BenchmarkClaimAndComplete(b *testing.B) {
	for _, backlog := range []int{1000, 100000} {
		b.Run(fmt.Sprintf("backlog=%d", backlog), func(b *testing.B) {
			ctx := context.Background()
			s := newStore(b)
			_, err := s.db.Exec(ctx, `
				INSERT INTO jobs (queue, kind, payload, max_attempts)
				SELECT 'default', 'greet', '{}', 5 FROM generate_series(1, $1::int) g`, backlog+b.N)
			if err != nil {
				b.Fatal(err)
			}
			if _, err := s.db.Exec(ctx, "ANALYZE jobs"); err != nil {
				b.Fatal(err)
			}
			b.ResetTimer()
			for range b.N {
				j, ok, err := s.Claim(ctx, ClaimOptions{Queues: []string{"default"}, Worker: "bench"})
				if err != nil || !ok {
					b.Fatal(ok, err)
				}
				if err := s.Complete(ctx, j); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
