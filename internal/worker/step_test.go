package worker

import (
	"context"
	"errors"
	"testing"
	"time"

	"kaamdar/internal/job"
	"kaamdar/internal/retry"
)

func TestARetryDoesNotRepeatFinishedSteps(t *testing.T) {
	w, s := newWorker(t)
	w.Backoff = retry.Policy{Base: time.Millisecond, Max: time.Millisecond}
	charges, sends := 0, 0
	var receipt string
	w.Registry.Handle("order", func(ctx context.Context, _ job.Job) error {
		id, err := Step(ctx, "charge", func(context.Context) (string, error) {
			charges++
			return "payment-7", nil
		})
		if err != nil {
			return err
		}
		receipt, err = Step(ctx, "receipt", func(context.Context) (string, error) {
			if sends++; sends == 1 {
				return "", errors.New("mail server is down")
			}
			return "sent for " + id, nil
		})
		return err
	})
	added := add(t, s, job.New{Kind: "order"})
	runOne(t, w)
	expect(t, s, added.ID, job.Ready)
	time.Sleep(10 * time.Millisecond)
	runOne(t, w)
	expect(t, s, added.ID, job.Done)
	if charges != 1 || sends != 2 || receipt != "sent for payment-7" {
		t.Errorf("charges %d, sends %d, %q", charges, sends, receipt)
	}
}

func TestStepNamesMustBeUnique(t *testing.T) {
	w, s := newWorker(t)
	w.Registry.Handle("twice", func(ctx context.Context, _ job.Job) error {
		one := func(context.Context) (int, error) { return 1, nil }
		if _, err := Step(ctx, "a", one); err != nil {
			return err
		}
		_, err := Step(ctx, "a", one)
		return err
	})
	added := add(t, s, job.New{Kind: "twice"})
	runOne(t, w)
	expect(t, s, added.ID, job.Failed)
}

func TestStepOutsideAHandler(t *testing.T) {
	if _, err := Step(context.Background(), "a", func(context.Context) (int, error) { return 0, nil }); err == nil {
		t.Error("want an error")
	}
}

func TestTheIdempotencyKeySurvivesARetry(t *testing.T) {
	w, s := newWorker(t)
	w.Backoff = retry.Policy{Base: time.Millisecond, Max: time.Millisecond}
	var keys []string
	w.Registry.Handle("pay", func(ctx context.Context, _ job.Job) error {
		keys = append(keys, IdempotencyKey(ctx, "charge"))
		if len(keys) == 1 {
			return errors.New("timeout, did it go through?")
		}
		return nil
	})
	added := add(t, s, job.New{Kind: "pay"})
	runOne(t, w)
	time.Sleep(10 * time.Millisecond)
	runOne(t, w)
	expect(t, s, added.ID, job.Done)
	if len(keys) != 2 || keys[0] != keys[1] || keys[0] == "" {
		t.Errorf("keys = %q", keys)
	}
}
