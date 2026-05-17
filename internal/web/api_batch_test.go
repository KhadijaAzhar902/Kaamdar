package web

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestAPIAddsAWorkflow(t *testing.T) {
	server, _ := newServer(t)
	server.Token = "t"
	h := server.Handler()
	code, body := call(h, "POST", "/api/batches", "t", `{"jobs":[{"kind":"resize"},{"kind":"resize"}],"then":{"kind":"publish"}}`)
	var out struct {
		Jobs []int64 `json:"jobs"`
		Then struct {
			ID      int64  `json:"id"`
			State   string `json:"state"`
			Pending int    `json:"pending"`
		} `json:"then"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil || code != 201 || len(out.Jobs) != 2 || out.Then.State != "waiting" || out.Then.Pending != 2 {
		t.Fatalf("%d %s", code, body)
	}
	// A single job can wait as well
	code, body = call(h, "POST", "/api/jobs", "t", fmt.Sprintf(`{"kind":"mail","after":[%d]}`, out.Then.ID))
	if code != 201 || !strings.Contains(body, `"state":"waiting","attempts":0`) {
		t.Errorf("%d %s", code, body)
	}
	for name, bad := range map[string]string{"empty": `{"jobs":[]}`, "bad kind": `{"jobs":[{"kind":"Bad Kind"}]}`, "unknown after": `{"jobs":[{"kind":"a"}],"then":{"kind":"b","after":[999]}}`} {
		if code, body := call(h, "POST", "/api/batches", "t", bad); code != 400 {
			t.Errorf("%s: %d %s", name, code, body)
		}
	}
}
