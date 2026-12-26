// ABOUTME: AnalyzeNode's argument checks: a call's arity and each argument against its slot, for builtins and declared subs.
// ABOUTME: What a call hands its slots: the argument check, declared calls, and an Undef that is possible or not.

package infer

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/types"
)

// checkBuiltin checks a call at byte pos of the builtin written, whose CORE.tpm candidates are sigs, with args from
// the slot first: an argument that fits its slot no way perl reads it is a type mismatch. One the builtin writes may
// hold undef, or what is not known, and open's first a string naming the handle it opens; each is a Scalar after.
func (w *nodeWalk[N]) checkBuiltin(written string, pos int, sigs []types.Signature, first int, args []N) {
	name := strings.TrimPrefix(written, "CORE::")
	writes := w.core.writes[name]
	_, orExpr := w.core.blockFirst(name)
	for i, arg := range args {
		if first+i == 0 && orExpr {
			continue // `map EXPR, LIST` runs EXPR for each element, in list context: it is no argument of one value
		}
		if slices.Contains(writes, first+i) && w.unset(arg) {
			continue
		}
		slot, t := builtinArgType(sigs, first+i), w.typeOf(arg)
		if slot&types.Glob != 0 && types.IsSubtype(t, types.Str) {
			if slices.Contains(writes, first+i) {
				if !w.strict.on[strictRefs] || !w.symbolicRef(w.writtenSlot(arg)) {
					continue // the name of the handle to open: perl 5.42.0 opens "F" and 3
				}
			} else if !types.IsSubtype(t, types.Num) {
				continue // a handle's name: under strict and -w perl 5.42.0 is silent on `my $h = "STDIN"; binmode($h)`
			}
		}
		if u, rule := w.unwrap(arg); rule == "term ::= amper" && w.amperWritten(u.Child(0, 0)) && t == types.Void {
			continue // `defined &f` names f and does not call it
		}
		if sigil, _, ok := w.variable(arg); i == 0 && name == "open" && ok && sigil == "$" && types.IsSubtype(w.typeOf(arg), types.Str) {
			continue
		}
		slurpy := slotContext(sigs, first+i) == types.ListCtx
		if slurpy {
			t = w.itemType(arg)
		}
		w.checkArg(name, first+i, arg, t, slot, slurpy, CodeTypeMismatch,
			func() *load.Unread { return w.mayOverride(written, pos) })
	}
	for i, arg := range args {
		if !slices.Contains(writes, first+i) {
			continue
		}
		slot := w.writtenSlot(arg)
		if sigil, v, ok := w.variable(slot); ok && sigil == "$" {
			w.forgetElements("$" + v)
			w.st.UpdateType("$"+v, types.Scalar)
		} else {
			w.writeElement(slot, types.Scalar)
		}
	}
}

// writtenSlot is what a builtin writes where arg is given for a slot it writes: arg, `($x)` without its parentheses, or what an
// assignment there writes, `open($r = undef, ...)`.
func (w *nodeWalk[N]) writtenSlot(arg N) N {
	if items, ok := w.parenthesized(arg); ok && len(items) == 1 {
		return w.writtenSlot(items[0])
	}
	if u, rule := w.unwrap(arg); nodeRules[rule] == rAssign {
		arg, _ = w.declared(u.Child(0, 0))
	}
	return arg
}

// symbolicRef is whether n, a string for a handle to open, is a variable, an element or a string that interpolates: a
// name perl has only when it runs, on which 5.42.0 dies under strict refs, `Can't use string ("F") as a symbol ref`.
// shortcut: a sub's or an operator's string is not told from one perl folds, `"a" . lc("B")`, so it is not reported.
func (w *nodeWalk[N]) symbolicRef(n N) bool {
	u, rule := w.unwrap(n)
	switch nodeRules[rule] {
	case rVariable, rSubscript:
		return true
	case rBuiltin:
		return u.Children(0) == 1 && u.Child(0, 0).Symbol() == "FUNC"
	}
	return false
}

// unset is whether arg is a variable or an element that may hold undef, or is an element of which only what the others
// hold is known: `$h{fh}` of `my %h = (n => 1)` is empty, and so may any element of an array be.
func (w *nodeWalk[N]) unset(arg N) bool {
	slot := w.writtenSlot(arg)
	u, rule := w.unwrap(slot)
	if nodeRules[rule] != rSubscript || listSlice(rule) {
		_, _, ok := w.variable(slot)
		return ok && w.typeOf(arg)&types.Undef != 0
	}
	holder, sigil := w.elementOf(u, 0)
	k, ok := w.constKey(u.Child(0, u.Children(0)-2))
	sym, _ := w.st.Lookup(holder)
	t, known := sym.KeyTypes[k]
	return sigil != "%" || !ok || !known || t&types.Undef != 0
}

// checkBuiltinArity is whether the call n of the builtin written has a number of arguments perl compiles it with, as far
// as is certain. One that does not contradicts the reading, and is perl 5.42.0's compile error, "Not enough arguments for each"
// or "Too many arguments for localtime", reported with its refusal code as checkPrototype reports a sub's. The name is
// the builtin's, where perl says "select system call" and "defined operator". A builtin that is a prefix operator too,
// `not`, takes an empty list as its operand, as each does: perl compiles `not()` and `!()`.
func (w *nodeWalk[N]) checkBuiltinArity(written string, n N, args []N) bool {
	name, k := strings.TrimPrefix(written, "CORE::"), len(args)
	ok, known := w.core.accepts(name, k)
	if ok || !known || k == 0 && len(w.core.operator(name, "prefix")) > 0 || slices.ContainsFunc(args, func(a N) bool { return !w.counted(a) }) {
		return true
	}
	for more := k + 1; more <= w.core.widest(name); more++ {
		if fits, _ := w.core.accepts(name, more); fits {
			return !w.refuse(n, CodeCallArity, "Not enough arguments for "+name, w.mayOverride(written, n.Span().Start))
		}
	}
	if w.core.takesExtra(name) {
		return true
	}
	return !w.refuse(n, CodeCallArity, "Too many arguments for "+name, w.mayOverride(written, n.Span().Start))
}

// counted is whether arg certainly is one argument of the builtin call it is in: a variable as it is written, an array
// too, or a form that is one value. perl takes others as the items they hold, `rename qw(a b)`, `pipe(local ($r, $w))`,
// or as one, `localtime((1, 2))`, by the builtin and the form.
func (w *nodeWalk[N]) counted(arg N) bool {
	_, rule := w.unwrap(arg)
	return nodeRules[rule] == rVariable || !w.flattens(arg)
}

// mayOverride is what the loader did not read that may make the word name at byte pos another sub's than the builtin's,
// as refuse takes it. An import whose hints alone are unread, `use Test::More`, overrides nothing, but may turn off the
// feature that makes the word a builtin (load.FeatureGated): perl 5.42.0 then compiles `sub fc {1} fc(1, 2)`.
// `CORE::name` is always the builtin.
//
// A sub this file declares by the name holds it too, though perl calls that only in place of `lock` (perl 5.42.0's
// toke.c, "any sub overrides weak keyword"): the chart reads the builtin there, and CORE.tpm does not say which are so.
// So does any import into CORE::GLOBAL, where a glob or a list may name more than the loader says.
func (w *nodeWalk[N]) mayOverride(name string, pos int) *load.Unread {
	l := w.opts.Loaded
	switch {
	case strings.HasPrefix(name, "CORE::"):
		return nil
	case l == nil:
		return &load.Unread{}
	}
	if u := firstUnread(l.Unread, func(u load.Unread) bool {
		return u.Pos <= pos && (u.Name == "" || bareName(u.Name) == name) && (!u.Hints || load.FeatureGated(name)) &&
			(u.Module == "" || u.In(w.pkg) || load.FeatureGated(name)) // a feature is the scope's, whatever the package
	}); u != nil {
		return u
	}
	if _, ok := w.declaredSub(name, pos); ok || slices.ContainsFunc(l.Decls, func(d load.Decl) bool {
		return d.Pos <= pos && strings.HasPrefix(qualify(colons(d.Name), d.Package), "CORE::GLOBAL::")
	}) {
		return &load.Unread{}
	}
	return nil
}

// firstUnread is the first of unread that may, nil where none may.
func firstUnread(unread []load.Unread, may func(load.Unread) bool) *load.Unread {
	if i := slices.IndexFunc(unread, may); i >= 0 {
		return &unread[i]
	}
	return nil
}

// declaredCall types the call n, with args, of a sub whose declared candidates are sigs and whose prototype is proto,
// RFC 0001 "Call sites": the candidate the arguments select gives its return, and a call no candidate takes
// is an arity mismatch. An argument that flattens, as flattens says, hands the call any number of values unless the
// prototype gives it a slot of its own, so the call has at least its other arguments. With bare it is `&f`, which passes on
// the caller's @_, or calls nothing in `\&f` and `defined &f`: its count of arguments is not known. A method called as a
// sub, `IO::Handle::fdopen($io, 1, "r")`, is given its invocant first.
func (w *nodeWalk[N]) declaredCall(name, proto string, sigs []types.Signature, n N, args []N, bare bool) types.Type {
	sigs = slices.Clone(sigs)
	for i, s := range sigs {
		if s.Invocant != nil {
			sigs[i].Params, sigs[i].Invocant = append([]types.Param{*s.Invocant}, s.Params...), nil
		}
	}
	argTypes := make([]types.Type, len(args))
	fixed, placed := 0, len(args)
	for i, arg := range args {
		if argTypes[i] = w.typeOf(arg); !protoSlotAt(proto, i) {
			argTypes[i] = w.itemType(arg)
		}
		if !w.flattens(arg) || protoSlotAt(proto, i) {
			fixed++
		} else {
			placed = min(placed, i)
		}
	}
	ctx := w.ctx[n.ID()]
	flat := fixed < len(args) || bare
	var sel types.Selection
	if flat {
		sel = flattenedSelect(sigs, fixed, ctx)
	} else {
		sel = types.Select(sigs, argTypes, ctx)
	}
	check := func(chosen []types.Signature, args []N) {
		for i, arg := range args {
			w.checkArg(name, i, arg, argTypes[i], builtinArgType(chosen, i), slotContext(chosen, i) == types.ListCtx, CodeCoercionMismatch, func() *load.Unread { return nil })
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
	w.markPossibleUndef(n, sel.Returns)
	return sel.Returns
}

// markPossibleUndef marks n, a call of a declared sub or method, for
// markedPossibleUndef and excusesMismatch to read, whenever t, the return
// the call resolved to (whether types.Select Selected one candidate or
// joined several, Undecided), carries the Undef bit beside some other bit (perigrin, 2026-10-20): "An Undef from a declared
// return is possible-undef unless the call's arguments prove that the
// Undef-returning candidate is selected." A union return proves nothing
// of the kind on its own -- Scalar::Util::blessed's one declared
// candidate, `(Any $ref) Str|Undef`, answers this way for every call
// regardless of argument, and Scalar::Util::reftype's and refaddr's
// widest, catch-all candidate the same -- so the call's own arguments,
// not just its declaration, would have to rule out every other outcome
// before this counts as proven.
//
// t equal to Undef outright, with no other bit at all, is the
// one shape that does: List::Util::sum's own `()` candidate, the only
// one admitting zero arguments, answers nothing but Undef, so a call
// the arguments force there -- sum() -- has no other possibility to be
// silent about, and is not marked.
func (w *nodeWalk[N]) markPossibleUndef(n N, t types.Type) {
	if t&types.Undef != 0 && t != types.Undef {
		w.possibleUndef[n.ID()] = true
	}
}

// protoSlotAt reports whether proto, parens included, gives the i-th argument a slot of its own, before any `@` or `%`
// takes the rest of the list: an array or a hash there is one argument. Measured on 5.42.0, `sub f (\[@%]) {}` passes
// `f(@x)` one reference, and a `$`, `_`, `*`, `+` or `;$` slot passes `@x` as one argument; `sub f {}`, with no
// prototype, passes its elements.
func protoSlotAt(proto string, i int) bool { return i < len(protoSlots(proto)) }

// protoSlots are the slots of proto, parens included, that take one argument each, as it writes them: `$`, `\@`,
// `\[$@%]`.
func protoSlots(proto string) []string {
	inner := strings.TrimSuffix(strings.TrimPrefix(proto, "("), ")")
	var slots []string
	for k := 0; k < len(inner); k++ {
		start := k
		switch inner[k] {
		case '\\':
			k++
			if k < len(inner) && inner[k] == '[' {
				for k < len(inner) && inner[k] != ']' {
					k++
				}
			}
			slots = append(slots, inner[start:min(k+1, len(inner))])
		case '@', '%':
			return slots
		case '$', '&', '*', '+', '_':
			slots = append(slots, inner[k:k+1])
		}
	}
	return slots
}

// checkArg is the argument check: an argument whose type, t, does not
// satisfy what the builtin's slot expects is a type mismatch. scalar's
// argument is counted first, as builtinArgActual says. One that does not
// satisfy the slot as it is may still as finite and numified judge it,
// one in a slurpy slot as flattened says, and one in a `$` slot as
// scalarValue or counted says, and last as lossyCoercion says. Flattening is a second
// chance, so an Any, which satisfies the slot as it is, is never
// rewritten; one that fails both is reported as flattened. A declared
// call's possible Undef under WarnPossibleUndef is reported whatever
// would otherwise excuse it, as forcedUndef says, unless it is a list
// into a slurpy slot.
//
// rests is what one that does not rests on, as refuse takes it; one that rests on the zero Unread is still reported.
func (w *nodeWalk[N]) checkArg(name string, i int, arg N, t, expected types.Type, slurpy bool, code string, rests func() *load.Unread) {
	if slurpy && t&types.Undef != 0 {
		if w.emptyList(arg) {
			return
		}
		l := w.inList(arg)
		if t = l.elem(); l.undef() == 0 && !w.opts.WarnPossibleUndef && !w.markedPossibleUndef(arg) {
			t &^= types.Undef // the certain one is what an empty list is in scalar context
		}
	}
	actual := builtinArgActual(name, t)
	if sigil, _, ok := w.variable(arg); ok && sigil != "$" && actual == types.List {
		actual = sigilTypes[sigil] // an array given a list is still an array: `splice @t, 0, @d` takes its count
	}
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
		if w.opts.silenced(w.warningsOff, actual, expected) || w.excusesMismatch(arg, actual, expected) {
			return
		}
		if u, rule := w.unwrap(arg); nodeRules[rule] == rRefgen && expected&types.Glob != 0 {
			if t := w.typeOf(u.Child(0, 1)); t == types.Unknown || t == types.Scalar {
				return // `\$v` is a handle where $v holds a glob
			}
		}
	}
	varName := ""
	if sigil, v, ok := w.variable(arg); ok {
		varName = sigil + v
	}
	sp := arg.Span()
	d := Diagnostic{
		StartByte: uint32(sp.Start), EndByte: uint32(sp.End),
		Severity:   argumentSeverity(actual, expected),
		Code:       code,
		Message:    typeMismatchMessage(name, i, expected, actual),
		Suggestion: SuggestGuard(varName, actual, expected),
	}
	if at := w.undefFrom(arg, actual); at > 0 {
		if rest := actual &^ types.Undef; w.excusesMismatch(arg, rest, expected) {
			d.undefAt = at
		} else { // what is wrong is not the undef
			d.Severity = argumentSeverity(rest, expected)
		}
	}
	if u := rests(); u != nil && u.Module != "" {
		d.Unread = *u
	}
	w.report(d)
}

// scalarOf is what a call or an operator typed t gives where one scalar is wanted: whatever makes t an array or a hash
// is a scalar there. perl 5.42.0's Text::Tabs::expand returns `@l if wantarray` and `$l[0]` otherwise.
func scalarOf(t types.Type) types.Type {
	if t == types.Any || t&(types.Array|types.Hash) == 0 {
		return t
	}
	return t&^(types.Array|types.Hash|types.Void) | types.Scalar
}

// scalarValue is what an argument typed actual hands a `$` slot: a call or an assignment in a `$` slot yields one scalar, and so does an
// operator, as the match in `chr $u =~ /[a-z]/` does. Either arm of a ternary is read as it would be alone there.
func (w *nodeWalk[N]) scalarValue(arg N, actual types.Type) types.Type {
	if items, ok := w.parenthesized(arg); ok && len(items) == 1 {
		return w.scalarValue(items[0], actual)
	}
	u, rule := w.unwrap(arg)
	switch nodeRules[rule] {
	case rBuiltin, rCall, rMethod, rAssign, rBinop, rPattern:
		return scalarOf(actual)
	case rTernary:
		then, els := u.Child(0, 2), u.Child(0, 4)
		return either(w.scalarValue(then, w.valueOf(then)), w.scalarValue(els, w.valueOf(els)))
	}
	return actual
}

// flattened is what an argument of type actual hands a slurpy slot: an
// array or a hash flattens into its elements, so the slot checks those --
// the recorded element type, else any Scalar -- and a hash's keys, which
// are strings. `print @parts` prints each element. A List's Void is the
// empty list, which hands the slot no element at all: perl 5.42 -w is
// silent on `print readline(*DATA)` at end of file.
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

// flattens is whether arg's own form may hand a call other than exactly one value: false only of a form that certainly is
// one, as perl 5.42.0's `sub cnt { scalar @_ } &cnt(ARG)` counts it. The form decides, not the inferred type (perigrin,
// 2026-10-21, "flattening is read from the expression").
func (w *nodeWalk[N]) flattens(arg N) bool {
	if items, ok := w.parenthesized(arg); ok {
		return len(items) != 1 || w.flattens(items[0])
	}
	u, rule := w.unwrap(arg)
	switch nodeRules[rule] {
	case rSubscript:
		// `(1, 2)[0, 1]` and `qw(a b)[0, 1]` are slices of a list.
		return strings.HasPrefix(rule, "subscripted ::= PERLY_PAREN_OPEN") || strings.HasPrefix(rule, "subscripted ::= QWLIST")
	case rPrefix, rArylen, rGlob, rIncDec, rAnonArray, rAnonHash, rAnonSub:
		return false
	case rVariable:
		return !strings.HasPrefix(rule, "scalar ::=")
	case rThing:
		text := w.text(u)
		return strings.HasPrefix(text, "<") && (!strings.HasPrefix(text, "<<") || text == "<<>>")
	case rCast:
		return !strings.HasPrefix(rule, "gelem ::=") && !strings.HasSuffix(rule, "CAST_STAR")
	case rWord:
		if rule != "term ::= QWLIST" {
			return w.gap(w.text(u), -1, u.Span().Start) // it may be a sub
		}
		return len(qwWords(w.text(u))) != 1
	case rMy, rLocal:
		return u.Children(0) != 2 || w.flattens(u.Child(0, 1))
	case rAssign:
		return w.flattens(u.Child(0, 0))
	case rRefgen:
		// `\(@a)` is a reference to each, and `\@a`, `\my @a` and `\&f` one.
		op := u.Child(0, 1)
		v, rule := w.unwrap(op)
		if nodeRules[rule] == rMy && v.Children(0) == 2 {
			_, list := w.parenthesized(v.Child(0, 1))
			return list
		}
		return nodeRules[rule] != rVariable && (rule != "term ::= amper" || !w.amperWritten(v.Child(0, 0))) && w.flattens(op)
	case rPattern:
		text := w.text(u)
		return !strings.HasPrefix(text, "s") && !strings.HasPrefix(text, "y") && !strings.HasPrefix(text, "tr") &&
			!strings.HasPrefix(text, "qr")
	case rTernary:
		return w.flattens(u.Child(0, 2)) || w.flattens(u.Child(0, 4))
	case rBinop:
		switch w.text(u.Child(0, 1)) {
		case "..", "...":
			return true
		case "||", "//", "&&", "or", "and":
			return w.flattens(u.Child(0, 2))
		case "=~":
			// A match gives its groups, by qr// or a string too: `"ab" =~ "(.)(.)"` is two.
			rt, rule := w.unwrap(u.Child(0, 2))
			return nodeRules[rule] != rPattern || strings.HasPrefix(w.text(rt), "qr") || w.flattens(rt)
		case "x":
			_, isList := w.parenthesized(u.Child(0, 0))
			_, left := w.unwrap(u.Child(0, 0))
			return isList || left == "term ::= QWLIST"
		}
		return false
	case rBuiltin:
		if u.Children(0) == 1 && u.Child(0, 0).Symbol() == "FUNC" {
			return w.typeOf(u) != types.Str // a string that interpolates, or a command
		}
		return w.returnsList(arg)
	}
	return true
}

// returnsList is whether n is a call of a builtin that may give a list: one of its candidates answers a list, which undef's does
// not, or answers Any, which CORE.tpm says of a builtin that gives what code it runs gives, `eval "1, 2"`.
func (w *nodeWalk[N]) returnsList(n N) bool {
	name, _, _ := w.builtinCall(n)
	if name == "undef" {
		return false
	}
	sigs := w.core.builtin(name)
	return len(sigs) == 0 || slices.ContainsFunc(sigs, func(s types.Signature) bool {
		return s.Returns == types.Any || s.Returns&(types.Array|types.Hash) != 0 && types.IsSubtype(s.Returns, types.List)
	})
}

// markedPossibleUndef is whether markPossibleUndef's mark holds of n: n is a declared call whose Undef is possible, a variable last
// given one, an assignment to such a variable, or a ternary each of whose arms that may be Undef is marked so. A call of a
// builtin CORE.tpm gives T|Undef or Maybe[T] is a declared call too: perl 5.42.0 -w is silent on `print prototype(\&f)`
// where f has a prototype.
func (w *nodeWalk[N]) markedPossibleUndef(n N) bool {
	if items, ok := w.parenthesized(n); ok && len(items) == 1 {
		return w.markedPossibleUndef(items[0])
	}
	u, rule := w.unwrap(n)
	if w.possibleUndef[u.ID()] || w.possibleUndef[n.ID()] || w.builtinUndef(n) {
		return true
	}
	if sigil, v, ok := w.variable(w.assignedVar(n)); ok && sigil == "$" {
		if sym, ok := w.st.Lookup("$" + v); ok {
			return w.onlyPossible(sym)
		}
	}
	if _, value, ok := w.assignment(n); ok { // to an element, or to a variable of no symbol, as `$_` mostly is
		return w.markedPossibleUndef(value)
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

// onlyPossible is whether the undef the variable sym holds is only possible. One that is all it holds, as in `if (!defined
// $x) { ... }`, is certain, but for what a turn before may have replaced.
func (w *nodeWalk[N]) onlyPossible(sym Symbol) bool {
	return sym.PossibleUndef && sym.Type != types.Undef || w.maySkip(sym)
}

// undefFrom is undefSource of n, whose type is actual, where only one path of several gives the undef: 0 where n is
// certainly undef, or its undef is only possible.
func (w *nodeWalk[N]) undefFrom(n N, actual types.Type) int {
	if actual&types.Undef == 0 || actual == types.Undef || w.markedPossibleUndef(n) {
		return 0
	}
	return w.undefSource(n)
}

// undefSource is 1 + the byte where the undef n may be is given: by a return of a sub of the file, an arm of a ternary, an
// operand of `||` or an assignment. It is 0 where that is not known, as of an element.
func (w *nodeWalk[N]) undefSource(n N) int {
	if items, ok := w.parenthesized(n); ok && len(items) == 1 {
		return w.undefSource(items[0])
	}
	u, rule := w.unwrap(n)
	if at := cmp.Or(w.undefAt[u.ID()], w.undefAt[n.ID()]); at > 0 {
		return at
	}
	if name, args, ok := w.builtinCall(n); ok && name == "scalar" && len(args) == 1 {
		return w.undefSource(args[0])
	}
	if _, value, ok := w.assignment(n); ok {
		return w.undefSource(value)
	}
	var arms []N
	switch nodeRules[rule] {
	case rTernary:
		arms = []N{u.Child(0, 2), u.Child(0, 4)}
	case rBinop:
		if w.core.yieldsOperand(w.text(u.Child(0, 1))) {
			arms = []N{u.Child(0, 2), u.Child(0, 0)} // `$x || f()` gives an undef of f, and not one of $x
		}
	}
	for _, arm := range arms {
		if w.typeOf(arm)&types.Undef != 0 && !w.markedPossibleUndef(arm) {
			return w.undefSource(arm)
		}
	}
	if w.typeOf(n) == types.Undef {
		return 1 + n.Span().Start
	}
	return 0
}

// builtinUndef is whether n is a call of a builtin whose Undef is possible: beside another type, so what one outcome
// gives. A Scalar says that the value is not known, not that it may be undef. `scalar` hands on its argument's.
func (w *nodeWalk[N]) builtinUndef(n N) bool {
	name, args, ok := w.builtinCall(n)
	if ok && name == "scalar" && len(args) == 1 {
		return w.markedPossibleUndef(args[0])
	}
	t := w.typeOf(n)
	return ok && t&types.Undef != 0 && t != types.Undef && !types.IsSubtype(types.Scalar, t)
}

// excusesMismatch composes the possible-undef rule, lossyCoercion and
// possibleMismatch over actual for a slot expecting expected, rather
// than trying each as an independent alternative (perigrin, 2026-10-21,
// "an argument is silent only if every non-fitting bit is excused by
// some rule. Compose the exemptions"): a declared call's Undef -- n
// itself, or a variable or ternary markedPossibleUndef traces back to
// one, an undef that one path alone may leave among them -- is removed
// first. Any other Undef is not excused, and under WarnPossibleUndef
// none is. So a fitting member possibleMismatch or lossyCoercion finds
// in what is left never hides an Undef that rule alone would not forgive
// (perigrin, 2026-10-21, "a fitting member must never hide Undef").
// What remains, whole or one bit at a time, is then lossyCoercion's
// and possibleMismatch's own second chance over what checkArg's and
// checkOperand's own earlier, stricter attempts already failed.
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

// forcedUndef reports whether n, typed actual, is a declared call's
// possible Undef that WarnPossibleUndef reports in a slot expecting
// expected, which takes no Undef. It overrides every ordinary reading
// that would otherwise excuse it: a declared call whose return is a
// broad, deliberately polymorphic family -- List::Util's max, min,
// maxstr and minstr, typed plain Scalar (S17) -- satisfies expected the
// ordinary, unmarked way (types.go's polymorphicMasks, "a general
// container that could hold any of its subtypes at runtime"), and that
// escape is exactly what the flag exists to see past.
func (w *nodeWalk[N]) forcedUndef(n N, actual, expected types.Type) bool {
	return w.opts.WarnPossibleUndef && expected != types.Unknown && expected&types.Undef == 0 &&
		actual&types.Undef != 0 && w.markedPossibleUndef(n)
}

// uncounted reports whether the builtin name's `$` slot refuses an array or a hash rather than take its count:
// CORE.tpm writes that slot Maybe[T]. perl 5.42.0 -w warns "length() used on @a" for length(@a).
func (w *nodeWalk[N]) uncounted(name string) bool {
	return w.core.uncounted[name]
}
