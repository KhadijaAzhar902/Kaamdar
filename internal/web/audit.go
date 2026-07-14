package web

import (
	"bytes"
	"io"
	"net/http"
	"strings"
)

// recorder remembers the status of an answer.
type recorder struct {
	http.ResponseWriter
	status int
}

func (r *recorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// audited records a change in the audit log once it has succeeded: who made it,
// what it was, on what, and what was sent with it. A failure to record is
// logged; the change itself stands.
func (s *Server) audited(action string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
		if err != nil {
			http.Error(w, "the request is too large", http.StatusRequestEntityTooLarge)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		answer := &recorder{ResponseWriter: w, status: http.StatusOK}
		next(answer, r)
		if answer.status >= 400 {
			return
		}
		actor := "dashboard"
		if who, ok := r.Context().Value(callerKey{}).(caller); ok {
			actor = who.name
		}
		var target string
		switch {
		case r.PathValue("id") != "":
			target = "job " + r.PathValue("id")
		case strings.Contains(r.URL.Path, "/queues/"):
			target = "queue " + r.PathValue("name")
		case strings.Contains(r.URL.Path, "/schedules/"):
			target = "schedule " + r.PathValue("name")
		default:
			target = "jobs"
		}
		detail := string(body)
		if r.PathValue("id") != "" && r.PathValue("name") != "" {
			detail = strings.TrimSpace(r.PathValue("name") + " " + detail)
		}
		if err := s.Store.Record(r.Context(), actor, action, target, detail); err != nil {
			s.log().Error("record in the audit log", "error", err, "action", action, "target", target)
		}
	}
}
