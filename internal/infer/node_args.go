// ABOUTME: AnalyzeNode's argument checks: a call's arity and each argument against its slot, for builtins and declared subs.
// ABOUTME: The walk over cst.Node of calls.go's checkArg, declaredCall and flattensArgument, with the same judgements.

package infer

import (
	"slices"
	"strconv"
	"strings"

	"tamarou.com/pvm/internal/types"
)

// checkBuiltin checks the builtin call n of name, whose CORE.tpm candidates are sigs, with args: fewer arguments
// than every candidate takes is an arity mismatch, and an argument that fits its slot no way perl reads it is a type
// mismatch. open's first argument may be a string naming the handle it opens, which then holds a Scalar.
func (w *nodeWalk[N]) checkBuiltin(name string, sigs []types.Signature, n N, args []N) {
	if least := builtinMinArity(sigs); len(args) < least {
		sp := n.Span()
		w.report(Diagnostic{
			StartByte: uint32(sp.Start), EndByte: uint32(sp.End), Severity: Error,
			Code: CodeArityMismatch, Message: arityMessage(name, least, len(args)),
		})
		return
	}
	opened := ""
	if name == "open" && len(args) > 0 {
		if sigil, v, ok := w.variable(args[0]); ok && sigil == "$" {
			opened = v
		}
	}
	for i, arg := range args {
		if i == 0 && opened != "" && types.IsSubtype(w.typeOf(arg), types.Str) {
			continue
		}
		w.checkArg(name, i, arg, builtinArgType(sigs, i), slotContext(sigs, i) == types.ListCtx, CodeTypeMismatch)
	}
	if opened != "" {
		w.st.UpdateType("$"+opened, types.Scalar)
	}
}

// declaredCall types the call n, with args, of a sub whose declared candidates are sigs and whose prototype is proto,
// as calls.go's declaredCall does: the candidate the arguments select gives its return, and a call no candidate takes
// is an arity mismatch. An argument that flattens, as flattens says, hands the call any number of values unless the
// prototype gives it a slot of its own, so the call has at least its other arguments.
func (w *nodeWalk[N]) declaredCall(name, proto string, sigs []types.Signature, n N, args []N) types.Type {
	argTypes := make([]types.Type, len(args))
	fixed, placed := 0, len(args)
	for i, arg := range args {
		argTypes[i] = w.typeOf(arg)
		if !w.flattens(arg) || protoSlotAt(proto, i) {
			fixed++
		} else {
			placed = min(placed, i)
		}
	}
	ctx := w.ctx[n.ID()]
	flat := fixed < len(args)
	var sel types.Selection
	if flat {
		sel = flattenedSelect(sigs, fixed, ctx)
	} else {
		sel = types.Select(sigs, argTypes, ctx)
	}
	check := func(chosen []types.Signature, args []N) {
		for i, arg := range args {
			w.checkArg(name, i, arg, builtinArgType(chosen, i), slotContext(chosen, i) == types.ListCtx, CodeCoercionMismatch)
		}
	}
	switch {
	case sel.Outcome == types.Failed && (flat || !types.Accepts(sigs, len(args))):
		count := strconv.Itoa(len(args))
		if flat {
			count = "at least " + strconv.Itoa(fixed)
		}
		sp := n.Span()
		w.report(Diagnostic{
			StartByte: uint32(sp.Start), EndByte: uint32(sp.End), Severity: Error,
			Code: CodeArityMismatch, Message: "call to " + name + ": no declared candidate takes " + count + " argument(s)",
		})
	case sel.Outcome == types.Selected:
		check(sigs[sel.Candidate:sel.Candidate+1], args)
	case flat:
		if c, ok := placedCandidate(sigs, argTypes[:placed], fixed, ctx); ok {
			check(sigs[c:c+1], args[:placed])
		}
	}
	// A declared Undef beside another type is possible, not certain, unless the selection is Undef alone: calls.go's
	// markPossibleUndef.
	if sel.Returns&types.Undef != 0 && sel.Returns != types.Undef {
		w.possibleUndef[n.ID()] = true
	}
	return sel.Returns
}

// protoSlotAt reports whether proto, parens included, gives the i-th argument a slot of its own, before any `@` or `%`
// takes the rest of the list: an array or a hash there is one argument. Measured on 5.42.0, `sub f (\[@%]) {}` passes
// `f(@x)` one reference, and a `$`, `_`, `*`, `+` or `;$` slot passes `@x` as one argument; `sub f {}`, with no
// prototype, passes its elements.
func protoSlotAt(proto string, i int) bool {
	inner := strings.TrimSuffix(strings.TrimPrefix(proto, "("), ")")
	slots := 0
	for k := 0; k < len(inner); k++ {
		switch inner[k] {
		case '\\':
			k++
			if k < len(inner) && inner[k] == '[' {
				for k < len(inner) && inner[k] != ']' {
					k++
				}
			}
			slots++
		case '@', '%':
			return i < slots
		case '$', '&', '*', '+', '_':
			slots++
		}
	}
	return i < slots
}

// checkArg is calls.go's checkArg over cst.Node, which documents each second chance an argument has to fit its slot.
// A `no warnings` is not read here.
func (w *nodeWalk[N]) checkArg(name string, i int, arg N, expected types.Type, slurpy bool, code string) {
	actual := builtinArgActual(name, w.typeOf(arg))
	listed := slurpy && actual&(types.Array|types.Hash) != 0 && types.IsSubtype(actual, types.List)
	if listed || !w.forcedUndef(arg, actual, expected) {
		if w.opts.argSatisfies(actual, expected) || w.opts.argSatisfies(w.succeeded(arg, actual), expected) {
			return
		}
		if slurpy {
			actual = w.flattened(arg, actual)
			if w.opts.argSatisfies(actual, expected) {
				return
			}
		} else if w.opts.argSatisfies(w.scalarValue(arg, actual), expected) || w.opts.argSatisfies(counted(w.uncounted(name), actual), expected) {
			return
		}
		if w.excusesMismatch(arg, actual, expected) {
			return
		}
	}
	varName := ""
	if sigil, v, ok := w.variable(arg); ok {
		varName = sigil + v
	}
	sp := arg.Span()
	w.report(Diagnostic{
		StartByte: uint32(sp.Start), EndByte: uint32(sp.End),
		Severity:   argumentSeverity(actual, expected),
		Code:       code,
		Message:    typeMismatchMessage(name, i, expected, actual),
		Suggestion: SuggestGuard(varName, actual, expected),
	})
}

// scalarValue is calls.go's scalarValue: a call or an assignment in a `$` slot yields one scalar.
func (w *nodeWalk[N]) scalarValue(arg N, actual types.Type) types.Type {
	_, rule := w.unwrap(arg)
	switch nodeRules[rule] {
	case rBuiltin, rCall, rMethod, rAssign:
		if actual&(types.Array|types.Hash) != 0 {
			return actual&^(types.Array|types.Hash|types.Void) | types.Scalar
		}
	}
	return actual
}

// flattened is calls.go's flattened: what an aggregate hands a slurpy slot is its elements, a hash's keys strings.
func (w *nodeWalk[N]) flattened(arg N, actual types.Type) types.Type {
	agg := actual & (types.Array | types.Hash)
	if agg == 0 {
		return actual
	}
	elem := types.Unknown
	if sigil, _, ok := w.variable(arg); ok && sigil != "$" {
		elem = w.elemType(arg)
	} else if items, ok := w.parenthesized(arg); ok {
		elem = w.join(items)
	}
	if elem == types.Unknown {
		elem = types.Scalar
	}
	if agg&types.Hash != 0 {
		elem |= types.Str
	}
	return actual&^(types.Array|types.Hash|types.Void) | elem
}

// flattens is calls.go's flattensArgument over cst.Node: whether arg's own form may hand a call other than exactly one
// value. An array, a hash, a dereference of either or of code, a slice, a call that may return a list, a do, a range
// and a qw of other than one word do; so does a parenthesized list of other than one item, and a ternary or a logical
// operator's right where an arm does.
func (w *nodeWalk[N]) flattens(arg N) bool {
	if items, ok := w.parenthesized(arg); ok {
		return len(items) != 1 || w.flattens(items[0])
	}
	u, rule := w.unwrap(arg)
	switch nodeRules[rule] {
	case rVariable:
		sigil, _, _ := w.variable(arg)
		return sigil == "@" || sigil == "%"
	case rCast:
		return w.typeOf(u)&(types.Array|types.Hash) != 0 || strings.HasSuffix(rule, "PERLY_AMPERSAND")
	case rSlice, rCall, rMethod, rDo:
		return true
	case rWord:
		if rule != "term ::= QWLIST" {
			return false
		}
		words := strings.TrimSpace(strings.TrimPrefix(w.text(u), "qw"))
		return len(words) < 2 || len(strings.Fields(words[1:len(words)-1])) != 1
	case rTernary:
		return w.flattens(u.Child(0, 2)) || w.flattens(u.Child(0, 4))
	case rBinop:
		switch w.text(u.Child(0, 1)) {
		case "..", "...":
			return true
		case "||", "//", "&&", "or", "and":
			return w.flattens(u.Child(0, 2))
		}
	case rBuiltin:
		return w.returnsList(arg)
	}
	return false
}

// returnsList is calls.go's callReturnsList for a builtin: one of its candidates answers a list, which undef's does
// not.
func (w *nodeWalk[N]) returnsList(n N) bool {
	name, _, _ := w.builtinCall(n)
	if name == "undef" {
		return false
	}
	sigs := w.core.builtin(name)
	return len(sigs) == 0 || slices.ContainsFunc(sigs, func(s types.Signature) bool {
		return s.Returns&(types.Array|types.Hash) != 0 && types.IsSubtype(s.Returns, types.List)
	})
}

// markedPossibleUndef is calls.go's markedPossibleUndef: n is a declared call whose Undef is possible, a variable last
// given one, or a ternary each of whose arms that may be Undef is marked so.
func (w *nodeWalk[N]) markedPossibleUndef(n N) bool {
	u, rule := w.unwrap(n)
	if w.possibleUndef[u.ID()] || w.possibleUndef[n.ID()] {
		return true
	}
	if sigil, v, ok := w.variable(n); ok && sigil == "$" {
		sym, ok := w.st.Lookup("$" + v)
		return ok && sym.PossibleUndef
	}
	if nodeRules[rule] == rTernary {
		marked, any := true, false
		for _, arm := range []N{u.Child(0, 2), u.Child(0, 4)} {
			if w.typeOf(arm)&types.Undef == 0 {
				continue
			}
			any = true
			marked = marked && w.markedPossibleUndef(arm)
		}
		return any && marked
	}
	return false
}

// excusesMismatch is calls.go's excusesMismatch, which documents how the exemptions compose.
func (w *nodeWalk[N]) excusesMismatch(n N, actual, expected types.Type) bool {
	rest := actual
	if rest&types.Undef != 0 {
		if w.opts.WarnPossibleUndef || !w.markedPossibleUndef(n) {
			return false
		}
		rest &^= types.Undef
	}
	if w.opts.argSatisfies(rest, expected) {
		return true
	}
	return w.lossyCoercion(n, rest, expected) || w.opts.possibleMismatch(rest, expected)
}

// forcedUndef is calls.go's forcedUndef: a declared call's possible Undef WarnPossibleUndef reports however else it
// would be excused.
func (w *nodeWalk[N]) forcedUndef(n N, actual, expected types.Type) bool {
	return w.opts.WarnPossibleUndef && expected != types.Unknown && expected&types.Undef == 0 &&
		actual&types.Undef != 0 && w.markedPossibleUndef(n)
}

// uncounted reports whether the builtin name's `$` slot refuses an array or a hash rather than take its count:
// CORE.tpm writes that slot Maybe[T]. perl 5.42.0 -w warns "length() used on @a" for length(@a).
func (w *nodeWalk[N]) uncounted(name string) bool {
	return w.core.uncounted[name] || name == "length"
}
