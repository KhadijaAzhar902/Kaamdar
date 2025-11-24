package web

import (
	"fmt"
	"strings"
	"testing"

	"kaamdar/internal/job"
)

func TestJobsPage(t *testing.T) {
	server, s := newServer(t)
	h := server.Handler()
	add(t, s, job.New{Kind: "receipt", Queue: "mail"})
	add(t, s, job.New{Kind: "report"})
	_, body := get(t, h, "/jobs?queue=mail")
	if !strings.Contains(body, "<td>receipt</td>") || strings.Contains(body, "<td>report</td>") {
		t.Errorf("filter: %s", body)
	}
	// What a visitor typed must never become markup
	if _, body := get(t, h, `/jobs?kind="><script>alert(1)</script>`); strings.Contains(body, "<script>") {
		t.Error("the filter was not escaped")
	}
}

func TestJobsPagesThroughManyJobs(t *testing.T) {
	server, s := newServer(t)
	var last job.Job
	for range pageSize + 1 {
		last = add(t, s, job.New{Kind: "n"})
	}
	_, body := get(t, server.Handler(), "/jobs")
	want := fmt.Sprintf("before=%d", last.ID-pageSize+1)
	if !strings.Contains(body, want) {
		t.Errorf("no link with %s", want)
	}
}
