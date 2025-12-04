package web

import (
	"errors"
	"net/http"

	"kaamdar/internal/store"
)

func (s *Server) schedules(w http.ResponseWriter, r *http.Request) {
	all, err := s.Store.Schedules(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	s.render(w, "schedules.html", map[string]any{"Title": "Schedules", "Schedules": all})
}

func (s *Server) runSchedule(w http.ResponseWriter, r *http.Request) {
	switch err := s.Store.FireNow(r.Context(), r.PathValue("name")); {
	case errors.Is(err, store.ErrNotFound):
		http.NotFound(w, r)
	case err != nil:
		s.fail(w, err)
	default:
		http.Redirect(w, r, "/schedules", http.StatusSeeOther)
	}
}
