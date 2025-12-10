package web

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kaamdar/internal/job"
)

// call sends an API request with the given token.
func call(h http.Handler, method, path, token, body string) (int, string) {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	r := httptest.NewRequest(method, path, reader)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

func TestAPIReadsAJob(t *testing.T) {
	server, s := newServer(t)
	id := add(t, s, job.New{Kind: "greet"}).ID
	path := fmt.Sprintf("/api/jobs/%d", id)
	if code, _ := call(server.Handler(), "GET", path, "anything", ""); code != 404 {
		t.Errorf("without a configured token: %d", code)
	}
	server.Token = "api-secret"
	h := server.Handler()
	for _, token := range []string{"", "wrong"} {
		if code, _ := call(h, "GET", path, token, ""); code != 401 {
			t.Errorf("token %q: %d", token, code)
		}
	}
	code, body := call(h, "GET", path, "api-secret", "")
	if code != 200 || !strings.Contains(body, `"state":"ready"`) {
		t.Errorf("%d %s", code, body)
	}
	if code, _ := call(h, "GET", "/api/jobs/999", "api-secret", ""); code != 404 {
		t.Errorf("unknown: %d", code)
	}
}
