package worker

import (
	"context"
	"strings"
	"testing"

	"kaamdar/internal/job"
)

func TestAHandlerSavesAResult(t *testing.T) {
	w, s := newWorker(t)
	w.Registry.Handle("count", func(ctx context.Context, _ job.Job) error {
		return SetResult(ctx, map[string]int{"rows": 42})
	})
	added := add(t, s, job.New{Kind: "count"})
	runOne(t, w)
	if j := expect(t, s, added.ID, job.Done); string(j.Result) != `{"rows": 42}` {
		t.Errorf("result %s", j.Result)
	}
}

func TestATooLargeResultFailsTheJob(t *testing.T) {
	w, s := newWorker(t)
	w.Registry.Handle("huge", func(ctx context.Context, _ job.Job) error {
		return SetResult(ctx, strings.Repeat("x", 300*1024))
	})
	added := add(t, s, job.New{Kind: "huge"})
	runOne(t, w)
	expect(t, s, added.ID, job.Failed)
	if err := SetResult(context.Background(), 1); err == nil {
		t.Error("SetResult worked outside a handler")
	}
}

func TestAJoinReadsTheResultsItWaitedFor(t *testing.T) {
	w, s := newWorker(t)
	w.Registry.Handle("part", func(ctx context.Context, j job.Job) error {
		return SetResult(ctx, len(j.Payload))
	})
	var total int
	w.Registry.Handle("join", func(ctx context.Context, _ job.Job) error {
		results, err := DependencyResults(ctx)
		if err != nil {
			return err
		}
		for _, r := range results {
			total += int(r[0] - '0')
		}
		return nil
	})
	a := add(t, s, job.New{Kind: "part", Payload: []byte(`"abc"`)})
	b := add(t, s, job.New{Kind: "part", Payload: []byte(`"ab"`)})
	join := add(t, s, job.New{Kind: "join", After: []int64{a.ID, b.ID}})
	for runOne(t, w) {
	}
	expect(t, s, join.ID, job.Done)
	if total != 9 {
		t.Errorf("total %d", total)
	}
}
