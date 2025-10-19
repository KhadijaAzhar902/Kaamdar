package store

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"kaamdar/internal/job"
)

func TestSchedules(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	for _, expression := range []string{"0 9 * * *", "0 10 * * *"} { // the second replaces the first
		if _, err := s.PutSchedule(ctx, Schedule{Name: "morning", Cron: expression, Zone: "Asia/Karachi", Kind: "report"}); err != nil {
			t.Fatal(err)
		}
	}
	all, err := s.Schedules(ctx)
	if err != nil || len(all) != 1 {
		t.Fatalf("%v, %v", all, err)
	}
	if got := all[0]; got.Cron != "0 10 * * *" || got.NextAt.UTC().Hour() != 5 || time.Until(got.NextAt) > 24*time.Hour {
		t.Errorf("got %+v", got)
	}
	if err := s.DeleteSchedule(ctx, "morning"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteSchedule(ctx, "morning"); !errors.Is(err, ErrNotFound) {
		t.Errorf("delete twice: %v", err)
	}
}

func TestPutScheduleRejects(t *testing.T) {
	s := newStore(t)
	ok := Schedule{Name: "a", Cron: "* * * * *", Kind: "k"}
	for name, change := range map[string]func(*Schedule){
		"bad name": func(s *Schedule) { s.Name = "A B" },
		"bad cron": func(s *Schedule) { s.Cron = "daily" },
		"bad zone": func(s *Schedule) { s.Zone = "Mars/Olympus" },
		"bad kind": func(s *Schedule) { s.Kind = "" },
		"never":    func(s *Schedule) { s.Cron = "0 0 30 2 *" },
	} {
		sc := ok
		change(&sc)
		if _, err := s.PutSchedule(context.Background(), sc); !errors.Is(err, job.ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// due moves the next run of every schedule into the past.
func due(t *testing.T, s *Store) {
	t.Helper()
	if _, err := s.db.Exec(context.Background(), `UPDATE schedules SET next_at = now() - interval '3 days'`); err != nil {
		t.Fatal(err)
	}
}

func TestADueScheduleFiresOnce(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	if _, err := s.PutSchedule(ctx, Schedule{Name: "hourly", Cron: "0 * * * *", Kind: "report"}); err != nil {
		t.Fatal(err)
	}
	if n, err := s.FireDue(ctx); n != 0 || err != nil {
		t.Fatalf("too early: %d, %v", n, err)
	}
	due(t, s)
	var wg sync.WaitGroup
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.FireDue(ctx); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	jobs, err := s.List(ctx, Filter{Kind: "report"})
	if err != nil || len(jobs) != 1 {
		t.Fatalf("%d jobs, %v", len(jobs), err)
	}
	all, _ := s.Schedules(ctx)
	if all[0].LastAt == nil || !all[0].NextAt.After(time.Now()) {
		t.Errorf("got %+v", all[0])
	}
}
