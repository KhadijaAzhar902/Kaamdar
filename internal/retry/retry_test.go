package retry

import (
	"testing"
	"time"
)

func TestDelayDoublesUpToTheMaximum(t *testing.T) {
	p := Policy{Base: time.Second, Max: 10 * time.Second}
	for attempt, full := range map[int]time.Duration{1: 1, 2: 2, 3: 4, 4: 8, 5: 10, 500: 10} {
		full *= time.Second
		for range 100 {
			if got := p.Delay(attempt); got > full || got < full*4/5 {
				t.Fatalf("attempt %d: %v, want between %v and %v", attempt, got, full*4/5, full)
			}
		}
	}
}

func TestTheZeroPolicyUsesTheDefault(t *testing.T) {
	if got := (Policy{}).Delay(1); got <= 0 || got > Default.Base {
		t.Errorf("delay = %v", got)
	}
}
