package web

import (
	"encoding/json"
	"strings"
	"testing"
)

// The description must list exactly the endpoints that exist.
func TestOpenAPIDescribesEveryEndpoint(t *testing.T) {
	raw, err := files.ReadFile("openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatal(err)
	}
	described := map[string]bool{}
	for path, methods := range spec.Paths {
		for method := range methods {
			described[strings.ToUpper(method)+" "+path] = true
		}
	}
	for _, r := range (&Server{}).apiRoutes() {
		if !described[r.pattern] {
			t.Errorf("%s is not described", r.pattern)
		}
		delete(described, r.pattern)
	}
	for pattern := range described {
		t.Errorf("%s is described but does not exist", pattern)
	}
}

func TestOpenAPIIsServedWithoutAToken(t *testing.T) {
	server, _ := newServer(t)
	server.Token = "t"
	code, body := get(t, server.Handler(), "/api/openapi.json")
	if code != 200 || !strings.Contains(body, `"openapi": "3.1.0"`) {
		t.Errorf("%d %.80s", code, body)
	}
}
