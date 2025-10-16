// Package cron reads schedules in the five field form of cron: minute, hour,
// day of month, month and day of week.
package cron

import (
	"fmt"
	"strconv"
	"strings"
)

// Schedule is a parsed cron expression. Each field is a set of bits.
type Schedule struct {
	minute, hour, day, month, weekday uint64
	anyDay, anyWeekday                bool
}

var fields = []struct {
	name     string
	min, max int
}{{"minute", 0, 59}, {"hour", 0, 23}, {"day", 1, 31}, {"month", 1, 12}, {"weekday", 0, 6}}

// Parse reads an expression such as "0 9 * * 1-5", nine o'clock from Monday to
// Friday. A field is *, a number, a range, a list of these, or any of them
// followed by /step.
func Parse(expression string) (Schedule, error) {
	parts := strings.Fields(expression)
	if len(parts) != len(fields) {
		return Schedule{}, fmt.Errorf("cron %q: want 5 fields, got %d", expression, len(parts))
	}
	var bits [5]uint64
	for i, f := range fields {
		set, err := parseField(parts[i], f.min, f.max)
		if err != nil {
			return Schedule{}, fmt.Errorf("cron %q: %s: %w", expression, f.name, err)
		}
		bits[i] = set
	}
	return Schedule{
		minute: bits[0], hour: bits[1], day: bits[2], month: bits[3], weekday: bits[4],
		anyDay: parts[2] == "*", anyWeekday: parts[4] == "*",
	}, nil
}

func parseField(field string, min, max int) (uint64, error) {
	var set uint64
	for _, item := range strings.Split(field, ",") {
		span, step := item, 1
		if before, after, ok := strings.Cut(item, "/"); ok {
			n, err := strconv.Atoi(after)
			if err != nil || n < 1 {
				return 0, fmt.Errorf("bad step %q", after)
			}
			span, step = before, n
		}
		low, high := min, max
		if span != "*" {
			first, last, isRange := strings.Cut(span, "-")
			var err error
			if low, err = strconv.Atoi(first); err != nil {
				return 0, fmt.Errorf("bad number %q", first)
			}
			high = low
			if isRange {
				if high, err = strconv.Atoi(last); err != nil {
					return 0, fmt.Errorf("bad number %q", last)
				}
			}
		}
		if low < min || high > max || low > high {
			return 0, fmt.Errorf("%q is outside %d-%d", span, min, max)
		}
		for v := low; v <= high; v += step {
			set |= 1 << v
		}
	}
	return set, nil
}
