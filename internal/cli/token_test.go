package cli

import (
	"strings"
	"testing"
)

func TestTokenCommands(t *testing.T) {
	kaamdar := ready(t)
	code, out, errs := kaamdar("token", "create", "ci", "write")
	if code != 0 || !strings.HasPrefix(out, "kd_") || !strings.Contains(out, "only time") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	if _, out, _ := kaamdar("token", "list"); !strings.Contains(out, "ci    write") || !strings.Contains(out, "never") {
		t.Errorf("%q", out)
	}
	if code, out, _ := kaamdar("token", "revoke", "ci"); code != 0 || !strings.Contains(out, "revoked") {
		t.Errorf("%d %q", code, out)
	}
	for _, args := range [][]string{{"token", "revoke", "ci"}, {"token", "create", "x", "root"}, {"token"}} {
		if code, _, _ := kaamdar(args...); code != 1 {
			t.Errorf("%v: %d", args, code)
		}
	}
}
