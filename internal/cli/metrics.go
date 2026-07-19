package cli

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"kaamdar/internal/worker"
)

// serveMetrics answers Prometheus on addr until stop is called, and returns
// the full address. A wrong or busy
// address is reported at once, so the worker does not start without it.
func serveMetrics(ctx context.Context, addr string, m *worker.Metrics, log *slog.Logger) (string, func(), error) {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return "", nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", m)
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			log.Error("metrics server", "error", err)
		}
	}()
	address := "http://" + listener.Addr().String() + "/metrics"
	log.Info("metrics served", "address", address)
	return address, func() {
		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdown)
		<-done
	}, nil
}
