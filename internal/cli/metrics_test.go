package cli

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"kaamdar/internal/worker"
)

func TestWorkerMetricsAreServed(t *testing.T) {
	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, _, err := serveMetrics(ctx, "not an address", &worker.Metrics{}, log); err == nil {
		t.Fatal("a wrong address was accepted")
	}
	address, stop, err := serveMetrics(ctx, "127.0.0.1:0", &worker.Metrics{}, log)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	resp, err := http.Get(address)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(body), "kaamdar_worker_running 0") {
		t.Errorf("%d %s", resp.StatusCode, body)
	}
}
