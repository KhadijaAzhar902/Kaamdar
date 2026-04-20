package web

import (
	"context"
	"strings"
	"testing"

	"kaamdar/internal/store"
)

func TestWorkersPage(t *testing.T) {
	server, s := newServer(t)
	h := server.Handler()
	if _, body := get(t, h, "/workers"); !strings.Contains(body, "No workers are running") {
		t.Error("empty page")
	}
	info := store.WorkerInfo{ID: "box-1-abc", Queues: []string{"mail", "default"}, Kinds: []string{"greet"}, Concurrency: 2, Version: "2.0.0"}
	if err := s.SeeWorker(context.Background(), info); err != nil {
		t.Fatal(err)
	}
	if code, body := get(t, h, "/workers"); code != 200 || !strings.Contains(body, "<td>mail, default</td>") || !strings.Contains(body, "<td>0/2</td>") {
		t.Errorf("%d %s", code, body)
	}
}
