// ABOUTME: AnalyzeNode's expression rules: literals, variables, elements, operators, assignment and declarations.
// ABOUTME: Each matches the grammar's rules by nodeRules' kind and reads operators and builtins from CORE.tpm's tables.

package infer

import (
	"slices"
	"strings"

	"tamarou.com/pvm/internal/types"
)

// rule types reading r of n, whose rule is of the given kind.
func (w *nodeWalk[N]) rule(kind nodeRule, n N, r int) types.Type {
	if t, ok := w.callRule(kind, n, r); ok {
		if kind == rCall && w.exitsReading(n, r) {
			w.res.NoReturn[n.ID()] = true
		}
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
		if n.Readings() == 1 {
			// A list before the last comma sets its own items'. Setting them here too would visit each once a comma.
			if first := n.Child(r, 0); !w.isList(first) {
				w.ctx[first.ID()] = w.ctx[n.ID()]
			}
			if n.Children(r) == 3 {
				w.ctx[n.Child(r, 2).ID()] = w.ctx[n.ID()]
			}
		}
		w.children(n, r)
		return types.Unknown
	case rThing:
		w.nameToken(n, readlineName)
		return w.thing(w.text(n.Child(r, 0)))
	case rDo:
		w.children(n, r)
		if ruleText(n.Rule(r)) == "termdo ::= KW_DO block" {
			if rs := w.implicitReturn(n.Child(r, 1)); rs.known && rs.t != types.Unknown {
				w.lists[n.ID()] = rs.list
			}
		}
		if items, ok := w.parenthesized(n.Child(r, 1)); ok && len(items) > 0 {
			w.checkBuiltinArity("do", n, items) // `do($x, $x)`; a block is none, and `do()` is do of an empty list
		}
		return types.Unknown
	case rIncDec:
		w.children(n, r)
		target := n.Child(r, 0)
		if target.Symbol() == "PREINC" || target.Symbol() == "PREDEC" {
			op := target
			target = n.Child(r, 1)
			w.checkAliased(n, target, w.text(op), "prefix")
		} else {
			w.checkAliased(n, target, w.text(n.Child(r, 1)), "postfix")
		}
		w.changed(target, false)
		return types.Unknown
	case rWord, rGlob, rLoopex, rSlice:
		if kind == rLoopex {
			w.jumps = append(slices.Clip(w.jumps), w.jumpLabel(n, r))
		}
		// None of these is typed: a word is a name, qw's value is its context's, and the rest are not read.
		w.children(n, r)
		if kind == rLoopex {
			w.jump(w.text(n.Child(r, 0)), w.jumpLabel(n, r))
		}
		if ruleText(n.Rule(r)) == "term ::= BAREWORD" {
			w.checkBareword(n)
		}
		return types.Unknown
	case rVariable:
		sigil, name, ok := w.variable(n)
		if !ok {
			// `@$r` is the whole array and `%$r` the whole hash; `$$r` is not typed.
			w.children(n, r)
			return derefTypes[map[string]string{"ary": "@", "hsh": "%"}[n.Symbol()]]
		}
		if agg, ok := w.aggregate[n.ID()]; ok {
			w.checkGlobal(n, agg, name)
			w.nameVar(n, agg+name, w.lookupVar(agg, name))
		} else {
			w.checkGlobal(n, sigil, name)
			w.nameVar(n, sigil+name, types.Unknown)
			if sigil != "$" { // for a sub's return, read once its scope is closed
				w.lists[n.ID()] = listReturn{{t: w.ownElems(n), many: true}}
			}
			if t, ok := w.capture(name); ok && sigil == "$" {
				return t
			}
		}
		if sym, ok := w.st.Lookup(sigil + name); ok && sigil == "$" { // for a sub's return, read once its scope is closed
			w.undefAt[n.ID()] = sym.undefAt
			if w.onlyPossible(sym) {
				w.possibleUndef[n.ID()] = true
			}
		}
		return w.lookupVar(sigil, name)
	case rArylen:
		w.children(n, r)
		w.nameToken(n, arylenName)
		return types.Int
	case rCast:
		return w.cast(n, r)
	case rSubscript:
		return w.guardedElement(n, r, w.subscript(n, r))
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
		w.escapeElems(n.Child(r, 1)) // it may be written through later
		if sigil, _, ok := w.variable(n.Child(r, 1)); ok {
			if sigil == "$" && w.typeOf(n.Child(r, 1)) == types.Glob {
				return types.GlobRef
			}
			return refTypes[sigil]
		}
		if items, ok := w.parenthesized(n.Child(r, 1)); ok && len(items) == 1 {
			if _, _, ok := w.variable(items[0]); ok {
				// `\(@a)` is a reference to each element, and in scalar context to the last: perl 5.42.0's ref says
				// SCALAR of it, @a empty too.
				return types.ScalarRef
			}
		}
		switch u, rule := w.unwrap(n.Child(r, 1)); {
		case nodeRules[rule] == rGlob:
			return types.GlobRef
		case rule == "term ::= amper" && w.amperWritten(u.Child(0, 0)):
			return types.CodeRef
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
		t := w.builtin(n, r)
		if w.exitsReading(n, r) {
			w.res.NoReturn[n.ID()] = true
		}
		if slices.Contains(w.defined, w.text(n)) && t != types.Undef {
			t &^= types.Undef
		}
		return t
	case rPattern:
		w.children(n, r)
		w.opens(n, r)
		return w.pattern(n)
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

// constKey is a hash key written as a constant: a bare word, or a string literal that interpolates nothing. `{+FOO}`
// is no bare word but what FOO gives.
func (w *nodeWalk[N]) constKey(n N) (string, bool) {
	if n.Readings() == 0 {
		return "", false
	}
	u, rule := w.unwrap(n)
	if rule == "term ::= BAREWORD" {
		return w.text(u), u.Span() == n.Span()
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
	switch {
	case op == "//":
		w.alternatives(1, false, func(int) bool {
			w.under(l, false, r, func() { w.walk(r) })
			return false
		})
	case logical:
		if op == "&&" || op == "and" {
			w.never[n.ID()] = slices.ContainsFunc(w.guards(l, true), func(g *guardResult) bool {
				t, _ := g.narrow(w.guardedVar(g.VarName))
				return t == types.None
			})
		}
		w.guarded(l, !w.core.testsDefined(op), r)
	default:
		w.walk(r)
	}
	if _, rule := w.unwrap(r); (op == "=~" || op == "!~") && nodeRules[rule] != rPattern {
		w.match = "" // by a pattern this does not read
	}
	if op == "=~" && w.rewrites(r) {
		defer w.changed(l, true) // the operand is checked as it was before
	}
	if len(sigs) == 0 {
		return types.Unknown
	}
	form, known := w.bitForm(sigs, l, r)
	if known && len(form) < len(sigs) {
		w.numbers[n.ID()] = form[0].Returns == types.Int
	}
	sigs = form
	w.checkOperand(l, builtinArgType(sigs, 0), op, "left")
	w.checkOperand(r, builtinArgType(sigs, 1), op, "right")
	if !known {
		return types.Unknown
	}
	result := builtinReturns(sigs, types.UnknownCtx)
	if op == "<=>" {
		return spaceshipResult(w.typeOf(l), w.typeOf(r), result)
	}
	if op == "=~" {
		return w.matchResult(r, ctx, result)
	}
	if result == types.Any && logical {
		left := w.valueOf(l)
		if u, _ := w.unwrap(l); op != "&&" && op != "and" && left == types.Unknown {
			left = w.evals[u.ID()] // the undef of one that died is not what this gives
		}
		if left == types.Undef && w.core.testsDefined(op) {
			left = types.None
		} else if w.core.testsDefined(op) {
			left = lessUndef(left)
		}
		return either(left, w.valueOf(r))
	}
	return result
}

// prefix types a prefix operator from its CORE.tpm candidates, except that minus keeps a numeric operand's own type: -5
// is an Int and -5.5 a Num.
func (w *nodeWalk[N]) prefix(n N, r int) types.Type {
	op, operand := w.text(n.Child(r, 0)), n.Child(r, 1)
	t := w.walk(operand)
	sigs := w.core.operator(op, "prefix")
	if len(sigs) == 0 {
		return types.Unknown
	}
	if op == "-" && types.IsSubtype(t, types.Num) {
		return t
	}
	sigs, known := w.bitForm(sigs, operand)
	if !known {
		return types.Unknown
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
			w.under(cond, true, then, func() { w.walk(then) })
			return w.exits(then) // `$c ? do { $y = undef; die } : 0`
		}
		w.under(cond, false, els, func() { w.walk(els) })
		return w.exits(els)
	})
	return either(w.valueOf(then), w.valueOf(els))
}

// either is the type of an operator that gives one of two operands: none where one of them has none, since that one may
// be what it gives.
func either(a, b types.Type) types.Type {
	if a == types.Unknown || b == types.Unknown {
		return types.Unknown
	}
	return types.Join(a, b)
}

// declaredKeyword is whether reading r of n, a builtin's, is of a term keyword a module's declaration adds, which wins over
// any sub of its name and gives what no declaration says.
func (w *nodeWalk[N]) declaredKeyword(n N, r int) bool {
	return w.opts.Loaded.TermKeyword(n.Child(r, 0).Span().Start)
}

// builtin types a call of a builtin from CORE.tpm's candidates for its name, chosen by its arguments' types and
// shapes and the context it is in. A name CORE.tpm does not declare is a sub's, and the call rules type it. undef is
// typed here: it denotes the undefined value whatever it is given, and CORE.tpm declares no return for it.
func (w *nodeWalk[N]) builtin(n N, r int) types.Type {
	head := n.Child(r, 0)
	if head.Symbol() == "FUNC" && n.Children(r) == 1 {
		// A string that interpolates, or a command, is a FUNC of its own.
		w.opens(n, r)
		if t := w.thing(w.text(head)); t != types.Unknown || strings.HasPrefix(w.text(head), "qx") || strings.HasPrefix(w.text(head), "`") {
			return t
		}
	}
	if w.declaredKeyword(n, r) {
		w.children(n, r)
		w.opens(n, r)
		return types.Unknown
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
	if d, ok := w.overriding(name, n.Span().Start); ok {
		w.children(n, r)
		if d.PrototypeKnown {
			// The chart reads the sub's call as one, but for a word that parses as itself whatever sub there is (CORE.tpm's
			// `:strong`). perl 5.42.0 calls the sub for glob, do and require of those and the builtin for the others.
			// shortcut: which is not told apart, so nothing is said of either's; upgrade with a mark for the three.
			return types.Unknown
		}
		if !w.checkPrototype(name, n, args) {
			return types.Unknown
		}
		return w.called(name, n, args, false, false)
	}
	sigs := w.core.builtin(name)
	// A `$` slot leaves its argument's context unknown, so an aggregate there reaches checkArg as itself, a ternary's
	// arm too: perl 5.42.0 -w warns "length() used on @a" on `length(1 ? @a : "x")`. A slurpy slot is list context.
	base, match := strings.TrimPrefix(name, "CORE::"), w.match
	takesBlock, lists := w.core.blockFirst(base)
	first := 0
	children := func() { w.children(n, r) }
	if _, block := w.blockArg(n); block && takesBlock {
		first = 1 // the block fills the first slot
		children = func() {
			for i := range n.Children(r) {
				walk := func() { w.walk(n.Child(r, i)) }
				if i == 1 {
					w.repeated(nil, walk) // the list may be empty
				} else {
					walk()
				}
			}
		}
	} else if lists {
		children = func() { w.repeated(nil, func() { w.children(n, r) }) } // `map EXPR, LIST`
	}
	for i, a := range args {
		if slotContext(sigs, first+i) == types.ListCtx {
			w.ctx[a.ID()] = types.ListCtx
		}
	}
	if base == "eval" || base == "sort" {
		// A return in an eval or sort block returns from the block, not the sub around it: perl 5.42.0 -w is
		// silent on `sub f { my $x = eval { return undef }; return 1 } f() + 1`. A map or grep block's returns
		// from the sub.
		saved := w.returns
		w.returns = nil
		if c := n.Child(r, n.Children(r)-1); base == "eval" && c.Symbol() == "block" {
			w.returns = &subReturns{known: true}
			w.evalBlock(n, func() { w.children(n, r) })
			if last, ok := w.lastExpr(c); ok && w.returns.known && w.returns.t == types.Unknown {
				w.evals[n.ID()] = oneValue(w.typeOf(last))
			}
		} else {
			children()
		}
		w.returns = saved
	} else if _, topic := w.st.Lookup("$_"); topic && lists {
		// $_ is each element here, whatever a loop around the call made it.
		w.st.EnterScope(base)
		w.st.Define(Symbol{Name: "$_", Type: types.Scalar, Kind: SymVariable})
		children()
		w.st.ExitScope()
	} else {
		children()
	}
	for i := range n.Children(r) {
		if c := n.Child(r, i); base == "sort" && c.Symbol() == "indirob" && w.text(c) != "" && wordStart(w.text(c)[0]) {
			w.nameSub(c, w.text(c), c.Span().Start)
		}
	}
	if base == "split" {
		w.match = match // split's pattern sets no groups
	}
	w.opens(n, r)
	if w.writesAlias(n, "$_", args...) { // a map or grep block writes the list's values through it
		w.escape(args...)
	}
	for i, a := range args {
		if aliasedSlot(sigs, first+i) {
			w.dropFacts(a)
		}
	}
	guessed := n.Readings() == 1 && w.handleGuessed(n, r) // readings weighs several
	if !guessed && !w.checkBuiltinArity(name, n, args) {
		return types.Unknown
	}
	if base == "return" {
		w.returned(n, args)
	}
	if base == "wantarray" && w.returns != nil {
		w.returns.wantarray = true
	}
	if base == "undef" {
		w.escapeElems(args...)
		for _, a := range args {
			if sigil, name, ok := w.variable(a); ok {
				w.st.endTurn(sigil + name)
			}
		}
		return types.Undef
	}
	if len(sigs) == 0 {
		return types.Unknown
	}
	if base != "return" && !guessed {
		w.checkBuiltin(name, n.Span().Start, sigs, first, args)
	}
	if added := w.core.fills(base); added > 0 && len(args) > added {
		if sigil, v, ok := w.variable(args[0]); ok && sigil == "@" {
			w.addElements("@"+v, w.join(args[added:]))
		}
	}
	if lists {
		return types.Unknown // what either gives is not typed; elemType types what it gives an array
	}
	switch base {
	case "pop", "shift":
		if len(args) == 1 {
			if sigil, v, ok := w.variable(args[0]); ok && sigil == "@" && w.elemOf("@"+v) != types.Unknown {
				return w.element("@" + v)
			}
		}
	case "eval":
		if c := n.Child(r, n.Children(r)-1); c.Symbol() == "block" {
			return types.Unknown // its value, or undef where it dies
		}
	case "sprintf":
		if len(args) > 0 {
			if format, ok := w.literalContent(args[0]); ok {
				if t, ok := numericFormatType(format); ok {
					return t
				}
			}
		}
	}
	arg0 := types.Unknown
	if len(args) == 1 {
		arg0 = w.typeOf(args[0])
	}
	if t, ok := argDirectedReturn(base, len(args), arg0); ok {
		return t
	}
	argTypes := make([]types.Type, len(args))
	shapes := ""
	for i, a := range args {
		argTypes[i] = w.typeOf(a)
		if _, rule := w.unwrap(a); nodeRules[rule] == rSlice {
			shapes += "@" // `delete @h{"a", "b"}` gives a list
		} else {
			shapes += w.shape(a)
		}
	}
	return shapedCallReturns(sigs, argTypes, shapes, w.ctx[n.ID()])
}

// assign types an assignment and narrows the variable it writes to what it is given. Parentheses on the left make it
// a list assignment, as perl reads it: the right is in list context, and a scalar declared first in the list takes
// the first element, so `my ($x) = @a` is an element of @a where `my $x = @a` is its count. As a scalar a list
// assignment is the count of its right side, whatever that holds, and in a list the variables on its left: perl 5.42.0
// prints 2 for `my $n = (my ($y) = (undef)); print $n + 1`.
func (w *nodeWalk[N]) assign(n N, r int) types.Type {
	l, op, rt := n.Child(r, 0), w.text(n.Child(r, 1)), n.Child(r, 2)
	target, lrule := w.unwrap(l)
	declared := strings.HasPrefix(lrule, "myattrterm ::= KW_MY")
	inner := l
	if declared {
		inner = target.Child(0, 1)
	}
	items, listAssign := w.parenthesized(inner)
	if listAssign && len(items) > 0 && (op != "=" || len(items) == 1 && strings.HasSuffix(lrule, " attrlist")) {
		// perl 5.42.0 gives $e the count of @n in `my ($e) :shared = @n` and in `my ($d, $e) ||= @n`, which leaves $d.
		last := items[len(items)-1]
		if sigil, _, ok := w.variable(last); ok && sigil == "$" {
			inner, listAssign = last, false
		}
	}
	sigil, name, single := w.variable(inner)
	switch {
	case listAssign || single && sigil != "$":
		w.ctx[rt.ID()] = types.ListCtx
	case single || strings.HasPrefix(lrule, "subscripted ::="):
		w.ctx[rt.ID()] = types.ScalarCtx
	}
	t := w.walk(rt)
	w.walk(l)
	w.dropFacts(l)
	w.opens(n, r)
	if !w.checkAliased(n, l, op, "infix") {
		return types.Unknown
	}
	if listAssign {
		var got *guardResult
		if len(items) > 0 && !(declared && w.bindsCaptures(items, rt)) {
			got = w.assignItems(items, rt, t)
		}
		if op != "=" {
			return t
		}
		w.ranThrough[n.ID()] = got
		w.lists[n.ID()] = w.held(items)
		return types.Int
	}
	if single && sigil == "$" && op == "=" {
		// `my $x = (1, 2)` is the last, as perl's comma operator gives it.
		if last, ok := w.parenthesized(rt); ok && len(last) > 1 {
			rt = last[len(last)-1]
			t = w.valueOf(rt)
		}
	}
	if !single {
		if op != "=" {
			t = w.compound(op, l, rt, w.typeOf(l), t)
		}
		value := t
		if op == "=" {
			value = w.valueOf(rt)
		}
		w.writeElement(l, value)
		if op == "=" && w.assignsList(l) {
			w.lists[n.ID()] = listReturn{{t: oneValue(t), many: w.flattens(l)}}
			return types.Int
		}
		return t
	}
	full := sigil + name
	if op == "=" {
		w.forgetElements(full)
		if t == types.Unknown {
			w.st.UpdateType(full, sigilTypes[sigil])
		}
	}
	number := op == "=" && w.madeNumber(rt)
	if op != "=" {
		t = w.compound(op, l, rt, w.lookupVar(sigil, name), t)
		// `||=`, which CORE.tpm says gives a Scalar, may leave what the variable held.
		number = numberType(t) && builtinReturns(w.core.operator(op, "infix"), types.UnknownCtx) != types.Scalar
		if t == types.Unknown {
			w.st.UpdateType(full, sigilTypes[sigil])
		}
	}
	was, _ := w.st.Lookup(full)
	t = w.narrow(sigil, name, rt, t)
	w.st.update(full, func(s *Symbol) {
		s.number = number && sigil == "$"
		s.carried = s.carried || was.carried && op != "=" // `$x ||= 5` may keep it
	})
	return t
}

// compound is what the compound assignment op leaves in the target l, which held old, given rt of type t.
func (w *nodeWalk[N]) compound(op string, l, rt N, old, t types.Type) types.Type {
	sigs, known := w.bitForm(w.core.operator(op, "infix"), l, rt)
	if !known {
		return types.Unknown
	}
	return compoundOf(op, old, t, sigs)
}

// assignsList is whether l, the left of an assignment and no variable or `my`, makes it a list assignment: a slice, a
// whole aggregate behind a reference, or `local` of a list.
func (w *nodeWalk[N]) assignsList(l N) bool {
	u, rule := w.unwrap(l)
	switch nodeRules[rule] {
	case rLocal:
		sigil, _, ok := w.variable(u.Child(0, 1))
		return ok && sigil != "$" || w.isParens(u.Child(0, 1)) || w.assignsList(u.Child(0, 1))
	case rSlice, rCast, rVariable:
		return w.flattens(l)
	}
	return false
}

// held is the list items, the left of a list assignment, are once it is done: what each variable now holds.
func (w *nodeWalk[N]) held(items []N) listReturn {
	var l listReturn
	for _, item := range items {
		it := listItem{many: w.flattens(item)}
		if sigil, name, ok := w.variable(item); ok && sigil != "$" {
			it.t = w.ownElems(item)
		} else if sym, found := w.st.Lookup("$" + name); ok && found {
			it.t, it.undef = sym.Type, sym.undefAt
		}
		l = append(l, it)
	}
	return l
}

// itemType is n's type as an item of a list, where a list assignment is not the count it is as a scalar.
func (w *nodeWalk[N]) itemType(n N) types.Type {
	if _, _, ok := w.assignment(n); ok {
		u, _ := w.unwrap(n)
		if l, ok := w.lists[u.ID()]; ok {
			return l.elem()
		}
	}
	if items, ok := w.parenthesized(n); ok && len(items) == 1 {
		return w.itemType(items[0])
	}
	return w.typeOf(n)
}

// assignItems gives each variable of the list items the item of rt, typed t, at its place, and an array or a hash the
// rest. What each is given is read before any changes, as `($x, $y) = ($y, $x)` does. It returns what the assignment
// says where it is true, so rt gave something: a scalar's undef is not that of a list with nothing in it.
func (w *nodeWalk[N]) assignItems(items []N, rt N, t types.Type) (got *guardResult) {
	if sigil, name, ok := w.variable(items[0]); ok && sigil != "$" { // it takes the whole
		w.forgetElements(sigil + name)
		w.st.UpdateType(sigil+name, sigilTypes[sigil])
		w.narrow(sigil, name, rt, t)
		return nil
	}
	type value struct {
		full, class string
		init        N // the expression that gives it, where one does
		alone       bool
		t, elem     types.Type
		possible    bool
		undefAt     int
	}
	l := w.inList(rt)
	var values []value
	placed := true // whether the place of each item so far is known
	for k, item := range items {
		sigil, name, ok := w.variable(item)
		v := value{full: sigil + name, t: sigilTypes[sigil]}
		switch {
		case !ok || v.t == types.Unknown || !placed:
		case sigil == "$":
			it := l.at(k)
			v.t, v.possible, v.undefAt = it.t, it.possible(), it.undef
			if it.undef == unplaced {
				v.undefAt = 1 + rt.Span().Start
			}
			if v.init, v.alone = w.source(rt, k); v.alone {
				if own := w.typeOf(v.init); own != types.Unknown && own&aggregateBits == 0 {
					v.t = own
				}
				u, _ := w.unwrap(v.init)
				v.class, v.possible, v.undefAt = w.class[u.ID()], w.markedPossibleUndef(v.init), w.undefGiven(v.init, v.t)
			} else if some := l.notEmpty().at(k).t; some != v.t {
				got = compound("&&", got, &guardResult{VarName: v.full, Type: some})
			}
		default:
			v.elem = l.from(k).elem()
		}
		if placed = placed && (ok && sigil == "$" || !ok && !w.flattens(item) || w.text(item) == "undef"); v.t != types.Unknown {
			values = append(values, v)
		}
	}
	for _, v := range values {
		w.forgetElements(v.full)
		w.st.UpdateType(v.full, v.t)
		if v.elem != types.Unknown && v.full[0] == '@' {
			w.st.UpdateElemType(v.full, v.elem)
		}
		if v.full[0] == '$' {
			if v.alone {
				w.recordElemType("$", v.full[1:], v.init)
			}
			w.st.UpdateClassType(v.full, v.class)
			w.st.UpdatePossibleUndef(v.full, v.possible)
			w.st.update(v.full, func(s *Symbol) { s.undefAt = v.undefAt })
		}
	}
	return got
}

// source is the expression in the list n that alone gives the item at place k; false where what gives it is a call whose
// list is known, or an item before it may be any number of values.
func (w *nodeWalk[N]) source(n N, k int) (N, bool) {
	flat := []N{n}
	for i := 0; i < len(flat); {
		if items, ok := w.parenthesized(flat[i]); ok {
			flat = slices.Concat(flat[:i], items, flat[i+1:])
			continue
		}
		if i == k {
			u, rule := w.unwrap(flat[i])
			_, listed := w.lists[u.ID()]
			return flat[i], !listed && nodeRules[rule] != rTernary
		}
		if w.flattens(flat[i]) {
			break
		}
		i++
	}
	return n, false
}

// narrow sets the variable sigil+name, just assigned init's value of type t, to the type it now holds: a scalar given
// an aggregate holds its count, and an array or a hash is never anything else whatever fills
// it.
func (w *nodeWalk[N]) narrow(sigil, name string, init N, t types.Type) types.Type {
	full := sigil + name
	if sigil == "$" && (t == types.Array || t == types.Hash || t == types.List) {
		if narrowed, ok := types.NarrowByContext(t, types.ScalarCtx); ok {
			t = narrowed
		}
	} else if sigil == "$" {
		t = scalarOf(t)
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
		possible, at := w.markedPossibleUndef(init), 0
		if !possible && t&types.Undef != 0 {
			at = w.undefSource(init)
		}
		w.st.UpdatePossibleUndef(full, possible)
		w.st.update(full, func(s *Symbol) { s.undefAt = at })
	}
	return t
}
