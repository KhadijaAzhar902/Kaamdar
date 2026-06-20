package cli

import (
	"strings"
	"testing"
)

func TestQueueCommands(t *testing.T) {
	kaamdar := ready(t)
	for _, args := range [][]string{{"pause", "mail"}, {"resume", "mail"}, {"limit", "mail", "2"}, {"pace", "mail", "200ms"}} {
		if code, _, errs := kaamdar(append([]string{"queue"}, args...)...); code != 0 {
			t.Errorf("%v: %s", args, errs)
		}
	}
	for _, args := range [][]string{{}, {"pause"}, {"limit", "mail", "many"}, {"pace", "mail", "soon"}, {"limit", "mail", "-1"}, {"dance", "mail"}} {
		if code, _, _ := kaamdar(append([]string{"queue"}, args...)...); code != 1 {
			t.Errorf("%v was accepted", args)
		}
	}
}

func TestLimitPerGroup(t *testing.T) {
	kaamdar := ready(t)
	if code, out, errs := kaamdar("queue", "limit-per-group", "mail", "2"); code != 0 || !strings.Contains(out, "done") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	kaamdar("enqueue", "--queue", "mail", "--group", "customer-7", "receipt")
	if _, out, _ := kaamdar("stats"); !strings.Contains(out, "2 per group") {
		t.Errorf("%q", out)
	}
}
