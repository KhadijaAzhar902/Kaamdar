package cron

import (
	"testing"
	"time"
)

func TestNext(t *testing.T) {
	// 1 January 2000 was a Saturday
	from := time.Date(2000, 1, 1, 10, 7, 30, 0, time.UTC)
	tests := map[string]string{
		"* * * * *":    "2000-01-01 10:08",
		"0 * * * *":    "2000-01-01 11:00",
		"30 9 * * *":   "2000-01-02 09:30",
		"0 9 * * 1-5":  "2000-01-03 09:00",
		"0 0 15 * *":   "2000-01-15 00:00",
		"0 0 29 2 *":   "2000-02-29 00:00",
		"0 0 13 * 5":   "2000-01-07 00:00", // a Friday or the 13th
		"15 14 1 12 *": "2000-12-01 14:15",
	}
	for expression, want := range tests {
		s, err := Parse(expression)
		if err != nil {
			t.Fatal(err)
		}
		if got := s.Next(from).Format("2006-01-02 15:04"); got != want {
			t.Errorf("%q: %s, want %s", expression, got, want)
		}
	}
}

func TestNextUsesTheZoneOfTheGivenTime(t *testing.T) {
	karachi := time.FixedZone("PKT", 5*60*60)
	s, _ := Parse("0 9 * * *")
	got := s.Next(time.Date(2000, 1, 1, 10, 0, 0, 0, karachi))
	if got.UTC().Hour() != 4 || got.Day() != 2 {
		t.Errorf("got %v", got)
	}
}

func TestADateThatNeverComes(t *testing.T) {
	s, _ := Parse("0 0 30 2 *")
	if got := s.Next(time.Now()); !got.IsZero() {
		t.Errorf("got %v", got)
	}
}
