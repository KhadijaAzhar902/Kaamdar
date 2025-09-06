package store

import (
	"context"
	"slices"
	"testing"

	"kaamdar/internal/job"
)

func ids(jobs []job.Job) []int64 {
	out := make([]int64, len(jobs))
	for i, j := range jobs {
		out[i] = j.ID
	}
	return out
}

func TestList(t *testing.T) {
	s := newStore(t)
	a := enqueue(t, s, job.New{Kind: "a"})
	b := enqueue(t, s, job.New{Kind: "b", Queue: "mail"})
	c := enqueue(t, s, job.New{Kind: "a", Queue: "mail"})

	tests := []struct {
		name   string
		filter Filter
		want   []int64
	}{
		{"all, newest first", Filter{}, []int64{c.ID, b.ID, a.ID}},
		{"by queue", Filter{Queue: "mail"}, []int64{c.ID, b.ID}},
		{"by kind", Filter{Kind: "a"}, []int64{c.ID, a.ID}},
		{"by state", Filter{State: job.Done}, []int64{}},
		{"next page", Filter{Before: c.ID, Limit: 1}, []int64{b.ID}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.List(context.Background(), tt.filter)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(ids(got), tt.want) {
				t.Errorf("got %v, want %v", ids(got), tt.want)
			}
		})
	}
}
