package cli

import (
	"context"
	"strings"
	"testing"
	_ "time/tzdata"

	"kaamdar/internal/testdb"
)

func TestMain(m *testing.M) { testdb.Main(m) }

// newApp returns a command runner on an empty schema.
func newApp(t *testing.T) func(args ...string) (int, string, string) {
	t.Helper()
	url := testdb.URL(t)
	return func(args ...string) (int, string, string) {
		var stdout, stderr strings.Builder
		a := app{stdout: &stdout, stderr: &stderr, getenv: func(k string) string {
			if k == "KAAMDAR_DATABASE_URL" {
				return url
			}
			return ""
		}}
		code := a.run(context.Background(), args)
		return code, stdout.String(), stderr.String()
	}
}

func TestMigrate(t *testing.T) {
	kaamdar := newApp(t)
	code, out, errs := kaamdar("migrate")
	if code != 0 || !strings.Contains(out, "applied") {
		t.Fatalf("code %d, %q, %q", code, out, errs)
	}
	if _, out, _ := kaamdar("migrate"); !strings.Contains(out, "applied 0 ") {
		t.Errorf("second run: %q", out)
	}
}
