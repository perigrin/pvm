// ABOUTME: What a condition proves of the variables it tests, read from cst.Node, and the narrowing where it holds.
// ABOUTME: flow.go reads the same guards from lower's kinds.

package infer

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/types"
)

// narrowBy narrows, where cond holds (or fails, where holds is false), each variable cond proves something of, and
// returns the names of those it narrowed.
func (w *nodeWalk[N]) narrowBy(cond N, holds bool) []string {
	return w.applyGuards(w.guards(cond, holds))
}

// under runs walk, the walk of x, where cond holds, or fails, as narrowBy says, and records what each variable it narrows holds there:
// the walk puts the variable back where the branches meet, and a reader of the table still finds what it was inside.
func (w *nodeWalk[N]) under(cond N, holds bool, x N, walk func()) {
	defer func(was []string) { w.defined = was }(w.defined)
	w.defined = append(slices.Clip(w.defined), w.definedCalls(cond, holds, cond, x)...)
	names := w.narrowBy(cond, holds)
	walk()
	for _, name := range names {
		w.shadow(name)
	}
}

// definedCalls is each call cond proves defined, as written, where it holds, or fails, as holds says: `prototype($f)` of
// `defined prototype($f) && ...`, whose variable neither tested nor x writes. No other builtin's undef is known to be the
// same again: `pos($s)` moves with a match, `glob($p)` steps on, `getc($fh)` reads on.
func (w *nodeWalk[N]) definedCalls(cond N, holds bool, tested, x N) []string {
	u, rule := w.unwrap(cond)
	switch rule {
	case "termunop ::= PERLY_EXCLAMATION_MARK term", "term ::= NOTOP listexpr":
		return w.definedCalls(u.Child(0, 1), !holds, tested, x)
	case "term ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE":
		return w.definedCalls(u.Child(0, 1), holds, tested, x)
	case "termbinop ::= term ANDAND term", "expr ::= expr ANDOP expr":
		if holds {
			return append(w.definedCalls(u.Child(0, 0), true, tested, x), w.definedCalls(u.Child(0, 2), true, tested, x)...)
		}
		return nil
	}
	if nodeRules[rule] != rBuiltin || !holds {
		return nil
	}
	name, args, _ := w.builtinCall(u)
	if name != "defined" || len(args) != 1 {
		return nil
	}
	call, crule := w.unwrap(args[0])
	if nodeRules[crule] != rBuiltin {
		return nil
	}
	name, args, _ = w.builtinCall(call)
	if name != "prototype" || len(args) != 1 {
		return nil
	}
	if sigil, v, ok := w.variable(args[0]); !ok || sigil != "$" || w.writtenIn(tested)["$"+v] || w.writtenIn(x)["$"+v] {
		return nil
	}
	return []string{w.text(call)}
}

// shadow records what name, a variable or an element of one, holds now, as SymbolTable.Shadow does.
func (w *nodeWalk[N]) shadow(name string) {
	if t, ok := w.elems[w.elemKey(name)]; ok {
		w.st.shadow(Symbol{Name: name, Type: t, Kind: SymVariable})
		return
	}
	w.st.Shadow(name)
}

// tested walks x where cond holds, or fails, as holds says, and gives, for each variable cond tests and x writes, the
// join of what x left it and what it was where cond went the other way: `defined $x or $x = 1` leaves $x defined, since
// it was where the right did not run.
func (w *nodeWalk[N]) tested(cond N, holds bool, x N) map[string]types.Type {
	skipped := map[string]types.Type{}
	for _, g := range w.guards(cond, !holds) {
		t, seen := skipped[g.VarName]
		if !seen {
			t = w.guardedVar(g.VarName)
		}
		skipped[g.VarName], _ = g.narrow(t)
	}
	left := map[string]types.Type{}
	w.under(cond, holds, x, func() {
		was := map[string]types.Type{}
		for name := range skipped {
			was[name] = w.guardedVar(name)
		}
		w.walk(x)
		for name, t := range was {
			if now := w.guardedVar(name); now != t {
				left[name] = types.Join(skipped[name], now)
			}
		}
	})
	return left
}

// guarded walks x, which runs only where cond, walked before it, holds, or fails, as holds says: the right of `&&` or
// `||`, or a statement with an if or unless modifier.
func (w *nodeWalk[N]) guarded(cond N, holds bool, x N) {
	var left map[string]types.Type
	w.alternatives(1, false, func(int) bool {
		left = w.tested(cond, holds, x)
		return w.exits(x)
	})
	w.past(cond, holds, x, left)
}

// past leaves what follows x, which tested walked and gave left for, and which runs only where cond holds, or fails, as
// holds says, knowing what that proves. Where x always exits, what follows runs only where cond went the other way, and
// where it leaves a loop, as leaveLoop says.
func (w *nodeWalk[N]) past(cond N, holds bool, x N, left map[string]types.Type) {
	switch {
	case w.exits(x):
		w.leaveEval(cond, !holds, x)
		w.narrowBy(cond, !holds)
	case w.leavesLoop(x):
		w.leaveLoop(cond, !holds)
	default:
		for name, t := range left {
			w.st.UpdateType(name, t)
		}
	}
}

// departures is, for each variable the walk narrowed past a statement that leaves the code around it, what the variable
// may hold where that statement left; and whether the code is an eval's block or a try's, which a die leaves, or a
// loop, which a next, last or redo does.
type departures struct {
	held      map[scopedName]Symbol
	eval, try bool
	loop      *loopExits // nil for all but a loop
	// returned is the variables of held noted at a return, whose value may be true, as an eval that ends well is.
	returned map[string]bool
}

// note adds what the variable name holds now to d.
func (w *nodeWalk[N]) note(d departures, name string) {
	s := w.st.scopeOf(name)
	if s == nil {
		return
	}
	v, now := scopedName{s, name}, s.symbols[name]
	if was, ok := d.held[v]; ok {
		now.Type, now.number = types.Join(was.Type, now.Type), was.number && now.number
		if was.ClassType != now.ClassType {
			now.ClassType = ""
		}
	}
	d.held[v] = now
}

// rejoin joins what d holds of each variable into what the variable holds now, since what follows runs on that path
// too.
func (w *nodeWalk[N]) rejoin(d departures) {
	for v, was := range d.held {
		if sym, held := v.scope.symbols[v.name]; held && v.scope.open {
			sym.Type = types.Join(sym.Type, was.Type)
			possible := sym.PossibleUndef || was.PossibleUndef
			sym.joinUndef(was)
			if possible && !d.eval { // as repeated says of what a loop leaves
				sym.PossibleUndef, sym.undefAt = true, 0
			}
			sym.earlierTurn = max(sym.earlierTurn, was.earlierTurn)
			sym.number = sym.number && was.number
			if sym.ClassType != was.ClassType {
				sym.ClassType = ""
			}
			w.st.set(v, sym)
		}
	}
}

// enter starts code a statement in it may leave, a loop's, an eval's or a try's as d says, and the func it returns ends
// it and gives what was noted of the statements that left it.
func (w *nodeWalk[N]) enter(d departures) func() departures {
	d.held, d.returned = map[scopedName]Symbol{}, map[string]bool{}
	w.left = append(w.left, d)
	return func() departures {
		w.left = w.left[:len(w.left)-1]
		return d
	}
}

// place is how many alternatives and jumps lie between the start of the code and the walk.
func (w *nodeWalk[N]) place() int { return w.depth + len(w.jumps) }

// maySkip reports whether sym holds the undef from before a loop where the first turn may not come, so that a later one,
// which finds what the turn before left, may be all that does.
func (w *nodeWalk[N]) maySkip(sym Symbol) bool {
	return sym.earlierTurn > 0 && w.place() >= sym.earlierTurn
}

// enterLoop starts a loop of body, and the func it returns ends it. A `do {} while` is no loop to perl's next and last,
// and its body no alternative: kind is noLoop for it. In between, the undef of a variable from outside that body assigns
// is only possible where maySkip says so: perl 5.42.0 -w is silent on `my $x = undef; for (1, 2) { print $x + 1 if $_ ==
// 2; $x = 5 }`, and warns without the `if`.
func (w *nodeWalk[N]) enterLoop(kind loopKind, body ...N) func() {
	loop := kind != noLoop
	var exits *loopExits
	if loop {
		exits = &loopExits{kind: kind, label: w.label}
	}
	end := w.enter(departures{loop: exits})
	mark := func(v scopedName, place int) {
		sym := v.scope.symbols[v.name]
		sym.earlierTurn = place
		w.st.set(v, sym)
	}
	jumps, label, turn := len(w.jumps), w.label, w.place()+1
	w.label = ""
	if loop {
		turn++ // repeated walks the body as an alternative
	}
	var marked []scopedName
	for _, v := range w.opensIn(body) {
		if v.scope.symbols[v.name].earlierTurn == 0 {
			marked = append(marked, v)
			mark(v, turn)
		}
	}
	for _, b := range body {
		for name := range w.assignedNames(b) {
			s := w.st.scopeOf(name)
			if s == nil || name[0] != '$' || s.symbols[name].earlierTurn > 0 {
				continue
			}
			if t := s.symbols[name].Type; t&types.Undef != 0 && !types.IsSubtype(types.Scalar, t) {
				marked = append(marked, scopedName{s, name})
				mark(marked[len(marked)-1], turn)
			}
		}
	}
	var carried []scopedName
	if kind == forever {
		carried = w.carry(body)
	}
	if loop {
		w.st.PushFrame()
		exits.frame = len(w.st.frames) - 1
	}
	return func() {
		if left := end(); loop {
			if kind != forever {
				w.rejoin(left)
			}
			w.loopEnd(exits)
			w.st.PopFrame()
			out := slices.DeleteFunc(slices.Clone(w.jumps[jumps:]), func(l string) bool { return l == "" || l == label })
			w.jumps = append(slices.Clip(w.jumps[:jumps]), out...)
		} else {
			w.rejoin(left)
		}
		for _, v := range carried {
			if v.scope.open {
				sym := v.scope.symbols[v.name]
				sym.carried = false
				w.st.set(v, sym)
			}
		}
		for _, v := range marked {
			if !v.scope.open {
				continue
			}
			mark(v, 0)
			for _, around := range w.left { // a last here was noted for these too
				if sym, ok := around.held[v]; ok {
					sym.earlierTurn = 0
					around.held[v] = sym
				}
			}
		}
	}
}

// evalBlock walks the block of n, an eval, by walk. A die or a return in it leaves it for what follows the eval: `eval {
// die unless defined $x }` proves nothing of $x after it, but where the eval is true its block ran to its end, which
// ranThrough keeps what that left each such variable for.
func (w *nodeWalk[N]) evalBlock(n N, walk func()) {
	end, elems := w.enter(departures{eval: true}), w.elems
	early := w.leftEarly(n, walk)
	left := end()
	w.noteEarly(left, early)
	var ran *guardResult
	for v := range left.held {
		if sym, held := v.scope.symbols[v.name]; held && v.scope.open && !left.returned[v.name] {
			ran = compound("&&", ran, &guardResult{VarName: v.name, Type: sym.Type})
		}
	}
	w.ranThrough[n.ID()] = ran
	w.rejoin(left)
	w.elems = factsInBoth(elems, w.elems)
}

// noteEarly adds what early says each variable held to what d holds of it.
func (w *nodeWalk[N]) noteEarly(d departures, early map[scopedName]Symbol) {
	for v, sym := range early {
		if was, ok := d.held[v]; ok {
			sym.Type = types.Join(sym.Type, was.Type)
			sym.joinUndef(was)
		}
		d.held[v] = sym
	}
}

// tryCatch walks reading r of n, a try with its catch and finally: the catch's block runs from where a die left the
// try's, and what follows runs past the end of either. An undef the catch alone gives a variable is only possible past
// it: perl 5.42.0 -w is silent on `my $x = 5; try { 1 } catch ($e) { $x = undef } print $x + 1`.
func (w *nodeWalk[N]) tryCatch(n N, r int) {
	end, elems, jumps := w.enter(departures{eval: true, try: true}), w.elems, len(w.jumps)
	try := n.Child(r, 1)
	early := w.leftEarly(try, func() { w.walk(try) })
	died, reached := end(), w.elems
	w.noteEarly(died, early)
	// Past a try that never ends, only the catch leads on, but where the try also leaves by a jump or a return for code
	// that is walked further on: what a variable held there is not noted.
	only, leaves := w.exits(try), len(w.jumps) > jumps
	finally := n.Child(r, 6).Span()
	if _, around := w.evalAround(); around || finally.End > finally.Start {
		leaves = leaves || w.returnsFrom(try)
	}
	var undone []scopedName
	w.alternatives(1, only, func(int) bool {
		w.rejoin(died)
		w.elems = factsInBoth(elems, reached)
		caught := map[scopedName]Symbol{}
		for v := range died.held {
			caught[v] = v.scope.symbols[v.name]
		}
		w.st.EnterScope("catch")
		w.declareLoopVars(n.Child(r, 4)) // `($e)`, the block's alone
		w.walk(n.Child(r, 4))
		w.walk(n.Child(r, 5))
		w.st.ExitScope()
		for v, before := range w.st.Touched() {
			if sym, ok := caught[v]; ok {
				before = sym
			}
			sym := v.scope.symbols[v.name]
			if only && !leaves || !v.scope.open || before.Type&types.Undef != 0 && !before.PossibleUndef || sym.Type&types.Undef == 0 {
				continue
			}
			undone = append(undone, v)
			sym.Type = types.Join(sym.Type, before.Type) // Undef alone would be certain
			w.st.set(v, sym)
		}
		return w.exits(n.Child(r, 5))
	})
	w.markPossible(undone)
	w.walk(n.Child(r, 6))
}

// leaveEval notes, for the eval or try around x, which always exits and runs only where cond went the other way than
// holds says, what each variable cond tests held where x left. A return leaves the sub around a try, not the try.
func (w *nodeWalk[N]) leaveEval(cond N, holds bool, x N) {
	d, ok := w.evalAround()
	if !ok || d.try && w.returnsFrom(x) {
		return
	}
	returns := w.returnsFrom(x)
	for _, g := range w.guards(cond, holds) {
		w.note(d, g.VarName)
		d.returned[g.VarName] = d.returned[g.VarName] || returns
	}
}

// evalAround is the innermost eval or try being walked.
func (w *nodeWalk[N]) evalAround() (departures, bool) {
	for _, d := range slices.Backward(w.left) {
		if d.eval {
			return d, true
		}
	}
	return departures{}, false
}

// returnsFrom reports whether n, which always exits, has a return in it.
func (w *nodeWalk[N]) returnsFrom(n N) (found bool) {
	w.each(n, func(c N) {
		if name, _, ok := w.builtinCall(c); ok && name == "return" {
			found = true
		}
	})
	return found
}

// loopBody is repeated for a loop whose body, a block, runs where cond holds, or fails, as holds says, and records what
// each variable that narrows holds there, as under does. A statement with a while or until modifier has no block to
// record it for, as the walk before it recorded none.
func (w *nodeWalk[N]) loopBody(cond N, holds bool, walk func()) {
	var names []string
	w.repeated(func() []string {
		names = w.narrowBy(cond, holds)
		return names
	}, func() {
		walk()
		for _, name := range names {
			w.shadow(name)
		}
	})
}

// repeated walks a loop's body, walk, which may run no times, under what narrow, nil for nothing, narrows by the
// loop's condition; narrow gives the names it narrowed. An undef a variable held before it, which the body
// replaces, is only possible past the loop: whether the loop runs is not known, and perl 5.42.0 -w is silent on `my $x =
// undef; for (1 .. 3) { $x = $_ } print $x + 1`.
func (w *nodeWalk[N]) repeated(narrow func() []string, walk func()) {
	var replaced []scopedName
	defer func(was func()) { w.bodyEnd = was }(w.bodyEnd)
	w.alternatives(1, false, func(int) bool {
		var names []string
		if narrow != nil {
			names = narrow()
		}
		was := map[scopedName]types.Type{}
		runs := true
		for _, name := range names {
			if s := w.st.scopeOf(name); s != nil {
				was[scopedName{s, name}] = s.symbols[name].Type
				runs = runs && s.symbols[name].Type != types.None // `while ($x)` of an undef $x
			}
		}
		ended := !runs
		w.bodyEnd = func() {
			if ended {
				return
			}
			ended = true
			for v, before := range w.st.Touched() {
				if !v.scope.open || before.Type&types.Undef == 0 || types.IsSubtype(types.Scalar, before.Type) {
					continue
				}
				sym := v.scope.symbols[v.name]
				now := sym.Type
				if now == types.None && len(w.left) > 0 {
					// No value reaches the body's end: `$x = 5; last if defined $x`. What it held where it left counts.
					now = cmp.Or(w.left[len(w.left)-1].held[v].Type, types.None)
				}
				if t, narrowed := was[v]; (now&types.Undef == 0 || sym.PossibleUndef) && now != types.None && !(narrowed && now == t) {
					replaced = append(replaced, v)
				}
			}
		}
		walk()
		w.bodyEnd()
		return false
	})
	w.markPossible(replaced)
}

// markPossible marks the undef each of vars may hold as only possible.
func (w *nodeWalk[N]) markPossible(vars []scopedName) {
	for _, v := range vars {
		sym := v.scope.symbols[v.name]
		sym.PossibleUndef, sym.undefAt = true, 0
		w.st.set(v, sym)
	}
}

// leaveLoop narrows what follows a next, last or redo that runs only where cond went the other way than holds says: the
// rest of the loop runs only where cond holds, or fails. What the variables held before is noted for each loop around
// it, as a label may leave any of them. perl 5.42.0 -w is silent on `next unless defined $x; print $x + 1`.
func (w *nodeWalk[N]) leaveLoop(cond N, holds bool) {
	if len(w.left) == 0 {
		return
	}
	for _, g := range w.guards(cond, holds) {
		for _, d := range w.left {
			w.note(d, g.VarName)
		}
	}
	for _, name := range w.narrowBy(cond, holds) {
		if w.guardedVar(name) == types.None && w.bodyEnd != nil {
			w.bodyEnd() // `next unless defined $x` of an undef $x: the rest never runs, and replaces nothing
		}
	}
}

// leavesLoop reports whether n, a statement, an expression or a block, always ends in a next, last or redo.
func (w *nodeWalk[N]) leavesLoop(n N) bool {
	if n.Readings() != 1 {
		return false
	}
	switch rule := ruleText(n.Rule(0)); {
	case rule == "stmtseq ::= stmtseq fullstmt":
		return w.leavesLoop(n.Child(0, 1))
	case strings.HasPrefix(rule, "block ::=") || strings.HasPrefix(rule, "mblock ::="):
		return w.leavesLoop(n.Child(0, 2))
	case nodeRules[rule] == rLoopex:
		op := w.text(n.Child(0, 0))
		return op == "next" || op == "last" || op == "redo"
	}
	c, ok := w.only(n, 0)
	return ok && w.leavesLoop(c)
}

// guards is each guard on one variable known where cond holds, or where it fails, as flow.go's flatten gives them.
func (w *nodeWalk[N]) guards(cond N, holds bool) []*guardResult {
	var kept []*guardResult
	for _, g := range flattenGuards(w.guard(cond, true), !holds) {
		// A value of any type stays one where it is defined or true.
		if (g.Guard.Kind == types.GuardDefined || g.Guard.Kind == types.GuardTruthy) && !g.Negated {
			if sym, ok := w.st.Lookup(g.VarName); ok && sym.Type == types.Any {
				continue
			}
		}
		kept = append(kept, g)
	}
	return kept
}

// applyGuards narrows the variables guards are on, and returns the names of those it narrowed, in guards' order.
func (w *nodeWalk[N]) applyGuards(guards []*guardResult) []string {
	var names []string
	for _, g := range guards {
		if g.Guard.Kind == types.GuardDefined && g.Negated {
			w.st.endTurn(g.VarName)
		}
		t, ok := g.narrow(w.guardedVar(g.VarName))
		if !ok {
			continue
		}
		if strings.HasSuffix(g.VarName, "]") {
			w.elems = maps.Clone(w.elems)
			if w.elems == nil {
				w.elems = map[scopedName]types.Type{}
			}
			w.elems[w.elemKey(g.VarName)] = t
		} else if !w.st.UpdateType(g.VarName, t) {
			continue
		}
		if g.ClassName != "" && !g.Negated {
			w.st.UpdateClassType(g.VarName, g.ClassName)
		}
		if !slices.Contains(names, g.VarName) {
			names = append(names, g.VarName)
		}
	}
	return names
}

// narrow is the type a value of type t has where g holds, and whether g says anything of it.
func (g *guardResult) narrow(t types.Type) (types.Type, bool) {
	if g.Type != types.Unknown {
		if g.Negated {
			return t, false
		}
		return g.Type, true
	}
	if g.Negated {
		return types.NegateGuard(guardedType(t), g.Guard)
	}
	return types.NarrowByGuard(guardedType(t), g.Guard)
}

// guardedVar is the type of the variable or element a guard names.
func (w *nodeWalk[N]) guardedVar(name string) types.Type {
	if array, _, ok := strings.Cut(name, "["); ok {
		if t, ok := w.elems[w.elemKey(name)]; ok {
			return t
		}
		return w.element("@" + array[1:])
	}
	return w.lookupVar(name[:1], name[1:])
}

// elemKey is where elems holds what is known of the element name, `$a[0]`.
func (w *nodeWalk[N]) elemKey(name string) scopedName {
	array, _, _ := strings.Cut(name, "[")
	return scopedName{w.st.scopeOf("@" + strings.TrimPrefix(array, "$")), name}
}

// elemName is the array n takes an element of by an index in brackets, and the element's name where the index is a
// literal number: `a` and `$a[0]` for `$a[0]`, `a` and "" for `$a[$i]`. An element through a reference has neither.
func (w *nodeWalk[N]) elemName(n N) (array, name string) {
	u, rule := w.unwrap(n)
	if nodeRules[rule] != rSubscript || u.Child(0, 1).Symbol() != "PERLY_BRACKET_OPEN" {
		return "", ""
	}
	sigil, array, ok := w.variable(u.Child(0, 0))
	if !ok || sigil != "$" {
		return "", ""
	}
	if i, irule := w.unwrap(u.Child(0, 2)); nodeRules[irule] == rThing {
		if t := w.text(i); strings.Trim(t, "0123456789") == "" {
			name = "$" + array + "[" + t + "]"
		}
	}
	return array, name
}

// guardedElement is the type of the element n, reading r, which its own rule types t: what a condition proves of it
// where it is one of a named array's. An element reached through a scalar, `$x->{k}`, leaves the scalar a reference to
// what holds it: perl 5.42.0 makes one of an undef $x, and under strict refs dies on any other value.
func (w *nodeWalk[N]) guardedElement(n N, r int, t types.Type) types.Type {
	if _, name := w.elemName(n); name != "" {
		if known, ok := w.elems[w.elemKey(name)]; ok {
			return known
		}
		return t
	}
	if n.Child(r, 1).Symbol() != "ARROW" {
		return t
	}
	ref := types.HashRef
	if n.Child(r, 2).Symbol() == "PERLY_BRACKET_OPEN" {
		ref = types.ArrayRef
	}
	if sigil, name, ok := w.variable(n.Child(r, 0)); ok && sigil == "$" {
		held := w.lookupVar(sigil, name)
		if left := held &^ types.Undef; types.IsSubtype(types.Scalar, held) {
			w.dies(name) // nothing is known of it
		} else if left != 0 { // an undef is made a reference, and does not die
			w.st.UpdateType("$"+name, left)
			w.dies(name)
		}
		w.st.UpdateType("$"+name, held&(types.BlessedRef&^(types.Object|types.Regex))|ref)
	}
	return t
}

// dies notes, for the eval or try around it, what the scalar name holds where a dereference of it dies.
func (w *nodeWalk[N]) dies(name string) {
	if d, ok := w.evalAround(); ok {
		w.note(d, "$"+name)
	}
}

// dropFacts drops what is known of the elements a write to n may change: each of any array named in n, whole, by
// an element or by a slice.
func (w *nodeWalk[N]) dropFacts(n N) {
	if len(w.elems) == 0 {
		return
	}
	arrays := map[string]bool{}
	w.each(n, func(c N) {
		if sigil, name, ok := w.variable(c); ok {
			if agg, held := w.aggregate[c.ID()]; held {
				sigil = agg
			}
			arrays[name] = arrays[name] || sigil == "@"
		}
	})
	kept := map[scopedName]types.Type{}
	for v, t := range w.elems {
		if array, _, _ := strings.Cut(v.name[1:], "["); !arrays[array] {
			kept[v] = t
		}
	}
	w.elems = kept
}

// writesAlias reports whether code under n may write the variable name, which aliases each value of the lists: as writtenIn
// says, by a pattern on $_, a reference taken to it, or a call given it, whose @_ aliases it.
func (w *nodeWalk[N]) writesAlias(n N, name string, lists ...N) bool {
	if len(w.elems) == 0 && !slices.ContainsFunc(lists, func(l N) bool {
		return slices.ContainsFunc(w.holders(l), func(h string) bool {
			sym, ok := w.st.Lookup(h)
			return w.elemOf(h) != types.Unknown || ok && w.certainUndef(sym)
		})
	}) {
		return false // no fact a write could change
	}
	names := func(n N) (found bool) {
		w.each(n, func(c N) {
			sigil, v, ok := w.variable(c)
			found = found || ok && sigil+v == name
		})
		return found
	}
	writes := w.writtenIn(n)[name]
	bound := map[cst.ID]bool{} // the patterns `=~` binds to something else than $_
	w.each(n, func(c N) {
		for r := range c.Readings() {
			switch nodeRules[ruleText(c.Rule(r))] {
			case rBinop:
				p, _ := w.unwrap(c.Child(r, 2))
				bound[p.ID()] = true
			case rRefgen, rCall, rMethod:
				writes = writes || names(c)
			case rPattern:
				writes = writes || name == "$_" && !bound[c.ID()] && w.rewrites(c)
			}
		}
	})
	return writes
}

// escape drops what is known of each of args and its elements, which code out of sight may write from here on: the @_ of a
// sub given it, or the variable of a loop over it.
func (w *nodeWalk[N]) escape(args ...N) {
	w.openVars(args...)
	w.escapeElems(args...)
}

// escapeElems is escape for the elements alone: a reference taken to a variable writes nothing yet, as openCall says.
func (w *nodeWalk[N]) escapeElems(args ...N) {
	for _, a := range args {
		w.dropFacts(a)
		for _, h := range w.holders(a) {
			w.forgetElements(h)
		}
	}
}

// holders is each variable whose elements n names: @l for `@l` and `$l[0]`, and $r, a reference to what holds them, for
// `$r` and `$r->{k}`.
func (w *nodeWalk[N]) holders(n N) []string {
	if items, ok := w.parenthesized(n); ok {
		var names []string
		for _, i := range items {
			names = append(names, w.holders(i)...)
		}
		return names
	}
	if sigil, name, ok := w.variable(n); ok {
		return []string{sigil + name}
	}
	if u, rule := w.unwrap(n); nodeRules[rule] == rSubscript && !listSlice(rule) {
		h, _ := w.elementOf(u, 0)
		return []string{h}
	}
	return nil
}

// factsInBoth is the facts of elements a and b share.
func factsInBoth(a, b map[scopedName]types.Type) map[scopedName]types.Type {
	if len(a) == 0 || sameMap(a, b) {
		return a
	}
	both := map[scopedName]types.Type{}
	for v, t := range a {
		if u, ok := b[v]; ok && u == t {
			both[v] = t
		}
	}
	return both
}

// guard is the guard the condition n states, nil for none: a scalar's truth, `defined`, `ref`, `isa`, a sub whose .tpm says `:guard(...)`, and what `!`, `&&` and `||` make of them. With user a call of a sub of this file whose
// result is itself such a guard on its parameter is one on its argument.
func (w *nodeWalk[N]) guard(n N, user bool) *guardResult {
	on := func(v N, g types.GuardPattern) *guardResult {
		v = w.assignedVar(v)
		if _, name := w.elemName(v); name != "" {
			return &guardResult{VarName: name, Guard: g}
		}
		if sigil, name, ok := w.variable(v); ok && sigil == "$" {
			return &guardResult{VarName: "$" + name, Guard: g}
		}
		return nil
	}
	u, rule := w.unwrap(n)
	switch rule {
	case "termunop ::= PERLY_EXCLAMATION_MARK term", "term ::= NOTOP listexpr":
		return negateGuard(w.guard(u.Child(0, 1), user))
	case "term ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE":
		return w.guard(u.Child(0, 1), user)
	case "termbinop ::= term ANDAND term", "expr ::= expr ANDOP expr":
		if w.never[u.ID()] {
			return w.guard(u.Child(0, 0), user) // the right never ran, so nothing it writes undoes what the left says
		}
		return compound("&&", w.stillTrue(w.guard(u.Child(0, 0), user), u.Child(0, 2)), w.guard(u.Child(0, 2), user))
	case "termbinop ::= term OROR term", "expr ::= expr OROP expr":
		if op := w.text(u.Child(0, 1)); op == "||" || op == "or" { // not `xor`
			return compound("||", w.stillTrue(w.guard(u.Child(0, 0), user), u.Child(0, 2)), w.guard(u.Child(0, 2), user))
		}
		return nil
	case "termrelop ::= term NCRELOP term":
		if w.text(u.Child(0, 1)) == "isa" {
			g := on(u.Child(0, 0), types.GuardPattern{Kind: types.GuardIsa})
			if _, crule := w.unwrap(u.Child(0, 2)); g != nil && crule == "term ::= BAREWORD" {
				g.ClassName = w.text(u.Child(0, 2))
			}
			return g
		}
		return nil
	case "eqopchain ::= term CHEQOP term":
		if w.text(u.Child(0, 1)) == "eq" {
			if g := w.refEqGuard(u.Child(0, 0), u.Child(0, 2), on); g != nil {
				return g
			}
			return w.refEqGuard(u.Child(0, 2), u.Child(0, 0), on)
		}
		return nil
	}
	switch nodeRules[rule] {
	case rBuiltin:
		if ran, ok := w.ranThrough[u.ID()]; ok {
			return ran
		}
		name, args, _ := w.builtinCall(n)
		if len(args) != 1 {
			return nil
		}
		switch name {
		case "defined":
			return on(args[0], types.GuardPattern{Kind: types.GuardDefined})
		case "ref":
			return on(args[0], types.GuardPattern{Kind: types.GuardRef})
		}
		return nil
	case rCall:
		name, args := w.callParts(u, 0)
		if name == "" || len(args) != 1 {
			return nil
		}
		if body, own := w.fileSubs()[qualify(colons(name), w.pkg)]; own {
			arg := on(args[0], types.GuardPattern{})
			if !user || arg == nil {
				return nil
			}
			return w.userGuard(body, arg.VarName)
		}
		c, _ := w.callee(name, u.Span().Start)
		if g, ok := w.opts.Index.guard(c.module, bareName(colons(name))); ok {
			return on(args[0], g)
		}
		return nil
	}
	return on(n, types.GuardPattern{Kind: types.GuardTruthy})
}

// stillTrue is g without its guards on the variables and arrays later, which runs after it, writes: `defined $x &&
// !defined($x = shift)` says nothing by its left of what $x holds past it.
func (w *nodeWalk[N]) stillTrue(g *guardResult, later N) *guardResult {
	if g == nil {
		return nil
	}
	return without(g, w.writtenIn(later))
}

// without is g without its guards on the variables, and on the elements of the arrays, written names.
func without(g *guardResult, written map[string]bool) *guardResult {
	switch array, _, element := strings.Cut(strings.TrimPrefix(g.VarName, "$"), "["); {
	case g.Compound != nil:
		var sides [2]*guardResult
		for i, side := range []*guardResult{g.Compound.Left, g.Compound.Right} {
			if side != nil {
				sides[i] = without(side, written)
			}
		}
		return compound(g.Compound.Op, sides[0], sides[1])
	case element && written["@"+array], !element && written["$"+array]:
		return nil
	}
	return g
}

// writtenIn is each variable n writes, by name: by an assignment, `++`, a substitution, or a builtin that writes its
// argument, `chomp $x` or `undef $x`. A write to an element is one to the array or hash that holds it. What a sub n
// calls writes through @_ is not found.
func (w *nodeWalk[N]) writtenIn(n N) map[string]bool {
	written := map[string]bool{}
	w.writes(n, func(t N) {
		w.each(t, func(c N) {
			if sigil, name, ok := w.variable(c); ok {
				if agg, held := w.aggregate[c.ID()]; held {
					sigil = agg
				}
				written[sigil+name] = true
			}
		})
	})
	return written
}

// writes calls add on each term n writes, as writtenIn says.
func (w *nodeWalk[N]) writes(n N, add func(N)) {
	w.each(n, func(c N) {
		for r := range c.Readings() {
			switch rule := ruleText(c.Rule(r)); nodeRules[rule] {
			case rAssign:
				add(c.Child(r, 0))
			case rIncDec:
				if strings.HasPrefix(rule, "termunop ::= term") {
					add(c.Child(r, 0))
				} else {
					add(c.Child(r, 1))
				}
			case rBinop:
				if w.rewrites(c.Child(r, 2)) {
					add(w.assignedVar(c.Child(r, 0))) // not the $_ of `(my $t = $_) =~ s/a//`
				}
			case rBuiltin:
				name, args, _ := w.builtinCall(c)
				sigs := w.core.builtin(name)
				for i, a := range args {
					if name == "undef" || aliasedSlot(sigs, i) || slices.Contains(w.core.writes[name], i) {
						add(a)
					}
				}
			}
		}
	})
}

// refEqGuard is the guard `ref($v) eq 'TYPE'` states on $v, that it is such a reference, or `ref(\$v) eq 'TYPE'`, of
// what $v itself holds, with call the `ref` and lit the literal; nil for anything else.
func (w *nodeWalk[N]) refEqGuard(call, lit N, on func(N, types.GuardPattern) *guardResult) *guardResult {
	name, args, ok := w.builtinCall(call)
	content, known := w.literalContent(lit)
	if !ok || name != "ref" || len(args) != 1 || !known || content == "" {
		return nil
	}
	if u, rule := w.unwrap(args[0]); nodeRules[rule] == rRefgen {
		return on(u.Child(0, 1), types.GuardPattern{Kind: types.GuardReferent, RefType: content})
	}
	return on(args[0], types.GuardPattern{Kind: types.GuardRef, RefType: content})
}

// assignedVar is the scalar n assigns where n is a scalar assignment, `$x = EXPR` or `my $x = EXPR`, which is what a
// condition on n tests: perl 5.42.0 -w is silent on `if (my $pid = fork) { waitpid($pid, 0) }`. The value of a list
// assignment is a count. Anything else is n.
func (w *nodeWalk[N]) assignedVar(n N) N {
	if items, ok := w.parenthesized(n); ok && len(items) == 1 {
		n = items[0]
	}
	l, _, ok := w.assignment(n)
	if !ok {
		return n
	}
	if u, rule := w.unwrap(l); strings.HasPrefix(rule, "myattrterm ::= KW_MY myterm") {
		l = u.Child(0, 1)
	}
	if _, list := w.parenthesized(l); list {
		return n
	}
	return l
}

// userGuard is the guard on arg a call of the sub whose body is body states: the sub takes one parameter, which only
// its declaration writes, and what it returns, its one return or its last statement, is a guard on that alone.
func (w *nodeWalk[N]) userGuard(body N, arg string) *guardResult {
	params, stmts := w.subParams(body), w.statements(body)
	if len(params) != 1 || len(stmts) == 0 {
		return nil
	}
	rest := stmts
	if len(w.unpacksArgs(stmts[0])) > 0 || w.shiftParam(stmts[0]) != "" {
		rest = stmts[1:]
	}
	for _, s := range rest {
		if w.mayWrite(s, params[0]) {
			return nil
		}
	}
	returns := 0
	w.each(body, func(n N) {
		if u, _ := w.unwrap(n); u.ID() == n.ID() {
			if _, ok := w.returnList(n); ok {
				returns++
			}
		}
	})
	value := stmts[len(stmts)-1]
	if args, ok := w.returnList(value); ok && len(args) == 1 {
		value, returns = args[0], returns-1
	}
	if returns != 0 {
		return nil
	}
	g := w.guard(value, false)
	if !guardsOnly(g, params[0]) {
		return nil
	}
	return remapGuardVar(g, params[0], arg)
}

// returnList is what n returns where it is a return. The chart also reads `return f($x)` as it does `print FH ($x)`, but
// perl looks for no handle after return: perl 5.42.0 -MO=Deparse gives `return f($x)`.
func (w *nodeWalk[N]) returnList(n N) ([]N, bool) {
	u, _ := w.unwrap(n)
	for r := range u.Readings() {
		if rule := ruleText(u.Rule(r)); nodeRules[rule] != rBuiltin || w.text(u.Child(r, 0)) != "return" || u.Children(r) > 2 {
			continue
		}
		if u.Children(r) == 1 {
			return nil, true
		}
		return w.items(u.Child(r, 1)), true
	}
	return nil, false
}

// mayWrite reports whether n, a statement of a sub whose parameter is param, may write it or the argument it was given:
// a write of it or of @_, a reference taken to either, a foreach over it, a call given @_ or an element of it, or a call
// of a sub of this file that writes its own @_, which may change param. Any other call is taken to change nothing: what
// it is given is a copy of the argument. A goto may leave for another sub, or skip what the last statement would say.
func (w *nodeWalk[N]) mayWrite(n N, param string) bool {
	written := w.writtenIn(n)
	found := written[param] || written["@_"]
	given := param == "@_"
	named := func(n N, param string) {
		w.each(n, func(v N) {
			sigil, name, ok := w.variable(v)
			found = found || ok && (sigil+name == param || name == "_") // $_[0] names $_ and @_
			if name, args, ok := w.builtinCall(v); given && ok && len(args) == 0 {
				found = found || slices.ContainsFunc(w.core.builtin(name), func(s types.Signature) bool {
					return len(s.Params) > 0 && s.Params[0].Default == "@_" // `shift` gives an element of @_ itself
				})
			}
		})
	}
	w.each(n, func(c N) {
		for r := range c.Readings() {
			switch nodeRules[ruleText(c.Rule(r))] {
			case rRefgen, rFor:
				named(c, param)
			case rMethod:
				named(c, "")
			case rCall:
				name, _ := w.callParts(c, r)
				if body, own := w.fileSubs()[qualify(colons(name), w.pkg)]; own && w.writtenIn(body)["@_"] {
					named(c, param)
				}
				named(c, "")
				if a := c.Child(r, 0); c.Children(r) == 1 && w.amperWritten(a) {
					found = true // `&f;` hands f this sub's own @_
				}
			case rModifier:
				if c.Child(r, 1).Symbol() == "KW_FOR" {
					named(c.Child(r, 2), param)
				}
			case rLoopex:
				found = found || w.text(c.Child(r, 0)) == "goto"
			}
		}
	})
	return found
}

// fileSubs is the body of each package sub the file declares at its top level, by its qualified name, the last
// declaration winning, as perl's does.
func (w *nodeWalk[N]) fileSubs() map[string]N {
	if w.topSubs != nil {
		return w.topSubs
	}
	w.topSubs = map[string]N{}
	pkg := "main"
	for _, s := range w.statements(w.root) {
		for s.Readings() == 1 && s.Children(0) == 1 && s.Child(0, 0).Readings() > 0 {
			s = s.Child(0, 0)
		}
		if s.Readings() != 1 {
			continue
		}
		switch rule := ruleText(s.Rule(0)); {
		case nodeRules[rule] == rPackage && strings.HasSuffix(rule, "PERLY_SEMICOLON"):
			pkg = w.text(s.Child(0, 1))
		case nodeRules[rule] == rSub:
			if h := w.subHead(s, 0); h.hasBody && h.name != "" && !h.lexical && !h.method {
				w.topSubs[qualify(h.name, pkg)] = h.body
			}
		}
	}
	w.each(w.root, func(n N) {
		if l, _, ok := w.assignment(n); ok {
			if u, rule := w.unwrap(l); nodeRules[rule] == rGlob {
				sp := u.Child(0, 1).Span()
				delete(w.topSubs, qualify(colons(string(w.src[sp.Start:sp.End])), pkg)) // `*ok = sub {...}`
			}
		}
	})
	return w.topSubs
}

// guardResult holds the result of extracting a guard pattern from a condition node.
// When Compound is non-nil, this is a compound guard and VarName/Guard/Negated are unused.
// ClassName is set for GuardIsa guards and holds the class name from the "isa" RHS bareword.
type guardResult struct {
	VarName   string
	Guard     types.GuardPattern
	Negated   bool
	ClassName string // Set for GuardIsa guards: the class name on the RHS of "isa"
	// Type is what the variable holds where the guard holds, in place of what Guard says: for an eval's block, see
	// evalBlock. Unknown for any other guard.
	Type     types.Type
	Compound *compoundGuard
}

// compoundGuard holds the structure of a compound boolean guard expression.
// Op is "&&" for AND conditions and "||" for OR conditions.
// Left and Right are the sub-guards, each of which may itself be compound,
// and either of which is nil when that side of the operator is not a guard.
type compoundGuard struct {
	Op    string // "&&" or "||"
	Left  *guardResult
	Right *guardResult
}

// guardedType is the type a guard narrows a variable from. Every name a
// guard narrows is a scalar, so one typed Any or Unknown narrows from
// Scalar: `!ref $v` on Any leaves Scalar less Ref, which a Num or Str slot
// takes, and not Any less Ref, whose Array, Hash, IO and Void fail every
// slot. perl 5.42 -w is silent on `my $v = eval "1"; unless (ref $v) {
// print $v + 1 }`.
func guardedType(t types.Type) types.Type {
	if t == types.Any || t == types.Unknown {
		return types.Scalar
	}
	return t
}

// remapGuardVar replaces occurrences of paramName in the guard result's
// VarName with argName. For compound guards, it recursively remaps both
// sides. Returns nil if the guard is nil.
func remapGuardVar(guard *guardResult, paramName, argName string) *guardResult {
	if guard == nil {
		return nil
	}

	result := *guard // shallow copy

	if result.Compound != nil {
		result.Compound = &compoundGuard{
			Op:    guard.Compound.Op,
			Left:  remapGuardVar(guard.Compound.Left, paramName, argName),
			Right: remapGuardVar(guard.Compound.Right, paramName, argName),
		}
		return &result
	}

	if result.VarName == paramName {
		result.VarName = argName
	}
	return &result
}

// flattenGuards converts a guardResult (possibly compound) into a flat list
// of leaf guards with the Negated flag resolved per compound semantics.
//
// The negate parameter represents an outer negation to XOR into each leaf's
// own Negated flag:
//
//   - For && (negate=false): both sub-guards apply → recurse into each.
//   - For || (negate=false): neither can be guaranteed → return nil.
//   - For && (negate=true, De Morgan → ||): no narrowing → return nil.
//   - For || (negate=true, De Morgan → &&): both negated sub-guards apply → recurse.
//
// For simple (non-compound) guards: return a one-element slice with Negated
// set to guard.Negated XOR negate. A nil side of a compound, one that is not
// a guard, flattens to nothing.
func flattenGuards(guard *guardResult, negate bool) []*guardResult {
	if guard == nil {
		return nil
	}

	if guard.Compound == nil {
		// Leaf guard: resolve the final Negated flag and return it.
		// ClassName is preserved so that GuardIsa guards retain the class name
		// when the flattened leaf is used to shadow variables in guardShadows.
		leaf := &guardResult{
			VarName:   guard.VarName,
			Guard:     guard.Guard,
			Negated:   guard.Negated != negate, // XOR: outer negate flips the leaf
			ClassName: guard.ClassName,
			Type:      guard.Type,
		}
		return []*guardResult{leaf}
	}

	// Compound guard: determine whether this compound's semantics yield all-leaf
	// or no-leaf based on the operator and the outer negate.
	//
	// Effective operator after applying De Morgan for the outer negation:
	//   negate=false: keep Op as-is.
	//   negate=true:  flip Op (De Morgan: !(A&&B) = !A||!B, !(A||B) = !A&&!B).
	effectiveOp := guard.Compound.Op
	if negate {
		if effectiveOp == "&&" {
			effectiveOp = "||"
		} else {
			effectiveOp = "&&"
		}
	}

	switch effectiveOp {
	case "&&":
		// Both sub-guards apply — flatten each with the (possibly flipped) negate.
		left := flattenGuards(guard.Compound.Left, negate)
		right := flattenGuards(guard.Compound.Right, negate)
		return append(left, right...)
	case "||":
		// Either sub-guard could be the true one — no narrowing is certain.
		return nil
	}

	return nil
}

// guardShadows applies guards to the symbol table's types and returns what
// each guarded variable narrows to, and the class an isa guard names. Only
// a variable at least one guard narrowed is in shadows.
//
// Guards that share the same variable are applied sequentially (the output
// type of one guard becomes the input type for the next), so that compound
// conditions on the same variable (e.g. defined($x) && ref($x)) correctly
// intersect their effects. A variable never declared is skipped, so no
// phantom shadow is made for it, except under a referent guard, where what
// `ref \$v eq 'GLOB'` narrows $v to does not depend on how $v was typed,
// and a variable a sub body declares is not found from the lowered walk, or
// for an element guard var name (`$results[0]`), which guardVarName gives a
// name for but which the symbol table never defines: index reads the same
// name back (vars.go), so a guard on a named array's literal-index element
// narrows just that read, perl 5.42 -w silent on JSON::PP's `if (@results
// and ref $results[0]) { if (refaddr($obj) eq refaddr($results[0])) {...`.
// $_, a grep or map block's topic, is the same story: no `my $_` ever
// defines it, yet perl 5.42 -w is silent on `grep { ref($_) &&
// reftype($_) eq 'CODE' } @list`.
func guardShadows(guards []*guardResult, st *SymbolTable) (map[string]types.Type, map[string]string) {
	// Build accumulated narrowed types by applying guards sequentially.
	// working tracks the current type for each variable as guards are applied,
	// whether or not each individual guard produced a change.
	// shadows collects only variables where at least one guard narrowed.
	// guardClassNames records the class name for GuardIsa guards by variable name.
	working := make(map[string]types.Type)
	shadows := make(map[string]types.Type)
	guardClassNames := make(map[string]string)

	for _, guard := range guards {
		// Determine the starting type for this variable: use the working type
		// from prior guards, or look up the declared type for the first guard.
		currentType, seen := working[guard.VarName]
		if !seen {
			sym, found := st.Lookup(guard.VarName)
			// A guard's VarName the symbol table never defines is still real:
			// guardVarName's own shape for an element read with a literal
			// index, `$arr[0]` (HasSuffix "]"), and $_, a grep or map block's
			// topic -- neither is declared with `my`, yet perl 5.42 -w is
			// silent narrowing either. Only a name genuinely never declared
			// is skipped, to avoid a phantom shadow.
			if !found && guard.Guard.Kind != types.GuardReferent && !strings.HasSuffix(guard.VarName, "]") && guard.VarName != "$_" {
				continue
			}
			currentType = guardedType(sym.Type)
		}

		var narrowedType types.Type
		var didNarrow bool
		if guard.Negated {
			narrowedType, didNarrow = types.NegateGuard(currentType, guard.Guard)
		} else {
			narrowedType, didNarrow = types.NarrowByGuard(currentType, guard.Guard)
		}

		if didNarrow {
			working[guard.VarName] = narrowedType
			shadows[guard.VarName] = narrowedType
		} else {
			// Guard did not change the type, but record the working type so
			// subsequent guards for the same variable chain from it.
			working[guard.VarName] = currentType
		}

		// Record the class name for GuardIsa guards so the shadow symbol can
		// carry ClassType, enabling method resolution inside the block.
		if guard.Guard.Kind == types.GuardIsa && guard.ClassName != "" && !guard.Negated {
			guardClassNames[guard.VarName] = guard.ClassName
		}
	}
	return shadows, guardClassNames
}

// guardsOnly reports whether every leaf of g guards name. A side of a
// compound guard that is no guard says nothing of any variable.
func guardsOnly(g *guardResult, name string) bool {
	if g == nil {
		return true
	}
	if g.Compound != nil {
		return guardsOnly(g.Compound.Left, name) && guardsOnly(g.Compound.Right, name)
	}
	return g.VarName == name
}

// compound is a compound guard, or nil when neither side is a guard. A
// side that is not a guard is a nil side, which says nothing, and the
// operator is kept: `defined $x && $y` failing may be $y failing.
func compound(op string, l, r *guardResult) *guardResult {
	if l == nil && r == nil {
		return nil
	}
	return &guardResult{Compound: &compoundGuard{Op: op, Left: l, Right: r}}
}

// negateGuard is a guard's negation: a simple guard
// flips, and a compound one goes through De Morgan at every level.
func negateGuard(g *guardResult) *guardResult {
	if g == nil {
		return nil
	}
	if g.Compound == nil {
		n := *g
		n.Negated = !n.Negated
		return &n
	}
	op := "||"
	if g.Compound.Op == "||" {
		op = "&&"
	}
	return &guardResult{Compound: &compoundGuard{Op: op, Left: negateGuard(g.Compound.Left), Right: negateGuard(g.Compound.Right)}}
}
