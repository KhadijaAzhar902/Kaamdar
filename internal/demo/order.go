package demo

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"kaamdar/internal/job"
	"kaamdar/internal/worker"
)

type order struct {
	Number string
	Rupees int
	Email  string
}

// orderHandler charges a customer and then sends a receipt. No real money or
// mail is involved: both actions only write to the log.
func orderHandler(log *slog.Logger) worker.Handler {
	return func(ctx context.Context, j job.Job) error {
		var o order
		if err := json.Unmarshal(j.Payload, &o); err != nil {
			return worker.Permanent(err)
		}
		if o.Number == "" || o.Rupees <= 0 || o.Email == "" {
			return worker.Permanent(errors.New("an order needs a number, rupees and email"))
		}
		payment, err := worker.Step(ctx, "charge", func(ctx context.Context) (string, error) {
			// A real payment service would get this key and refuse to charge twice
			key := worker.IdempotencyKey(ctx, "charge")
			log.Info("charging", "order", o.Number, "rupees", o.Rupees, "key", key)
			return "pay-" + o.Number, nil
		})
		if err != nil {
			return err
		}
		_, err = worker.Step(ctx, "receipt", func(context.Context) (bool, error) {
			log.Info("sending receipt", "to", o.Email, "payment", payment)
			return true, nil
		})
		return err
	}
}
