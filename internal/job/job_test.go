package job

import "testing"

func TestFinished(t *testing.T) {
	finished := map[State]bool{Done: true, Failed: true, Cancelled: true}
	for _, s := range States {
		if s.Finished() != finished[s] {
			t.Errorf("%s.Finished() = %v", s, s.Finished())
		}
	}
}
