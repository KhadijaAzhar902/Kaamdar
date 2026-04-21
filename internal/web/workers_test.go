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

func TestAPIListsWorkers(t *testing.T) {
	server, s := newServer(t)
	server.Token = "t"
	info := store.WorkerInfo{ID: "w", Queues: []string{"default"}, Kinds: []string{"greet"}, Concurrency: 1, Version: "2.0.0"}
	if err := s.SeeWorker(context.Background(), info); err != nil {
		t.Fatal(err)
	}
	code, body := call(server.Handler(), "GET", "/api/workers", "t", "")
	if code != 200 || !strings.Contains(body, `"id":"w","queues":["default"]`) {
		t.Errorf("%d %s", code, body)
	}
}
