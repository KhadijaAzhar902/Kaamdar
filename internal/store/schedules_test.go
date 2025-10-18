package store

import (
	"context"
	"errors"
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
