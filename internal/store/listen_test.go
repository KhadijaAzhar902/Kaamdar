package store

import (
	"context"
	"testing"
	"time"

	"kaamdar/internal/job"
)

func TestListenHearsAboutNewJobs(t *testing.T) {
	s := newStore(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	heard := make(chan string, 100)
	done := make(chan error)
	go func() { done <- s.Listen(ctx, func(q string) { heard <- q }) }()

	if q := <-heard; q != "" {
		t.Fatalf("ready signal = %q", q)
	}
	enqueue(t, s, job.New{Queue: "listen-test"})
	// Other tests share the channel, so wait for our own queue
	for {
		select {
		case q := <-heard:
			if q == "listen-test" {
				cancel()
				<-done
				return
			}
		case <-ctx.Done():
			t.Fatal("no notification")
		}
	}
}
