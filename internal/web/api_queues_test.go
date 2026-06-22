package web

import (
	"strings"
	"testing"
)

func TestAPIControlsQueues(t *testing.T) {
	server, _ := newServer(t)
	server.Token = "t"
	h := server.Handler()
	for _, step := range []struct {
		method, path, body string
		code               int
	}{
		{"POST", "/api/queues/mail/pause", "", 204},
		{"PUT", "/api/queues/mail/limits", `{"max_running":2,"interval_ms":500,"max_per_group":1}`, 204},
		{"PUT", "/api/queues/mail/limits", `{"max_running":-1}`, 400},
		{"PUT", "/api/queues/Bad%20Name/limits", `{"max_running":1}`, 400},
		{"POST", "/api/queues/Bad%20Name/pause", "", 400},
	} {
		if code, body := call(h, step.method, step.path, "t", step.body); code != step.code {
			t.Errorf("%s %s: %d %s", step.method, step.path, code, body)
		}
	}
	code, body := call(h, "GET", "/api/queues", "t", "")
	want := `{"queue":"mail","counts":{"cancelled":0,"done":0,"failed":0,"ready":0,"running":0,"waiting":0},"oldest_waiting_seconds":0,"paused":true,"max_running":2,"interval_ms":500,"max_per_group":1}`
	if code != 200 || !strings.Contains(body, want) {
		t.Errorf("%d %s", code, body)
	}
}

func TestAPIAddsAJobToAGroup(t *testing.T) {
	server, _ := newServer(t)
	server.Token = "t"
	code, body := call(server.Handler(), "POST", "/api/jobs", "t", `{"kind":"receipt","group":"customer-7"}`)
	if code != 201 || !strings.Contains(body, `"group":"customer-7"`) {
		t.Errorf("%d %s", code, body)
	}
}
