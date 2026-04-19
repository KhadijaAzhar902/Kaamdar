package cli

import (
	"strings"
	"testing"
)

func TestWorkersWhenNoneRun(t *testing.T) {
	kaamdar := ready(t)
	if code, out, errs := kaamdar("workers"); code != 0 || !strings.Contains(out, "no workers") {
		t.Errorf("%d %q %q", code, out, errs)
	}
}
