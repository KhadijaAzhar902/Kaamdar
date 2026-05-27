package cli

import (
	"strings"
	"testing"
)

func TestListAndShow(t *testing.T) {
	kaamdar := ready(t)
	kaamdar("enqueue", "greet", `{"name":"Hira"}`)
	kaamdar("enqueue", "--queue", "mail", "receipt")

	_, out, _ := kaamdar("list", "--queue", "mail")
	if !strings.Contains(out, "receipt") || strings.Contains(out, "greet") {
		t.Errorf("list: %q", out)
	}
	_, out, _ = kaamdar("show", "1")
	if !strings.Contains(out, "history:") {
		t.Errorf("no history: %q", out)
	}
	if !strings.Contains(out, "job 1: ready") || !strings.Contains(out, `{"name": "Hira"}`) {
		t.Errorf("show: %q", out)
	}
}

func TestListAndShowExplainMistakes(t *testing.T) {
	kaamdar := ready(t)
	for want, args := range map[string][]string{
		"unknown state": {"list", "--state", "sleeping"},
		"usage:":        {"show", "abc"},
		"job not found": {"show", "99"},
	} {
		code, _, errs := kaamdar(args...)
		if code != 1 || !strings.Contains(errs, want) {
			t.Errorf("%v: code %d, stderr %q", args, code, errs)
		}
	}
}

func TestEnqueueAfterOtherJobs(t *testing.T) {
	kaamdar := ready(t)
	kaamdar("enqueue", "resize")
	kaamdar("enqueue", "resize")
	if code, out, errs := kaamdar("enqueue", "--after", "1,2", "publish"); code != 0 || !strings.Contains(out, "added job 3, waiting for 2 jobs") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	if _, out, _ := kaamdar("show", "3"); !strings.Contains(out, "waits for: 1 (ready), 2 (ready)") {
		t.Errorf("%q", out)
	}
	if code, _, errs := kaamdar("enqueue", "--after", "x", "publish"); code != 2 && code != 1 || !strings.Contains(errs, "not a job number") {
		t.Errorf("%d %q", code, errs)
	}
}
