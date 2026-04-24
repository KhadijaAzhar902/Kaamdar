package cli

import (
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
)

func TestLocal(t *testing.T) {
	for address, want := range map[string]bool{"127.0.0.1:8080": true, "localhost:80": true, "[::1]:8080": true,
		":8080": false, "0.0.0.0:8080": false, "192.168.1.5:80": false, "nonsense": false} {
		if local(address) != want {
			t.Errorf("local(%q) = %v", address, !want)
		}
	}
}

func TestServeWantsAPasswordForOthers(t *testing.T) {
	kaamdar := ready(t)
	code, _, errs := kaamdar("serve", "--addr", "0.0.0.0:0")
	if code != 1 || !strings.Contains(errs, "KAAMDAR_PASSWORD") {
		t.Errorf("%d %q", code, errs)
	}
}

func TestServeUntilTheContextEnds(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() {
		done <- serveUntil(ctx, listener, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, "salaam")
		}))
	}()
	response, err := http.Get("http://" + listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(response.Body)
	_ = response.Body.Close()
	cancel()
	if err := <-done; err != nil || string(body) != "salaam" {
		t.Errorf("%q, %v", body, err)
	}
}

func TestServeRefusesABadLogSetting(t *testing.T) {
	var stdout, stderr strings.Builder
	a := app{stdout: &stdout, stderr: &stderr, getenv: func(k string) string {
		return map[string]string{"KAAMDAR_DATABASE_URL": "postgres://127.0.0.1:1/none", "KAAMDAR_LOG_FORMAT": "xml"}[k]
	}}
	if code := a.run(context.Background(), []string{"serve"}); code != 1 || !strings.Contains(stderr.String(), "KAAMDAR_LOG_FORMAT") {
		t.Errorf("%d %q", code, stderr.String())
	}
}
