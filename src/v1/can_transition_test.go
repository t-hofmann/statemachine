package state

import "testing"

func TestCanTransitionToReturnsTerminatedIfChIsClosed(t *testing.T) {

	canTransition := newCanTransition()

	canTransition.closeTransitionCh()

	if id := canTransition.To(Done); id != Done {
		t.Fatalf("1. expected error - got %v", id)
	}

	if id := canTransition.To(Done); id != Done {
		t.Fatalf("2. expected error - got %v", id)
	}
}
