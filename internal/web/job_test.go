package web

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

func TestJobPage(t *testing.T) {
	ctx := context.Background()
	server, s := newServer(t)
	h := server.Handler()
	added := add(t, s, job.New{Kind: "order", Payload: []byte(`{"email":"<b>a@b.pk</b>"}`)})
	running, _, err := s.Claim(ctx, store.ClaimOptions{Queues: []string{"default"}, Worker: "kitchen-9"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SaveStep(ctx, running, "charge", []byte(`"pay-1"`)); err != nil {
		t.Fatal(err)
	}
	code, body := get(t, h, fmt.Sprintf("/jobs/%d", added.ID))
	for _, want := range []string{"charge", "pay-1", "kitchen-9", "running"} {
		if code != 200 || !strings.Contains(body, want) {
			t.Errorf("%d, missing %q", code, want)
		}
	}
	if strings.Contains(body, "<b>") {
		t.Error("the payload was not escaped")
	}
	for _, path := range []string{"/jobs/999", "/jobs/abc"} {
		if code, _ := get(t, h, path); code != 404 {
			t.Errorf("%s: %d", path, code)
		}
	}
}

// post sends a form the way a browser would, from the given site.
func post(t *testing.T, h http.Handler, path, site string) int {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, path, nil)
	r.Header.Set("Sec-Fetch-Site", site)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code
}

func TestCancelAndRunAgainFromThePage(t *testing.T) {
	server, s := newServer(t)
	h := server.Handler()
	id := add(t, s, job.New{Kind: "greet"}).ID
	path := fmt.Sprintf("/jobs/%d/", id)
	if code := post(t, h, path+"cancel", "cross-site"); code != 403 {
		t.Errorf("another website could cancel: %d", code)
	}
	for _, step := range []struct {
		action string
		want   int
	}{{"cancel", 303}, {"cancel", 409}, {"retry", 303}} {
		if code := post(t, h, path+step.action, "same-origin"); code != step.want {
			t.Errorf("%s: %d, want %d", step.action, code, step.want)
		}
	}
	if code := post(t, h, "/jobs/999/cancel", "same-origin"); code != 404 {
		t.Errorf("unknown job: %d", code)
	}
}

func TestTheJobPageShowsLinks(t *testing.T) {
	server, s := newServer(t)
	h := server.Handler()
	first := add(t, s, job.New{Kind: "resize"})
	after := add(t, s, job.New{Kind: "publish", After: []int64{first.ID}})
	_, body := get(t, h, fmt.Sprintf("/jobs/%d", after.ID))
	if !strings.Contains(body, "Waits for") || !strings.Contains(body, fmt.Sprintf(`<a href="/jobs/%d">%d resize</a> (ready)`, first.ID, first.ID)) || !strings.Contains(body, "Cancel job") {
		t.Errorf("%s", body)
	}
	if _, body := get(t, h, fmt.Sprintf("/jobs/%d", first.ID)); !strings.Contains(body, "Needed by") {
		t.Error("no link back")
	}
}

func TestApproveFromTheJobPage(t *testing.T) {
	server, s := newServer(t)
	h := server.Handler()
	id := add(t, s, job.New{Kind: "publish"}).ID
	w := submit(h, fmt.Sprintf("/jobs/%d/signals", id), "name=approved&payload=%7B%22by%22%3A%22Sana%22%7D")
	if w.Code != 303 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if _, body := get(t, h, fmt.Sprintf("/jobs/%d", id)); !strings.Contains(body, "<th>approved</th>") {
		t.Errorf("%s", body)
	}
	if w := submit(h, fmt.Sprintf("/jobs/%d/signals", id), "name=Bad+Name"); w.Code != 400 {
		t.Errorf("bad name: %d", w.Code)
	}
}
