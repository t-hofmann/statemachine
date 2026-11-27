package state

import (
	"context"
	"log"
)

type Fn func(Stateful) Id

type Stateful interface {
	HasTransitions

	// returns the state-function for the given Id
	stateFn(Id) Fn

	Id() string

	// context
	Ctx() context.Context

	// the stateful's work-function calls this to indicate that its work is done
	WorkCancel()

	ErrC() chan error

	running() Id
	work() Id

	init() Id
	// Initialized -> Running
	run() Id
	// Stopped -> Running
	start() Id
	// Running -> Stopped
	stop() Id
	// Running -> Paused
	pause() Id
	// Paused  -> Running
	unpause() Id
	// done -> .
	done() Id

	doneFromInitialized() Id
	doneFromRunning() Id
	doneFromStopped() Id
	doneFromPaused() Id
}

type StatefulFnOptType func(*StatefulImpl) error

type StatefulImpl struct {
	HasTransitions

	id string

	states map[Id]Fn

	errC        chan error
	ctx         context.Context
	_workCancel context.CancelFunc

	_running Fn
	_work    Fn

	_init    Fn
	_run     Fn
	_start   Fn
	_stop    Fn
	_pause   Fn
	_unpause Fn

	_done                Fn
	_doneFromInitialized Fn
	_doneFromRunning     Fn
	_doneFromStopped     Fn
	_doneFromPaused      Fn
}

type MachineImpl struct {
	Stateful
}

func NewStateful(ff ...StatefulFnOptType) (Stateful, error) {

	workCtx, workCancel := context.WithCancel(context.Background())

	stateful := &StatefulImpl{

		HasTransitions: newCanTransition(),

		id: "DEFAULT ID",

		ctx:         workCtx,
		_workCancel: workCancel,

		errC: make(chan error, 1),

		// used if not OptWork() sets the work-function => _workFn is nil
		// use cases, e. g.: process working in the background (e. g. sound card access via callbacks),
		// to enable transitions between states the respective transition-functions must be implemented.
		_running: func(m Stateful) Id {

			log.Printf("%s.%s()", m.Id(), "runningFnForNilWork")

			select {

			case <-m.Ctx().Done():

				return m.doneFromRunning()

			case transition, ok := <-m.TransitionCh():

				if !ok {
					return m.doneFromRunning()
				}

				return m.respond(transitFromRunning(m, transition))
			}

		},
		_work: nil,

		_init:    makeTransitionCb(Initialized, "_init"),
		_run:     makeTransitionCb(Running, "_run"),
		_start:   makeTransitionCb(Running, "_start"),
		_stop:    makeTransitionCb(Stopped, "_stop"),
		_pause:   makeTransitionCb(Paused, "_pause"),
		_unpause: makeTransitionCb(Running, "_unpause"),

		_done:                makeTransitionCb(Done, "_done"),
		_doneFromInitialized: makeTransitionCb(Done, "_doneFromInitialized"),
		_doneFromRunning:     makeTransitionCb(Done, "_doneFromRunning"),
		_doneFromStopped:     makeTransitionCb(Done, "_doneFromStopped"),
		_doneFromPaused:      makeTransitionCb(Done, "_doneFromPaused"),

		states: map[Id]Fn{
			Error:       errorFn,
			Initialized: initialized,
			Running:     running,
			Stopped:     stopped,
			Paused:      paused,
			Done:        done,
		},
	}

	for _, f := range ff {
		if err := f(stateful); err != nil {
			return nil, err
		}
	}

	return stateful, nil
}

func makeTransitionCb(target Id, msg string) Fn {

	return func(s Stateful) Id {
		if ENABLE_LOG := true; ENABLE_LOG {
			log.Printf("%s uses default %s()", s.Id(), msg)
		}

		return target
	}
}

func OptId(id string) StatefulFnOptType {

	return func(m *StatefulImpl) error {

		m.id = id
		return nil
	}
}

func OptCtx(parentCtx context.Context) StatefulFnOptType {

	return func(m *StatefulImpl) error {

		ctx, workCancel := context.WithCancel(parentCtx)
		m.ctx = ctx
		m._workCancel = workCancel

		return nil
	}
}

func OptErrC(errC chan error) StatefulFnOptType {

	return func(m *StatefulImpl) error {
		m.errC = errC
		return nil
	}
}

func OptWork(f Fn) StatefulFnOptType {

	return func(m *StatefulImpl) error {

		m._work = f

		m._running = func(s Stateful) Id {

			log.Printf("%s.%s()", s.Id(), "runningFn")

			for {

				select {

				case <-m.Ctx().Done():

					return transitFromRunning(s, Done)

				case targetState, ok := <-s.TransitionCh():

					if !ok {
						return s.doneFromRunning()
					}

					reachedState := transitFromRunning(s, targetState)
					return s.respond(reachedState)

				default:

					if id := s.work(); id != Running {
						return id
					}
				}
			}
		}

		return nil
	}
}

func transitFromRunning(m Stateful, target Id) Id {

	log.Printf("%s.%s()", m.Id(), "transitFromRunning")

	switch target {

	case Paused:

		return m.pause()

	case Stopped:

		return m.stop()

	case Done:

		return m.doneFromRunning()

	default:

		log.Printf("%s: '%v' not possible - staying in '%v'", m.Id(), target, Running)
		return Running
	}
}

func OptInit(f Fn) StatefulFnOptType {

	return func(m *StatefulImpl) error {
		m._init = f
		return nil
	}
}

func OptRun(f Fn) StatefulFnOptType {

	return func(m *StatefulImpl) error {
		m._run = f
		return nil
	}
}

func OptStart(f Fn) StatefulFnOptType {

	return func(m *StatefulImpl) error {
		m._start = f
		return nil
	}
}

func OptStop(f Fn) StatefulFnOptType {

	return func(m *StatefulImpl) error {
		m._stop = f
		return nil
	}
}

func optPause(f Fn) StatefulFnOptType {

	return func(m *StatefulImpl) error {
		m._pause = f
		return nil
	}
}

func optUnpause(f Fn) StatefulFnOptType {

	return func(m *StatefulImpl) error {
		m._unpause = f
		return nil
	}
}

func OptDone(f Fn) StatefulFnOptType {

	return func(m *StatefulImpl) error {
		m._done = f
		return nil
	}
}

func OptDoneFromInitialized(f Fn) StatefulFnOptType {

	return func(m *StatefulImpl) error {
		m._doneFromInitialized = f
		return nil
	}
}

func OptDoneFromRunning(f Fn) StatefulFnOptType {

	return func(m *StatefulImpl) error {
		m._doneFromRunning = f
		return nil
	}
}

func OptDoneFromStopped(f Fn) StatefulFnOptType {

	return func(m *StatefulImpl) error {
		m._doneFromStopped = f
		return nil
	}
}

func OptDoneFromPaused(f Fn) StatefulFnOptType {

	return func(m *StatefulImpl) error {
		m._doneFromPaused = f
		return nil
	}
}

func (m *StatefulImpl) stateFn(id Id) Fn {
	return m.states[id]
}

func (m *StatefulImpl) Id() string { return m.id }

func (m *StatefulImpl) Ctx() context.Context { return m.ctx }

// When called the context of this stateful is done, and it will go to the Done-state.
//
// useful for background work, e. g. audio-callbacks, servers, ...
// and provided so that those can tell state-functions that they are done
func (m *StatefulImpl) WorkCancel() { m._workCancel() }

func (m *StatefulImpl) ErrC() chan error {

	return m.errC
}

func (m *StatefulImpl) running() Id {

	log.Printf("%s.%s()", m.Id(), "running")
	return m._running(m)
}

func (m *StatefulImpl) work() Id { return m._work(m) }

func (m *StatefulImpl) init() Id    { log.Printf("%s.%s()", m.Id(), "init"); return m._init(m) }
func (m *StatefulImpl) run() Id     { log.Printf("%s.%s()", m.Id(), "run"); return m._run(m) }
func (m *StatefulImpl) start() Id   { log.Printf("%s.%s()", m.Id(), "start"); return m._start(m) }
func (m *StatefulImpl) stop() Id    { log.Printf("%s.%s()", m.Id(), "stop"); return m._stop(m) }
func (m *StatefulImpl) pause() Id   { log.Printf("%s.%s()", m.Id(), "pause"); return m._pause(m) }
func (m *StatefulImpl) unpause() Id { log.Printf("%s.%s()", m.Id(), "unpause"); return m._unpause(m) }

func (m *StatefulImpl) done() Id {

	log.Printf("%s.%s()", m.Id(), "done")
	return m._done(m)
}

func (m *StatefulImpl) doneFromInitialized() Id {

	log.Printf("%s.%s()", m.Id(), "doneFromInitialized")
	return m._doneFromInitialized(m)
}

func (m *StatefulImpl) doneFromRunning() Id {

	log.Printf("%s.%s()", m.Id(), "doneFromRunning")
	return m._doneFromRunning(m)
}

func (m *StatefulImpl) doneFromStopped() Id {

	log.Printf("%s.%s()", m.Id(), "ddoneFromStopped")
	return m._doneFromStopped(m)
}

func (m *StatefulImpl) doneFromPaused() Id {

	log.Printf("%s.%s()", m.Id(), "doneFromPaused")
	return m._doneFromPaused(m)
}
