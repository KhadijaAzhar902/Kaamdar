package cli

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"kaamdar/internal/config"
	"kaamdar/internal/store"
	"kaamdar/internal/web"
)

// local reports whether an address can only be reached from this computer.
func local(address string) bool {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (a app) serve(ctx context.Context, args []string) error {
	f := a.flags("serve")
	address := f.String("addr", "127.0.0.1:8080", "address to listen on")
	if err := f.Parse(args); err != nil {
		return err
	}
	password := a.getenv("KAAMDAR_PASSWORD")
	if password == "" && !local(*address) {
		return errors.New("set KAAMDAR_PASSWORD before listening on an address that others can reach")
	}
	log, err := config.Logger(a.getenv, a.stderr)
	if err != nil {
		return err
	}
	return a.withStore(ctx, func(s *store.Store) error {
		handler := (&web.Server{Store: s, Logger: log, Password: password,
			Token: a.getenv("KAAMDAR_TOKEN")}).Handler()
		listener, err := net.Listen("tcp", *address)
		if err != nil {
			return err
		}
		fmt.Fprintf(a.stdout, "dashboard on http://%s\n", listener.Addr())
		return serveUntil(ctx, listener, handler)
	})
}

// serveUntil serves until ctx ends and then lets running requests finish.
func serveUntil(ctx context.Context, listener net.Listener, handler http.Handler) error {
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: time.Minute}
	stopped := make(chan error, 1)
	go func() {
		<-ctx.Done()
		grace, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		stopped <- server.Shutdown(grace)
	}()
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return <-stopped
}
