package cli

import "testing"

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
