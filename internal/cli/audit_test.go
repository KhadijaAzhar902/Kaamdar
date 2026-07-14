package cli

import (
	"strings"
	"testing"
)

func TestCommandsAreAudited(t *testing.T) {
	kaamdar := ready(t)
	kaamdar("enqueue", "greet")
	kaamdar("cancel", "1")
	kaamdar("queue", "pause", "mail")
	kaamdar("token", "create", "ci", "read")
	_, out, errs := kaamdar("audit")
	for _, want := range []string{"create token  token ci", "pause", "queue mail", "cancel        job 1"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s%s", want, out, errs)
		}
	}
	if strings.Contains(out, "enqueue") {
		t.Error("adding a job was audited")
	}
}
