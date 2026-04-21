package web

import (
	"strings"
	"testing"

	"kaamdar/internal/job"
)

func TestMetrics(t *testing.T) {
	server, s := newServer(t)
	add(t, s, job.New{Kind: "greet", Queue: "mail"})
	code, body := get(t, server.Handler(), "/metrics")
	for _, want := range []string{`kaamdar_jobs{queue="mail",state="ready"} 1`, `kaamdar_oldest_waiting_seconds{queue="mail"}`, "kaamdar_workers 0\n"} {
		if code != 200 || !strings.Contains(body, want) {
			t.Errorf("%d, missing %s in %s", code, want, body)
		}
	}
}
