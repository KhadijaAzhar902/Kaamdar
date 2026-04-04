package web

import (
	"context"
	"net/http"
	"net/url"

	"kaamdar/internal/store"
)

// bulk changes the jobs that the job list is filtered to, then shows the list.
func (s *Server) bulk(apply func(*store.Store, context.Context, store.Match) (int, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m := store.Match{Queue: r.PostFormValue("queue"), Kind: r.PostFormValue("kind")}
		if _, err := apply(s.Store, r.Context(), m); err != nil {
			s.fail(w, err)
			return
		}
		back := url.Values{"queue": {m.Queue}, "kind": {m.Kind}}
		http.Redirect(w, r, "/jobs?"+back.Encode(), http.StatusSeeOther)
	}
}
