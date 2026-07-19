package worker

import (
	"cmp"
	"fmt"
	"io"
	"net/http"
	"slices"
	"sync"
	"time"
)

// Outcomes of one attempt, as the metrics name them.
const (
	outcomeDone     = "done"
	outcomeRetry    = "retry"
	outcomeFailed   = "failed"
	outcomeSleep    = "sleep"
	outcomeReleased = "released"
	outcomeLost     = "lost"
)

// durationBuckets are the upper bounds, in seconds, of the histograms.
var durationBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60, 300, 900}

type histogram struct {
	counts []uint64 // one per bucket, not cumulative
	sum    float64
	total  uint64
}

func (h *histogram) observe(seconds float64) {
	if h.counts == nil {
		h.counts = make([]uint64, len(durationBuckets))
	}
	if i, _ := slices.BinarySearch(durationBuckets, seconds); i < len(durationBuckets) {
		h.counts[i]++
	}
	h.sum += seconds
	h.total++
}

func (h *histogram) write(out io.Writer, name, labels string) {
	var running uint64
	for i, bound := range durationBuckets {
		if h.counts != nil {
			running += h.counts[i]
		}
		fmt.Fprintf(out, "%s_bucket{%s,le=\"%g\"} %d\n", name, labels, bound, running)
	}
	fmt.Fprintf(out, "%s_bucket{%s,le=\"+Inf\"} %d\n", name, labels, h.total)
	fmt.Fprintf(out, "%s_sum{%s} %g\n", name, labels, h.sum)
	fmt.Fprintf(out, "%s_count{%s} %d\n", name, labels, h.total)
}

// Metrics counts what one worker process did. The numbers live in memory and
// start from zero with the process, as Prometheus expects of counters. The
// zero value is ready to use.
type Metrics struct {
	mu       sync.Mutex
	outcomes map[[2]string]uint64 // kind and outcome
	duration map[string]*histogram
	lag      map[string]*histogram // from due to claimed, by queue
	running  int
}

func (m *Metrics) started(queue string, lag time.Duration) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.lag == nil {
		m.lag = map[string]*histogram{}
	}
	h := m.lag[queue]
	if h == nil {
		h = &histogram{}
		m.lag[queue] = h
	}
	h.observe(max(lag, 0).Seconds())
	m.running++
}

func (m *Metrics) finished(kind, outcome string, took time.Duration) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.outcomes == nil {
		m.outcomes = map[[2]string]uint64{}
		m.duration = map[string]*histogram{}
	}
	m.outcomes[[2]string{kind, outcome}]++
	h := m.duration[kind]
	if h == nil {
		h = &histogram{}
		m.duration[kind] = h
	}
	h.observe(took.Seconds())
	m.running--
}

// Count returns how many attempts of kind ended with outcome.
func (m *Metrics) Count(kind, outcome string) uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.outcomes[[2]string{kind, outcome}]
}

// WriteText writes the numbers in the text format that Prometheus reads.
func (m *Metrics) WriteText(out io.Writer) {
	m.mu.Lock()
	defer m.mu.Unlock()
	keys := make([][2]string, 0, len(m.outcomes))
	for k := range m.outcomes {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b [2]string) int {
		if a[0] != b[0] {
			return cmp.Compare(a[0], b[0])
		}
		return cmp.Compare(a[1], b[1])
	})
	fmt.Fprint(out, "# HELP kaamdar_worker_attempts_total Attempts this worker finished, by kind and outcome.\n# TYPE kaamdar_worker_attempts_total counter\n")
	for _, k := range keys {
		fmt.Fprintf(out, "kaamdar_worker_attempts_total{kind=%q,outcome=%q} %d\n", k[0], k[1], m.outcomes[k])
	}
	fmt.Fprint(out, "# HELP kaamdar_worker_attempt_seconds How long attempts took, by kind.\n# TYPE kaamdar_worker_attempt_seconds histogram\n")
	for _, kind := range sorted(m.duration) {
		m.duration[kind].write(out, "kaamdar_worker_attempt_seconds", fmt.Sprintf("kind=%q", kind))
	}
	fmt.Fprint(out, "# HELP kaamdar_worker_lag_seconds Time from a job being due to this worker claiming it, by queue.\n# TYPE kaamdar_worker_lag_seconds histogram\n")
	for _, queue := range sorted(m.lag) {
		m.lag[queue].write(out, "kaamdar_worker_lag_seconds", fmt.Sprintf("queue=%q", queue))
	}
	fmt.Fprintf(out, "# HELP kaamdar_worker_running Attempts running in this worker now.\n# TYPE kaamdar_worker_running gauge\nkaamdar_worker_running %d\n", m.running)
}

// ServeHTTP answers a Prometheus scrape.
func (m *Metrics) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	m.WriteText(w)
}

func sorted(m map[string]*histogram) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
