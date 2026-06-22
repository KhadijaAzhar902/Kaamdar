package kaamdar_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"kaamdar"
	"kaamdar/internal/testdb"
)

func TestMain(m *testing.M) { testdb.Main(m) }

// newClient uses only what a program outside this module can use, apart from
// the test database.
func newClient(t *testing.T) *kaamdar.Client {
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
	return client
}

func TestAddAndReadAJob(t *testing.T) {
	ctx := context.Background()
	client := newClient(t)
	added, err := client.Enqueue(ctx, kaamdar.NewJob{Kind: "greet"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := client.Get(ctx, added.ID)
	if err != nil || got.State != kaamdar.Ready {
		t.Errorf("%+v, %v", got, err)
	}
	if _, err := client.Get(ctx, added.ID+1); !errors.Is(err, kaamdar.ErrNotFound) {
		t.Error(err)
	}
}

func TestAWorkerRunsAMultiStepJob(t *testing.T) {
	ctx := context.Background()
	client := newClient(t)
	var registry kaamdar.Registry
	calls := 0
	registry.Handle("two", func(ctx context.Context, _ kaamdar.Job) error {
		first, err := kaamdar.Step(ctx, "first", func(context.Context) (int, error) { calls++; return 41, nil })
		if err != nil {
			return err
		}
		_, err = kaamdar.Step(ctx, "second", func(context.Context) (int, error) { return first + 1, nil })
		return err
	})
	added, err := client.Enqueue(ctx, kaamdar.NewJob{Kind: "two"})
	if err != nil {
		t.Fatal(err)
	}
	if ran, err := client.NewWorker(&registry).RunOne(ctx); !ran || err != nil {
		t.Fatal(ran, err)
	}
	if got, _ := client.Get(ctx, added.ID); got.State != kaamdar.Done || calls != 1 {
		t.Errorf("state %s, %d calls", got.State, calls)
	}
}

func TestAJobFollowsItsTransaction(t *testing.T) {
	ctx := context.Background()
	client := newClient(t)
	for _, commit := range []bool{false, true} {
		tx, err := client.Pool().Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		added, err := client.EnqueueTx(ctx, tx, kaamdar.NewJob{Kind: "greet"})
		if err != nil {
			t.Fatal(err)
		}
		if commit {
			err = tx.Commit(ctx)
		} else {
			err = tx.Rollback(ctx)
		}
		if err != nil {
			t.Fatal(err)
		}
		if _, err := client.Get(ctx, added.ID); (err == nil) != commit {
			t.Errorf("commit %v: %v", commit, err)
		}
	}
}

func TestManageJobsAndSchedules(t *testing.T) {
	ctx := context.Background()
	client := newClient(t)
	added, err := client.Enqueue(ctx, kaamdar.NewJob{Kind: "greet"})
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Cancel(ctx, added.ID); err != nil {
		t.Fatal(err)
	}
	if err := client.RunAgain(ctx, added.ID); err != nil {
		t.Fatal(err)
	}
	if err := client.PutSchedule(ctx, kaamdar.Schedule{Name: "daily", Cron: "0 9 * * *", Kind: "greet"}); err != nil {
		t.Fatal(err)
	}
	if err := client.DeleteSchedule(ctx, "daily"); err != nil {
		t.Error(err)
	}
}

func TestTheDashboardCanBeMounted(t *testing.T) {
	client := newClient(t)
	handler := client.Handler(kaamdar.Dashboard{Password: "secret"})
	for path, want := range map[string]int{"/healthz": 200, "/": 401} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
}

func TestListAndBulkChanges(t *testing.T) {
	ctx := context.Background()
	client := newClient(t)
	for range 3 {
		if _, err := client.Enqueue(ctx, kaamdar.NewJob{Kind: "greet"}); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := client.CancelMatching(ctx, kaamdar.Match{Kind: "greet"}); err != nil || n != 3 {
		t.Fatal(n, err)
	}
	jobs, err := client.List(ctx, kaamdar.Filter{State: kaamdar.Cancelled, Limit: 2})
	if err != nil || len(jobs) != 2 {
		t.Errorf("%d jobs, %v", len(jobs), err)
	}
}

func TestHistory(t *testing.T) {
	ctx := context.Background()
	client := newClient(t)
	added, err := client.Enqueue(ctx, kaamdar.NewJob{Kind: "greet"})
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Cancel(ctx, added.ID); err != nil {
		t.Fatal(err)
	}
	events, err := client.History(ctx, added.ID)
	if err != nil || len(events) != 2 || events[1].State != kaamdar.Cancelled {
		t.Errorf("%+v, %v", events, err)
	}
}

func TestWorkersWhileOneRuns(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	client := newClient(t)
	var registry kaamdar.Registry
	registry.Handle("greet", func(context.Context, kaamdar.Job) error { return nil })
	w := client.NewWorker(&registry)
	done := make(chan error)
	go func() { done <- w.Run(ctx) }()
	defer func() {
		cancel()
		<-done
	}()
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if workers, err := client.Workers(context.Background()); err == nil && len(workers) == 1 {
			return
		}
	}
	t.Error("the worker was never listed")
}

func TestAWorkflowFromTheLibrary(t *testing.T) {
	ctx := context.Background()
	client := newClient(t)
	var registry kaamdar.Registry
	registry.Handle("square", func(ctx context.Context, j kaamdar.Job) error {
		var n int
		if err := json.Unmarshal(j.Payload, &n); err != nil {
			return kaamdar.Permanent(err)
		}
		return kaamdar.SetResult(ctx, n*n)
	})
	registry.Handle("sum", func(ctx context.Context, _ kaamdar.Job) error {
		results, err := kaamdar.DependencyResults(ctx)
		if err != nil {
			return err
		}
		total := 0
		for _, raw := range results {
			var n int
			if err := json.Unmarshal(raw, &n); err != nil {
				return err
			}
			total += n
		}
		return kaamdar.SetResult(ctx, total)
	})
	var parts []int64
	for _, n := range []string{"1", "2", "3"} {
		j, err := client.Enqueue(ctx, kaamdar.NewJob{Kind: "square", Payload: json.RawMessage(n)})
		if err != nil {
			t.Fatal(err)
		}
		parts = append(parts, j.ID)
	}
	sum, err := client.Enqueue(ctx, kaamdar.NewJob{Kind: "sum", After: parts})
	if err != nil || sum.State != kaamdar.Waiting {
		t.Fatal(sum.State, err)
	}
	w := client.NewWorker(&registry)
	for {
		ran, err := w.RunOne(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if !ran {
			break
		}
	}
	if got, _ := client.Get(ctx, sum.ID); string(got.Result) != "14" {
		t.Errorf("%s %s", got.State, got.Result)
	}
}

func TestABatchFromTheLibrary(t *testing.T) {
	ctx := context.Background()
	client := newClient(t)
	ids, then, err := client.EnqueueBatch(ctx, kaamdar.Batch{
		Jobs: []kaamdar.NewJob{{Kind: "resize"}, {Kind: "resize"}},
		Then: &kaamdar.NewJob{Kind: "publish"},
	})
	if err != nil || len(ids) != 2 || then.Pending != 2 {
		t.Errorf("%v %+v %v", ids, then, err)
	}
}

func TestSleepAndSignalsFromTheLibrary(t *testing.T) {
	ctx := context.Background()
	client := newClient(t)
	var registry kaamdar.Registry
	registry.Handle("order", func(ctx context.Context, _ kaamdar.Job) error {
		if err := kaamdar.Sleep(ctx, "cooling-off", time.Millisecond); err != nil {
			return err
		}
		ok, _, err := kaamdar.WaitForSignal[bool](ctx, "paid", time.Hour)
		if err != nil {
			return err
		}
		return kaamdar.SetResult(ctx, ok)
	})
	added, err := client.Enqueue(ctx, kaamdar.NewJob{Kind: "order"})
	if err != nil {
		t.Fatal(err)
	}
	w := client.NewWorker(&registry)
	run := func() {
		for {
			ran, err := w.RunOne(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if !ran {
				return
			}
		}
	}
	run()
	time.Sleep(10 * time.Millisecond)
	run()
	if fresh, err := client.Signal(ctx, added.ID, "paid", true); !fresh || err != nil {
		t.Fatal(fresh, err)
	}
	run()
	got, _ := client.Get(ctx, added.ID)
	if signals, _ := client.Signals(ctx, added.ID); got.State != kaamdar.Done || string(got.Result) != "true" || len(signals) != 1 {
		t.Errorf("%s %s %d", got.State, got.Result, len(signals))
	}
}

func TestControlQueuesFromTheLibrary(t *testing.T) {
	ctx := context.Background()
	client := newClient(t)
	for _, step := range []func() error{
		func() error { return client.Pause(ctx, "mail") },
		func() error { return client.Limit(ctx, "mail", 4) },
		func() error { return client.LimitPerGroup(ctx, "mail", 1) },
		func() error { return client.Pace(ctx, "mail", time.Second) },
	} {
		if err := step(); err != nil {
			t.Fatal(err)
		}
	}
	queues, err := client.Queues(ctx)
	if err != nil || len(queues) != 1 || !queues[0].Paused || queues[0].MaxPerGroup != 1 || queues[0].Interval != time.Second {
		t.Errorf("%+v %v", queues, err)
	}
	if err := client.Resume(ctx, "mail"); err != nil {
		t.Error(err)
	}
}
