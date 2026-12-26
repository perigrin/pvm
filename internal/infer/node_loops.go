// ABOUTME: How a loop is left: what each next, last and redo leaves its variables for the code after, and whether a
// ABOUTME: condition ever ends it. perl decides a loop's way out as it runs; what is not known counts as a way out.

package infer

import (
	"cmp"
	"maps"
	"slices"
	"strconv"

	"tamarou.com/pvm/internal/types"
)

// loopKind is how often a loop's body runs.
type loopKind int

const (
	noLoop  loopKind = iota // a `do {} while`, which is none to next and last
	once                    // a bare block
	maybe                   // it may run no times, and ends by its condition
	forever                 // its condition always holds, so that only a jump ends it
)

// anyLoop is the label of a jump that may leave any loop around it: one computed, or a goto.
const anyLoop = "?"

// loopExits is the ways out of a loop: what the variables written in it held at each next or redo, and at each last.
type loopExits struct {
	kind       loopKind
	label      string
	frame      int // the frame of the loop
	next, last []loopExit
}

// loopExit is what each variable the loop had touched held at a jump, and the facts of elements in force there.
type loopExit struct {
	vars  map[scopedName]Symbol
	elems map[scopedName]types.Type
}

// jump records that op, a next, last, redo or goto, leaves the loop label names from here.
func (w *nodeWalk[N]) jump(op, label string) {
	if op != "next" && op != "last" && op != "redo" {
		label = anyLoop
	}
	at := loopExit{map[scopedName]Symbol{}, w.elems}
	for _, d := range slices.Backward(w.left) {
		l := d.loop
		if l == nil || label != "" && label != anyLoop && label != l.label {
			continue // perl leaves an eval or a `do {} while` on the way, and a loop of another label
		}
		for _, f := range w.st.frames[l.frame:] {
			for v := range f.vars {
				if sym, held := v.scope.symbols[v.name]; held && v.scope.open {
					at.vars[v] = sym
				}
			}
		}
		if op == "next" || op == "redo" {
			l.next = append(l.next, at)
		} else {
			l.last = append(l.last, at)
		}
		if label != anyLoop {
			return
		}
		at.vars = maps.Clone(at.vars)
	}
}

// joinSymbol is what a variable holds that either path leaves as a or b.
func joinSymbol(a, b Symbol) Symbol {
	a.Type = types.Join(a.Type, b.Type)
	a.ElemType = types.Join(a.ElemType, b.ElemType)
	a.KeyTypes = joinKeys(a.KeyTypes, b.KeyTypes)
	a.joinUndef(b)
	a.earlierTurn = max(a.earlierTurn, b.earlierTurn)
	a.carried = a.carried || b.carried
	a.number = a.number && b.number
	if a.ClassType != b.ClassType {
		a.ClassType = ""
	}
	return a
}

// joinWays is joinSymbol for a loop's end, a, and a jump out of it, b. Which of them ends it is not known, so an undef
// that a jump alone leaves, or that a jump replaces, is only possible, as repeated says.
func joinWays(a, b Symbol) Symbol {
	sym := joinSymbol(a, b)
	inA, inB := a.Type&types.Undef != 0, b.Type&types.Undef != 0
	if inB && !inA || a.Type == types.Undef && !inB || a.PossibleUndef || b.PossibleUndef {
		sym.PossibleUndef, sym.undefAt = true, 0
	}
	if a.ElemType == types.Unknown || b.ElemType == types.Unknown {
		sym.ElemType = types.Unknown
	}
	return sym
}

// joinExits joins into each variable what it held at each of exits. before is what each touched since the loop began
// held then, as one a jump did not find touched still does.
func (w *nodeWalk[N]) joinExits(exits []loopExit, before map[scopedName]Symbol) {
	for v, was := range before {
		sym, held := v.scope.symbols[v.name]
		if !held || !v.scope.open || len(exits) == 0 {
			continue
		}
		for _, e := range exits {
			at, ok := e.vars[v]
			if !ok {
				at = was
			}
			sym = joinWays(sym, at)
		}
		w.st.set(v, sym)
	}
	for _, e := range exits {
		w.elems = factsInBoth(w.elems, e.elems)
	}
}

// loopEnd leaves each variable what the ways out of l leave it. A loop that runs forever ends at a last alone, so what
// its other turns leave counts only where the last finds it: in a variable its own turn has not surely written.
func (w *nodeWalk[N]) loopEnd(l *loopExits) {
	before := maps.Clone(w.st.Touched())
	w.joinExits(l.next, before)
	w.dead = w.dead || l.kind == forever && len(l.last) == 0 && len(w.weighing) == 0
	if l.kind != forever || len(l.last) == 0 {
		w.joinExits(l.last, before)
		return
	}
	for v, was := range before {
		turn, held := v.scope.symbols[v.name]
		if !held || !v.scope.open {
			continue
		}
		var sym Symbol
		for i, e := range l.last {
			at, ok := e.vars[v]
			if !ok {
				at = was
			}
			if at.carried {
				at = joinWays(turn, at)
			}
			if i == 0 {
				sym = at
			} else {
				sym = joinSymbol(sym, at)
			}
		}
		w.st.set(v, sym)
	}
	for _, e := range l.last {
		w.elems = factsInBoth(w.elems, e.elems)
	}
}

// carry marks each variable body writes as carried into a turn of it, and gives those that were not. An assignment to a
// scalar takes the mark off, so an aggregate keeps it.
func (w *nodeWalk[N]) carry(body []N) []scopedName {
	var marked []scopedName
	for _, b := range body {
		for name := range w.writtenIn(b) {
			if s := w.st.scopeOf(name); s != nil && !s.symbols[name].carried {
				v := scopedName{s, name}
				sym := s.symbols[name]
				sym.carried = true
				w.st.set(v, sym)
				marked = append(marked, v)
			}
		}
	}
	return marked
}

// loopBlocks walks body, a loop's block and its continue block, which runs after a next too.
func (w *nodeWalk[N]) loopBlocks(body []N) {
	for _, b := range body {
		if sp := b.Span(); b.Symbol() == "cont" && sp.End > sp.Start {
			if l := w.left[len(w.left)-1].loop; len(l.next) > 0 {
				w.joinExits(l.next, maps.Clone(w.st.Touched()))
			}
		}
		w.walk(b)
	}
}

// jumpLabel is the label reading r of n, a jump, names, "" for none.
func (w *nodeWalk[N]) jumpLabel(n N, r int) string {
	if n.Children(r) == 1 {
		return ""
	}
	return cmp.Or(w.text(n.Child(r, 1)), anyLoop) // an expression may name any loop
}

// runs is how often the body of a loop runs whose condition cond goes on where it holds, or fails, as holds says: forever
// where cond is a literal that says so, or is left out. A constant's name is no literal here, nor is `!0`.
func (w *nodeWalk[N]) runs(cond N, holds bool) loopKind {
	u, _ := w.unwrap(cond)
	truth := cond.Span().Start == cond.Span().End
	if s, ok := w.literalContent(u); ok {
		truth = s != "" && s != "0"
	} else if k, err := strconv.ParseInt(w.text(u), 0, 64); err == nil {
		truth = k != 0
	} else if !truth {
		return maybe
	}
	if truth == holds {
		return forever
	}
	return maybe
}
