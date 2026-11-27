package state

import (
	"context"
	"fmt"
	"log"
	"sync"
	"testing"
	"time"

	"github.com/pkg/errors"
)

func TestMachineHasErrorChannel(t *testing.T) {

	wantErr := errors.New("intentional error")

	errC := make(chan error, 1)

	m, err := NewStateful(
		OptId(("machine_id")),
		OptErrC(errC),
		OptWork(
			func(s Stateful) Id {

				s.ErrC() <- wantErr
				return Running
			}),
	)
	if err != nil {
		t.Fatal(err)
	}

	go func() {
		Exec(m)
		close(errC)
	}()

	if id := m.To(Running); id != Running {
		t.Fatalf("got %s want %s", id, Running)
	}

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		for err := range errC {

			if err != wantErr {
				t.Errorf("want %v got %v", wantErr, err)
			}
		}
		wg.Done()
	}()

	id := m.To(Done)
	if id != Done {
		t.Errorf("got %s want %s", id, Done)
	}

	wg.Wait()
}

func TestMachineWork(t *testing.T) {

	tt := []struct {
		name   string
		doneFn func(Stateful) Id
	}{
		{"quit OK", func(Stateful) Id { return Done }},
		{"quit ERR", func(Stateful) Id { log.Println("QUIT CALLED"); return Done }},
	}

	for _, test := range tt {
		t.Run(test.name, func(t *testing.T) {

			m, err := NewStateful(
				OptWork(func(m Stateful) Id { return Done }),
				OptDone(test.doneFn),
			)
			if err != nil {
				t.Fatal(err)
			}

			var wg sync.WaitGroup
			wg.Add(1)
			go func() {
				Exec(m)
				wg.Done()
			}()
			if id := m.To(Running); id != Running {
				t.Fatal(id)
			}

			wg.Wait()
		})
	}
}

func TestMachineTransitions(t *testing.T) {

	var transitionTests = []struct {
		name         string
		initialState Id
		targetState  Id
	}{
		{"", Initialized, Running},
		{"", Initialized, Initialized},
		{"", Initialized, Done},

		{"", Running, Running},
		{"", Running, Stopped},
		{"", Running, Done},

		{"", Stopped, Running},
		{"", Stopped, Done},
		{"", Stopped, Stopped},
		// {"stopped -> paused (shall fail)", Stopped, Paused},

		{"", Running, Paused},

		{"", Paused, Running},
		{"", Paused, Paused},
		{"", Paused, Stopped},

		{"", Done, Done},
	}

	for _, test := range transitionTests {

		test.name = fmt.Sprintf("%s->%s", test.initialState, test.targetState)

		t.Run(test.name, func(t *testing.T) {
			m, err := NewStateful(OptId(test.name))
			if err != nil {
				t.Fatal(err)
			}

			var wg sync.WaitGroup

			wg.Add(1)
			go func() {
				Exec(m)
				wg.Done()
			}()

			var id Id

			if id = m.To(test.initialState); id != test.initialState {
				t.Fatal(id)
			}

			if id = m.To(test.targetState); id != test.targetState {
				t.Fatal(id)
			}

			if id != Done {
				if id = m.To(Done); id != Done {
					t.Fatalf("%v", id)
				}
			}

			wg.Wait()
		})
	}

}

func TestMachineTerminatesOnFailingCallbacks(t *testing.T) {

	makeFailingFn := func(name string) Fn {
		return func(Stateful) Id {
			log.Printf("FAILING %v", name)
			return Error //errors.New("intentional")
		}
	}

	var failingCbTests = []struct {
		name         string
		initialState Id
		targetState  Id
		optF         StatefulFnOptType
	}{
		{"initFn->initialized", startState, Initialized, OptInit(makeFailingFn("init"))},

		{"initialized->running", Initialized, Running, OptRun(makeFailingFn("run"))},
		{"initialized->Done", Initialized, Done, OptDoneFromInitialized(makeFailingFn("initializedToDone"))},

		{"running->stopped", Running, Stopped, OptStop(makeFailingFn("stop"))},
		{"running->paused", Running, Paused, optPause(makeFailingFn("pause"))},
		{"running->Done", Running, Done, OptDoneFromRunning(makeFailingFn("quit"))},

		{"stopped->running", Stopped, Running, OptStart(makeFailingFn("start"))},
		{"stopped->running", Stopped, Done, OptDoneFromStopped(makeFailingFn("quit"))},

		{"paused->running", Paused, Running, optUnpause(makeFailingFn("unpause"))},
		{"paused->stopped", Paused, Stopped, OptStop(makeFailingFn("stop"))},
		{"paused->Done", Paused, Done, OptDoneFromPaused(makeFailingFn("quit"))},
	}

	for _, test := range failingCbTests {

		t.Run(test.name, func(t *testing.T) {

			m, err := NewStateful(test.optF)
			if err != nil {
				t.Fatal(err)
			}

			go Exec(m)

			if id := m.To(test.initialState); id != test.initialState {
				t.Errorf("could not initialize machine to '%s'", id)
			}

			if id := m.To(test.targetState); id == test.targetState { // @TODO maybe more specific: id != Error
				t.Error("expected error got: ", id)
			}
		})
	}
}

func TestMachineTerminatesIfWorkReturnsErrorState(t *testing.T) {

	makeFailingWorkCb := func(name string) Fn {
		return func(m Stateful) Id {
			log.Printf("FAILING %v", name)
			err := errors.New("intentional")
			m.ErrC() <- err
			return Error
		}
	}

	m, err := NewStateful(
		OptId("FailingWork()"),
		OptWork(makeFailingWorkCb("work")),
	)
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		Exec(m)
		wg.Done()
	}()

	trgt := Running
	if id := m.To(trgt); id != trgt {
		t.Fatal(id)
	}

	wg.Wait()

	if id := m.To(Running); id != Done {
		t.Fatalf("got %s want %s", id, Done)
	}

}

func TestMachineTerminatesIfProcessorWorkTerminates(t *testing.T) {

	m, err := NewStateful(
		OptWork(func(m Stateful) Id {
			return Done
		}),
	)
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		Exec(m)
		wg.Done()
	}()
	m.To(Initialized)

	if id := m.To(Running); id != Running {
		t.Fatal(id)
	}

	wg.Wait()
}

func TestMachineConstructorReturnsErrorOnFailingFunctionOption(t *testing.T) {

	failingOptionFn := func(*StatefulImpl) error { return errors.New("intentional") }

	_, err := NewStateful(failingOptionFn)
	if err == nil {
		t.Fatalf("expected error got %v", err)
	}
}

func TestMachineExitsIfItsParentContextIsDone(t *testing.T) {

	var transitionTests = []struct {
		name         string
		initialState Id
	}{
		{"initialized", Initialized},
		{"running", Running},
		{"stopped", Stopped},
		{"paused", Paused},
		{"done", Done},
	}

	for _, test := range transitionTests {

		t.Run(test.name, func(t *testing.T) {

			ctx, cancel := context.WithCancel(context.Background())

			m, err := NewStateful(OptCtx(ctx))
			if err != nil {
				t.Fatal()
			}

			var wg sync.WaitGroup

			wg.Add(1)
			go func() {
				Exec(m)
				wg.Done()
			}()

			if id := m.To(test.initialState); id != test.initialState {
				t.Fatalf("got %s want %s", id, test.initialState)
			}

			cancel()
			wg.Wait()
		})
	}
}

func TestProcPerformance(t *testing.T) {

	p, id := newMockProcCounting()
	if id != nil {
		t.Fatal(id)
	}

	baseline := 0
	go func() {
		loopBaseline(&baseline)
	}()

	go Exec(p)

	if id := p.To(Initialized); id != Initialized {
		t.Fatal(id)
	}

	if id := p.To(Running); id != Running {
		t.Fatal(id)
	}

	time.Sleep(500 * time.Millisecond)

	if id := p.To(Stopped); id != Stopped {
		t.Fatal(id)
	}

	relPerformance := float64(p.i) / float64(baseline)
	minRelPerf := 0.70

	t.Logf("work function was called %d times", p.n)
	t.Logf("absolute measures: got %d want at least %d", p.i, baseline)

	if relPerformance < minRelPerf {
		t.Fatalf("relative performance too low: got %.4f want at least %.4f", relPerformance, minRelPerf)
	}
}

func loopBaseline(j *int) {

	go func(j *int) {
		for {
			*j++
		}
	}(j)
}

type mockProcCounting struct {
	Stateful

	i, n int
}

func newMockProcCounting() (*mockProcCounting, error) {

	proc := new(mockProcCounting)

	machine, err := NewStateful(
		OptInit(func(Stateful) Id {
			log.Println("custom _initFn")
			proc.i = 0
			return Initialized
		}),
		OptWork(proc._work),
	)
	if err != nil {
		return nil, err
	}

	proc.Stateful = machine

	return proc, nil
}

func (p *mockProcCounting) _work(Stateful) Id {

	p.n++
	// the bigger the ranging intervall the higher the throughput
	// but also the lower the responsiveness to user interactions,
	// e.g. stop/start/done
	for range 1000 {
		p.i++
	}

	return Running
}
