package cli

import (
	"strings"
	"testing"
)

func TestCancelAndRetry(t *testing.T) {
	kaamdar := ready(t)
	kaamdar("enqueue", "greet")
	for _, step := range []struct{ command, want string }{
		{"cancel", "job 1 cancelled"},
		{"retry", "job 1 queued again"},
	} {
		if code, out, errs := kaamdar(step.command, "1"); code != 0 || !strings.Contains(out, step.want) {
			t.Errorf("%s: %d %q %q", step.command, code, out, errs)
		}
	}
	if code, _, errs := kaamdar("retry", "1"); code != 1 || !strings.Contains(errs, "not in a state") {
		t.Errorf("retry of a waiting job: %d %q", code, errs)
	}
}

func TestRetryAll(t *testing.T) {
	kaamdar := ready(t)
	kaamdar("enqueue", "greet")
	kaamdar("enqueue", "greet")
	kaamdar("cancel", "1")
	// Cancelled jobs were stopped on purpose and stay stopped
	code, out, errs := kaamdar("retry", "--all")
	if code != 0 || !strings.Contains(out, "0 jobs queued again") {
		t.Errorf("%d %q %q", code, out, errs)
	}
	if code, _, errs := kaamdar("retry", "--queue", "default"); code != 1 || !strings.Contains(errs, "usage") {
		t.Errorf("without --all: %d %q", code, errs)
	}
}

func TestCancelAll(t *testing.T) {
	kaamdar := ready(t)
	kaamdar("enqueue", "greet")
	kaamdar("enqueue", "--queue", "mail", "greet")
	if code, out, errs := kaamdar("cancel", "--all", "--queue", "mail"); code != 0 || !strings.Contains(out, "1 jobs cancelled") {
		t.Errorf("%d %q %q", code, out, errs)
	}
}
