package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

type apiSchedule struct {
	Name    string          `json:"name"`
	Cron    string          `json:"cron"`
	Zone    string          `json:"zone"`
	Queue   string          `json:"queue"`
	Kind    string          `json:"kind"`
	Payload json.RawMessage `json:"payload"`
	NextAt  time.Time       `json:"next_at"`
	LastAt  *time.Time      `json:"last_at,omitempty"`
}

func (s *Server) apiSchedules(w http.ResponseWriter, r *http.Request) {
	all, err := s.Store.Schedules(r.Context())
	if err != nil {
		s.apiFail(w, err)
		return
	}
	out := struct {
		Schedules []apiSchedule `json:"schedules"`
	}{Schedules: make([]apiSchedule, 0, len(all))}
	for _, sc := range all {
		out.Schedules = append(out.Schedules, apiSchedule(sc))
	}
	writeJSON(w, http.StatusOK, out)
}

// apiPutSchedule creates or replaces the schedule named in the path.
func (s *Server) apiPutSchedule(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Cron    string          `json:"cron"`
		Zone    string          `json:"zone"`
		Queue   string          `json:"queue"`
		Kind    string          `json:"kind"`
		Payload json.RawMessage `json:"payload"`
	}
	if !decode(w, r, &in) {
		return
	}
	sc, err := s.Store.PutSchedule(r.Context(), store.Schedule{Name: r.PathValue("name"), Cron: in.Cron,
		Zone: in.Zone, Queue: in.Queue, Kind: in.Kind, Payload: in.Payload})
	switch {
	case errors.Is(err, job.ErrInvalid):
		apiError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		s.apiFail(w, err)
	default:
		writeJSON(w, http.StatusOK, apiSchedule(sc))
	}
}

func (s *Server) apiDeleteSchedule(w http.ResponseWriter, r *http.Request) {
	s.scheduleAnswer(w, s.Store.DeleteSchedule(r.Context(), r.PathValue("name")))
}

func (s *Server) apiRunSchedule(w http.ResponseWriter, r *http.Request) {
	s.scheduleAnswer(w, s.Store.FireNow(r.Context(), r.PathValue("name")))
}

func (s *Server) scheduleAnswer(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		apiError(w, http.StatusNotFound, "schedule not found")
	case err != nil:
		s.apiFail(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
