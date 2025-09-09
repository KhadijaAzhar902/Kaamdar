// Package worker runs jobs.
package worker

import (
	"context"
	"fmt"
	"sort"

	"kaamdar/internal/job"
)

// Handler does the work of one job. An error means the attempt failed.
type Handler func(ctx context.Context, j job.Job) error

// Registry knows which handler runs which kind of job.
type Registry struct {
	handlers map[string]Handler
}

// Handle sets the handler of a kind. It panics on a bad or repeated name,
// because that is a mistake in the program itself.
func (r *Registry) Handle(kind string, h Handler) {
	if !job.ValidName(kind) || h == nil {
		panic(fmt.Sprintf("worker: invalid handler for kind %q", kind))
	}
	if _, ok := r.handlers[kind]; ok {
		panic(fmt.Sprintf("worker: kind %q already has a handler", kind))
	}
	if r.handlers == nil {
		r.handlers = map[string]Handler{}
	}
	r.handlers[kind] = h
}

// Lookup returns the handler of a kind.
func (r *Registry) Lookup(kind string) (Handler, bool) {
	h, ok := r.handlers[kind]
	return h, ok
}

// Kinds returns the registered kinds in alphabetical order.
func (r *Registry) Kinds() []string {
	kinds := make([]string, 0, len(r.handlers))
	for k := range r.handlers {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	return kinds
}
