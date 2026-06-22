package web

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kaamdar/internal/db"
	"kaamdar/internal/job"
	"kaamdar/internal/store"
	"kaamdar/internal/testdb"
)

func TestMain(m *testing.M) { testdb.Main(m) }

func newServer(t *testing.T) (*Server, *store.Store) {
	t.Helper()
	pool := testdb.New(t)
	if _, err := db.Migrate(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
	s := store.New(pool)
	return &Server{Store: s, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}, s
}

func add(t *testing.T, s *store.Store, n job.New) job.Job {
	t.Helper()
	j, err := s.Enqueue(context.Background(), n)
	if err != nil {
		t.Fatal(err)
	}
	return j
}

// get sends a request and returns the status and the body.
func get(t *testing.T, h http.Handler, path string) (int, string) {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w.Code, w.Body.String()
}

func TestOverview(t *testing.T) {
	server, s := newServer(t)
	h := server.Handler()
	if code, body := get(t, h, "/"); code != 200 || !strings.Contains(body, "No jobs yet") {
		t.Errorf("empty: %d %s", code, body)
	}
	add(t, s, job.New{Kind: "greet", Queue: "mail"})
	if code, body := get(t, h, "/"); code != 200 || !strings.Contains(body, "<td>mail</td>") {
		t.Errorf("%d %s", code, body)
	}
	if code, body := get(t, h, "/static/style.css"); code != 200 || !strings.Contains(body, "table") {
		t.Errorf("style: %d", code)
	}
}

func TestOverviewShowsQueueSettings(t *testing.T) {
	server, s := newServer(t)
	if err := s.LimitPerGroup(context.Background(), "mail", 3); err != nil {
		t.Fatal(err)
	}
	if _, body := get(t, server.Handler(), "/"); !strings.Contains(body, "3 per group") {
		t.Errorf("%s", body)
	}
}
