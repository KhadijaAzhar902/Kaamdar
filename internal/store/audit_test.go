package store

import (
	"context"
	"testing"
)

func TestTheAuditLogKeepsTheNewestFirst(t *testing.T) {
	ctx := context.Background()
	s := newStore(t)
	for _, target := range []string{"job 1", "job 2", "job 3"} {
		if err := s.Record(ctx, "dashboard", "cancel", target, ""); err != nil {
			t.Fatal(err)
		}
	}
	page, err := s.Audit(ctx, 0, 2)
	if err != nil || len(page) != 2 || page[0].Target != "job 3" {
		t.Fatalf("%+v %v", page, err)
	}
	rest, err := s.Audit(ctx, page[1].ID, 2)
	if err != nil || len(rest) != 1 || rest[0].Target != "job 1" || rest[0].Actor != "dashboard" {
		t.Errorf("%+v %v", rest, err)
	}
}
