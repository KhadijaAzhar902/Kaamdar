// Package job defines what a job is.
package job

import (
	"encoding/json"
	"time"
)

// State says where a job is in its life.
type State string

// The states a job can be in.
const (
	Waiting   State = "waiting"   // waiting for other jobs to be done
	Ready     State = "ready"     // waiting for a worker, possibly until a later time
	Running   State = "running"   // a worker is on it
	Done      State = "done"      // finished successfully
	Failed    State = "failed"    // gave up
	Cancelled State = "cancelled" // stopped by a person
)

// States lists every state, in the order of a job's life.
var States = []State{Waiting, Ready, Running, Done, Failed, Cancelled}

// Finished reports whether a job in this state will not run again by itself.
func (s State) Finished() bool { return s == Done || s == Failed || s == Cancelled }

// Job is one piece of work.
type Job struct {
	ID          int64
	Queue       string
	Kind        string
	Payload     json.RawMessage
	Priority    int // higher runs first
	State       State
	Attempts    int
	MaxAttempts int
	RunAt       time.Time
	Timeout     time.Duration // limit of one attempt, 0 means none
	CreatedAt   time.Time
	FinishedAt  *time.Time
	LastError   string
	LeaseOwner  string          // the worker that runs or last ran the job
	LeaseToken  int64           // proves which claim a result belongs to
	LeaseUntil  *time.Time      // only while running
	Pending     int             // jobs it still waits for
	Result      json.RawMessage // what the handler saved with SetResult, if anything
	Group       string          // for limits per group; empty means none
}
