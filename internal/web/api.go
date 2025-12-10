package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

// apiJob is a job as the API shows it. It is separate from job.Job, so that the
// inside can change without breaking the programs that call the API.
type apiJob struct {
	ID          int64           `json:"id"`
	Kind        string          `json:"kind"`
	Queue       string          `json:"queue"`
	State       job.State       `json:"state"`
	Attempts    int             `json:"attempts"`
	MaxAttempts int             `json:"max_attempts"`
	Priority    int             `json:"priority"`
	Payload     json.RawMessage `json:"payload"`
	Error       string          `json:"error,omitempty"`
	RunAt       time.Time       `json:"run_at"`
	CreatedAt   time.Time       `json:"created_at"`
	FinishedAt  *time.Time      `json:"finished_at,omitempty"`
}

func toAPI(j job.Job) apiJob {
	return apiJob{ID: j.ID, Kind: j.Kind, Queue: j.Queue, State: j.State, Attempts: j.Attempts,
		MaxAttempts: j.MaxAttempts, Priority: j.Priority, Payload: j.Payload, Error: j.LastError,
		RunAt: j.RunAt, CreatedAt: j.CreatedAt, FinishedAt: j.FinishedAt}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func apiError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func (s *Server) apiGet(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		apiError(w, http.StatusNotFound, "job not found")
		return
	}
	switch j, err := s.Store.Get(r.Context(), id); {
	case errors.Is(err, store.ErrNotFound):
		apiError(w, http.StatusNotFound, "job not found")
	case err != nil:
		s.fail(w, err)
	default:
		writeJSON(w, http.StatusOK, toAPI(j))
	}
}

// token lets a request through when it carries the API token. Without a token
// in the settings, the API is off.
func (s *Server) token(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.Token == "" {
			apiError(w, http.StatusNotFound, "the API is off: set KAAMDAR_TOKEN")
			return
		}
		given, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || !same(given, s.Token) {
			apiError(w, http.StatusUnauthorized, "a valid token is needed")
			return
		}
		next(w, r)
	})
}
