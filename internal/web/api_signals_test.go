package web

import (
	"fmt"
	"strings"
	"testing"

	"kaamdar/internal/job"
)

func TestAPISendsSignals(t *testing.T) {
	server, s := newServer(t)
	server.Token = "t"
	h := server.Handler()
	path := fmt.Sprintf("/api/jobs/%d/signals", add(t, s, job.New{Kind: "publish"}).ID)
	for _, step := range []struct {
		path, body string
		code       int
		answer     string
	}{
		{path + "/approved", `{"by":"Sana"}`, 200, `{"delivered":true}`},
		{path + "/approved", `{"by":"someone else"}`, 200, `{"delivered":false}`},
		{path + "/nudge", ``, 200, `{"delivered":true}`},
		{path + "/Bad%20Name", `{}`, 400, ""},
		{path + "/broken", `{`, 400, ""},
		{"/api/jobs/999/signals/approved", `{}`, 404, ""},
	} {
		code, body := call(h, "POST", step.path, "t", step.body)
		if code != step.code || !strings.Contains(body, step.answer) {
			t.Errorf("%s %s: %d %s", step.path, step.body, code, body)
		}
	}
	code, body := call(h, "GET", path, "t", "")
	if code != 200 || !strings.Contains(body, `"name":"approved","payload":{"by":"Sana"}`) || !strings.Contains(body, `"name":"nudge","payload":{}`) {
		t.Errorf("%d %s", code, body)
	}
}
