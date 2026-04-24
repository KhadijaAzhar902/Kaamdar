package config

import (
	"fmt"
	"io"
	"log/slog"
	"strings"
)

// Logger builds the logger that KAAMDAR_LOG_FORMAT (text or json) and
// KAAMDAR_LOG_LEVEL (debug, info, warn or error) ask for. JSON suits log
// collectors; text suits people.
func Logger(getenv func(string) string, out io.Writer) (*slog.Logger, error) {
	var level slog.Level
	if name := getenv("KAAMDAR_LOG_LEVEL"); name != "" {
		if err := level.UnmarshalText([]byte(name)); err != nil {
			return nil, fmt.Errorf("KAAMDAR_LOG_LEVEL must be debug, info, warn or error, not %q", name)
		}
	}
	options := &slog.HandlerOptions{Level: level}
	switch format := strings.ToLower(getenv("KAAMDAR_LOG_FORMAT")); format {
	case "", "text":
		return slog.New(slog.NewTextHandler(out, options)), nil
	case "json":
		return slog.New(slog.NewJSONHandler(out, options)), nil
	default:
		return nil, fmt.Errorf("KAAMDAR_LOG_FORMAT must be text or json, not %q", format)
	}
}
