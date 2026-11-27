package state

import (
	"context"
	"sync"
	"testing"
	"time"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

func TestMachine(t *testing.T) {

	m, err := NewMachine()
	if err != nil {
		t.Fatal(err)
	}

	sigA := make(chan struct{})
	a, err := NewState(m, "a",
		optF(func(s State) (State, error) {
			close(sigA)
			return nil, nil
		}))
	if err != nil {
		t.Fatal(err)
	}

	sigB := make(chan struct{})
	_, err = NewState(m, "b",
		optF(func(s State) (State, error) {
			close(sigB)
			return a, nil
		}))
	if err != nil {
		t.Fatal(err)
	}

	m.Exec("b")
	<-sigA
	<-sigB
}

func TestMachineWorkAndTerminate(t *testing.T) {

	n := 0

	m, err := NewMachine()
	if err != nil {
		t.Fatal(err)
	}

	_, err = NewState(
		m, "running",
		optF(func(cur State) (State, error) {

			for range 10 {
				n++
			}
			return nil, nil
		}))
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		m.Exec("running")
		wg.Done()
	}()

	wg.Wait()
}

func TestMachinePerformance(t *testing.T) {

	n := 0

	DURATION := 200 * time.Millisecond
	ITERATIONS := 200

	MIN_REL_PERF := 0.50

	baseline := 0

	var wg sync.WaitGroup

	wg.Add(1)
	go func() { // determine baseline

		ctx, cancel := context.WithTimeout(context.Background(), DURATION)
		defer cancel()

	LOOP:
		for {
			select {
			case <-ctx.Done():
				break LOOP
			default:
				for range ITERATIONS {
					baseline++
				}
			}
		}

		wg.Done()
	}()

	m, err := NewMachine()
	if err != nil {
		t.Fatal(err)
	}

	working, err := NewState(m, "working", optF(func(cur State) (State, error) {

		for range ITERATIONS {
			n++
		}

		return m.State("running")
	}))
	if err != nil {
		t.Fatal(err)
	}

	_, err = NewStateControllableWithDefault(
		m, "running",
		working,
		Requestable("done"),
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = NewState(
		m, "done",
		optF(func(cur State) (State, error) {
			return nil, nil
		}))
	if err != nil {
		t.Fatal(err)
	}

	wg.Add(1)
	go func() {
		m.Exec("running")
		wg.Done()
	}()

	time.Sleep(DURATION)
	m.reqC() <- "done"

	wg.Wait()

	relPerf := float64(n) / float64(baseline)

	formatter := message.NewPrinter(language.English)
	if relPerf < MIN_REL_PERF {
		t.Fatal(formatter.Sprintf("count: %d/%d => relative performance: %.2f", n, baseline, relPerf))
	}
}
