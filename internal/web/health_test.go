package web

import "testing"

func TestHealthNeedsNoPassword(t *testing.T) {
	server, _ := newServer(t)
	server.Password = "secret"
	if code, body := get(t, server.Handler(), "/healthz"); code != 200 || body != "ok\n" {
		t.Errorf("%d %q", code, body)
	}
}
