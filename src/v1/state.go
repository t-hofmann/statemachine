package state

import (
	"context"
	"fmt"
	"log"
	"sync"
)

// When the given context is done the stateful will receive a request to terminate (.To(Done)).
// Errors from the stateful's error channel will be spooled to the given error-channel.
// Each stateful must have an individual error-channel, since they will be closed
// when the stateful's execution is done.
//
// parameters:
// - stateful to be started
// - context of the execution
// - error channel to spool errors to
func Run(ctx context.Context, s Stateful, errC chan error) {

	sigDone := make(chan struct{})

	go func() {
		Exec(s)
		close(sigDone)
		close(s.ErrC())
	}()

	if id := s.To(Running); id != Running {
		errC <- fmt.Errorf("got %s want %s", id, Running)
	}

	var wg sync.WaitGroup
	wg.Add(2)

	go func() { // spool errors
		for err := range s.ErrC() {
			errC <- err
		}

		wg.Done()
	}()

	go func() {
		select {
		case <-ctx.Done():
			log.Println("ctx.Done: sending Done request")
			if id := s.To(Done); id != Done {
				errC <- fmt.Errorf("got %s want %s", id, Done)
			}
		case <-sigDone:
			// p is done => no need to wait for ctx.done, - thereby guaranteeing that this go-routine returns
		}

		wg.Done()
	}()

	wg.Wait()
	log.Printf("%s: Run(): done", s.Id())
}
