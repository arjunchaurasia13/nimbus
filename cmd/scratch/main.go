// Command scratch is a throwaway playground for poking at the domain model by
// hand. It is not part of the platform and can be deleted at any time.
package main

import (
	"fmt"

	"github.com/arjunchaurasia13/nimbus/internal/job"
)

func main() {
	j := job.New("demo-1", job.Spec{Image: "busybox", Command: []string{"echo", "hi"}})
	fmt.Printf("created: state=%s\n", j.Status.State)

	// 1) Illegal shortcut: PENDING cannot jump straight to RUNNING.
	if err := j.TransitionTo(job.StateRunning); err != nil {
		fmt.Printf("blocked as expected: %v\n", err)
	}
	fmt.Printf("state after illegal attempt (should still be PENDING): %s\n", j.Status.State)

	// 2) Legal path all the way to a terminal state.
	_ = j.TransitionTo(job.StateQueued)
	_ = j.TransitionTo(job.StateRunning)
	_ = j.TransitionTo(job.StateSucceeded)
	fmt.Printf("reached terminal state: %s (IsTerminal=%v)\n", j.Status.State, j.Status.State.IsTerminal())

	// 3) Escaping a terminal state must be refused.
	if err := j.TransitionTo(job.StateQueued); err != nil {
		fmt.Printf("terminal state is final, blocked as expected: %v\n", err)
	}
}
