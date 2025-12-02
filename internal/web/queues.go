package web

import (
	"context"
	"errors"
	"net/http"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

func (s *Server) queue(apply func(*store.Store, context.Context, string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch err := apply(s.Store, r.Context(), r.PathValue("name")); {
		case errors.Is(err, job.ErrInvalid):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case err != nil:
			s.fail(w, err)
		default:
			http.Redirect(w, r, "/", http.StatusSeeOther)
		}
	}
}
