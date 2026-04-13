package store

import (
	"context"
	"testing"
	"time"

	"kaamdar/internal/job"
)

func TestStats(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	enqueue(t, s, job.New{})
	enqueue(t, s, job.New{})
	claim(t, s)
	enqueue(t, s, job.New{Queue: "mail", RunAt: time.Now().Add(time.Hour)})
	if _, err := s.db.Exec(ctx, `UPDATE jobs SET run_at = now() - interval '1 minute' WHERE state = 'ready' AND queue = 'default'`); err != nil {
		t.Fatal(err)
	}
	stats, err := s.Stats(ctx)
	if err != nil || len(stats) != 2 {
		t.Fatalf("%+v, %v", stats, err)
	}
	def, mail := stats[0], stats[1]
	if def.Counts[job.Ready] != 1 || def.Counts[job.Running] != 1 || def.Oldest < 30*time.Second {
		t.Errorf("default: %+v", def)
	}
	if mail.Queue != "mail" || mail.Oldest != 0 {
		t.Errorf("mail: %+v", mail)
	}
}

func TestStatsSayWhichQueueIsPaused(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	enqueue(t, s, job.New{Queue: "a"})
	enqueue(t, s, job.New{Queue: "b"})
	if err := s.Pause(ctx, "b"); err != nil {
		t.Fatal(err)
	}
	stats, err := s.Stats(ctx)
	if err != nil || stats[0].Paused || !stats[1].Paused {
		t.Errorf("%+v, %v", stats, err)
	}
}

func TestStatsShowSettingsAndQueuesWithoutJobs(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	enqueue(t, s, job.New{Queue: "b"})
	if err := s.Limit(ctx, "a", 3); err != nil {
		t.Fatal(err)
	}
	if err := s.Pace(ctx, "b", time.Second); err != nil {
		t.Fatal(err)
	}
	stats, err := s.Stats(ctx)
	if err != nil || len(stats) != 2 {
		t.Fatal(stats, err)
	}
	if stats[0].Queue != "a" || stats[0].MaxRunning != 3 || stats[1].Interval != time.Second || stats[1].Counts[job.Ready] != 1 {
		t.Errorf("%+v", stats)
	}
}
