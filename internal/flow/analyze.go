// ABOUTME: Analyze: a Perl file in, and out the type of each expression that was asked about, at its byte.
// ABOUTME: It loads and parses the file as psc does, writes it down as a Program, and runs the loop.

// Package flow finds what values each variable and expression of a Perl program may have where. It follows the ways a
// run may take, so a type is what holds there and not what was written last above it. README.md says how it works.
package flow

import (
	"fmt"
	"math/rand"
	"runtime/debug"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/source"
)

// Question asks for the type of Expr at byte Byte of the file, which is where a statement may start; what stands before
// it has run. List asks for all of its values, and else for the one of scalar context.
type Question struct {
	Byte int
	Expr string
	List bool
}

// Analysis is the finished types of a file.
type Analysis struct {
	run   *run
	asked [][]OpID
	list  []bool
}

// Analyze analyses src, the file at path. The error is a *source.Refusal where the file does not parse. A panic, which is
// a fault of this package, comes back as an error too, with where it was: one file must not end the work on the others,
// and no type is said of it.
func Analyze(path string, src []byte, cache *load.ModuleCache, inc load.INC, questions ...Question) (a *Analysis, err error) {
	defer func() {
		if fault := recover(); fault != nil {
			a, err = nil, fmt.Errorf("the flow analysis of %s: %v\n%s", path, fault, debug.Stack())
		}
	}()
	p, asked, err := program(path, src, cache, inc, questions)
	if err != nil {
		return nil, err
	}
	return newAnalysis(p, asked, questions, nil), nil
}

func newAnalysis(p *Program, asked [][]OpID, questions []Question, shuffle *rand.Rand) *Analysis {
	a := &Analysis{run: solve(p, shuffle), asked: asked}
	for _, q := range questions {
		a.list = append(a.list, q.List)
	}
	return a
}

// program loads, parses and lowers.
func program(path string, src []byte, cache *load.ModuleCache, inc load.INC, questions []Question) (*Program, [][]OpID, error) {
	loaded := cache.LoadINC(src, inc)
	s, err := source.Parse(path, src, loaded, nil)
	if err != nil {
		return nil, nil, err
	}
	p, asked := lower(path, s.Root(), src, questions, loaded, func(module string) map[string]string {
		if f, _, ok := cache.ModuleFacts(module, inc); ok {
			return f.Guards
		}
		return nil
	})
	return p, asked, nil
}

// GaveUp is whether the file took more work than maxSteps. Every answer is any value then.
func (a *Analysis) GaveUp() bool { return a.run.gaveUp() }

// Type is what question i is answered. Where the code around it is not lowered yet it is any value.
func (a *Analysis) Type(i int) Type {
	widest := one(Scalar)
	if a.list[i] {
		widest = anyList
	}
	if len(a.asked[i]) == 0 || a.GaveUp() {
		return widest
	}
	var t Type
	for _, id := range a.asked[i] {
		if a.run.ops[id].Kind == opNotDone && a.run.reached(a.run.ops[id].block) {
			return widest
		}
		t = join(t, a.run.result(id))
	}
	return t
}
