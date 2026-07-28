// Package job defines Nimbus's core domain type: the Job, together with the
// state machine that governs its lifecycle.
//
// This package is intentionally pure: it knows nothing about databases,
// networking, or workers. That isolation is what lets us unit-test the heart
// of the platform with zero infrastructure, and it keeps the domain rules in
// one obvious place.
package job

import (
	"fmt"
	"time"
)

// State is where a job is in its lifecycle. It is a string rather than an int
// enum so that it stays human-readable everywhere it surfaces: logs, JSON API
// responses, and database rows. Readability beats the few bytes we'd save.
type State string

const (
	StatePending   State = "PENDING"
	StateQueued    State = "QUEUED"
	StateRunning   State = "RUNNING"
	StateSucceeded State = "SUCCEEDED"
	StateFailed    State = "FAILED"
	StateCancelled State = "CANCELLED"
)

// legalTransitions encodes the MECHANISM of the state machine: which moves are
// permitted. It deliberately says nothing about POLICY (whether a given move
// *should* be taken). Terminal states map to an empty slice: nothing follows.
var legalTransitions = map[State][]State{
	StatePending:   {StateQueued, StateCancelled},
	StateQueued:    {StateRunning, StateCancelled},
	StateRunning:   {StateSucceeded, StateFailed, StateQueued, StateCancelled}, // -> QUEUED is a retry
	StateSucceeded: {},
	StateFailed:    {},
	StateCancelled: {},
}

// IsTerminal reports whether the state is final and can never change again.
func (s State) IsTerminal() bool {
	return len(legalTransitions[s]) == 0
}

// CanTransitionTo reports whether moving from s to next is a legal move.
func (s State) CanTransitionTo(next State) bool {
	for _, allowed := range legalTransitions[s] {
		if allowed == next {
			return true
		}
	}
	return false
}

// Spec is the DESIRED state of a job: exactly what the user asked for. It is
// set once at submission and thereafter treated as immutable.
type Spec struct {
	Image      string   // container image the job runs in
	Command    []string // command to execute inside the image
	MaxRetries int       // how many times the job may be retried on failure
}

// Status is the OBSERVED state of a job: what the system currently sees. The
// system owns this and mutates it as the job progresses.
type Status struct {
	State         State     // current lifecycle state
	Attempts      int       // number of times we have started running the job
	WorkerID      string    // worker currently holding the job, if any
	LastHeartbeat time.Time // liveness signal; a stale value implies the worker died
	Message       string    // human-readable detail (e.g. an error message)
}

// Job is the central domain object: a stable identity plus the desired Spec
// and the observed Status. The whole platform is, in the end, machinery for
// driving each Job's Status toward the intent of its Spec.
type Job struct {
	ID        string
	Spec      Spec
	Status    Status
	CreatedAt time.Time
	UpdatedAt time.Time
}

// New creates a Job in the initial PENDING state. Timestamps are UTC so that
// stored times are unambiguous regardless of where a component runs.
func New(id string, spec Spec) *Job {
	now := time.Now().UTC()
	return &Job{
		ID:        id,
		Spec:      spec,
		Status:    Status{State: StatePending},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// TransitionTo enforces the state-machine mechanism: it advances the job to
// next only when that move is legal, returning an error otherwise and leaving
// the job unchanged. It makes no policy decision (such as whether a retry is
// warranted) — callers own policy.
func (j *Job) TransitionTo(next State) error {
	if !j.Status.State.CanTransitionTo(next) {
		return fmt.Errorf("illegal transition: %s -> %s", j.Status.State, next)
	}
	j.Status.State = next
	j.UpdatedAt = time.Now().UTC()
	return nil
}
