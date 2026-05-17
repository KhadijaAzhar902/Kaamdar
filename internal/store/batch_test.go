package store

import (
	"context"
	"errors"
	"testing"

	"kaamdar/internal/job"
)

func TestABatchIsAddedWithItsJoin(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	existing := enqueue(t, s, job.New{UniqueKey: "k"})
	jobs := []job.New{{Kind: "a"}, {Kind: "b", UniqueKey: "k"}, {Kind: "c", Queue: "mail"}}
	ids, then, err := s.EnqueueBatch(ctx, Batch{Jobs: jobs, Then: &job.New{Kind: "join"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 3 || ids[1] != existing.ID || get(t, s, ids[2]).Queue != "mail" {
		t.Errorf("ids %v", ids)
	}
	if then == nil || then.State != job.Waiting || then.Pending != 3 {
		t.Fatalf("join %+v", then)
	}
}

func TestABadBatchAddsNothing(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	for name, b := range map[string]Batch{
		"empty":     {},
		"bad job":   {Jobs: []job.New{{Kind: "a"}, {Kind: "Bad Kind"}}},
		"bad join":  {Jobs: []job.New{{Kind: "a"}}, Then: &job.New{Kind: "Bad Kind"}},
		"waits too": {Jobs: []job.New{{Kind: "a", After: []int64{1}}}},
	} {
		if _, _, err := s.EnqueueBatch(ctx, b); !errors.Is(err, job.ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if n := count(t, s, job.Ready); n != 0 {
		t.Errorf("%d jobs were added", n)
	}
}
