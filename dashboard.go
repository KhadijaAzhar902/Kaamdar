package kaamdar

import (
	"log/slog"
	"net/http"

	"kaamdar/internal/web"
)

// Dashboard describes who may use the web pages and the API.
type Dashboard struct {
	Password string // asked for by the browser; empty means none, so keep it off the network then
	Token    string // needed by the API; empty turns the API off
	Logger   *slog.Logger
}

// Handler serves the dashboard, the API, health and metrics at the root path.
func (c *Client) Handler(d Dashboard) http.Handler {
	if d.Logger == nil {
		d.Logger = slog.Default()
	}
	return (&web.Server{Store: c.store, Logger: d.Logger, Password: d.Password, Token: d.Token}).Handler()
}
