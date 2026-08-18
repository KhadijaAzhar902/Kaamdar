package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

// apiJob is a job as the API shows it. It is separate from job.Job, so that the
// inside can change without breaking the programs that call the API.
type apiJob struct {
	ID          int64           `json:"id"`
	Kind        string          `json:"kind"`
	Queue       string          `json:"queue"`
	State       job.State       `json:"state"`
	Attempts    int             `json:"attempts"`
	MaxAttempts int             `json:"max_attempts"`
	Priority    int             `json:"priority"`
	Payload     json.RawMessage `json:"payload"`
	Error       string          `json:"error,omitempty"`
	RunAt       time.Time       `json:"run_at"`
	CreatedAt   time.Time       `json:"created_at"`
	FinishedAt  *time.Time      `json:"finished_at,omitempty"`
	Pending     int             `json:"pending,omitempty"`
	Result      json.RawMessage `json:"result,omitempty"`
	Group       string          `json:"group,omitempty"`
}

func toAPI(j job.Job) apiJob {
	return apiJob{ID: j.ID, Kind: j.Kind, Queue: j.Queue, State: j.State, Attempts: j.Attempts,
		MaxAttempts: j.MaxAttempts, Priority: j.Priority, Payload: j.Payload, Error: j.LastError,
		RunAt: j.RunAt, CreatedAt: j.CreatedAt, FinishedAt: j.FinishedAt, Pending: j.Pending, Result: j.Result, Group: j.Group}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func apiError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// route is one endpoint of the API and the role it needs.
type route struct {
	pattern string
	role    store.Role
	handler http.HandlerFunc
	audit   string // the action written to the audit log, for changes made by hand
}

// apiRoutes lists every endpoint. openapi.json describes the same list; a test
// keeps the two in step.
func (s *Server) apiRoutes() []route {
	return []route{
		{"POST /api/jobs", store.RoleWrite, s.apiAdd, ""},
		{"GET /api/jobs", store.RoleRead, s.apiList, ""},
		{"POST /api/batches", store.RoleWrite, s.apiBatch, ""},
		{"GET /api/jobs/{id}", store.RoleRead, s.apiGet, ""},
		{"GET /api/jobs/{id}/events", store.RoleRead, s.apiEvents, ""},
		{"GET /api/jobs/{id}/signals", store.RoleRead, s.apiSignals, ""},
		{"POST /api/jobs/{id}/signals/{name}", store.RoleWrite, s.apiSignal, "signal"},
		{"POST /api/jobs/{id}/cancel", store.RoleWrite, s.apiChange((*store.Store).Cancel), "cancel"},
		{"POST /api/jobs/{id}/retry", store.RoleWrite, s.apiChange((*store.Store).RunAgain), "retry"},
		{"POST /api/jobs/bulk/retry-failed", store.RoleWrite, s.apiBulk((*store.Store).RetryFailed), "retry failed jobs"},
		{"POST /api/jobs/bulk/cancel", store.RoleWrite, s.apiBulk((*store.Store).CancelMatching), "cancel jobs"},
		{"GET /api/queues", store.RoleRead, s.apiQueues, ""},
		{"GET /api/workers", store.RoleRead, s.apiWorkers, ""},
		{"GET /api/audit", store.RoleAdmin, s.apiAudit, ""},
		{"POST /api/queues/{name}/pause", store.RoleAdmin, s.apiQueue((*store.Store).Pause), "pause"},
		{"POST /api/queues/{name}/resume", store.RoleAdmin, s.apiQueue((*store.Store).Resume), "resume"},
		{"PUT /api/queues/{name}/limits", store.RoleAdmin, s.apiLimits, "set limits"},
		{"GET /api/schedules", store.RoleRead, s.apiSchedules, ""},
		{"PUT /api/schedules/{name}", store.RoleAdmin, s.apiPutSchedule, "set schedule"},
		{"DELETE /api/schedules/{name}", store.RoleAdmin, s.apiDeleteSchedule, "delete schedule"},
		{"POST /api/schedules/{name}/run", store.RoleAdmin, s.apiRunSchedule, "run schedule"},
	}
}

// api returns the routes of the HTTP API. Every answer is JSON, errors included.
func (s *Server) api() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		apiError(w, http.StatusNotFound, "no such endpoint")
	})
	for _, r := range s.apiRoutes() {
		handler := r.handler
		if r.audit != "" {
			handler = s.audited(r.audit, handler)
		}
		mux.HandleFunc(r.pattern, require(r.role, handler))
	}
	return mux
}

// apiFail logs the reason and tells the caller nothing about the inside.
func (s *Server) apiFail(w http.ResponseWriter, err error) {
	s.log().Error("api request", "error", err)
	apiError(w, http.StatusInternalServerError, "internal error, see the server log")
}

func (s *Server) apiGet(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		apiError(w, http.StatusNotFound, "job not found")
		return
	}
	switch j, err := s.Store.Get(r.Context(), id); {
	case errors.Is(err, store.ErrNotFound):
		apiError(w, http.StatusNotFound, "job not found")
	case err != nil:
		s.apiFail(w, err)
	default:
		writeJSON(w, http.StatusOK, toAPI(j))
	}
}

// caller is who sent an API request, and what they may do.
type caller struct {
	name string
	role store.Role
}

type callerKey struct{}

// token lets a request through when it carries a valid token: KAAMDAR_TOKEN,
// which may do everything, or a token made with kaamdar token create.
func (s *Server) token(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		given, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || given == "" {
			apiError(w, http.StatusUnauthorized, "a valid token is needed")
			return
		}
		from := peer(r)
		if wait := s.guesses.wait(from); wait > 0 {
			refuse(w, wait, true)
			return
		}
		var who caller
		if s.Token != "" && same(given, s.Token) {
			who = caller{name: "KAAMDAR_TOKEN", role: store.RoleAdmin}
		} else {
			t, err := s.Store.Authenticate(r.Context(), given)
			if errors.Is(err, store.ErrNotFound) {
				s.guesses.fail(from)
				apiError(w, http.StatusUnauthorized, "a valid token is needed")
				return
			}
			if err != nil {
				s.apiFail(w, err)
				return
			}
			who = caller{name: "token " + t.Name, role: t.Role}
		}
		next(w, r.WithContext(context.WithValue(r.Context(), callerKey{}, who)))
	})
}

// require refuses a request whose token has a role below need.
func require(need store.Role, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		who, _ := r.Context().Value(callerKey{}).(caller)
		if !who.role.Allows(need) {
			apiError(w, http.StatusForbidden, "this needs a token with the role "+string(need))
			return
		}
		next(w, r)
	}
}

// apiNew is the body of a request that adds a job.
type apiNew struct {
	Kind           string          `json:"kind"`
	Queue          string          `json:"queue"`
	Payload        json.RawMessage `json:"payload"`
	Priority       int             `json:"priority"`
	MaxAttempts    int             `json:"max_attempts"`
	DelaySeconds   int             `json:"delay_seconds"`
	TimeoutSeconds int             `json:"timeout_seconds"`
	UniqueKey      string          `json:"unique_key"`
	After          []int64         `json:"after"`
	Group          string          `json:"group"`
}

func (in apiNew) toNew() job.New {
	n := job.New{Kind: in.Kind, Queue: in.Queue, Payload: in.Payload, Priority: in.Priority, After: in.After, Group: in.Group,
		MaxAttempts: in.MaxAttempts, Timeout: time.Duration(in.TimeoutSeconds) * time.Second, UniqueKey: in.UniqueKey}
	if in.DelaySeconds > 0 {
		n.RunAt = time.Now().Add(time.Duration(in.DelaySeconds) * time.Second)
	}
	return n
}

// maxBody leaves room for the largest payload and the other fields.
const maxBody = job.MaxPayload + 4096

// maxBatchBody limits a batch to 16 MiB, whatever its jobs hold.
const maxBatchBody = 16 << 20

// apiAdd adds a job. Sending a request with the same unique_key again answers
// 200 with the job that exists, so a client can safely repeat it.
func (s *Server) apiAdd(w http.ResponseWriter, r *http.Request) {
	var in apiNew
	if !decode(w, r, &in) {
		return
	}
	switch j, err := s.Store.Enqueue(r.Context(), in.toNew()); {
	case errors.Is(err, store.ErrDuplicate):
		writeJSON(w, http.StatusOK, toAPI(j))
	case errors.Is(err, job.ErrInvalid):
		apiError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		s.apiFail(w, err)
	default:
		writeJSON(w, http.StatusCreated, toAPI(j))
	}
}

// apiList returns one page of jobs, newest first. When there are more, next
// holds the value for the before parameter of the following page.
func (s *Server) apiList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := filterFrom(q)
	if f.State != "" && !slices.Contains(job.States, f.State) {
		apiError(w, http.StatusBadRequest, "unknown state "+strconv.Quote(string(f.State)))
		return
	}
	if limit := q.Get("limit"); limit != "" {
		n, err := strconv.Atoi(limit)
		if err != nil || n < 1 || n > 200 {
			apiError(w, http.StatusBadRequest, "limit must be between 1 and 200")
			return
		}
		f.Limit = n
	}
	jobs, err := s.Store.List(r.Context(), f)
	if err != nil {
		s.apiFail(w, err)
		return
	}
	page := struct {
		Jobs []apiJob `json:"jobs"`
		Next string   `json:"next,omitempty"`
	}{Jobs: make([]apiJob, 0, len(jobs))}
	for _, j := range jobs {
		page.Jobs = append(page.Jobs, toAPI(j))
	}
	if len(jobs) == f.Limit {
		page.Next = strconv.FormatInt(jobs[len(jobs)-1].ID, 10)
	}
	writeJSON(w, http.StatusOK, page)
}

// apiChange applies one change to a job and answers with the job as it is now.
// 409 means that the job is in a state that does not allow the change.
func (s *Server) apiChange(apply func(*store.Store, context.Context, int64) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			apiError(w, http.StatusNotFound, "job not found")
			return
		}
		switch err := apply(s.Store, r.Context(), id); {
		case errors.Is(err, store.ErrNotFound):
			apiError(w, http.StatusNotFound, "job not found")
		case errors.Is(err, store.ErrState):
			apiError(w, http.StatusConflict, err.Error())
		case err != nil:
			s.apiFail(w, err)
		default:
			s.apiGet(w, r)
		}
	}
}

type apiEvent struct {
	State   job.State `json:"state"`
	Attempt int       `json:"attempt"`
	Worker  string    `json:"worker,omitempty"`
	Detail  string    `json:"detail,omitempty"`
	At      time.Time `json:"at"`
}

// apiEvents returns the history of a job, oldest first.
func (s *Server) apiEvents(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err == nil {
		_, err = s.Store.Get(r.Context(), id)
	}
	if err != nil {
		if errors.Is(err, store.ErrNotFound) || errors.Is(err, strconv.ErrSyntax) || errors.Is(err, strconv.ErrRange) {
			apiError(w, http.StatusNotFound, "job not found")
		} else {
			s.apiFail(w, err)
		}
		return
	}
	events, err := s.Store.Events(r.Context(), id)
	if err != nil {
		s.apiFail(w, err)
		return
	}
	out := struct {
		Events []apiEvent `json:"events"`
	}{Events: make([]apiEvent, 0, len(events))}
	for _, e := range events {
		out.Events = append(out.Events, apiEvent(e))
	}
	writeJSON(w, http.StatusOK, out)
}

// apiBulk changes every job that matches the body. A body without queue and
// kind must say all: true, so that a mistake cannot change every job.
func (s *Server) apiBulk(apply func(*store.Store, context.Context, store.Match) (int, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Queue string `json:"queue"`
			Kind  string `json:"kind"`
			All   bool   `json:"all"`
		}
		if !decode(w, r, &in) {
			return
		}
		if in.Queue == "" && in.Kind == "" && !in.All {
			apiError(w, http.StatusBadRequest, "give a queue or a kind, or set all to true")
			return
		}
		n, err := apply(s.Store, r.Context(), store.Match{Queue: in.Queue, Kind: in.Kind})
		if err != nil {
			s.apiFail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]int{"changed": n})
	}
}

// decode reads a JSON body into v and answers 400 when it cannot.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(v); err != nil {
		apiError(w, http.StatusBadRequest, "the body is not valid: "+err.Error())
		return false
	}
	return true
}

// apiBatch adds many jobs and an optional job that joins them, all or none.
func (s *Server) apiBatch(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Jobs []apiNew `json:"jobs"`
		Then *apiNew  `json:"then"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBatchBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&in); err != nil {
		apiError(w, http.StatusBadRequest, "the body is not valid: "+err.Error())
		return
	}
	b := store.Batch{Jobs: make([]job.New, len(in.Jobs))}
	for i, n := range in.Jobs {
		b.Jobs[i] = n.toNew()
	}
	if in.Then != nil {
		then := in.Then.toNew()
		b.Then = &then
	}
	ids, then, err := s.Store.EnqueueBatch(r.Context(), b)
	switch {
	case errors.Is(err, job.ErrInvalid):
		apiError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		s.apiFail(w, err)
	default:
		out := struct {
			Jobs []int64 `json:"jobs"`
			Then *apiJob `json:"then,omitempty"`
		}{Jobs: ids}
		if then != nil {
			j := toAPI(*then)
			out.Then = &j
		}
		writeJSON(w, http.StatusCreated, out)
	}
}
