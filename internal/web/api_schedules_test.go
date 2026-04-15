package web

import (
	"strings"
	"testing"
	_ "time/tzdata"
)

func TestAPIManagesSchedules(t *testing.T) {
	server, _ := newServer(t)
	server.Token = "t"
	h := server.Handler()
	code, body := call(h, "PUT", "/api/schedules/daily", "t", `{"cron":"0 9 * * *","zone":"Asia/Karachi","kind":"report"}`)
	if code != 200 || !strings.Contains(body, `"queue":"default"`) {
		t.Fatalf("%d %s", code, body)
	}
	for _, step := range []struct {
		method, path, body string
		code               int
	}{
		{"PUT", "/api/schedules/bad", `{"cron":"61 * * * *","kind":"report"}`, 400},
		{"PUT", "/api/schedules/zone", `{"cron":"* * * * *","zone":"Mars/Base","kind":"report"}`, 400},
		{"POST", "/api/schedules/daily/run", "", 204},
		{"POST", "/api/schedules/none/run", "", 404},
		{"DELETE", "/api/schedules/daily", "", 204},
		{"DELETE", "/api/schedules/daily", "", 404},
	} {
		if code, body := call(h, step.method, step.path, "t", step.body); code != step.code {
			t.Errorf("%s %s: %d %s", step.method, step.path, code, body)
		}
	}
	if _, body := call(h, "GET", "/api/schedules", "t", ""); body != "{\"schedules\":[]}\n" {
		t.Errorf("%q", body)
	}
}
