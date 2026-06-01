package worker

import (
	"context"
	"testing"
	"time"

	"kaamdar/internal/job"
)

func TestAJobSleepsWithoutHoldingAWorker(t *testing.T) {
	w, s := newWorker(t)
	calls := 0
	w.Registry.Handle("remind", func(ctx context.Context, _ job.Job) error {
		if _, err := Step(ctx, "first", func(context.Context) (int, error) { calls++; return 1, nil }); err != nil {
			return err
		}
		if err := Sleep(ctx, "a-while", 300*time.Millisecond); err != nil {
			return err
		}
		return SetResult(ctx, "woke up")
	})
	added := add(t, s, job.New{Kind: "remind", MaxAttempts: 1})
	runOne(t, w)
	j := expect(t, s, added.ID, job.Ready)
	if j.Attempts != 0 || !j.RunAt.After(time.Now()) {
		t.Fatalf("%d attempts, runs at %v", j.Attempts, j.RunAt)
	}
	if runOne(t, w) {
		t.Fatal("the sleeping job ran at once")
	}
	time.Sleep(400 * time.Millisecond)
	runOne(t, w)
	if j := expect(t, s, added.ID, job.Done); string(j.Result) != `"woke up"` || calls != 1 || j.Attempts != 1 {
		t.Errorf("result %s, %d calls, %d attempts", j.Result, calls, j.Attempts)
	}
}

func TestSleepRefusesNonsense(t *testing.T) {
	w, s := newWorker(t)
	w.Registry.Handle("bad", func(ctx context.Context, _ job.Job) error {
		return Sleep(ctx, "", time.Second)
	})
	added := add(t, s, job.New{Kind: "bad"})
	runOne(t, w)
	expect(t, s, added.ID, job.Failed)
}
