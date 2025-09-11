package cli

import (
	"strings"
	"testing"
)

// ready returns a command runner on a migrated database.
func ready(t *testing.T) func(args ...string) (int, string, string) {
	t.Helper()
	kaamdar := newApp(t)
	if code, _, errs := kaamdar("migrate"); code != 0 {
		t.Fatal(errs)
	}
	return kaamdar
}

func TestEnqueue(t *testing.T) {
	kaamdar := ready(t)
	code, out, errs := kaamdar("enqueue", "--queue", "mail", "greet", `{"name":"Bilal"}`)
	if code != 0 || out != "added job 1\n" {
		t.Fatalf("code %d, %q, %q", code, out, errs)
	}
}

func TestEnqueueExplainsMistakes(t *testing.T) {
	kaamdar := ready(t)
	for want, args := range map[string][]string{
		"usage:":              {"enqueue"},
		"payload is not JSON": {"enqueue", "greet", "{oops"},
		"kind":                {"enqueue", "Greet!"},
	} {
		code, _, errs := kaamdar(args...)
		if code != 1 || !strings.Contains(errs, want) {
			t.Errorf("%v: code %d, stderr %q", args, code, errs)
		}
	}
}
