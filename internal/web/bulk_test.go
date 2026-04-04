package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

// submit sends a form from the dashboard's own page.
func submit(h http.Handler, path, form string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestRetryAllFailedFromTheList(t *testing.T) {
	ctx := context.Background()
	server, s := newServer(t)
	h := server.Handler()
	add(t, s, job.New{Kind: "report"})
	claimed, ok, err := s.Claim(ctx, store.ClaimOptions{Queues: []string{job.DefaultQueue}, Worker: "w"})
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if err := s.Fail(ctx, claimed, "no"); err != nil {
		t.Fatal(err)
	}
	if _, body := get(t, h, "/jobs?state=failed"); !strings.Contains(body, "Retry all") {
		t.Error("no button on the failed list")
	}
	w := submit(h, "/jobs/retry-failed", "kind=report")
	if w.Code != 303 || w.Header().Get("Location") != "/jobs?kind=report&queue=" {
		t.Fatal(w.Code, w.Header().Get("Location"))
	}
	if got, _ := s.Get(ctx, claimed.ID); got.State != job.Ready {
		t.Errorf("state %s", got.State)
	}
}
