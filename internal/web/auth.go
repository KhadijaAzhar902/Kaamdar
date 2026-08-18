package web

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
)

// same compares secrets without telling through timing how much was right.
func same(a, b string) bool {
	x, y := sha256.Sum256([]byte(a)), sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(x[:], y[:]) == 1
}

// password asks the browser for the password, when one is set.
func (s *Server) password(next http.Handler) http.Handler {
	if s.Password == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		from := peer(r)
		if wait := s.guesses.wait(from); wait > 0 {
			refuse(w, wait, false)
			return
		}
		if _, given, ok := r.BasicAuth(); !ok || !same(given, s.Password) {
			if ok {
				s.guesses.fail(from)
			}
			w.Header().Set("WWW-Authenticate", `Basic realm="Kaamdar", charset="UTF-8"`)
			http.Error(w, "A password is needed.", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// secure adds the headers that keep a browser from doing surprising things.
func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
