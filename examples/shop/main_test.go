package main

import (
	"context"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"kaamdar"
	"kaamdar/internal/testdb"
)

func TestMain(m *testing.M) { testdb.Main(m) }

func newShop(t *testing.T) shop {
	t.Helper()
	ctx := context.Background()
	client, err := kaamdar.Open(ctx, testdb.URL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(client.Close)
	if err := client.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Pool().Exec(ctx, schema); err != nil {
		t.Fatal(err)
	}
	return shop{client: client, log: slog.New(slog.NewTextHandler(io.Discard, nil))}
}

func order(s shop, body string) int {
	w := httptest.NewRecorder()
	s.routes().ServeHTTP(w, httptest.NewRequest("POST", "/orders", strings.NewReader(body)))
	return w.Code
}

func count(t *testing.T, s shop, query string) (n int) {
	t.Helper()
	if err := s.client.Pool().QueryRow(context.Background(), query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestAnOrderAndItsJobAreSavedTogether(t *testing.T) {
	s := newShop(t)
	if code := order(s, `{"email":"a@example.com","rupees":500}`); code != 202 {
		t.Fatal(code)
	}
	if code := order(s, `{"email":"a@example.com","rupees":0}`); code != 400 {
		t.Error(code)
	}
	if orders, jobs := count(t, s, "SELECT count(*) FROM shop_orders"), count(t, s, "SELECT count(*) FROM jobs"); orders != 1 || jobs != 1 {
		t.Errorf("%d orders, %d jobs", orders, jobs)
	}
}

func TestTheWorkerFinishesAnOrder(t *testing.T) {
	s := newShop(t)
	if code := order(s, `{"email":"a@example.com","rupees":500}`); code != 202 {
		t.Fatal(code)
	}
	var registry kaamdar.Registry
	registry.Handle("order", s.handle)
	w := s.client.NewWorker(&registry)
	w.Logger = s.log
	if ran, err := w.RunOne(context.Background()); !ran || err != nil {
		t.Fatal(ran, err)
	}
	if n := count(t, s, "SELECT count(*) FROM shop_orders WHERE status = 'done'"); n != 1 {
		t.Errorf("%d orders done", n)
	}
}
