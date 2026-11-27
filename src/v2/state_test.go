package state

import (
	"sync"
	"testing"
)

func TestState(t *testing.T) {

	m, err := NewMachine()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := NewState(m, "initial", optF(
		func(State) (State, error) {
			return nil, nil
		}),
	); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		m.Exec("s")
		wg.Done()
	}()

	wg.Wait()
}

func TestStateCanHaveRequestableStates(t *testing.T) {

	m, err := NewMachine()
	if err != nil {
		t.Fatal(err)
	}

	sigB := make(chan struct{})
	if _, err := NewState(
		m, "b",
		optF(func(State) (State, error) { close(sigB); return nil, nil }),
	); err != nil {
		t.Fatal(err)
	}

	if _, err := NewStateControllable(
		m, "a",
		Requestable("b"),
	); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		m.Exec("a")
		wg.Done()
	}()

	m.reqC() <- "b"

	wg.Wait()

	<-sigB
}
