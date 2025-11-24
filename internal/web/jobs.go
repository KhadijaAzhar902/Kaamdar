package web

import (
	"net/http"
	"net/url"
	"strconv"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

const pageSize = 50

// filterFrom reads which jobs a request asks for.
func filterFrom(q url.Values) store.Filter {
	f := store.Filter{State: job.State(q.Get("state")), Queue: q.Get("queue"), Kind: q.Get("kind"), Limit: pageSize}
	f.Before, _ = strconv.ParseInt(q.Get("before"), 10, 64)
	return f
}

func (s *Server) jobs(w http.ResponseWriter, r *http.Request) {
	filter := filterFrom(r.URL.Query())
	jobs, err := s.Store.List(r.Context(), filter)
	if err != nil {
		s.fail(w, err)
		return
	}
	older := ""
	if len(jobs) == filter.Limit {
		q := r.URL.Query()
		q.Set("before", strconv.FormatInt(jobs[len(jobs)-1].ID, 10))
		older = "/jobs?" + q.Encode()
	}
	s.render(w, "jobs.html", map[string]any{"Title": "Jobs", "Jobs": jobs, "Filter": filter, "States": job.States, "Older": older})
}
