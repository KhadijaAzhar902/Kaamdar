package web

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

func TestChangesByHandAreAudited(t *testing.T) {
	ctx := context.Background()
	server, s := newServer(t)
	h := server.Handler()
	secret, err := s.CreateToken(ctx, "ops", store.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	id := add(t, s, job.New{Kind: "publish"}).ID
	submit(h, fmt.Sprintf("/jobs/%d/signals", id), "name=approved&payload=%7B%7D")
	call(h, "POST", fmt.Sprintf("/api/jobs/%d/cancel", id), secret, "")
	call(h, "POST", "/api/queues/mail/pause", secret, "")
	call(h, "POST", fmt.Sprintf("/api/jobs/%d/cancel", id), secret, "") // refused: already cancelled
	call(h, "POST", "/api/jobs", secret, `{"kind":"greet"}`)            // ordinary traffic
	entries, err := s.Audit(ctx, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"token ops pause queue mail", fmt.Sprintf("token ops cancel job %d", id), fmt.Sprintf("dashboard signal job %d", id)}
	if len(entries) != len(want) {
		t.Fatalf("%d entries: %+v", len(entries), entries)
	}
	for i, e := range entries {
		if got := e.Actor + " " + e.Action + " " + e.Target; got != want[i] {
			t.Errorf("entry %d: %q, want %q", i, got, want[i])
		}
	}
}

func TestAuditCanBeRead(t *testing.T) {
	server, s := newServer(t)
	server.Token = "t"
	h := server.Handler()
	if _, body := get(t, h, "/audit"); !strings.Contains(body, "Nothing has been changed yet") {
		t.Error("empty page")
	}
	for i := range 3 {
		if err := s.Record(context.Background(), "ops", "pause", "queue q"+strconv.Itoa(i), ""); err != nil {
			t.Fatal(err)
		}
	}
	if _, body := get(t, h, "/audit"); !strings.Contains(body, "<td>queue q2</td>") {
		t.Error(body)
	}
	code, body := call(h, "GET", "/api/audit?limit=2", "t", "")
	if code != 200 || !strings.Contains(body, `"target":"queue q2"`) || strings.Contains(body, "queue q0") || !strings.Contains(body, `"next":`) {
		t.Fatalf("%d %s", code, body)
	}
	if code, body := call(h, "GET", "/api/audit?limit=900", "t", ""); code != 400 {
		t.Errorf("%d %s", code, body)
	}
	reader, err := s.CreateToken(context.Background(), "reader", store.RoleRead)
	if err != nil {
		t.Fatal(err)
	}
	if code, _ := call(h, "GET", "/api/audit", reader, ""); code != 403 {
		t.Errorf("a read token got %d from the audit log", code)
	}
}
