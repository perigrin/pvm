// ABOUTME: How a loop is left: what each next, last and redo leaves its variables for the code after, and whether a
// ABOUTME: condition ever ends it. perl decides a loop's way out as it runs; what is not known counts as a way out.

package infer

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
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

// anyLoop is the label of a jump that may leave any loop around it: one computed, or a call of code that jumps.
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

// mayJump records what a call of code of this file, one of whose subs jumps out of its caller's loop, may leave.
func (w *nodeWalk[N]) mayJump() {
	if w.hidden.jumps {
		w.jump("last", anyLoop)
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

// carry marks each scalar body assigns as carried into a turn of it, and gives those that were not.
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

// eachJump calls f on the operator and the label of each jump in n, and on `last ?` for each call or eval of a string that
// may jump, with the labels of the loops in n around it. What a sub or a block given to a call holds runs elsewhere.
func (w *nodeWalk[N]) eachJump(n N, f func(op, label string, around []string)) {
	seen := map[cst.ID]bool{}
	var visit func(n N, label string, around []string, shared bool)
	visit = func(n N, label string, around []string, shared bool) {
		if shared { // as each says
			if seen[n.ID()] {
				return
			}
			seen[n.ID()] = true
		}
		for r := range n.Readings() {
			kind, in := nodeRules[ruleText(n.Rule(r))], around
			switch kind {
			case rSub, rAnonSub:
				continue
			case rLoopex:
				f(w.text(n.Child(r, 0)), w.jumpLabel(n, r), around)
			case rCall, rMethod:
				if w.hidden.jumps {
					f("last", anyLoop, around)
				}
			case rBuiltin:
				if _, args, _ := w.builtinCall(n); w.runsText(n, args) {
					f("last", anyLoop, around)
				}
			case rWhile, rFor:
				in = append(slices.Clip(around), label)
			case rModifier:
				if kw := n.Child(r, 1).Symbol(); (kw == "KW_WHILE" || kw == "KW_UNTIL" || kw == "KW_FOR") && !w.runsFirst(n, r) {
					in = append(slices.Clip(around), label)
				}
			}
			if n.Symbol() == "bare_statement_block" {
				in = append(slices.Clip(around), label)
			}
			for i := range n.Children(r) {
				c, l := n.Child(r, i), ""
				if kind == rCall && c.Symbol() == "block" {
					continue
				}
				if first := n.Child(r, 0); first.Symbol() == "LABEL" {
					l = w.text(first)
				} else if c.Symbol() == "barestmt" || strings.HasPrefix(c.Symbol(), "bare_statement") || c.Symbol() == "sideff" {
					l = label
				}
				visit(c, l, in, shared || n.Readings() > 1)
			}
		}
	}
	visit(n, "", nil, false)
}

// jumpLabel is the label reading r of n, a jump, names, "" for none.
func (w *nodeWalk[N]) jumpLabel(n N, r int) string {
	if n.Children(r) == 1 {
		return ""
	}
	return cmp.Or(w.text(n.Child(r, 1)), anyLoop) // an expression may name any loop
}

// runsFirst is whether reading r of n, a statement modifier, is a `do BLOCK while C`, no loop to next and last.
func (w *nodeWalk[N]) runsFirst(n N, r int) bool {
	_, rule := w.unwrap(n.Child(r, 0))
	return rule == "termdo ::= KW_DO block" && n.Child(r, 1).Symbol() != "KW_FOR"
}

// jumpsOut is whether code n, a sub's body, has a jump that no loop in it takes: perl 5.42.0 leaves the loop its caller
// is in, "Exiting subroutine via last".
func (w *nodeWalk[N]) jumpsOut(n N) (out bool) {
	w.eachJump(n, func(op, label string, around []string) {
		out = out || op != "goto" && op != "dump" && label != anyLoop && (label == "" && len(around) == 0 || label != "" && !slices.Contains(around, label))
	})
	return out
}

// endless is whether n, a statement, is a loop that never ends: its condition always holds, and it has no last. What
// follows it never runs; a return or a die in it is no way there.
func (w *nodeWalk[N]) endless(n N, label string) bool {
	if n.Readings() != 1 {
		return false
	}
	do := false
	switch rule := ruleText(n.Rule(0)); nodeRules[rule] {
	case rWhile:
		if !w.constantly(n.Child(0, 3), n.Child(0, 0).Symbol() == "KW_WHILE") {
			return false
		}
	case rFor:
		if !cStyle(n, 0) || !w.constantly(n.Child(0, 5), true) {
			return false
		}
	case rModifier:
		kw := n.Child(0, 1).Symbol()
		if kw != "KW_WHILE" && kw != "KW_UNTIL" || !w.constantly(n.Child(0, 2), kw == "KW_WHILE") {
			return false
		}
		do = w.runsFirst(n, 0)
	default:
		if strings.HasPrefix(rule, "labfullstmt ::= LABEL") {
			return w.endless(n.Child(0, 2), w.text(n.Child(0, 0)))
		}
		switch n.Symbol() {
		case "fullstmt", "labfullstmt", "barestmt", "bare_statement_expression":
			return w.endless(n.Child(0, 0), label)
		}
		return false
	}
	ends := false
	for i := range n.Children(0) {
		w.eachJump(n.Child(0, i), func(op, to string, around []string) {
			switch {
			case op == "next" || op == "redo":
			case op != "last" || to == anyLoop:
				ends = true
			case to == "":
				ends = ends || len(around) == 0 && !do
			default:
				ends = ends || to == label && !slices.Contains(around, to)
			}
		})
	}
	return !ends
}

// cStyle is whether reading r of n, a for, is `for (A; B; C)`.
func cStyle[N cst.Node[N]](n N, r int) bool {
	return n.Children(r) == 11 && n.Child(r, 1).Symbol() == "PERLY_PAREN_OPEN"
}

// constantly is whether the condition n is always true, or false where holds is false. One left out is true.
func (w *nodeWalk[N]) constantly(n N, holds bool) bool {
	if sp := n.Span(); sp.Start == sp.End {
		return holds
	}
	truth, ok := w.constant(n)
	return ok && truth == holds
}

// constant is whether n is true, where it is a literal, `!` or `not` of one, or a constant `use constant` gives one.
// shortcut: perl folds any operator over constants, `1 == 1` too; fold more when code is seen that writes it.
func (w *nodeWalk[N]) constant(n N) (truth, ok bool) {
	if items, ok := w.parenthesized(n); ok {
		if len(items) != 1 {
			return false, false
		}
		return w.constant(items[0])
	}
	u, rule := w.unwrap(n)
	switch nodeRules[rule] {
	case rThing:
		if s, ok := w.literalContent(u); ok {
			return s != "" && s != "0", true
		}
		if t := w.text(u); w.thing(t) == types.Int || w.thing(t) == types.Num {
			digits := strings.TrimLeft(strings.ToLower(t), "0")
			if hex := strings.TrimLeft(digits, "xbo"); hex != digits {
				return strings.Trim(hex, "0_") != "", true
			}
			digits, _, _ = strings.Cut(digits, "e")
			return strings.Trim(digits, "0._") != "", true
		}
	case rPrefix:
		if op := w.text(u.Child(0, 0)); op == "!" || op == "not" {
			truth, ok := w.constant(u.Child(0, 1))
			return !truth, ok
		}
	case rCall:
		name, _ := w.callParts(u, 0)
		return w.declaredConstant(u, name)
	case rUnported: // a word of two readings, a constant's name and a string, has no one rule
		return w.declaredConstant(u, w.text(u))
	}
	return false, false
}

// declaredConstant is constant for name, used at n, by the one `use constant NAME => VALUE` before it that declares it.
func (w *nodeWalk[N]) declaredConstant(n N, name string) (truth, ok bool) {
	k := 0
	w.each(w.root, func(c N) {
		if c.Readings() != 1 || nodeRules[ruleText(c.Rule(0))] != rUse || c.Span().End > n.Span().Start || w.text(c.Child(0, 2)) != "constant" {
			return
		}
		items := w.items(c.Child(0, 3))
		if len(items) != 2 {
			return
		}
		if key, named := w.constKey(items[0]); named && key == name {
			truth, ok = w.constant(items[1])
			k++
		}
	})
	return truth, ok && k == 1
}

// runs is how often the body of a while loop runs, or a C-style for's, whose condition cond goes on where it holds, or
// fails, as holds says.
func (w *nodeWalk[N]) runs(cond N, holds bool) loopKind {
	if w.constantly(cond, holds) {
		return forever
	}
	return maybe
}

// jumpsOutOf is jumpsOut for the body of the sub that reading r of n declares.
func (w *nodeWalk[N]) jumpsOutOf(n N, r int) bool {
	for i := range n.Children(r) {
		if w.jumpsOut(n.Child(r, i)) {
			return true
		}
	}
	return false
}
