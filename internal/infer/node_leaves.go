// ABOUTME: Whether a statement always leaves the code around it, by a return or a die or by a next or last of a loop.
// ABOUTME: Also what each variable holds where a next or last leaves a loop, which what follows the loop runs with.

package infer

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/types"
)

// jump is a next, last or redo: where it is, which it is, the loop it goes to, no span where none in the file is
// around it by its label, and whether its label is computed, so that it may go to any.
type jump struct {
	at       int
	op       string
	to       cst.Span
	computed bool
}

// loopSpan is a loop a next or last may name: its span, its label, and where the part of it they leave it from is.
type loopSpan struct {
	span, body cst.Span
	label      string
}

// jumpsOf is what wordPlaces finds of a file's jumps: each, the loops, and each label, by where the statement it is on
// starts.
type jumpsOf struct {
	jumps  []jump
	names  []string // the label each jump writes, or ""
	loops  []loopSpan
	labels map[int]string
	// free is whether the file has a goto of a label, or a dump: any statement may be where control comes back to.
	free bool
}

// settled is each jump by where it is, with the loop it goes to.
func (j *jumpsOf) settled() []jump {
	for i, l := range j.loops {
		j.loops[i].label = j.labels[l.span.Start]
	}
	slices.SortFunc(j.loops, func(a, b loopSpan) int { return cmp.Or(a.body.Start-b.body.Start, b.body.End-a.body.End) })
	for i := range j.jumps {
		at := j.jumps[i].at
		after, _ := slices.BinarySearchFunc(j.loops, at+1, func(l loopSpan, at int) int { return l.body.Start - at })
		for _, l := range slices.Backward(j.loops[:after]) {
			if !j.jumps[i].computed && at < l.body.End && (j.names[i] == "" || j.names[i] == l.label) {
				j.jumps[i].to = l.span
				break
			}
		}
	}
	slices.SortFunc(j.jumps, func(a, b jump) int { return a.at - b.at })
	return j.jumps
}

// noteJumps adds what reading r of n, read by rule, a rule of kind, says to j.
func (w *nodeWalk[N]) noteJumps(j *jumpsOf, n N, r int, rule string, kind nodeRule) {
	loop := func(from, to int) {
		j.loops = append(j.loops, loopSpan{span: n.Span(), body: cst.Span{Start: from, End: to}})
	}
	sp := n.Span()
	switch {
	case strings.HasPrefix(rule, "labfullstmt ::="):
		j.labels[n.Child(r, 2).Span().Start] = w.text(n.Child(r, 0))
	case kind == rLoopex:
		op := w.text(n.Child(r, 0))
		if op != "next" && op != "last" && op != "redo" {
			j.free = j.free || !w.gotoSub(n, r)
			return
		}
		label, computed := "", false
		if n.Children(r) == 2 {
			u, rule := w.unwrap(n.Child(r, 1))
			label, computed = w.text(u), rule != "term ::= BAREWORD"
		}
		j.jumps, j.names = append(j.jumps, jump{at: sp.Start, op: op, computed: computed}), append(j.names, label)
	case rule == "bare_statement_block ::= block cont", kind == rWhile:
		loop(sp.Start, sp.End)
	case kind == rFor:
		for i := range n.Children(r) {
			if c := n.Child(r, i); c.Symbol() == "mblock" { // the list is read before the loop is entered
				loop(c.Span().Start, sp.End)
			}
		}
	case kind == rModifier && n.Child(r, 1).Symbol() == "KW_FOR": // perl 5.42.0's `last while 1` leaves the loop around it
		loop(sp.Start, n.Child(r, 0).Span().End)
	}
}

// gotoSub reports whether reading r of n, a LOOPEX, is `goto &f`, which leaves the sub as a return does.
func (w *nodeWalk[N]) gotoSub(n N, r int) bool {
	if n.Children(r) != 2 || w.text(n.Child(r, 0)) != "goto" {
		return false
	}
	_, rule := w.unwrap(n.Child(r, 1))
	return rule == "term ::= amper"
}

// jumpsIn is the jumps in sp, by where they are.
func (w *nodeWalk[N]) jumpsIn(sp cst.Span) []jump {
	from, _ := slices.BinarySearchFunc(w.jumps, sp.Start, func(j jump, at int) int { return j.at - at })
	to, _ := slices.BinarySearchFunc(w.jumps, sp.End, func(j jump, at int) int { return j.at - at })
	return w.jumps[from:max(from, to)]
}

// alwaysLeaves reports whether what follows n never runs after it: n always returns, dies, or goes to the end or the next
// turn of a loop around it. A node of several readings leaves where every reading does, since one of them is perl's.
func (w *nodeWalk[N]) alwaysLeaves(n N) bool {
	if n.Readings() == 0 {
		return false
	}
	known, seen := w.leaving[n.ID()]
	if seen {
		return known
	}
	all := true
	for r := range n.Readings() {
		all = all && w.leavesReading(n, r)
	}
	if n.Symbol() == "fullstmt" { // a block around it asks again
		w.leaving[n.ID()] = all
	}
	return all
}

// leavesReading is alwaysLeaves for reading r of n.
func (w *nodeWalk[N]) leavesReading(n N, r int) bool {
	rule := ruleText(n.Rule(r))
	kind := nodeRules[rule]
	switch {
	case rule == "stmtseq ::= stmtseq fullstmt":
		return w.alwaysLeaves(n.Child(r, 1)) || w.alwaysLeaves(n.Child(r, 0))
	case kind == rBlock:
		return w.alwaysLeaves(n.Child(r, 2))
	case kind == rIf:
		return w.alwaysLeaves(n.Child(r, 5)) && w.alwaysLeaves(n.Child(r, 6))
	case strings.HasPrefix(rule, "else ::= KW_ELSIF"):
		return w.alwaysLeaves(n.Child(r, 4)) && w.alwaysLeaves(n.Child(r, 5))
	case rule == "bare_statement_block ::= block cont": // a loop that runs once
		return w.alwaysLeaves(n.Child(r, 0)) && !slices.ContainsFunc(w.jumpsIn(n.Span()), func(j jump) bool {
			return j.op != "redo" && (j.computed || j.to == n.Span())
		})
	case n.Symbol() == "bare_statement_try_catch":
		return w.alwaysLeaves(n.Child(r, 1)) && w.alwaysLeaves(n.Child(r, 5)) || w.alwaysLeaves(n.Child(r, 6))
	case kind == rAnonSub, kind == rSub, n.Symbol() == "bare_statement_defer": // its block runs when it is called, or at the end
		return false
	case kind == rLoopex:
		op := w.text(n.Child(r, 0))
		return op == "next" || op == "last" || op == "redo" || w.gotoSub(n, r)
	case kind == rBuiltin:
		name := w.text(n.Child(r, 0))
		core := strings.TrimPrefix(name, "CORE::")
		if core == "return" || !neverReturns(w.core.builtin(core)) {
			return core == "return"
		}
		_, replaced := w.imported(name, n.Span().Start) // `use subs 'die'`
		return !replaced
	case kind == rCall:
		name, _ := w.callParts(n, r)
		c, _ := w.callee(name, n.Span().Start)
		return neverReturns(c.sigs)
	}
	c, ok := w.only(n, r)
	return ok && w.alwaysLeaves(c)
}

// neverReturns reports whether every one of sigs is declared to return nothing; false where there is none.
func neverReturns(sigs []types.Signature) bool {
	return len(sigs) > 0 && !slices.ContainsFunc(sigs, func(s types.Signature) bool { return s.Returns != types.None })
}

// exits reports whether n leaves, and never by a next, last or redo of a loop around it: by a return, or a call of a
// builtin or a sub a .tpm file declares to return nothing, as CORE.tpm does die and exit, and Carp.tpm croak.
func (w *nodeWalk[N]) exits(n N) bool {
	sp := n.Span()
	return w.alwaysLeaves(n) && !slices.ContainsFunc(w.jumpsIn(sp), func(j jump) bool {
		return j.computed || j.to.Start < sp.Start || j.to.End > sp.End || j.to == cst.Span{}
	})
}

// landing is what each variable the body of a loop, an eval or a try writes held where a next, a last or a die left it.
type landing struct {
	frame  int // the first frame of the symbol table the loop opened
	jumped bool
	// depth is how many frames are open in the loop's body, and sure what a guard there finds undef before it jumps: perl
	// 5.42.0 -w warns of the last $x of `my $x = undef; for (1) { last if !defined $x; $x = 5 } print $x + 1`.
	depth  int
	sure   map[scopedName]bool
	writes int // the symbol table's writes at the last note
	vars   map[scopedName]Symbol
	elems  map[scopedName]types.Type
}

// landing is an empty landing of what starts here.
func (w *nodeWalk[N]) landing() *landing {
	return &landing{frame: len(w.st.frames), vars: map[scopedName]Symbol{}, sure: map[scopedName]bool{}}
}

// leftAt is what l holds of each variable the loop has written, and of each l notes, where none is noted what it was
// before the loop.
func (w *nodeWalk[N]) leftAt(l *landing) map[scopedName]Symbol {
	left := w.st.touchedSince(l.frame)
	maps.Copy(left, l.vars)
	return left
}

// jumpFrom notes what the variables hold at n, a next, last or redo, for the loop it goes to.
func (w *nodeWalk[N]) jumpFrom(n N) {
	found := w.jumpsIn(cst.Span{Start: n.Span().Start, End: n.Span().Start + 1})
	if len(found) == 0 || w.dead {
		return
	}
	for _, d := range w.left {
		if d.loop == (cst.Span{}) || d.loop != found[0].to && !found[0].computed {
			continue
		}
		switch found[0].op {
		case "last":
			w.noteAt(d.last)
		case "next":
			w.noteAt(d.next)
			w.noteAt(d.back)
		case "redo":
			w.noteAt(d.back)
		}
	}
}

// dieFrom notes what the variables hold at reading r of n, read by a rule of kind, for the eval or try around it, where
// it may die, or return from an eval. A builtin that returns is taken not to die, as CORE.tpm does not say which may.
func (w *nodeWalk[N]) dieFrom(n N, r int, kind nodeRule) {
	d, ok := w.evalAround()
	if !ok || w.dead || d.dies.jumped && d.dies.writes == w.st.writes {
		return
	}
	switch kind {
	case rCall, rMethod, rSubscript, rCast, rBinop:
	case rBuiltin:
		if !w.leavesReading(n, r) || d.try && w.text(n.Child(r, 0)) == "return" {
			return
		}
	default:
		return
	}
	d.dies.writes = w.st.writes
	w.noteAt(d.dies)
}

// noteAt adds to l what the variables hold now.
func (w *nodeWalk[N]) noteAt(l *landing) {
	for v, before := range w.leftAt(l) {
		now, ok := v.scope.symbols[v.name]
		if !ok {
			continue
		}
		if l.jumped {
			now = l.join(v, before, now)
		}
		l.vars[v] = now
	}
	if l.jumped {
		l.elems = factsInBoth(l.elems, w.elems)
	} else {
		l.elems = w.elems
	}
	l.jumped = true
}

// mayComeBack starts a statement of span sp, and the func it returns, called where its branches have joined, joins into
// each variable what a next or redo in it takes to the loop's next turn, but for one the loop has written before it on
// every turn: perl 5.42.0 blesses the {} of `my $x; for (1, 2) { if ($_ == 1) { $x = {}; next } bless $x, 'F' }`.
func (w *nodeWalk[N]) mayComeBack(sp cst.Span) func() {
	var loops []departures
	var wrote []map[scopedName]Symbol
	for _, d := range w.left {
		if slices.ContainsFunc(w.jumpsIn(sp), func(j jump) bool {
			return d.loop != (cst.Span{}) && (j.computed || j.to == d.loop) && (j.op == "redo" || j.op == "next" && !d.once)
		}) {
			*d.back = landing{frame: d.back.frame, vars: map[scopedName]Symbol{}}
			loops, wrote = append(loops, d), append(wrote, w.st.touchedSince(d.back.frame))
		}
	}
	return func() {
		for i, d := range loops {
			for v, back := range d.back.vars {
				now, held := v.scope.symbols[v.name]
				if _, before := wrote[i][v]; held && v.scope.open && !before {
					w.st.set(v, joinJump(now, back))
				}
			}
		}
	}
}

// land joins what l notes into what the variables hold, or puts it in its place where reached is false: nothing else
// comes here. It reports whether anything does.
func (w *nodeWalk[N]) land(l *landing, reached bool) bool {
	if !l.jumped {
		return reached
	}
	for v, from := range w.leftAt(l) {
		now, held := v.scope.symbols[v.name]
		if !held || !v.scope.open {
			continue
		}
		if reached {
			from = l.join(v, from, now)
		}
		w.st.set(v, from)
	}
	if reached {
		w.elems = factsInBoth(w.elems, l.elems)
	} else {
		w.elems = l.elems
	}
	return true
}

// join is joinJump of what v holds where a jump left the loop and what it holds on a later path.
func (l *landing) join(v scopedName, jumped, later Symbol) Symbol {
	out := joinJump(jumped, later)
	if l.sure[v] && jumped.Type&types.Undef != 0 {
		out.PossibleUndef = jumped.PossibleUndef || later.PossibleUndef
	}
	return out
}

// joinJump is what a variable holds that is a on one path and b on another. An undef only one of them may hold is only
// possible.
func joinJump(a, b Symbol) Symbol {
	if a.Type == types.None {
		return b
	}
	if b.Type == types.None {
		return a
	}
	out := joinRest(a, b)
	out.Type, out.ElemType = types.Join(a.Type, b.Type), types.Join(a.ElemType, b.ElemType)
	out.KeyTypes = joinKeys(a.KeyTypes, b.KeyTypes)
	out.PossibleUndef = a.PossibleUndef || b.PossibleUndef || a.Type&types.Undef != b.Type&types.Undef
	if a.ClassType != b.ClassType {
		out.ClassType = ""
	}
	return out
}

// body walks the parts of a loop's body, its block and its continue, and reports whether its end is reached, by the
// block's or by a next or last.
func (w *nodeWalk[N]) body(parts ...N) bool {
	d := w.left[len(w.left)-1]
	reached := true
	defer func(dead bool) { w.dead = dead }(w.dead)
	d.next.depth, d.last.depth = len(w.st.frames), len(w.st.frames)
	for _, p := range parts {
		w.dead = w.dead || !reached && !w.free // the continue of a block that always ends by a last
		w.walk(p)
		if p.Symbol() != "cont" {
			reached = w.land(d.next, !w.alwaysLeaves(p))
		}
	}
	return w.land(d.last, reached)
}

// touchedSince is every name the frames from the k-th on have touched, with what it was before them.
func (st *SymbolTable) touchedSince(k int) map[scopedName]Symbol {
	out := map[scopedName]Symbol{}
	for _, f := range slices.Backward(st.frames[k:]) {
		maps.Copy(out, f.vars)
	}
	return out
}
