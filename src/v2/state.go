package state

import (
	"fmt"
	"log"

	cmap "github.com/orcaman/concurrent-map/v2"
	"github.com/pkg/errors"
)

type State interface {
	Id() string

	// the machine this state belongs to
	m() Machine

	// parameter is the current State, returns new State
	f(State) (State, error)

	// error that is the reason this state was reached (if any)
	Err() error

	isRequestable(string) bool
}

type StateFn func(State) (State, error)

type stateImpl struct {
	id string

	err error

	_m Machine

	_f StateFn

	_def State

	_reqC    chan string
	reqables cmap.ConcurrentMap[string, string]

	// defaultSubsequentState State
}

type stateImplFnOpt func(*stateImpl) error

// A state belongs to a machine and defines a function that is executed by that machine.
//
// That function returns the next state, so that the machine can promote to the next state.
//
// Parameters:
//
// If requestable states are specified, it will wait until a request is received
// and proceed as requested.
//
// A default state will be returned if no requestable is specified or no request is received.
//
// At least one of OptDefault and OptRequestable is required.
func NewState(m Machine, id string, oo ...stateImplFnOpt) (State, error) {

	s := &stateImpl{
		_m: m,
		id: id,
		//_f: func(State) State { return nil },

		_reqC:    make(chan string),
		reqables: cmap.New[string](),
	}

	for _, o := range oo {
		if err := o(s); err != nil {
			return nil, err
		}
	}

	if s._f == nil && s._def != nil {
		s._f = s._def.f // ob das geht? - nötig?
	}

	if err := m.add(s); err != nil {
		return nil, err
	}

	return s, nil
}

func NewStateControllable(m Machine, id string, oo ...stateImplFnOpt) (State, error) {

	oo = append(oo,
		optF(func(cur State) (State, error) {

			req := <-cur.m().reqC()

			if cur.isRequestable(req) {
				return cur.m().State(req)
			}

			return nil, errors.New(fmt.Sprintf("state '%s' not requestable from current state '%s'", req, cur))
		}),
	)

	return NewState(m, id, oo...)
}

func NewStateControllableWithDefault(m Machine, id string, def State, opt ...stateImplFnOpt) (State, error) {

	opt = append(opt,
		Default(def),

		optF(func(cur State) (State, error) {

			select {
			case req := <-cur.m().reqC():
				log.Printf("%s received %s", id, req)

				if cur.isRequestable(req) {
					return cur.m().State(req)
				}
				return nil, errors.New(fmt.Sprintf("state '%s' not requestable from current state '%s'", req, cur))
			default:
				return def, nil

			}
		}),
	)

	return NewState(m, id, opt...)
}

func optF(f func(State) (

	State, error)) func(*stateImpl) error {

	return func(s *stateImpl) error {

		s._f = f
		return nil
	}
}

// Specifies the default state.
func Default(def State) func(*stateImpl) error {

	return func(s *stateImpl) error {

		if s._def != nil {
			return errors.New("default state already set")
		}

		s._def = def
		return nil
	}
}

// Specifies states that are requestable.
func Requestable(ss ...string) stateImplFnOpt {

	return func(s *stateImpl) error {

		for _, r := range ss {
			if err := s.addRequestable(r); err != nil {
				return err
			}
		}

		return nil
	}
}

func (s *stateImpl) addRequestable(r string) error {

	if ok := s.reqables.SetIfAbsent(r, r); !ok {
		return errors.New(fmt.Sprintf("could not add '%s'", r))
	}

	return nil
}

func (s *stateImpl) Id() string { return s.id }
func (s *stateImpl) f(State) (State, error) {

	return s._f(s)
}

func (s *stateImpl) m() Machine { return s._m }

func (s *stateImpl) Err() error { return s.err }

func (s *stateImpl) isRequestable(id string) bool {

	return s.reqables.Has(id)
}

func (s *stateImpl) String() string { return s.Id() }
