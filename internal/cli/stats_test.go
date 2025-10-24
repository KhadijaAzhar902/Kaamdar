package cli

import (
	"strings"
	"testing"
)

func TestStats(t *testing.T) {
	kaamdar := ready(t)
	kaamdar("enqueue", "--queue", "mail", "greet")
	code, out, errs := kaamdar("stats")
	if code != 0 || !strings.Contains(out, "mail") || !strings.Contains(out, "CANCELLED") {
		t.Errorf("%d %q %q", code, out, errs)
	}
}
