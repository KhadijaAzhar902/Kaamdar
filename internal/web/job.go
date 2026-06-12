package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"kaamdar/internal/job"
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
	waitsFor, neededBy, err := s.Store.Links(r.Context(), id)
	if err != nil {
		s.fail(w, err)
		return
	}
	signals, err := s.Store.Signals(r.Context(), id)
	if err != nil {
		s.fail(w, err)
		return
	}
	s.render(w, "job.html", map[string]any{"Title": fmt.Sprintf("Job %d", id), "Job": j, "Events": events, "Steps": steps,
		"WaitsFor": waitsFor, "NeededBy": neededBy, "Signals": signals})
}

// signal sends a signal from the form on the job page, for approvals by a person.
func (s *Server) signal(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	_, err = s.Store.Signal(r.Context(), id, r.PostFormValue("name"), json.RawMessage(r.PostFormValue("payload")))
	switch {
	case errors.Is(err, store.ErrNotFound):
		http.NotFound(w, r)
	case errors.Is(err, store.ErrState), errors.Is(err, job.ErrInvalid):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case err != nil:
		s.fail(w, err)
	default:
		http.Redirect(w, r, fmt.Sprintf("/jobs/%d", id), http.StatusSeeOther)
	}
}

// change applies an action to a job and shows the job again.
func (s *Server) change(apply func(*store.Store, context.Context, int64) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		switch err := apply(s.Store, r.Context(), id); {
		case errors.Is(err, store.ErrNotFound):
			http.NotFound(w, r)
		case errors.Is(err, store.ErrState):
			http.Error(w, "The job has changed in the meantime. Go back and reload.", http.StatusConflict)
		case err != nil:
			s.fail(w, err)
		default:
			http.Redirect(w, r, fmt.Sprintf("/jobs/%d", id), http.StatusSeeOther)
		}
	}
}
