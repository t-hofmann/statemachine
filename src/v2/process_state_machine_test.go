package state

import (
	"sync"
	"testing"
)

func TestProcessStateMachine(t *testing.T) {

	m, err := NewMachine()
	if err != nil {
		t.Fatal(err)
	}

	// HINT:
	// In order to build a new machine,
	// build it from the end state,
	// that facilitates testing, - because
	// if all is good it keeps terminating.

	_, err = NewState(m, "done",
		optF(
			func(s State) (State, error) {
				return nil, nil
			},
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	// replace with:
	// m.Add(id, Default(), Requestable())
	// can Default be removed in favor of F?
	//     maybe not: maybe it is either F() or Default()
	_, err = NewStateControllable(m, "stopped", Requestable("done", "running"))
	if err != nil {
		t.Fatal(err)
	}

	_, err = NewStateControllable(m, "running", Requestable("stopped"))
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {

		if err := m.Exec("stopped"); err != nil {
			t.Errorf("%+v", err)
		}
		wg.Done()
	}()

	// @todo: request response scheme with:
	// chan controllMsg
	// type controllMsg struct { id string; err error }
	m.reqC() <- "running"
	m.reqC() <- "stopped"
	m.reqC() <- "done"

	wg.Wait()
}
