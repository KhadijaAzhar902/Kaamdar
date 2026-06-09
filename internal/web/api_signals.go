package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"kaamdar/internal/job"
	"kaamdar/internal/store"
)

// apiSignal delivers the body as the payload of a signal.
func (s *Server) apiSignal(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		apiError(w, http.StatusNotFound, "job not found")
		return
	}
	payload, err := io.ReadAll(http.MaxBytesReader(w, r.Body, job.MaxPayload))
	if err != nil {
		apiError(w, http.StatusBadRequest, "the body is too large")
		return
	}
	delivered, err := s.Store.Signal(r.Context(), id, r.PathValue("name"), payload)
	switch {
	case errors.Is(err, store.ErrNotFound):
		apiError(w, http.StatusNotFound, "job not found")
	case errors.Is(err, store.ErrState):
		apiError(w, http.StatusConflict, err.Error())
	case errors.Is(err, job.ErrInvalid):
		apiError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		s.apiFail(w, err)
	default:
		writeJSON(w, http.StatusOK, map[string]bool{"delivered": delivered})
	}
}

type apiSignalInfo struct {
	Name    string          `json:"name"`
	Payload json.RawMessage `json:"payload"`
	At      time.Time       `json:"at"`
}

func (s *Server) apiSignals(w http.ResponseWriter, r *http.Request) {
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
	signals, err := s.Store.Signals(r.Context(), id)
	if err != nil {
		s.apiFail(w, err)
		return
	}
	out := struct {
		Signals []apiSignalInfo `json:"signals"`
	}{Signals: make([]apiSignalInfo, 0, len(signals))}
	for _, x := range signals {
		out.Signals = append(out.Signals, apiSignalInfo(x))
	}
	writeJSON(w, http.StatusOK, out)
}
