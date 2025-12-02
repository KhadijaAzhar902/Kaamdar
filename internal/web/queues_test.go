package web

import (
	"strings"
	"testing"

	"kaamdar/internal/job"
)

func TestPauseAQueueFromThePage(t *testing.T) {
	server, s := newServer(t)
	h := server.Handler()
	add(t, s, job.New{Kind: "greet", Queue: "mail"})
	if code := post(t, h, "/queues/mail/pause", "same-origin"); code != 303 {
		t.Fatalf("pause: %d", code)
	}
	if _, body := get(t, h, "/"); !strings.Contains(body, ">Resume</button>") {
		t.Error("the page does not offer to resume")
	}
	if code := post(t, h, "/queues/mail/resume", "same-origin"); code != 303 {
		t.Errorf("resume: %d", code)
	}
	if code := post(t, h, "/queues/Bad%20Name/pause", "same-origin"); code != 400 {
		t.Errorf("bad name: %d", code)
	}
}
