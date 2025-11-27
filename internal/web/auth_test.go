package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPassword(t *testing.T) {
	server, _ := newServer(t)
	server.Password = "sabz-chai"
	h := server.Handler()
	for given, want := range map[string]int{"": 401, "wrong": 401, "sabz-chai": 200} {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		if given != "" {
			r.SetBasicAuth("anyone", given)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("password %q: %d, want %d", given, w.Code, want)
		}
		if w.Header().Get("Content-Security-Policy") == "" {
			t.Error("no security policy")
		}
	}
}
