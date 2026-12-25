// ABOUTME: AnalyzeNode's expression rules: literals, variables, elements, operators, assignment and declarations.
// ABOUTME: Each matches the grammar's rules by nodeRules' kind and reads operators and builtins from CORE.tpm's tables.

package infer

import (
	"strings"

	"tamarou.com/pvm/internal/types"
)

// rule types reading r of n, whose rule is of the given kind.
func (w *nodeWalk[N]) rule(kind nodeRule, n N, r int) types.Type {
	if t, ok := w.callRule(kind, n, r); ok {
		return t
	}
	switch kind {
	case rEmpty:
		return types.Unknown
	case rPass:
		if c, ok := w.only(n, r); ok {
			w.ctx[c.ID()] = w.ctx[n.ID()]
			w.children(n, r)
			return w.typeOf(c)
		}
		w.children(n, r)
		return types.Unknown
	case rParens:
		w.parens[n.ID()] = true
		if n.Children(r) == 3 {
			inner := n.Child(r, 1)
			w.ctx[inner.ID()] = w.ctx[n.ID()]
			return w.walk(inner)
		}
		return types.Unknown
	case rList:
		for _, item := range w.items(n) {
			w.ctx[item.ID()] = w.ctx[n.ID()]
		}
		w.children(n, r)
		return types.Unknown
	case rThing:
		return w.thing(w.text(n.Child(r, 0)))
	case rDo:
		w.children(n, r)
		if items, ok := w.parenthesized(n.Child(r, 1)); ok && len(items) > 0 {
			w.checkBuiltinArity("do", n, items) // `do($x, $x)`; a block is none, and `do()` is do of an empty list
		}
		return types.Unknown
	case rIncDec:
		w.children(n, r)
		if first := n.Child(r, 0); first.Symbol() == "PREINC" || first.Symbol() == "PREDEC" {
			w.checkAliased(n, n.Child(r, 1), w.text(first), "prefix")
		} else {
			w.checkAliased(n, first, w.text(n.Child(r, 1)), "postfix")
		}
		return types.Unknown
	case rWord, rGlob, rLoopex, rSlice:
		// None of these is typed: a word is a name, qw's value is its context's, and the rest are not read.
		w.children(n, r)
		if ruleText(n.Rule(r)) == "term ::= BAREWORD" {
			w.checkBareword(n)
		}
		return types.Unknown
	case rVariable:
		sigil, name, ok := w.variable(n)
		if !ok {
			w.children(n, r)
			return types.Unknown
		}
		if agg, ok := w.aggregate[n.ID()]; ok {
			w.checkGlobal(n, agg, name)
		} else {
			w.checkGlobal(n, sigil, name)
		}
		return w.lookupVar(sigil, name)
	case rArylen:
		w.children(n, r)
		return types.Int
	case rCast:
		return w.cast(n, r)
	case rSubscript:
		return w.subscript(n, r)
	case rMy:
		w.declare(n.Child(r, 1))
		w.children(n, r)
		return w.typeOf(n.Child(r, 1))
	case rLocal:
		w.children(n, r)
		return w.typeOf(n.Child(r, 1))
	case rAssign:
		return w.assign(n, r)
	case rBinop:
		l, op, rt := n.Child(r, 0), w.text(n.Child(r, 1)), n.Child(r, 2)
		shapes := w.shape(l) + w.shape(rt)
		if op == "x" {
			// A list repeats as a list: `(0) x 3` and `qw(a b) x 2`.
			if _, word := w.unwrap(l); word == "term ::= QWLIST" || w.isParens(l) {
				shapes = "@" + shapes[1:]
			}
		}
		return w.infix(n, op, shapes, l, rt)
	case rPrefix:
		return w.prefix(n, r)
	case rTernary:
		return w.ternary(n, r)
	case rRefgen:
		w.children(n, r)
		if sigil, _, ok := w.variable(n.Child(r, 1)); ok {
			return refTypes[sigil]
		}
		return types.Unknown
	case rAnonArray:
		w.children(n, r)
		return types.ArrayRef
	case rAnonHash:
		w.children(n, r)
		return types.HashRef
	case rAnonSub:
		// The body runs when the sub is called, not here: what it does to a variable around it is not kept.
		w.code(n, func() { w.children(n, r) })
		return types.CodeRef
	case rBuiltin:
		return w.builtin(n, r)
	case rPattern:
		w.children(n, r)
		if strings.HasPrefix(w.text(n), "qr") {
			return types.Regex
		}
		return types.Unknown
	}
	return w.statement(kind, n, r)
}

// isParens reports whether n is a term written in parentheses.
func (w *nodeWalk[N]) isParens(n N) bool {
	_, ok := w.parenthesized(n)
	return ok
}

// thing types a literal by its bytes: a number is an Int unless it has a fraction or an exponent, a string that
// interpolates nothing is a Str, and a command's output is not typed, since qx// gives undef when the command cannot
// run.
func (w *nodeWalk[N]) thing(t string) types.Type {
	if t == "" {
		return types.Unknown
	}
	switch c := t[0]; {
	case c >= '0' && c <= '9', c == '.' && len(t) > 1 && t[1] >= '0' && t[1] <= '9':
		if len(t) > 1 && t[0] == '0' && strings.ContainsRune("xXbB", rune(t[1])) || !strings.ContainsAny(t, ".eE") {
			return types.Int
		}
		return types.Num
	case c == '`', strings.HasPrefix(t, "qx"), strings.HasPrefix(t, "<<`"), strings.HasPrefix(t, "<<~`"):
		return types.Unknown
	case c == '\'', c == '"', c == 'v', strings.HasPrefix(t, "<<"), strings.HasPrefix(t, "q"):
		return types.Str
	}
	return types.Unknown
}

// cast types a dereference: `@$r` and `$r->@*` are the whole aggregate, `$#$r` its last index, and `$$r` an element
// of nothing known.
func (w *nodeWalk[N]) cast(n N, r int) types.Type {
	w.children(n, r)
	sigil := ""
	for i := range n.Children(r) {
		switch n.Child(r, i).Symbol() {
		case "CAST_SNAIL", "PERLY_SNAIL":
			sigil = "@"
		case "CAST_PERCENT_SIGN", "PERLY_PERCENT_SIGN":
			sigil = "%"
		case "CAST_DOLSHARP", "DOLSHARP":
			sigil = "$#"
		}
	}
	return derefTypes[sigil]
}

// subscript types an element. `$a[0]` and `$h{k}` are an element of @a and %h, `$h{k}` the type a literal filled
// under k where one did; an element through a reference, `$r->[0]`, is one value of nothing known.
func (w *nodeWalk[N]) subscript(n N, r int) types.Type {
	base, open := n.Child(r, 0), n.Child(r, 1).Symbol()
	var idx N
	for i := range n.Children(r) {
		if c := n.Child(r, i); c.Symbol() == "expr" {
			idx = c
			w.ctx[c.ID()] = types.ScalarCtx
		}
	}
	w.children(n, r)
	sigil, name, ok := w.variable(base)
	if !ok || sigil != "$" {
		return oneElement(types.Unknown)
	}
	if open == "PERLY_BRACKET_OPEN" {
		return w.element("@" + name)
	}
	if k, ok := w.constKey(idx); ok {
		if sym, ok := w.st.Lookup("%" + name); ok {
			if t, ok := sym.KeyTypes[k]; ok {
				return oneElement(t)
			}
		}
	}
	return w.element("%" + name)
}

// constKey is a hash key written as a constant: a bare word, or a string literal that interpolates nothing.
func (w *nodeWalk[N]) constKey(n N) (string, bool) {
	if n.Readings() == 0 {
		return "", false
	}
	u, rule := w.unwrap(n)
	if rule == "term ::= BAREWORD" {
		return w.text(u), true
	}
	return w.literalContent(n)
}

// infix types the infix operator op over l and r, whose shapes are one "$" or "@" each, from its CORE.tpm
// candidates, and checks both operands against what it expects. An operator that yields an operand, `||` or `and`,
// tests its left in scalar context and yields its right in the context it is in; its right runs only some of the
// time, under what the left proved.
func (w *nodeWalk[N]) infix(n N, op, shapes string, l, r N) types.Type {
	ctx := w.ctx[n.ID()]
	sigs := w.core.candidates(op, "infix", shapes, ctx)
	logical := w.core.yieldsOperand(op)
	for i, o := range []N{l, r} {
		switch {
		case len(sigs) == 0:
		case logical && i == 1:
			w.ctx[o.ID()] = ctx
		case logical || builtinArgType(sigs, i) != types.List:
			w.ctx[o.ID()] = types.ScalarCtx
		}
	}
	w.walk(l)
	if logical {
		positive := !w.core.testsDefined(op)
		w.alternatives(1, false, func(int) bool {
			w.under(l, positive, func() { w.walk(r) })
			return false
		})
	} else {
		w.walk(r)
	}
	if len(sigs) == 0 {
		return types.Unknown
	}
	w.checkOperand(l, builtinArgType(sigs, 0), op, "left")
	w.checkOperand(r, patternType(op, builtinArgType(sigs, 1)), op, "right")
	result := builtinReturns(sigs, types.UnknownCtx)
	if op == "<=>" {
		return spaceshipResult(w.typeOf(l), w.typeOf(r), result)
	}
	if result == types.Any && logical {
		left := w.valueOf(l)
		if w.core.testsDefined(op) {
			left &^= types.Undef
		}
		return types.Join(left, w.valueOf(r))
	}
	return result
}

// prefix types a prefix operator from its CORE.tpm candidates, except that minus and plus keep a numeric operand's own
// type: -5 is an Int and -5.5 a Num. Plus is the identity, its operand's value.
func (w *nodeWalk[N]) prefix(n N, r int) types.Type {
	op, operand := w.text(n.Child(r, 0)), n.Child(r, 1)
	if op == "+" {
		ctx := w.ctx[n.ID()]
		if ctx != types.ListCtx {
			ctx = types.ScalarCtx
		}
		w.ctx[operand.ID()] = ctx
		w.walk(operand)
		return w.valueOf(operand)
	}
	t := w.walk(operand)
	sigs := w.core.operator(op, "prefix")
	if len(sigs) == 0 {
		return types.Unknown
	}
	if op == "-" && types.IsSubtype(t, types.Num) {
		return t
	}
	return builtinReturns(sigs, types.UnknownCtx)
}

// ternary types `C ? A : B` as the join of its arms, each walked under what C proves there.
func (w *nodeWalk[N]) ternary(n N, r int) types.Type {
	cond, then, els := n.Child(r, 0), n.Child(r, 2), n.Child(r, 4)
	ctx := w.ctx[n.ID()]
	w.ctx[then.ID()], w.ctx[els.ID()] = ctx, ctx
	w.walk(cond)
	w.alternatives(2, true, func(i int) bool {
		if i == 0 {
			w.under(cond, true, func() { w.walk(then) })
		} else {
			w.walk(els)
		}
		return false
	})
	return types.Join(w.valueOf(then), w.valueOf(els))
}

// builtin types a call of a builtin from CORE.tpm's candidates for its name, chosen by its arguments' types and
// shapes and the context it is in. A name CORE.tpm does not declare is a sub's, and the call rules type it. undef is
// typed here: it denotes the undefined value whatever it is given, and CORE.tpm declares no return for it.
func (w *nodeWalk[N]) builtin(n N, r int) types.Type {
	head := n.Child(r, 0)
	if head.Symbol() == "FUNC" && n.Children(r) == 1 {
		// A string that interpolates, or a command, is a FUNC of its own.
		if t := w.thing(w.text(head)); t != types.Unknown || strings.HasPrefix(w.text(head), "qx") || strings.HasPrefix(w.text(head), "`") {
			return t
		}
	}
	name := w.text(head)
	var args []N
	for i := 1; i < n.Children(r); i++ {
		c := n.Child(r, i)
		switch c.Symbol() {
		case "expr", "optexpr", "listexpr", "optlistexpr", "term":
			args = append(args, w.items(c)...)
		}
	}
	if _, ok := w.imported(name, n.Span().Start); ok {
		// The import overrides the builtin.
		w.children(n, r)
		if !w.checkPrototype(name, n, args) {
			return types.Unknown
		}
		return w.called(name, n, args, false, false)
	}
	sigs := w.core.builtin(name)
	// A `$` slot leaves its argument's context unknown, so an aggregate there reaches checkArg as itself, a ternary's
	// arm too: perl 5.42.0 -w warns "length() used on @a" on `length(1 ? @a : "x")`. A slurpy slot is list context.
	for i, a := range args {
		if slotContext(sigs, i) == types.ListCtx {
			w.ctx[a.ID()] = types.ListCtx
		}
	}
	if base := strings.TrimPrefix(name, "CORE::"); base == "eval" || base == "sort" {
		// A return in an eval or sort block returns from the block, not the sub around it: perl 5.42.0 -w is
		// silent on `sub f { my $x = eval { return undef }; return 1 } f() + 1`. A map or grep block's returns
		// from the sub.
		saved := w.returns
		w.returns = nil
		w.children(n, r)
		w.returns = saved
	} else {
		w.children(n, r)
	}
	if !w.checkBuiltinArity(name, n, args) {
		return types.Unknown
	}
	if strings.TrimPrefix(name, "CORE::") == "return" {
		w.returned(args)
	}
	if strings.TrimPrefix(name, "CORE::") == "undef" {
		return types.Undef
	}
	if len(sigs) == 0 {
		return types.Unknown
	}
	if base := strings.TrimPrefix(name, "CORE::"); base != "return" {
		w.checkBuiltin(base, sigs, args)
	}
	if len(args) == 1 {
		if base := strings.TrimPrefix(name, "CORE::"); base == "pop" || base == "shift" {
			if sigil, v, ok := w.variable(args[0]); ok && sigil == "@" {
				if sym, ok := w.st.Lookup("@" + v); ok && sym.ElemType != types.Unknown {
					return oneElement(sym.ElemType)
				}
			}
		}
	}
	arg0 := types.Unknown
	if len(args) == 1 {
		arg0 = w.typeOf(args[0])
	}
	if t, ok := argDirectedReturn(strings.TrimPrefix(name, "CORE::"), len(args), arg0); ok {
		return t
	}
	argTypes := make([]types.Type, len(args))
	shapes := ""
	for i, a := range args {
		argTypes[i] = w.typeOf(a)
		shapes += w.shape(a)
	}
	return shapedCallReturns(sigs, argTypes, shapes, w.ctx[n.ID()])
}

// assign types an assignment and narrows the variable it writes to what it is given. Parentheses on the left make it
// a list assignment, as perl reads it: the right is in list context, and a scalar declared first in the list takes
// the first element, so `my ($x) = @a` is an element of @a where `my $x = @a` is its count.
func (w *nodeWalk[N]) assign(n N, r int) types.Type {
	l, op, rt := n.Child(r, 0), w.text(n.Child(r, 1)), n.Child(r, 2)
	target, lrule := w.unwrap(l)
	declared := strings.HasPrefix(lrule, "myattrterm ::= KW_MY")
	inner := l
	if declared {
		inner = target.Child(0, 1)
	}
	items, listAssign := w.parenthesized(inner)
	sigil, name, single := w.variable(inner)
	switch {
	case listAssign || single && sigil != "$":
		w.ctx[rt.ID()] = types.ListCtx
	case single || strings.HasPrefix(lrule, "subscripted ::="):
		w.ctx[rt.ID()] = types.ScalarCtx
	}
	t := w.walk(rt)
	w.walk(l)
	if !w.checkAliased(n, l, op, "infix") {
		return types.Unknown
	}
	if listAssign {
		if !declared {
			for _, item := range items {
				if s, nm, ok := w.variable(item); ok {
					if typ, named := sigilTypes[s]; named {
						w.st.UpdateType(s+nm, typ)
					}
				}
			}
			return t
		}
		if len(items) == 0 {
			return t
		}
		if sigil, name, single = w.variable(items[0]); !single {
			return t
		}
		if sigil == "$" {
			t = w.firstElement(rt, t)
		}
	}
	if !single {
		return t
	}
	full := sigil + name
	if t == types.Unknown && op == "=" {
		w.st.UpdateType(full, sigilTypes[sigil])
	}
	if op != "=" {
		t = compoundOf(op, w.lookupVar(sigil, name), t, w.core.operator(op, "infix"))
	}
	return w.narrow(sigil, name, rt, t)
}

// narrow sets the variable sigil+name, just assigned init's value of type t, to the type it now holds: a scalar given
// an aggregate holds its count, `my $n = () = f()` holds a count, and an array or a hash is never anything else
// whatever fills it.
func (w *nodeWalk[N]) narrow(sigil, name string, init N, t types.Type) types.Type {
	full := sigil + name
	if sigil == "$" && (t == types.Array || t == types.Hash || t == types.List) {
		if narrowed, ok := types.NarrowByContext(t, types.ScalarCtx); ok {
			t = narrowed
		}
	}
	if sigil == "$" && w.isCountOf(init) {
		w.st.UpdateType(full, types.Int)
		return types.Int
	}
	w.recordElemType(sigil, name, init)
	if agg, ok := sigilTypes[sigil]; ok && sigil != "$" && t != types.Unknown && t != types.List {
		t = agg
	}
	if t != types.Unknown {
		w.st.UpdateType(full, t)
	}
	if sigil == "$" {
		u, _ := w.unwrap(init)
		w.st.UpdateClassType(full, w.class[u.ID()])
		w.st.UpdatePossibleUndef(full, w.markedPossibleUndef(init))
	}
	return t
}

// isCountOf reports whether n is the inner `() = EXPR` of the count-of idiom.
func (w *nodeWalk[N]) isCountOf(n N) bool {
	u, rule := w.unwrap(n)
	if rule != "termbinop ::= term ASSIGNOP term" {
		return false
	}
	items, ok := w.parenthesized(u.Child(0, 0))
	return ok && len(items) == 0
}

// firstElement is the type of the first element of init, a list typed t, as a parenthesized declaration's first
// scalar takes it: an array's element, a hash's key, a ternary's first element of either arm; an initialiser that is
// no aggregate is t as it is.
func (w *nodeWalk[N]) firstElement(init N, t types.Type) types.Type {
	u, rule := w.unwrap(init)
	if rule == "term ::= term PERLY_QUESTION_MARK term PERLY_COLON term" {
		then, els := u.Child(0, 2), u.Child(0, 4)
		a, b := w.firstElement(then, w.typeOf(then)), w.firstElement(els, w.typeOf(els))
		if a == types.Unknown || b == types.Unknown {
			return types.Unknown
		}
		return types.Join(a, b)
	}
	if t != types.Array && t != types.Hash && t != types.List {
		if t&(types.Array|types.Hash) != 0 {
			return types.Scalar
		}
		return t
	}
	if sigil, name, ok := w.variable(init); ok {
		if sigil == "%" {
			return types.Str
		}
		return w.element(sigil + name)
	}
	elem := w.elemType(init)
	if elem&(types.Array|types.Hash|types.List) != 0 {
		return types.Scalar
	}
	return oneElement(elem)
}

// elemType is the join of the types of the elements n holds: a list's or an anonymous constructor's items, an
// aggregate's elements; anything else is one element, of its own type.
func (w *nodeWalk[N]) elemType(n N) types.Type {
	u, rule := w.unwrap(n)
	switch rule {
	case "anonymous ::= PERLY_BRACKET_OPEN optexpr PERLY_BRACKET_CLOSE", "anonymous ::= HASHBRACK optexpr PERLY_BRACE_CLOSE":
		return w.join(w.items(u.Child(0, 1)))
	}
	if items, ok := w.parenthesized(n); ok {
		return w.join(items)
	}
	if sigil, name, ok := w.variable(n); ok && sigil != "$" {
		if sym, ok := w.st.Lookup(sigil + name); ok {
			return sym.ElemType
		}
		return types.Unknown
	}
	return w.typeOf(n)
}

// join is the join of the types the walk recorded for ns.
func (w *nodeWalk[N]) join(ns []N) types.Type {
	t := types.Unknown
	for _, n := range ns {
		t = types.Join(t, w.typeOf(n))
	}
	return t
}

// recordElemType records what an array or a hash, sigil+name, holds once init fills it: a hash filled from a list
// of pairs holds its values, and each constant key's.
func (w *nodeWalk[N]) recordElemType(sigil, name string, init N) {
	if sigil != "@" && sigil != "%" {
		return
	}
	full := sigil + name
	if items, ok := w.parenthesized(init); ok && sigil == "%" {
		values, keys := types.Unknown, map[string]types.Type{}
		for i := 1; i < len(items); i += 2 {
			t := w.typeOf(items[i])
			values = types.Join(values, t)
			if k, ok := w.constKey(items[i-1]); ok {
				keys[k] = t
			}
		}
		if values != types.Unknown {
			w.st.UpdateElemType(full, values)
			w.st.UpdateKeyTypes(full, keys)
		}
		return
	}
	if elem := w.elemType(init); elem != types.Unknown {
		w.st.UpdateElemType(full, elem)
	}
}

// narrowBy narrows, where cond holds (or fails, where holds is false), the variable cond tests, as the walk over
// lower's kinds' guards do: `$x` is true, `defined $x` and `ref $x` test $x, and `!C` and `not C` are C negated.
// types.NarrowByGuard and types.NegateGuard say what each proves. It returns the name of the variable it narrowed, ""
// for none.
func (w *nodeWalk[N]) narrowBy(cond N, holds bool) string {
	u, rule := w.unwrap(cond)
	switch rule {
	case "termunop ::= PERLY_EXCLAMATION_MARK term", "term ::= NOTOP listexpr":
		return w.narrowBy(u.Child(0, 1), !holds)
	case "term ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE":
		return w.narrowBy(u.Child(0, 1), holds)
	}
	v, guard := cond, types.GuardPattern{Kind: types.GuardTruthy}
	if nodeRules[rule] == rBuiltin {
		var args []N
		for i := 1; i < u.Children(0); i++ {
			if c := u.Child(0, i); c.Readings() > 0 {
				args = append(args, w.items(c)...)
			}
		}
		switch strings.TrimPrefix(w.text(u.Child(0, 0)), "CORE::") {
		case "defined":
			guard.Kind = types.GuardDefined
		case "ref":
			guard.Kind = types.GuardRef
		default:
			return ""
		}
		if len(args) != 1 {
			return ""
		}
		v = args[0]
	}
	sigil, name, ok := w.variable(v)
	if !ok || sigil != "$" {
		return ""
	}
	t := w.lookupVar(sigil, name)
	narrow := types.NarrowByGuard
	if !holds {
		narrow = types.NegateGuard
	}
	if narrowed, ok := narrow(t, guard); ok && w.st.UpdateType(sigil+name, narrowed) {
		return sigil + name
	}
	return ""
}

// under runs walk where cond holds, or fails, as narrowBy says, and records what the variable it narrows holds there:
// the walk puts the variable back where the branches meet, and a reader of the table still finds what it was inside.
func (w *nodeWalk[N]) under(cond N, holds bool, walk func()) {
	name := w.narrowBy(cond, holds)
	walk()
	w.st.Shadow(name)
}
