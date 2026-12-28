// ABOUTME: Tests Stop: how often it asks, that it gives its error until that is caught, and that it catches nothing else.
// ABOUTME: The packages that ask test that they do, and what a stop leaves behind.

package lex

import (
	"errors"
	"testing"
)

func TestStopGivesItsErrorUntilCaught(t *testing.T) {
	over, asked := errors.New("over"), 0
	s := NewStop(func() error { asked++; return over })
	run := func(f func()) (err error) {
		defer s.Caught(&err)
		f()
		return nil
	}
	if err := run(func() { s.Step(stopEvery - 1) }); err != nil || asked != 0 {
		t.Fatalf("one step short of an ask: %v, asked %d times", err, asked)
	}
	err := run(func() {
		defer s.Ask() // as what is deferred may, while the first stop unwinds
		s.Step(1)
	})
	if err != over || asked != 1 {
		t.Fatalf("%v, asked %d times; want the error, asked for once", err, asked)
	}
	if err := run(s.Ask); err != over || asked != 2 {
		t.Fatalf("after Caught: %v, asked %d times; want it asked again", err, asked)
	}
}

func TestStopLetsAPanicThrough(t *testing.T) {
	s := NewStop(func() error { panic("the ask's own") })
	defer func() {
		if p := recover(); p != "the ask's own" {
			t.Errorf("recovered %v", p)
		}
	}()
	var err error
	defer s.Caught(&err)
	s.Ask()
}
