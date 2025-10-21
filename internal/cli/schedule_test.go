package cli

import (
	"strings"
	"testing"
)

func TestSchedule(t *testing.T) {
	kaamdar := ready(t)
	steps := []struct {
		args []string
		want string
	}{
		{[]string{"schedule", "add", "--zone", "Asia/Karachi", "daily", "0 9 * * *", "greet", `{"name":"Team"}`}, "next run"},
		{[]string{"schedule", "list"}, "Asia/Karachi"},
		{[]string{"schedule", "run", "daily"}, "will run now"},
		{[]string{"schedule", "remove", "daily"}, "removed"},
	}
	for _, step := range steps {
		if code, out, errs := kaamdar(step.args...); code != 0 || !strings.Contains(out, step.want) {
			t.Errorf("%v: %d %q %q", step.args, code, out, errs)
		}
	}
	for _, args := range [][]string{{"schedule"}, {"schedule", "add", "x"}, {"schedule", "remove", "daily"}} {
		if code, _, _ := kaamdar(args...); code != 1 {
			t.Errorf("%v: code %d", args, code)
		}
	}
}
