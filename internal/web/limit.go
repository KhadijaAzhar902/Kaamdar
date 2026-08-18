package web

import (
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Wrong passwords and tokens allowed from one address per window, and the window.
const (
	allowedFailures = 20
	failureWindow   = time.Minute
	rememberedPeers = 10000
)

// failures counts wrong passwords and tokens by address. An address that
// guessed wrong too often is refused until its window ends, right or wrong,
// so that guessing stays slow.
type failures struct {
	mu   sync.Mutex
	seen map[string]*window
	now  func() time.Time
}

type window struct {
	start time.Time
	n     int
}

func newFailures() *failures {
	return &failures{seen: map[string]*window{}, now: time.Now}
}

// peer is the address a request came from, without its port.
func peer(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// wait reports how long the address must wait, or 0.
func (f *failures) wait(addr string) time.Duration {
	f.mu.Lock()
	defer f.mu.Unlock()
	w := f.seen[addr]
	if w == nil {
		return 0
	}
	left := w.start.Add(failureWindow).Sub(f.now())
	if left <= 0 {
		delete(f.seen, addr)
		return 0
	}
	if w.n < allowedFailures {
		return 0
	}
	return left
}

// fail counts one wrong guess.
func (f *failures) fail(addr string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := f.now()
	w := f.seen[addr]
	if w == nil || now.Sub(w.start) >= failureWindow {
		if len(f.seen) >= rememberedPeers {
			f.forget(now)
		}
		w = &window{start: now}
		f.seen[addr] = w
	}
	w.n++
}

// forget drops ended windows, and if that is not enough, all of them: losing
// count is better than growing without end.
func (f *failures) forget(now time.Time) {
	for addr, w := range f.seen {
		if now.Sub(w.start) >= failureWindow {
			delete(f.seen, addr)
		}
	}
	if len(f.seen) >= rememberedPeers {
		clear(f.seen)
	}
}

// refuse writes the answer for an address that must wait.
func refuse(w http.ResponseWriter, wait time.Duration, api bool) {
	w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
	const message = "too many wrong passwords or tokens from this address; try again later"
	if api {
		apiError(w, http.StatusTooManyRequests, message)
		return
	}
	http.Error(w, message, http.StatusTooManyRequests)
}
