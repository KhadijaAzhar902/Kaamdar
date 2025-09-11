// Package testdb gives every test an empty schema in a real PostgreSQL server.
//
// Set KAAMDAR_TEST_DATABASE_URL to use a running server. Without it, a private server is
// downloaded once and started for the duration of the tests.
package testdb

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	neturl "net/url"
	"os"
	"path/filepath"
	"sync"
	"testing"

	embedded "github.com/fergusstrange/embedded-postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	once    sync.Once
	url     string
	private *embedded.EmbeddedPostgres
	dir     string
	failure error
)

// Main runs the tests of a package and stops the private server afterwards.
func Main(m *testing.M) {
	code := m.Run()
	if private != nil {
		_ = private.Stop()
		_ = os.RemoveAll(dir)
	}
	os.Exit(code)
}

func start() {
	if url = os.Getenv("KAAMDAR_TEST_DATABASE_URL"); url != "" {
		return
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		failure = err
		return
	}
	port := uint32(listener.Addr().(*net.TCPAddr).Port)
	_ = listener.Close()
	if dir, failure = os.MkdirTemp("", "kaamdar-pg-"); failure != nil {
		return
	}
	private = embedded.NewDatabase(embedded.DefaultConfig().
		Port(port).
		RuntimePath(filepath.Join(dir, "run")).
		Logger(io.Discard))
	if failure = private.Start(); failure != nil {
		private = nil
		return
	}
	url = fmt.Sprintf("postgres://postgres:postgres@127.0.0.1:%d/postgres?sslmode=disable", port)
}

// URL returns the address of a new, empty schema, for code that opens its own connections.
func URL(t testing.TB) string {
	t.Helper()
	pool := New(t)
	address, err := neturl.Parse(url)
	if err != nil {
		t.Fatal(err)
	}
	query := address.Query()
	query.Set("search_path", pool.Config().ConnConfig.RuntimeParams["search_path"])
	address.RawQuery = query.Encode()
	return address.String()
}

// New returns a pool whose connections only see a new, empty schema.
func New(t testing.TB) *pgxpool.Pool {
	t.Helper()
	once.Do(start)
	if failure != nil {
		t.Fatalf("start PostgreSQL: %v", failure)
	}
	ctx := context.Background()
	random := make([]byte, 8)
	_, _ = rand.Read(random)
	schema := "test_" + hex.EncodeToString(random)

	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema
	config.MaxConns = 8
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Logf("drop %s: %v", schema, err)
		}
		pool.Close()
	})
	return pool
}
