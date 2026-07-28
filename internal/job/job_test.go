package job

import "testing"

func TestNewJobStartsPending(t *testing.T) {
	j := New("job-1", Spec{Image: "busybox", Command: []string{"echo", "hi"}})
	if j.Status.State != StatePending {
		t.Fatalf("new job should start PENDING, got %s", j.Status.State)
	}
	if j.CreatedAt.IsZero() || j.UpdatedAt.IsZero() {
		t.Fatal("new job should have timestamps set")
	}
}

func TestLegalHappyPath(t *testing.T) {
	j := New("job-1", Spec{})
	for _, want := range []State{StateQueued, StateRunning, StateSucceeded} {
		if err := j.TransitionTo(want); err != nil {
			t.Fatalf("expected legal transition to %s, got error: %v", want, err)
		}
		if j.Status.State != want {
			t.Fatalf("want state %s, got %s", want, j.Status.State)
		}
	}
}

func TestIllegalTransitionRejectedAndStateUnchanged(t *testing.T) {
	j := New("job-1", Spec{})
	// A brand-new PENDING job cannot jump straight to RUNNING.
	if err := j.TransitionTo(StateRunning); err == nil {
		t.Fatal("expected error for PENDING -> RUNNING, got nil")
	}
	if j.Status.State != StatePending {
		t.Fatalf("state must not change on an illegal transition, got %s", j.Status.State)
	}
}

func TestRetryEdgeRunningToQueued(t *testing.T) {
	j := New("job-1", Spec{})
	mustTransition(t, j, StateQueued)
	mustTransition(t, j, StateRunning)
	// A failed attempt may be requeued for a retry.
	if err := j.TransitionTo(StateQueued); err != nil {
		t.Fatalf("RUNNING -> QUEUED (retry) should be legal, got: %v", err)
	}
}

func TestTerminalStatesAreFinal(t *testing.T) {
	for _, term := range []State{StateSucceeded, StateFailed, StateCancelled} {
		if !term.IsTerminal() {
			t.Errorf("%s should report as terminal", term)
		}
		j := New("job-1", Spec{})
		j.Status.State = term // force into the terminal state for the test
		if err := j.TransitionTo(StateQueued); err == nil {
			t.Errorf("%s is terminal; no transition should be permitted", term)
		}
	}
}

func mustTransition(t *testing.T, j *Job, s State) {
	t.Helper()
	if err := j.TransitionTo(s); err != nil {
		t.Fatalf("unexpected error transitioning to %s: %v", s, err)
	}
}
