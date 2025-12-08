package web

import (
	"fmt"
	"io"
	"net/http"

	"kaamdar/internal/job"
)

// metrics writes the queue numbers in the text format that Prometheus reads.
func (s *Server) metrics(w http.ResponseWriter, r *http.Request) {
	queues, err := s.Store.Stats(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	_, _ = io.WriteString(w, "# HELP kaamdar_jobs Jobs in the database by queue and state.\n# TYPE kaamdar_jobs gauge\n")
	for _, q := range queues {
		for _, state := range job.States {
			fmt.Fprintf(w, "kaamdar_jobs{queue=%q,state=%q} %d\n", q.Queue, state, q.Counts[state])
		}
	}
	_, _ = io.WriteString(w, "# HELP kaamdar_oldest_waiting_seconds Age of the oldest job that is due.\n# TYPE kaamdar_oldest_waiting_seconds gauge\n")
	for _, q := range queues {
		fmt.Fprintf(w, "kaamdar_oldest_waiting_seconds{queue=%q} %g\n", q.Queue, q.Oldest.Seconds())
	}
}
