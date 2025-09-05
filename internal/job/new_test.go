package job

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestNormalizeFillsInDefaults(t *testing.T) {
	n := New{Kind: "send-receipt"}
	if err := n.Normalize(); err != nil {
		t.Fatal(err)
	}
	if n.Queue != DefaultQueue || n.MaxAttempts != DefaultMaxAttempts || string(n.Payload) != "{}" {
		t.Errorf("got %+v", n)
	}
}

func TestNormalizeRejects(t *testing.T) {
	tests := map[string]New{
		"no kind":          {},
		"space in kind":    {Kind: "send receipt"},
		"bad queue":        {Kind: "a", Queue: "Mail!"},
		"negative tries":   {Kind: "a", MaxAttempts: -1},
		"too many tries":   {Kind: "a", MaxAttempts: MaxAttemptsLimit + 1},
		"broken payload":   {Kind: "a", Payload: json.RawMessage("{")},
		"oversize payload": {Kind: "a", Payload: json.RawMessage(`"` + strings.Repeat("x", MaxPayload) + `"`)},
	}
	for name, n := range tests {
		t.Run(name, func(t *testing.T) {
			if err := n.Normalize(); !errors.Is(err, ErrInvalid) {
				t.Errorf("err = %v, want ErrInvalid", err)
			}
		})
	}
}
