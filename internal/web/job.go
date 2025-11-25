package web

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"kaamdar/internal/store"
)

func (s *Server) job(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	j, err := s.Store.Get(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	events, err := s.Store.Events(r.Context(), id)
	if err != nil {
		s.fail(w, err)
		return
	}
	steps, err := s.Store.Steps(r.Context(), id)
	if err != nil {
		s.fail(w, err)
		return
	}
	s.render(w, "job.html", map[string]any{"Title": fmt.Sprintf("Job %d", id), "Job": j, "Events": events, "Steps": steps})
}
