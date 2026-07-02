package web

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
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
	if code, _ := call(server.Handler(), "GET", path, "anything", ""); code != 401 {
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

func TestAPIAddsAJob(t *testing.T) {
	server, _ := newServer(t)
	server.Token = "t"
	h := server.Handler()
	body := `{"kind":"greet","payload":{"name":"Zoya"},"unique_key":"once","delay_seconds":60}`
	for _, want := range []int{201, 200} {
		if code, out := call(h, "POST", "/api/jobs", "t", body); code != want {
			t.Errorf("%d, want %d: %s", code, want, out)
		}
	}
	for name, bad := range map[string]string{
		"not json": "{", "unknown field": `{"kind":"a","colour":"red"}`, "no kind": `{}`,
		"too large": `{"kind":"a","payload":"` + strings.Repeat("x", maxBody) + `"}`,
	} {
		if code, _ := call(h, "POST", "/api/jobs", "t", bad); code != 400 {
			t.Errorf("%s: %d", name, code)
		}
	}
}

func TestAPIAnswersInJSONEvenForUnknownPaths(t *testing.T) {
	server, _ := newServer(t)
	server.Token = "t"
	h := server.Handler()
	for _, path := range []string{"/api/nothing", "/api/jobs/1/nothing"} {
		code, body := call(h, "GET", path, "t", "")
		if code != 404 || !strings.HasPrefix(body, `{"error":`) {
			t.Errorf("%s: %d %s", path, code, body)
		}
	}
	if code, _ := call(h, "DELETE", "/api/jobs/1", "t", ""); code != 404 {
		t.Errorf("wrong method: %d", code)
	}
}

func TestAPIListsJobsPageByPage(t *testing.T) {
	server, s := newServer(t)
	server.Token = "t"
	h := server.Handler()
	for range 3 {
		add(t, s, job.New{Kind: "greet", Queue: "mail"})
	}
	add(t, s, job.New{Kind: "greet"})
	code, body := call(h, "GET", "/api/jobs?queue=mail&limit=2", "t", "")
	var page struct {
		Jobs []struct{ ID int64 } `json:"jobs"`
		Next string               `json:"next"`
	}
	if err := json.Unmarshal([]byte(body), &page); err != nil || code != 200 || len(page.Jobs) != 2 || page.Next == "" {
		t.Fatalf("%d %s %v", code, body, err)
	}
	_, body = call(h, "GET", "/api/jobs?queue=mail&limit=2&before="+page.Next, "t", "")
	page.Jobs, page.Next = nil, ""
	if err := json.Unmarshal([]byte(body), &page); err != nil || len(page.Jobs) != 1 || page.Next != "" {
		t.Errorf("second page: %s", body)
	}
	for _, bad := range []string{"state=lost", "limit=0", "limit=500", "limit=x"} {
		if code, _ := call(h, "GET", "/api/jobs?"+bad, "t", ""); code != 400 {
			t.Errorf("%s: %d", bad, code)
		}
	}
}

func TestAPICancelsAndRetriesAJob(t *testing.T) {
	server, s := newServer(t)
	server.Token = "t"
	h := server.Handler()
	path := fmt.Sprintf("/api/jobs/%d/", add(t, s, job.New{Kind: "greet"}).ID)
	for _, step := range []struct {
		action string
		code   int
		state  string
	}{{"retry", 409, ""}, {"cancel", 200, "cancelled"}, {"cancel", 409, ""}, {"retry", 200, "ready"}} {
		code, body := call(h, "POST", path+step.action, "t", "")
		if code != step.code || !strings.Contains(body, step.state) {
			t.Errorf("%s: %d %s", step.action, code, body)
		}
	}
	if code, _ := call(h, "POST", "/api/jobs/999/cancel", "t", ""); code != 404 {
		t.Errorf("unknown job: %d", code)
	}
}

func TestAPIShowsTheHistoryOfAJob(t *testing.T) {
	server, s := newServer(t)
	server.Token = "t"
	h := server.Handler()
	id := add(t, s, job.New{Kind: "greet"}).ID
	call(h, "POST", fmt.Sprintf("/api/jobs/%d/cancel", id), "t", "")
	code, body := call(h, "GET", fmt.Sprintf("/api/jobs/%d/events", id), "t", "")
	if code != 200 || !strings.Contains(body, `"state":"ready"`) || !strings.Contains(body, `"state":"cancelled"`) {
		t.Errorf("%d %s", code, body)
	}
	for _, path := range []string{"/api/jobs/999/events", "/api/jobs/x/events"} {
		if code, _ := call(h, "GET", path, "t", ""); code != 404 {
			t.Errorf("%s: %d", path, code)
		}
	}
}

func TestAPIChangesManyJobs(t *testing.T) {
	server, s := newServer(t)
	server.Token = "t"
	h := server.Handler()
	add(t, s, job.New{Kind: "report"})
	add(t, s, job.New{Kind: "report"})
	add(t, s, job.New{Kind: "mail"})
	if code, body := call(h, "POST", "/api/jobs/bulk/cancel", "t", `{}`); code != 400 {
		t.Errorf("without a match: %d %s", code, body)
	}
	if code, body := call(h, "POST", "/api/jobs/bulk/cancel", "t", `{"kind":"report"}`); code != 200 || body != "{\"changed\":2}\n" {
		t.Errorf("%d %q", code, body)
	}
	if code, body := call(h, "POST", "/api/jobs/bulk/retry-failed", "t", `{"all":true}`); code != 200 || body != "{\"changed\":0}\n" {
		t.Errorf("%d %q", code, body)
	}
}

func TestTokenRolesDecideWhatIsAllowed(t *testing.T) {
	ctx := context.Background()
	server, s := newServer(t)
	h := server.Handler()
	secrets := map[store.Role]string{}
	for _, role := range []store.Role{store.RoleRead, store.RoleWrite, store.RoleAdmin} {
		secret, err := s.CreateToken(ctx, string(role)+"-token", role)
		if err != nil {
			t.Fatal(err)
		}
		secrets[role] = secret
	}
	for _, c := range []struct {
		role         store.Role
		method, path string
		body         string
		code         int
	}{
		{store.RoleRead, "GET", "/api/jobs", "", 200},
		{store.RoleRead, "POST", "/api/jobs", `{"kind":"greet"}`, 403},
		{store.RoleWrite, "POST", "/api/jobs", `{"kind":"greet"}`, 201},
		{store.RoleWrite, "POST", "/api/queues/mail/pause", "", 403},
		{store.RoleAdmin, "POST", "/api/queues/mail/pause", "", 204},
	} {
		if code, body := call(h, c.method, c.path, secrets[c.role], c.body); code != c.code {
			t.Errorf("%s %s %s: %d %s", c.role, c.method, c.path, code, body)
		}
	}
}
