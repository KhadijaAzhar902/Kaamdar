package cli

import (
	"strings"
	"testing"
)

func TestSignal(t *testing.T) {
	kaamdar := ready(t)
	kaamdar("enqueue", "publish")
	for _, step := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"signal", "1", "approved", `{"by":"Sana"}`}, 0, "signal approved sent to job 1"},
		{[]string{"signal", "1", "approved"}, 0, "already had signal approved"},
		{[]string{"signal", "1"}, 1, "usage"},
		{[]string{"signal", "9", "approved"}, 1, "job not found"},
	} {
		code, out, errs := kaamdar(step.args...)
		if code != step.code || !strings.Contains(out+errs, step.want) {
			t.Errorf("%v: %d %q %q", step.args, code, out, errs)
		}
	}
	if _, out, _ := kaamdar("show", "1"); !strings.Contains(out, `signal:   approved {"by": "Sana"}`) {
		t.Errorf("%q", out)
	}
}
