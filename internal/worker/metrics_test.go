package worker

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"kaamdar/internal/job"
)

func TestMetricsCountAttempts(t *testing.T) {
	w, s := newWorker(t)
	w.Metrics = &Metrics{}
	w.Registry.Handle("ok", func(context.Context, job.Job) error { return nil })
	w.Registry.Handle("bad", func(context.Context, job.Job) error { return errors.New("no") })
	add(t, s, job.New{Kind: "ok"})
	add(t, s, job.New{Kind: "ok", Queue: "mail"})
	add(t, s, job.New{Kind: "bad", MaxAttempts: 1})
	w.Queues = []string{"default", "mail"}
	for range 3 {
		runOne(t, w)
	}
	if n := w.Metrics.Count("ok", "done"); n != 2 {
		t.Errorf("%d done", n)
	}
	if n := w.Metrics.Count("bad", "failed"); n != 1 {
		t.Errorf("%d failed", n)
	}
	rec := httptest.NewRecorder()
	w.Metrics.ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	body := rec.Body.String()
	for _, want := range []string{
		`kaamdar_worker_attempts_total{kind="bad",outcome="failed"} 1`,
		`kaamdar_worker_attempts_total{kind="ok",outcome="done"} 2`,
		`kaamdar_worker_attempt_seconds_bucket{kind="ok",le="+Inf"} 2`,
		`kaamdar_worker_attempt_seconds_count{kind="bad"} 1`,
		`kaamdar_worker_lag_seconds_count{queue="mail"} 1`,
		"kaamdar_worker_running 0",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s in\n%s", want, body)
		}
	}
}

func TestHistogramBuckets(t *testing.T) {
	var h histogram
	for _, v := range []float64{0.001, 0.01, 0.3, 2000} {
		h.observe(v)
	}
	var out strings.Builder
	h.write(&out, "x", `k="v"`)
	for _, want := range []string{`x_bucket{k="v",le="0.005"} 1`, `x_bucket{k="v",le="0.01"} 2`, `x_bucket{k="v",le="0.5"} 3`,
		`x_bucket{k="v",le="900"} 3`, `x_bucket{k="v",le="+Inf"} 4`, `x_count{k="v"} 4`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %s in\n%s", want, out.String())
		}
	}
}
