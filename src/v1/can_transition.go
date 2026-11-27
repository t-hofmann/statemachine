package state

import (
	"fmt"
	"log"
	"os"
	"sync"
	"sync/atomic"
)

type HasTransitions interface {
	// request transition to state -
	// returns reached stated
	To(Id) Id
	respond(Id) Id

	// communicate transition requests -
	// closed when parent context or work is done
	TransitionCh() <-chan Id
	closeTransitionCh()
}

type CanTransition struct {
	sync.Mutex
	ch chan Id

	isClosed atomic.Bool
}

func newCanTransition() *CanTransition {

	canTransition := &CanTransition{
		Mutex: sync.Mutex{},
		ch:    make(chan Id),
	}

	return canTransition
}

func (canTr *CanTransition) To(req Id) Id {

	// locking => one request at a time, to realize a request-response scheme
	canTr.Lock()
	defer canTr.Unlock()

	if canTr.isClosed.Load() {

		if req != Done {
			fmt.Fprintf(os.Stderr, "error: '%v' rejected because process is already terminated and hence stopped processing requests", req)
			log.Printf("returning '%s'", Done)
		}

		return Done
	}

	canTr.ch <- req
	res := <-canTr.ch

	log.Printf("requested: %s, reached: %s", req, res)

	if res != req {
		fmt.Fprintf(os.Stderr, "request %v failed - got %v", req, res)
	}

	return res
}

func (canTr *CanTransition) respond(state Id) Id {

	canTr.ch <- state
	return state
}

func (canTr *CanTransition) TransitionCh() <-chan Id {

	return canTr.ch
}

func (canTr *CanTransition) closeTransitionCh() {

	canTr.Lock()
	defer canTr.Unlock()

	isSwapped := canTr.isClosed.CompareAndSwap(false, true)
	if isSwapped {
		close(canTr.ch)
	}
}
