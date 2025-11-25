package web

import (
	"context"
	"fmt"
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
