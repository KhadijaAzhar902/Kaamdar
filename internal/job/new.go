package job

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"time"
)

// Defaults and limits of a new job.
const (
	DefaultQueue       = "default"
	DefaultMaxAttempts = 5
	MaxAttemptsLimit   = 100
	MaxPayload         = 256 * 1024
	MaxAfter           = 10000
)

var name = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,63}$`)

// ValidName reports whether s can be the name of a queue or a kind.
func ValidName(s string) bool { return name.MatchString(s) }

// New describes a job to be added. Only Kind is required.
type New struct {
	Kind        string
	Queue       string
	Payload     json.RawMessage
	MaxAttempts int
	Priority    int           // -100 to 100, higher runs first
	RunAt       time.Time     // zero means now
	Timeout     time.Duration // limit of one attempt, 0 means none
	UniqueKey   string        // if a job of the queue has this key, no second one is added
	After       []int64       // jobs that must be done before this one starts
	Group       string        // such as a customer, for limits per group; empty means none
}

// ErrInvalid is wrapped by every error about the content of a new job.
var ErrInvalid = errors.New("invalid job")

// Normalize fills in the defaults and reports the first problem.
func (n *New) Normalize() error {
	if n.Queue == "" {
		n.Queue = DefaultQueue
	}
	if len(n.Payload) == 0 {
		n.Payload = json.RawMessage("{}")
	}
	if n.MaxAttempts == 0 {
		n.MaxAttempts = DefaultMaxAttempts
	}
	switch {
	case n.Priority < -100 || n.Priority > 100:
		return fmt.Errorf("%w: priority must be between -100 and 100", ErrInvalid)
	case len(n.Group) > 200:
		return fmt.Errorf("%w: group is longer than 200 bytes", ErrInvalid)
	case len(n.UniqueKey) > 200:
		return fmt.Errorf("%w: unique key is longer than 200 bytes", ErrInvalid)
	case n.Timeout < 0 || n.Timeout > 24*time.Hour:
		return fmt.Errorf("%w: timeout must be between 0 and 24 hours", ErrInvalid)
	case !ValidName(n.Kind):
		return fmt.Errorf("%w: kind %q must be 1 to 64 of a-z 0-9 _ . -", ErrInvalid, n.Kind)
	case !ValidName(n.Queue):
		return fmt.Errorf("%w: queue %q must be 1 to 64 of a-z 0-9 _ . -", ErrInvalid, n.Queue)
	case n.MaxAttempts < 1 || n.MaxAttempts > MaxAttemptsLimit:
		return fmt.Errorf("%w: attempts must be between 1 and %d", ErrInvalid, MaxAttemptsLimit)
	case len(n.Payload) > MaxPayload:
		return fmt.Errorf("%w: payload is larger than %d bytes", ErrInvalid, MaxPayload)
	case !json.Valid(n.Payload):
		return fmt.Errorf("%w: payload is not JSON", ErrInvalid)
	case len(n.After) > MaxAfter:
		return fmt.Errorf("%w: a job can wait for at most %d jobs", ErrInvalid, MaxAfter)
	}
	slices.Sort(n.After)
	n.After = slices.Compact(n.After)
	return nil
}
