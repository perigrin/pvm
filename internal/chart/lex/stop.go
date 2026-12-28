// ABOUTME: Stop: how the caller of a parse ends it partway, asked by the long loops of the lexer's walk, the recognizer, the forest and the loader.
// ABOUTME: A step only counts, so an ordinary parse pays for a nil test and an increment.

package lex

// Stop is what a parse asks whether it is to stop. Its caller's function says so by an error; Step and Ask then leave
// the parse by a panic that Caught, which who made the Stop defers, turns back into that error: the loops that ask are
// deep in recursion whose results are values, not errors. A step is therefore never taken where something that outlives
// the parse is half written, or a lock is held. A nil *Stop never stops. It is for one goroutine.
type Stop struct {
	ask   func() error
	steps int
	err   error
}

// stopEvery is how many steps go by between two asks: some tens of microseconds in the recognizer.
const stopEvery = 256

// NewStop is a Stop that asks ask, nil for a nil ask.
func NewStop(ask func() error) *Stop {
	if ask == nil {
		return nil
	}
	return &Stop{ask: ask}
}

// Step counts n small pieces of work, and asks once stopEvery are counted.
func (s *Stop) Step(n int) {
	if s != nil {
		if s.steps += n; s.steps >= stopEvery {
			s.Ask()
		}
	}
}

// Ask asks now: before a piece of work that may be long and takes no steps itself. Once it has been given an error it
// gives that again, without a question, until Caught.
func (s *Stop) Ask() {
	if s == nil {
		return
	}
	s.steps = 0
	if s.err == nil {
		s.err = s.ask()
	}
	if s.err != nil {
		panic(s)
	}
}

// Caught, deferred, puts in err the error the parse was stopped by, if it was, and has the Stop ask
// again; any other panic goes on.
func (s *Stop) Caught(err *error) {
	if s != nil && s.err != nil {
		recover()
		*err, s.err = s.err, nil
	}
}
