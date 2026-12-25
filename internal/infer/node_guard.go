// ABOUTME: What a condition proves of the variables it tests, read from cst.Node, and the narrowing where it holds.
// ABOUTME: flow.go reads the same guards from lower's kinds.

package infer

import (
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
		w.st.Shadow(name)
	}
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
	shadows, _ := guardShadows(guards, w.st)
	var names []string
	for _, g := range guards {
		if t, ok := shadows[g.VarName]; ok && w.st.UpdateType(g.VarName, t) {
			names = append(names, g.VarName)
			delete(shadows, g.VarName)
		}
	}
	return names
}

// guard is the guard the condition n states, nil for none: a scalar's truth, `defined`, `ref`, `isa`, a function
// guardFunctionTable lists, and what `!`, `&&` and `||` make of them. With user a call of a sub of this file whose
// result is itself such a guard on its parameter is one on its argument.
func (w *nodeWalk[N]) guard(n N, user bool) *guardResult {
	on := func(v N, g types.GuardPattern) *guardResult {
		if w.isArg0(v) {
			return &guardResult{VarName: "$_[0]", Guard: g}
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
			return on(u.Child(0, 0), types.GuardPattern{Kind: types.GuardIsa})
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
