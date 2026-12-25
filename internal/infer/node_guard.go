// ABOUTME: What a condition proves of the variables it tests, read from cst.Node, and the narrowing where it holds.
// ABOUTME: flow.go reads the same guards from lower's kinds.

package infer

import (
	"maps"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/types"
)

// narrowBy narrows, where cond holds (or fails, where holds is false), each variable cond proves something of, and
// returns the names of those it narrowed.
func (w *nodeWalk[N]) narrowBy(cond N, holds bool) []string {
	return w.applyGuards(w.guards(cond, holds))
}

// under runs walk where cond holds, or fails, as narrowBy says, and records what each variable it narrows holds there:
// the walk puts the variable back where the branches meet, and a reader of the table still finds what it was inside.
func (w *nodeWalk[N]) under(cond N, holds bool, walk func()) {
	names := w.narrowBy(cond, holds)
	walk()
	for _, name := range names {
		w.shadow(name)
	}
}

// shadow records what name, a variable or an element of one, holds now, as SymbolTable.Shadow does.
func (w *nodeWalk[N]) shadow(name string) {
	if t, ok := w.elems[w.elemKey(name)]; ok {
		w.st.shadow(Symbol{Name: name, Type: t, Kind: SymVariable})
		return
	}
	w.st.Shadow(name)
}

// guarded walks x, which runs only where cond, walked before it, holds, or fails, as holds says: the right of `&&` or
// `||`, or a statement with an if or unless modifier. Where x always exits, what follows runs only where cond went the
// other way, and where it leaves a loop, as leaveLoop says. A variable cond tests and x writes holds, past them, what x
// left it or what it was where cond went the other way: `defined $x or $x = 1` leaves $x defined.
func (w *nodeWalk[N]) guarded(cond N, holds bool, x N) {
	skipped := map[string]types.Type{}
	for _, g := range w.guards(cond, !holds) {
		t, seen := skipped[g.VarName]
		if !seen {
			t = w.guardedVar(g.VarName)
		}
		skipped[g.VarName], _ = g.narrow(t)
	}
	wrote := map[string]types.Type{}
	w.alternatives(1, false, func(int) bool {
		names := w.narrowBy(cond, holds)
		was := map[string]types.Type{}
		for _, name := range names {
			was[name] = w.guardedVar(name)
		}
		w.walk(x)
		for _, name := range names {
			w.shadow(name)
			if t := w.guardedVar(name); t != was[name] {
				wrote[name] = t
			}
		}
		return w.exits(x)
	})
	switch {
	case w.exits(x):
		w.narrowBy(cond, !holds)
	case w.leavesLoop(x):
		w.leaveLoop(cond, !holds)
	default:
		for name, t := range wrote {
			if other, ok := skipped[name]; ok {
				w.st.UpdateType(name, types.Join(other, t))
			}
		}
	}
}

// enterLoop starts a loop, and the func it returns ends it: past the loop each variable a next, last or redo in it
// narrowed holds also what it held where that left, since what follows runs on that path too.
func (w *nodeWalk[N]) enterLoop() func() {
	w.loops = append(w.loops, map[scopedName]types.Type{})
	return func() {
		left := w.loops[len(w.loops)-1]
		w.loops = w.loops[:len(w.loops)-1]
		for v, t := range left {
			if sym, held := v.scope.symbols[v.name]; held && v.scope.open {
				sym.Type = types.Join(sym.Type, t)
				w.st.set(v, sym)
			}
		}
	}
}

// leaveLoop narrows what follows a next, last or redo that runs only where cond went the other way than holds says: the
// rest of the loop runs only where cond holds, or fails. What the variables held before is noted for each loop around
// it, as a label may leave any of them. perl 5.42.0 -w is silent on `next unless defined $x; print $x + 1`.
func (w *nodeWalk[N]) leaveLoop(cond N, holds bool) {
	if len(w.loops) == 0 {
		return
	}
	for _, g := range w.guards(cond, holds) {
		if s := w.st.scopeOf(g.VarName); s != nil {
			v := scopedName{s, g.VarName}
			for _, left := range w.loops {
				left[v] = types.Join(left[v], s.symbols[g.VarName].Type)
			}
		}
	}
	w.narrowBy(cond, holds)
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
		w.st.UpdateType("$"+name, held&(types.BlessedRef&^(types.Object|types.Regex))|ref)
	}
	return t
}

// forgetElements drops what is known of the elements a write to n may change: each of any array named in n, whole, by
// an element or by a slice.
func (w *nodeWalk[N]) forgetElements(n N) {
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

// writesAlias reports whether code under n may write the variable name, which aliases each value of a list: by an
// assignment, an increment, a reference taken to it, or a call given it, whose @_ aliases it.
func (w *nodeWalk[N]) writesAlias(n N, name string) bool {
	if len(w.elems) == 0 {
		return false // no fact a write could change
	}
	names := func(n N) (found bool) {
		w.each(n, func(c N) {
			sigil, v, ok := w.variable(c)
			found = found || ok && sigil+v == name
		})
		return found
	}
	writes := false
	w.each(n, func(c N) {
		for r := range c.Readings() {
			switch nodeRules[ruleText(c.Rule(r))] {
			case rAssign:
				writes = writes || names(c.Child(r, 0))
			case rIncDec, rRefgen, rCall, rMethod:
				writes = writes || names(c)
			}
		}
	})
	return writes
}

// forgetArgs is forgetElements for the arguments of a call.
func (w *nodeWalk[N]) forgetArgs(args []N) {
	for _, a := range args {
		w.forgetElements(a)
	}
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

// guard is the guard the condition n states, nil for none: a scalar's truth, `defined`, `ref`, `isa`, a function
// guardFunctionTable lists, and what `!`, `&&` and `||` make of them. With user a call of a sub of this file whose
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
		return compound("&&", w.guard(u.Child(0, 0), user), w.guard(u.Child(0, 2), user))
	case "termbinop ::= term OROR term", "expr ::= expr OROP expr":
		if op := w.text(u.Child(0, 1)); op == "||" || op == "or" { // not `xor`
			return compound("||", w.guard(u.Child(0, 0), user), w.guard(u.Child(0, 2), user))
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
		if g, ok := guardFunctionTable[bareName(colons(name))]; ok {
			return on(args[0], g)
		}
		return nil
	}
	return on(n, types.GuardPattern{Kind: types.GuardTruthy})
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
	params := w.subParams(body)
	if len(params) != 1 || w.assignedNames(body)[params[0]] {
		return nil
	}
	stmts := w.statements(body)
	if len(stmts) == 0 {
		return nil
	}
	returns := 0
	w.each(body, func(n N) {
		if _, rule := w.unwrap(n); n.Readings() > 0 && ruleText(n.Rule(0)) == rule && nodeRules[rule] == rBuiltin && w.text(n.Child(0, 0)) == "return" {
			returns++
		}
	})
	value := stmts[len(stmts)-1]
	if name, args, ok := w.builtinCall(value); ok && name == "return" && len(args) == 1 {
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
	Compound  *compoundGuard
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

// guardFunctionTable maps known guard function base names to their guard patterns.
// Both bare names and fully-qualified names are recognized — the package prefix
// is stripped before lookup.
var guardFunctionTable = map[string]types.GuardPattern{
	"blessed": {Kind: types.GuardIsa},
	"reftype": {Kind: types.GuardRef},
	"is_bool": {Kind: types.GuardBool},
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
