package web

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func TestFailuresWindow(t *testing.T) {
	f := newFailures()
	clock := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	f.now = func() time.Time { return clock }
	for range allowedFailures - 1 {
		f.fail("a")
	}
	if f.wait("a") != 0 {
		t.Fatal("blocked too early")
	}
	f.fail("a")
	if f.wait("a") != failureWindow || f.wait("b") != 0 {
		t.Fatalf("a waits %v, b waits %v", f.wait("a"), f.wait("b"))
	}
	clock = clock.Add(failureWindow)
	if f.wait("a") != 0 {
		t.Fatal("still blocked after the window")
	}
	for i := range rememberedPeers + 5 {
		f.fail(strconv.Itoa(i))
	}
	if len(f.seen) > rememberedPeers {
		t.Errorf("remembers %d addresses", len(f.seen))
	}
}

func TestGuessingPasswordsIsSlowedDown(t *testing.T) {
	server, _ := newServer(t)
	server.Password = "right"
	h := server.Handler()
	try := func(password, from string) int {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.RemoteAddr = from + ":5000"
		if password != "" {
			r.SetBasicAuth("", password)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if code := try("", "10.0.0.1"); code != 401 {
		t.Fatalf("no password: %d", code)
	}
	for range allowedFailures {
		if code := try("wrong", "10.0.0.1"); code != 401 {
			t.Fatalf("wrong password: %d", code)
		}
	}
	if code := try("right", "10.0.0.1"); code != 429 {
		t.Errorf("the right password after many guesses: %d", code)
	}
	if code := try("right", "10.0.0.2"); code != 200 {
		t.Errorf("another address: %d", code)
	}
}

func TestGuessingTokensIsSlowedDown(t *testing.T) {
	server, _ := newServer(t)
	server.Token = "right"
	h := server.Handler()
	for range allowedFailures {
		if code, _ := call(h, "GET", "/api/jobs", "wrong", ""); code != 401 {
			t.Fatalf("wrong token: %d", code)
		}
	}
	code, body := call(h, "GET", "/api/jobs", "right", "")
	if code != 429 || body == "" {
		t.Errorf("%d %s", code, body)
	}
}
