package main

import (
	"context"
	"encoding/json"

	"kaamdar"
)

// handle charges an order and sends its receipt. No real money or mail is
// involved: both actions only write to the log.
func (s shop) handle(ctx context.Context, j kaamdar.Job) error {
	var p struct {
		Order int64 `json:"order"`
	}
	if err := json.Unmarshal(j.Payload, &p); err != nil {
		return kaamdar.Permanent(err)
	}
	payment, err := kaamdar.Step(ctx, "charge", func(ctx context.Context) (string, error) {
		// A real payment service would get this key and refuse to charge twice
		key := kaamdar.IdempotencyKey(ctx, "charge")
		s.log.Info("charging", "order", p.Order, "key", key)
		return "paid-" + key, s.mark(ctx, p.Order, "paid")
	})
	if err != nil {
		return err
	}
	_, err = kaamdar.Step(ctx, "receipt", func(ctx context.Context) (bool, error) {
		s.log.Info("sending receipt", "order", p.Order, "payment", payment)
		return true, s.mark(ctx, p.Order, "done")
	})
	return err
}

func (s shop) mark(ctx context.Context, order int64, status string) error {
	_, err := s.client.Pool().Exec(ctx, "UPDATE shop_orders SET status = $2 WHERE id = $1", order, status)
	return err
}
