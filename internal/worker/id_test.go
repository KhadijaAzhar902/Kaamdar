package worker

import (
	"testing"

	"kaamdar/internal/job"
)

func TestEveryWorkerHasItsOwnName(t *testing.T) {
	if NewID() == NewID() {
		t.Error("two names are equal")
	}
}

func TestTheJobRemembersItsWorker(t *testing.T) {
	w, s := newWorker(t)
	w.ID = "kitchen-1"
	w.Registry.Handle("greet", nothing)
	added := add(t, s, job.New{Kind: "greet"})
	runOne(t, w)
	if j := expect(t, s, added.ID, job.Done); j.LeaseOwner != "kitchen-1" {
		t.Errorf("owner = %q", j.LeaseOwner)
	}
}
