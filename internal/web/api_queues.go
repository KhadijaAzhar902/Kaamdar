package web

import (
	"context"
	"errors"
	"net/http"
	"time"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

type apiQueueStats struct {
	Queue         string            `json:"queue"`
	Counts        map[job.State]int `json:"counts"`
	OldestSeconds float64           `json:"oldest_waiting_seconds"`
	Paused        bool              `json:"paused"`
	MaxRunning    int               `json:"max_running"`
	IntervalMS    int64             `json:"interval_ms"`
	MaxPerGroup   int               `json:"max_per_group"`
}

func (s *Server) apiQueues(w http.ResponseWriter, r *http.Request) {
	stats, err := s.Store.Stats(r.Context())
	if err != nil {
		s.apiFail(w, err)
		return
	}
	out := struct {
		Queues []apiQueueStats `json:"queues"`
	}{Queues: make([]apiQueueStats, 0, len(stats))}
	for _, q := range stats {
		counts := map[job.State]int{}
		for _, state := range job.States {
			counts[state] = q.Counts[state]
		}
		out.Queues = append(out.Queues, apiQueueStats{Queue: q.Queue, Counts: counts, OldestSeconds: q.Oldest.Seconds(),
			Paused: q.Paused, MaxRunning: q.MaxRunning, IntervalMS: q.Interval.Milliseconds(), MaxPerGroup: q.MaxPerGroup})
	}
	writeJSON(w, http.StatusOK, out)
}

// apiQueue pauses or resumes a queue.
func (s *Server) apiQueue(apply func(*store.Store, context.Context, string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.queueAnswer(w, apply(s.Store, r.Context(), r.PathValue("name")))
	}
}

// apiLimits changes the limits of a queue. A field that is left out stays as
// it is; 0 removes the limit.
func (s *Server) apiLimits(w http.ResponseWriter, r *http.Request) {
	var in struct {
		MaxRunning  *int   `json:"max_running"`
		IntervalMS  *int64 `json:"interval_ms"`
		MaxPerGroup *int   `json:"max_per_group"`
	}
	if !decode(w, r, &in) {
		return
	}
	name := r.PathValue("name")
	var err error
	if in.MaxRunning != nil {
		err = s.Store.Limit(r.Context(), name, *in.MaxRunning)
	}
	if err == nil && in.MaxPerGroup != nil {
		err = s.Store.LimitPerGroup(r.Context(), name, *in.MaxPerGroup)
	}
	if err == nil && in.IntervalMS != nil {
		err = s.Store.Pace(r.Context(), name, time.Duration(*in.IntervalMS)*time.Millisecond)
	}
	s.queueAnswer(w, err)
}

func (s *Server) queueAnswer(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, job.ErrInvalid):
		apiError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		s.apiFail(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

type apiWorker struct {
	ID          string    `json:"id"`
	Queues      []string  `json:"queues"`
	Kinds       []string  `json:"kinds"`
	Running     int       `json:"running"`
	Concurrency int       `json:"concurrency"`
	Version     string    `json:"version"`
	StartedAt   time.Time `json:"started_at"`
	SeenAt      time.Time `json:"seen_at"`
}

func (s *Server) apiWorkers(w http.ResponseWriter, r *http.Request) {
	workers, err := s.Store.Workers(r.Context(), store.Silent)
	if err != nil {
		s.apiFail(w, err)
		return
	}
	out := struct {
		Workers []apiWorker `json:"workers"`
	}{Workers: make([]apiWorker, 0, len(workers))}
	for _, x := range workers {
		out.Workers = append(out.Workers, apiWorker{ID: x.ID, Queues: x.Queues, Kinds: x.Kinds, Running: x.Running,
			Concurrency: x.Concurrency, Version: x.Version, StartedAt: x.StartedAt, SeenAt: x.SeenAt})
	}
	writeJSON(w, http.StatusOK, out)
}
