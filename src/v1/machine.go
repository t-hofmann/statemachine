package state

import (
	"fmt"
	"log"
	"os"
)

//go:generate stringer -type Id
type Id int

// state types
const (
	endState Id = iota
	startState
	Error
	Initialized
	Running
	Stopped
	Paused
	Done
)

// Starts the machine in the initialized state.
func Exec(m Stateful) {

	for id := start(m); id != endState; {

		id = m.stateFn(id)(m)
	}
}

func errorFn(m Stateful) Id {

	log.Printf("%s.%s()", m.Id(), "errorFn")

	return Done // Done => doneFn() is executed
}

func start(m Stateful) Id {

	startState2Running := func(m Stateful) Id {

		var id Id
		if id = m.init(); id != Initialized {
			return Error
		}

		if id != Initialized {
			return Error
		}

		if id = m.run(); id != Running {
			return Error
		}
		return Running
	}

	for {
		select {

		case <-m.Ctx().Done():

			return Done

		case transition, ok := <-m.TransitionCh():

			if !ok {
				return Done
			}

			switch transition {

			case Initialized:

				return m.respond(m.init())

			case Running:

				return m.respond(startState2Running(m))

			case Stopped:

				if id := startState2Running(m); id != Running {
					return m.respond(id)
				}

				return m.respond(m.stop())

			case Paused:

				if id := startState2Running(m); id != Running {
					return m.respond(Error)
				}

				return m.respond(m.pause())

			case Done:
				if id := m.init(); id != Initialized {
					return m.respond(Error)
				}
				return m.respond(m.doneFromInitialized())

			default:
				fmt.Printf("'%v' not possible - staying in '%v'", transition, startState)
				m.respond(startState)
			}
		}
	}
}

func initialized(m Stateful) Id {

	for {

		select {

		case <-m.Ctx().Done():

			return m.doneFromInitialized()

		case tr, ok := <-m.TransitionCh():

			if !ok {
				return m.doneFromInitialized()
			}

			switch tr {

			case Running:

				if id := m.run(); id != Running {
					return m.respond(Error)
				}

				return m.respond(tr)

			case Done:

				if id := m.doneFromInitialized(); id != Done {
					return m.respond(Error)
				}

				return m.respond(tr)

			default:

				log.Printf("'%v' not possible - staying in '%v'", tr, Initialized)
				m.respond(Initialized) // stay in this loop => accept further transition requests
			}
		}
	}
}

func running(m Stateful) Id {

	return m.running()
}

func stopped(m Stateful) Id {

	for {
		select {

		case <-m.Ctx().Done():

			return m.doneFromStopped()

		case transition, ok := <-m.TransitionCh():

			if !ok {
				return m.doneFromStopped()
			}

			switch transition {

			case Running:

				if id := m.start(); id != Running {
					return m.respond(Error)
				}

				return m.respond(transition)

			case Done:

				log.Println("state.stopped() handling DONE request")

				if id := m.doneFromStopped(); id != Done {
					return m.respond(Error)
				}

				return m.respond(transition)

			default:

				log.Printf("%s.%s()", m.Id(), fmt.Sprintf("'%v' not possible - staying in '%v'", transition, Stopped))
				m.respond(Stopped)
			}
		}
	}
}

func paused(m Stateful) Id {

	for {
		select {

		case <-m.Ctx().Done():

			return m.doneFromPaused()

		case transition, ok := <-m.TransitionCh():

			if !ok {
				return m.doneFromPaused()
			}

			switch transition {

			case Running:

				if id := m.unpause(); id != Running {
					return m.respond(Error)
				}

				return m.respond(transition)

			case Stopped:

				if id := m.stop(); id != Stopped {
					return m.respond(Error)
				}

				return m.respond(transition)

			case Done:

				if id := m.doneFromPaused(); id != Done {
					return m.respond(Error)
				}
				return m.respond(transition)

			default:
				log.Printf("%s: '%v' not possible - staying in '%v'", m.Id(), transition, Paused)
				m.respond(Paused)
			}
		}
	}
}

func done(m Stateful) Id {

	log.Printf("%s.%s()", m.Id(), "state.done")

	if id := m.done(); id != Done {
		fmt.Fprintf(os.Stderr, "%s: done() returned: %s", m.Id(), id)
		return errorFn(m)
	}

	go m.closeTransitionCh()

	for req := range m.TransitionCh() { // ranges over requests until closed

		fmt.Fprintf(os.Stderr, "already in shutdown mode: received request: %s, staying in %s", req, Done)
		m.respond(Done)
	}

	return endState

}
