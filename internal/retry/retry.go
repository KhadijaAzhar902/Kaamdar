// Package retry decides how long to wait before the next attempt.
package retry

import (
	"math/rand/v2"
	"time"
)

// Policy is an exponential backoff: each wait is twice the one before.
type Policy struct {
	Base time.Duration // wait after the first failure
	Max  time.Duration // longest wait
}

// Default waits 2s, 4s, 8s and so on, up to an hour.
var Default = Policy{Base: 2 * time.Second, Max: time.Hour}

// Delay returns the wait after the given failed attempt, counted from 1. A
// random part of up to 20% keeps jobs that failed together from returning together.
func (p Policy) Delay(attempt int) time.Duration {
	if p.Base <= 0 {
		p.Base = Default.Base
	}
	if p.Max <= 0 {
		p.Max = Default.Max
	}
	wait := p.Base
	for i := 1; i < attempt && wait < p.Max; i++ {
		wait *= 2
	}
	wait = min(wait, p.Max)
	return wait - time.Duration(rand.Int64N(int64(wait)/5+1))
}
