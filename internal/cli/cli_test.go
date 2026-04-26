package cli

import (
	"context"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		code   int
		stdout string
		stderr string
	}{
		{name: "version", args: []string{"version"}, code: 0, stdout: "kaamdar " + Version},
		{name: "no command", code: 2, stderr: "usage:"},
		{name: "unknown command", args: []string{"dance"}, code: 2, stderr: `unknown command "dance"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			if code := Run(context.Background(), tt.args, &stdout, &stderr); code != tt.code {
				t.Fatalf("exit code = %d, want %d", code, tt.code)
			}
			if !strings.Contains(stdout.String(), tt.stdout) || !strings.Contains(stderr.String(), tt.stderr) {
				t.Errorf("stdout = %q, stderr = %q", stdout.String(), stderr.String())
			}
		})
	}
}

func TestVersionWithDetails(t *testing.T) {
	var out, errs strings.Builder
	code := Run(context.Background(), []string{"version", "-v"}, &out, &errs)
	if code != 0 || !strings.Contains(out.String(), "go        go") {
		t.Errorf("%d %q", code, out.String())
	}
}
