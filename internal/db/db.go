// Package db opens the PostgreSQL database that holds all state of Kaamdar.
package db

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Open connects to the database and fails early when it cannot be reached.
func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	return OpenFor(ctx, url, 0)
}

// OpenFor is Open with a pool of at least need connections, unless the
// address sets pool_max_conns itself.
func OpenFor(ctx context.Context, url string, need int) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("database address: %w", err)
	}
	if !strings.Contains(url, "pool_max_conns") && int(config.MaxConns) < need {
		config.MaxConns = int32(need)
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("database address: %w", err)
	}
	ping, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := pool.Ping(ping); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to the database: %w", err)
	}
	return pool, nil
}
