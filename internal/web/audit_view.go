package web

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"kaamdar/internal/store"
)

var errBadPage = errors.New("before must be a positive whole number and limit between 1 and 500")

// auditPage reads before and limit from the query. The page returns newest
// entries first; next is the id to pass as before for the following page.
func auditPage(r *http.Request, s *store.Store) ([]store.AuditEntry, int64, error) {
	q := r.URL.Query()
	var before int64
	limit := 100
	if v := q.Get("before"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 1 {
			return nil, 0, errBadPage
		}
		before = n
	}
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 500 {
			return nil, 0, errBadPage
		}
		limit = n
	}
	entries, err := s.Audit(r.Context(), before, limit)
	var next int64
	if err == nil && len(entries) == limit {
		next = entries[len(entries)-1].ID
	}
	return entries, next, err
}

func (s *Server) audit(w http.ResponseWriter, r *http.Request) {
	entries, next, err := auditPage(r, s.Store)
	if errors.Is(err, errBadPage) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	s.render(w, "audit.html", map[string]any{"Title": "Audit log", "Entries": entries, "Next": next})
}

type apiAuditEntry struct {
	ID     int64     `json:"id"`
	At     time.Time `json:"at"`
	Actor  string    `json:"actor"`
	Action string    `json:"action"`
	Target string    `json:"target"`
	Detail string    `json:"detail"`
}

func (s *Server) apiAudit(w http.ResponseWriter, r *http.Request) {
	entries, next, err := auditPage(r, s.Store)
	if errors.Is(err, errBadPage) {
		apiError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		s.apiFail(w, err)
		return
	}
	out := struct {
		Entries []apiAuditEntry `json:"entries"`
		Next    *int64          `json:"next,omitempty"`
	}{Entries: make([]apiAuditEntry, 0, len(entries))}
	for _, e := range entries {
		out.Entries = append(out.Entries, apiAuditEntry(e))
	}
	if next != 0 {
		out.Next = &next
	}
	writeJSON(w, http.StatusOK, out)
}
