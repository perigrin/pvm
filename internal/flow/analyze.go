// ABOUTME: Analyze: a Perl file in, and out the type of each expression that was asked about, at its byte.
// ABOUTME: It loads and parses the file as psc does, writes it down as a Program, and runs the loop.

// Package flow finds what values each variable and expression of a Perl program may have where. It follows the ways a
// run may take, so a type is what holds there and not what was written last above it. README.md says how it works.
package flow

import (
	"cmp"
	"fmt"
	"math/rand"
	"runtime/debug"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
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

// Options is what a check may ask for besides. The zero Options warns of the least.
type Options struct {
	// WarnLossyCoercion warns where a conversion loses a value and perl does not say so, WarnPossibleUndef where a sub's
	// declaration says that it may give undef, and WarnPossibleMismatch where only some of the values do not fit.
	WarnLossyCoercion, WarnPossibleUndef, WarnPossibleMismatch bool
	// Untrusted is the names, without sigil or package, that text taken out of the file holds: a variable or a sub of one
	// may be anything. Unread is the imports in that text.
	Untrusted map[string]bool
	Unread    []load.Unread
	// Stop is asked now and then whether to go on. An error it gives ends the analysis, which returns it.
	Stop func() error
}

// Analysis is what is found of a file.
type Analysis struct {
	// Diagnostics is what is reported of it, each once, in the order of the file.
	Diagnostics []source.Diagnostic
	// Strict is what perl refuses under `use strict`, and Undeclared the names that nothing read declares.
	Strict     []source.Diagnostic
	Undeclared []source.Undeclared
	SPPF       *cst.SPPF    // its parse
	Loaded     *load.Result // and what was loaded for it

	names    *compiler           // what each name in it means
	demands  map[bodyID][]demand // what each sub asks of its parameters
	methods  map[bodyID]bool     // the subs that are called as methods, with what they are called on first
	reported map[said][]blockID  // the faults that were reported, each with the blocks that it was reported in
	settled  map[node]int
	live     []OpID // the operations that a report may be of, see operations
	run      *run
	asked    [][]OpID
	list     []bool
}

// Analyze is Options.Analyze with none set.
func Analyze(path string, src []byte, cache *load.ModuleCache, inc load.INC, questions ...Question) (*Analysis, error) {
	return Options{}.Analyze(path, src, cache, inc, questions...)
}

// Analyze analyses src, the file at path. The error is a *source.Refusal where the file does not parse, and Stop's where
// that ended it: cache is whole then. A panic, which is a fault of this package, comes back as an error too, with where it
// was: one file must not end the work on the others, and no type is said of it.
func (o Options) Analyze(path string, src []byte, cache *load.ModuleCache, inc load.INC, questions ...Question) (a *Analysis, err error) {
	h := &halt{ask: o.Stop}
	defer func() {
		if fault := recover(); fault == h {
			a, err = nil, h.err
		} else if fault != nil {
			a, err = nil, fmt.Errorf("the flow analysis of %s: %v\n%s", path, fault, debug.Stack())
		}
	}()
	a = &Analysis{}
	if a.Loaded, err = cache.LoadUntil(src, inc, h.asked); err != nil {
		return nil, err
	}
	if len(o.Unread) > 0 {
		a.Loaded.Unread = slices.Concat(a.Loaded.Unread, o.Unread)
		slices.SortStableFunc(a.Loaded.Unread, func(a, b load.Unread) int { return cmp.Compare(a.Pos, b.Pos) })
	}
	if a.SPPF, err = source.Parse(path, src, a.Loaded, h.asked); err != nil {
		return nil, err
	}
	known := map[string]*load.Facts{} // cache works them out again each time
	facts := func(module string) *load.Facts {
		if f := known[module]; f != nil {
			return f
		}
		// what is asked here only a declaration says, so with no @INC the source of a module that has none is not read
		f, _, _ := cache.ModuleFacts(module, load.INC{Version: inc.Version})
		known[module] = cmp.Or(f, &load.Facts{})
		return known[module]
	}
	c := compile(a.SPPF.Root(), src, a.Loaded, facts, h)
	c.brought = broughtBy(cache, inc, h.asked)
	c.isModule = isModule(cache, inc)
	a.Diagnostics, a.Strict, a.Undeclared = c.diagnostics, c.strictly, c.unknownNames()
	a.names = c
	byPlace := func(a, b source.Diagnostic) int { return cmp.Compare(a.StartByte, b.StartByte) }
	slices.SortStableFunc(a.Strict, byPlace)
	p, asked := lower(path, a.SPPF.Root(), src, questions, a.Loaded, facts, o.Untrusted, c, h)
	types := newAnalysis(p, asked, questions, nil)
	a.run, a.asked, a.list = types.run, types.asked, types.list
	a.settle()
	a.judge(o)
	a.arities()
	a.lacking()
	a.counts()
	a.misgiven(o)
	slices.SortStableFunc(a.Diagnostics, byPlace)
	return a, nil
}

// isModule is whether inc has the module that name says.
func isModule(cache *load.ModuleCache, inc load.INC) func(name string) bool {
	return func(name string) bool {
		_, _, ok := cache.ModuleFacts(name, inc)
		return ok
	}
}

// broughtBy is globs.brings, as the loader has it.
func broughtBy(cache *load.ModuleCache, inc load.INC, stop func() error) func(text string) ([]string, bool) {
	return func(text string) (names []string, others bool) {
		r, err := cache.LoadUntil([]byte(text), inc, stop)
		if err != nil {
			return nil, true
		}
		for _, d := range r.Decls {
			names = append(names, d.Name)
		}
		for _, name := range r.Globs {
			names = append(names, name[strings.LastIndex(name, ":")+1:])
		}
		return names, slices.ContainsFunc(r.Unread, func(u load.Unread) bool { return !u.Hints })
	}
}

func newAnalysis(p *Program, asked [][]OpID, questions []Question, shuffle *rand.Rand) *Analysis {
	a := &Analysis{run: solve(p, shuffle), asked: asked}
	for _, q := range questions {
		a.list = append(a.list, q.List)
	}
	return a
}

// halt asks whether to stop. What it stops is left by a panic with it.
type halt struct {
	ask   func() error
	err   error
	steps int
}

// step counts a small piece of work.
func (h *halt) step() {
	if h == nil {
		return
	}
	if h.steps++; h.steps%1000 == 0 && h.asked() != nil {
		panic(h)
	}
}

// asked is the error that ends the work, which no later question takes back.
func (h *halt) asked() error {
	if h.err == nil && h.ask != nil {
		h.err = h.ask()
	}
	return h.err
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
