package state

import (
	"fmt"
	"os"

	"github.com/pkg/errors"

	cmap "github.com/orcaman/concurrent-map/v2"
)

type Machine interface {
	add(State) error

	// starts the execution of this state-machine from the state defined by the given ID
	Exec(initialStateId string) error

	// get state by id, error if not found
	State(string) (State, error)

	reqC() chan string
}

type machineImpl struct {
	_reqC chan string

	ss cmap.ConcurrentMap[string, State]
}

// the first state is used as the initial state
func NewMachine(ss ...State) (Machine, error) {

	m := &machineImpl{
		_reqC: make(chan string),
		ss:    cmap.New[State](),
	}

	for _, s := range ss {
		if err := m.add(s); err != nil {
			return nil, err
		}
	}

	return m, nil
}

func (m *machineImpl) add(s State) error {

	if ok := m.ss.SetIfAbsent(s.Id(), s); !ok {
		return errors.New(fmt.Sprintf("could not add state - state with key '%s' already exists", s.Id()))
	}

	return nil
}

func (m *machineImpl) State(id string) (State, error) {

	s, ok := m.ss.Get(id)
	if !ok {
		return nil, errors.New(fmt.Sprintf("state %s not found", id))
	}

	return s, nil
}

func (m *machineImpl) String() string {

	str := "machine-states:\n"

	m.ss.IterCb(func(key string, v State) {
		str += fmt.Sprintf("%s\n", v)
	})

	return str
}

func (m *machineImpl) reqC() chan string { return m._reqC }

func (m *machineImpl) Exec(initialStateId string) error {

	initial, err := m.State(initialStateId)
	if err != nil {
		fmt.Fprintf(os.Stderr, "could not get initial state '%s' from machine", initialStateId)
		return err
	}

	return exec(initial)
}

func exec(initial State) error {

	var err error

	for s := initial; s != nil; {

		old := s

		s, err = s.f(s) // beware of: `s, err:=...` - that would shadow `s`
		if err != nil {

			fmt.Fprintf(os.Stderr, "error on transition from '%s' to '%s'", old, s)
			return err // maybe write this to an error channel of the machine...
		}

	}

	return err
}
