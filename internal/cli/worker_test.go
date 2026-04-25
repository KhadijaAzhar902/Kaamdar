package cli

import (
	"context"
	"strings"
	"testing"
	"time"

	"kaamdar/internal/testdb"
)

func TestWorkerRunsQueuedJobs(t *testing.T) {
	url := testdb.URL(t)
	getenv := func(key string) string {
		if key == "KAAMDAR_DATABASE_URL" {
			return url
		}
		return ""
	}
	var out, errs strings.Builder
	a := app{stdout: &out, stderr: &errs, getenv: getenv}
	a.run(context.Background(), []string{"migrate"})
	a.run(context.Background(), []string{"enqueue", "greet", `{"name":"Sana"}`})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	exit := make(chan int, 1)
	var said strings.Builder
	go func() {
		running := app{stdout: &said, stderr: &said, getenv: getenv}
		exit <- running.run(ctx, []string{"worker"})
	}()
	// Wait for the job instead of a fixed time, which a busy machine may miss
	for end := time.Now().Add(time.Minute); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		out.Reset()
		a.run(context.Background(), []string{"show", "1"})
		if strings.Contains(out.String(), "job 1: done") {
			break
		}
	}
	cancel()
	if code := <-exit; code != 0 {
		t.Fatal(said.String())
	}
	out.Reset()
	a.run(context.Background(), []string{"show", "1"})
	if !strings.Contains(out.String(), "job 1: done") {
		t.Errorf("show: %q\n%s", out.String(), errs.String())
	}
}

func TestWorkerRefusesBadSettings(t *testing.T) {
	kaamdar := newApp(t)
	for _, args := range [][]string{{"--lease", "1s"}, {"--grace", "0s"}, {"--concurrency", "0"}} {
		code, _, errs := kaamdar(append([]string{"worker"}, args...)...)
		if code != 1 || !strings.Contains(errs, "must be") {
			t.Errorf("%v: %d %q", args, code, errs)
		}
	}
}
