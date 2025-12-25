package main

import (
	"context"
	"errors"
	"net/http"
	"time"
)

const address = "127.0.0.1:8090"

// serve takes orders until ctx is cancelled.
func serve(ctx context.Context, s shop) error {
	server := &http.Server{Addr: address, Handler: s.routes(), ReadHeaderTimeout: 5 * time.Second}
	context.AfterFunc(ctx, func() {
		patience, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(patience)
	})
	s.log.Info("taking orders", "address", address)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
