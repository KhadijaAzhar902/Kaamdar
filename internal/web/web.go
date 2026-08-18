// Package web serves the dashboard of Kaamdar.
package web

import (
	"bytes"
	"embed"
	"html/template"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

//go:embed templates/*.html static/* openapi.json
var files embed.FS

var pages = template.Must(template.New("").Funcs(template.FuncMap{
	"duration": func(d time.Duration) string { return d.Round(time.Second).String() },
	"when":     func(t time.Time) string { return t.UTC().Format("2006-01-02 15:04:05 UTC") },
	"join":     func(s []string) string { return strings.Join(s, ", ") },
}).ParseFS(files, "templates/*.html"))

// Server answers the requests of the dashboard.
type Server struct {
	Store    *store.Store
	Logger   *slog.Logger
	Password string // asked for by the browser; empty means none
	Token    string // an API token that may do everything; more are made with kaamdar token

	guesses *failures
}

// Handler returns all routes.
func (s *Server) Handler() http.Handler {
	s.guesses = newFailures()
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServerFS(files))
	mux.HandleFunc("GET /{$}", s.overview)
	mux.HandleFunc("GET /jobs", s.jobs)
	mux.HandleFunc("POST /jobs/retry-failed", s.audited("retry failed jobs", s.bulk((*store.Store).RetryFailed)))
	mux.HandleFunc("GET /metrics", s.metrics)
	mux.HandleFunc("GET /schedules", s.schedules)
	mux.HandleFunc("GET /workers", s.workers)
	mux.HandleFunc("GET /audit", s.audit)
	mux.HandleFunc("POST /schedules/{name}/run", s.audited("run schedule", s.runSchedule))
	mux.HandleFunc("POST /queues/{name}/pause", s.audited("pause", s.queue((*store.Store).Pause)))
	mux.HandleFunc("POST /queues/{name}/resume", s.audited("resume", s.queue((*store.Store).Resume)))
	mux.HandleFunc("GET /jobs/{id}", s.job)
	mux.HandleFunc("POST /jobs/{id}/cancel", s.audited("cancel", s.change((*store.Store).Cancel)))
	mux.HandleFunc("POST /jobs/{id}/retry", s.audited("retry", s.change((*store.Store).RunAgain)))
	mux.HandleFunc("POST /jobs/{id}/signals", s.audited("signal", s.signal))
	// Refuses forms that other websites send with the visitor's login
	open := http.NewServeMux()
	open.HandleFunc("GET /healthz", s.health)
	open.HandleFunc("GET /api/openapi.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, files, "openapi.json")
	})
	open.Handle("/api/", s.token(s.api().ServeHTTP))
	open.Handle("/", s.password(http.NewCrossOriginProtection().Handler(mux)))
	return secure(open)
}

func (s *Server) overview(w http.ResponseWriter, r *http.Request) {
	queues, err := s.Store.Stats(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	s.render(w, "overview.html", map[string]any{"Title": "Queues", "Queues": queues, "States": job.States})
}

// render fills a page completely before sending it, so that an error cannot
// leave half a page behind.
func (s *Server) render(w http.ResponseWriter, page string, data any) {
	var out bytes.Buffer
	if err := pages.ExecuteTemplate(&out, page, data); err != nil {
		s.fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = out.WriteTo(w)
}

func (s *Server) log() *slog.Logger {
	if s.Logger == nil {
		return slog.Default()
	}
	return s.Logger
}

// fail logs the reason and tells the visitor nothing about the inside.
func (s *Server) fail(w http.ResponseWriter, err error) {
	s.log().Error("web request", "error", err)
	http.Error(w, "Something went wrong. The log of the server says what.", http.StatusInternalServerError)
}

func (s *Server) workers(w http.ResponseWriter, r *http.Request) {
	workers, err := s.Store.Workers(r.Context(), store.Silent)
	if err != nil {
		s.fail(w, err)
		return
	}
	s.render(w, "workers.html", map[string]any{"Title": "Workers", "Workers": workers})
}
