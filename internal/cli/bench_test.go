package cli

import (
	"strings"
	"testing"
)

func TestBench(t *testing.T) {
	kaamdar := ready(t)
	code, out, errs := kaamdar("bench", "--jobs", "300", "--concurrency", "4")
	if code != 0 || !strings.Contains(out, "added 300 jobs") || !strings.Contains(out, "ran 300 jobs with 4 at once") {
		t.Fatalf("%d %s %s", code, out, errs)
	}
	if _, out, _ := kaamdar("stats"); strings.Contains(out, "kaamdar-bench") {
		t.Errorf("bench jobs were left behind:\n%s", out)
	}
	kaamdar("enqueue", "--queue", "busy", "greet")
	if code, _, errs := kaamdar("bench", "--queue", "busy", "--jobs", "10"); code != 1 || !strings.Contains(errs, "empty queue") {
		t.Errorf("%d %s", code, errs)
	}
	if _, out, _ := kaamdar("list"); !strings.Contains(out, "greet") {
		t.Error("bench touched a queue in use")
	}
}
