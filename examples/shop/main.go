// Command shop is a small example: it takes orders over HTTP and handles them
// in the background. An order and its job are saved in one transaction.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"

	"kaamdar"
)

const schema = `CREATE TABLE IF NOT EXISTS shop_orders (
	id     bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	email  text NOT NULL,
	rupees integer NOT NULL CHECK (rupees > 0),
	status text NOT NULL DEFAULT 'received'
)`

type shop struct {
	client *kaamdar.Client
	log    *slog.Logger
}

// takeOrder saves the order and the job that handles it, both or neither.
func (s shop) takeOrder(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email  string `json:"email"`
		Rupees int    `json:"rupees"`
	}
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in)
	if err != nil || in.Email == "" || in.Rupees <= 0 {
		http.Error(w, "send an email and a positive number of rupees", http.StatusBadRequest)
		return
	}
	id, err := s.save(r.Context(), in.Email, in.Rupees)
	if err != nil {
		s.log.Error("take order", "error", err)
		http.Error(w, "the order was not accepted", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(map[string]int64{"order": id})
}

func (s shop) save(ctx context.Context, email string, rupees int) (int64, error) {
	tx, err := s.client.Pool().Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }() // does nothing after a commit
	var id int64
	err = tx.QueryRow(ctx, "INSERT INTO shop_orders (email, rupees) VALUES ($1, $2) RETURNING id",
		email, rupees).Scan(&id)
	if err != nil {
		return 0, err
	}
	payload, err := json.Marshal(map[string]int64{"order": id})
	if err != nil {
		return 0, err
	}
	_, err = s.client.EnqueueTx(ctx, tx, kaamdar.NewJob{
		Kind: "order", Payload: payload, UniqueKey: "order-" + strconv.FormatInt(id, 10),
	})
	if err != nil {
		return 0, err
	}
	return id, tx.Commit(ctx)
}

func (s shop) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", s.takeOrder)
	return mux
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(ctx, log); err != nil {
		log.Error("shop", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, log *slog.Logger) error {
	client, err := kaamdar.Open(ctx, os.Getenv("KAAMDAR_DATABASE_URL"))
	if err != nil {
		return err
	}
	defer client.Close()
	if err := client.Migrate(ctx); err != nil {
		return err
	}
	if _, err := client.Pool().Exec(ctx, schema); err != nil {
		return err
	}
	s := shop{client: client, log: log}
	registry := &kaamdar.Registry{}
	registry.Handle("order", s.handle)
	w := client.NewWorker(registry)
	w.Logger = log
	stopped := make(chan error, 1)
	working, stop := context.WithCancel(ctx)
	defer stop()
	go func() { stopped <- w.Run(working) }()
	err = serve(ctx, s)
	stop()
	return errors.Join(err, <-stopped)
}
