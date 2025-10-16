package cron

import "testing"

func TestParseRejects(t *testing.T) {
	for _, expression := range []string{"", "* * * *", "60 * * * *", "* 24 * * *", "* * 0 * *",
		"* * * 13 *", "* * * * 7", "5-1 * * * *", "*/0 * * * *", "a * * * *"} {
		if _, err := Parse(expression); err == nil {
			t.Errorf("%q was accepted", expression)
		}
	}
}

func TestParseFields(t *testing.T) {
	s, err := Parse("*/15 9-11,18 * * *")
	if err != nil {
		t.Fatal(err)
	}
	if want := uint64(1<<0 | 1<<15 | 1<<30 | 1<<45); s.minute != want {
		t.Errorf("minutes = %b", s.minute)
	}
	if want := uint64(1<<9 | 1<<10 | 1<<11 | 1<<18); s.hour != want {
		t.Errorf("hours = %b", s.hour)
	}
}
