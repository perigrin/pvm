// ABOUTME: AnalyzeNode's statement, scope and flow rules: blocks, if and unless, loops and statement modifiers.
// ABOUTME: A branch is an arm of alternatives, walked under what its condition proves, and joined where the branches meet.

package infer

import (
	"cmp"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/types"
)

// statement types reading r of n, a statement or a rule nodeUnported lists. A statement is typed Any, and a rule
// nodeUnported lists is left untyped.
func (w *nodeWalk[N]) statement(kind nodeRule, n N, r int) types.Type {
	if n.Children(r) > 0 && n.Child(r, 0).Symbol() == "LABEL" {
		w.label = w.text(n.Child(r, 0))
		defer func() { w.label = "" }()
	}
	switch kind {
	case rUnported:
		w.children(n, r)
		return types.Unknown
	case rBlock:
		// A package statement in the block, the strict pragma, the warnings and the feature a use in it sets, and the
		// groups a match in it sets, are in force to its end.
		pkg, strict, match, off, bitwise, dead := w.pkg, w.strict, w.match, w.warningsOff, w.bitwise, w.dead
		around := w.deferred
		w.deferred = nil
		w.st.EnterScope("block")
		w.children(n, r)
		w.st.ExitScope()
		for _, d := range w.deferred { // each runs here
			w.writes(d, func(t N) { w.openVars(t) })
			w.openCall(d.Span().End)
		}
		w.deferred = around
		w.blocks[n.Span().Start] = n.Span().End
		w.pkg, w.strict, w.match, w.warningsOff, w.bitwise, w.dead = pkg, strict, match, off, bitwise, dead
	case rIf:
		w.st.EnterScope("if")
		cond, then, els := n.Child(r, 3), n.Child(r, 5), n.Child(r, 6)
		w.walk(cond)
		w.ifChain(cond, n.Child(r, 0).Symbol() == "KW_IF", then, els)
		w.st.ExitScope()
	case rWhile:
		w.st.EnterScope("loop")
		cond := n.Child(r, 3)
		w.walk(cond)
		var body []N
		for i := 5; i < n.Children(r); i++ {
			body = append(body, n.Child(r, i))
		}
		positive := n.Child(r, 0).Symbol() == "KW_WHILE"
		defer w.enterLoop(w.runs(cond, positive), body...)()
		w.loopBody(cond, positive, func() { w.loopBlocks(body) })
		w.st.ExitScope()
	case rFor:
		w.forLoop(n, r)
	case rModifier:
		w.modifier(n, r)
	default:
		if n.Symbol() == "bare_statement_block" { // a loop that runs once
			defer w.enterLoop(once)()
			w.loopBlocks([]N{n.Child(r, 0), n.Child(r, 1)})
			break
		}
		if n.Symbol() == "bare_statement_defer" {
			w.code(n, func() { w.children(n, r) })
			w.deferred = append(w.deferred, n)
			break
		}
		if n.Symbol() == "bare_statement_try_catch" {
			w.tryCatch(n, r)
			break
		}
		w.children(n, r)
		// What follows a statement that always exits never runs, so what it does is undone where the scope ends. A
		// reading weighed against others is walked in frames of its own, which that would cross.
		if n.Symbol() == "fullstmt" && len(w.weighing) == 0 {
			if x, ok := w.expression(n); ok && w.exits(x) {
				w.st.Unreached()
			}
		}
	}
	return types.Any
}

// ifChain walks the branches of an if or unless whose condition cond holds where positive says: then where it does,
// and els, an else or an elsif chain, where it does not. What a branch leaves a variable joins what the others leave
// it, and what it held before where no else makes the branches exhaustive. A then branch that always exits, with no
// else, leaves what follows knowing the condition went the other way.
func (w *nodeWalk[N]) ifChain(cond N, positive bool, then, els N) {
	var left map[string]types.Type
	arms := []func() bool{func() bool {
		left = w.tested(cond, positive, then)
		return w.exits(then)
	}}
	exhaustive := false
	switch ruleText(els.Rule(0)) {
	case "else ::= KW_ELSE mblock":
		exhaustive = true
		arms = append(arms, func() bool {
			b := els.Child(0, 1)
			w.under(cond, !positive, b, func() { w.walk(b) })
			return w.exits(b)
		})
	case "else ::= KW_ELSIF PERLY_PAREN_OPEN mexpr PERLY_PAREN_CLOSE mblock else":
		exhaustive = true
		arms = append(arms, func() bool {
			// Only a guard this failure proves to hold is carried on: a chain that tests one variable again, `if
			// (defined $x) {...} elsif (ref $x) {...}`, says there what the later test does.
			w.applyGuards(slices.DeleteFunc(w.guards(cond, !positive), func(g *guardResult) bool { return g.Negated }))
			next := els.Child(0, 2)
			w.walk(next)
			w.ifChain(next, true, els.Child(0, 4), els.Child(0, 5))
			return false
		})
	}
	w.alternatives(len(arms), exhaustive, func(i int) bool { return arms[i]() })
	if exhaustive {
		return
	}
	// Only one test's failure is carried past a branch that exits.
	if g := w.guard(cond, true); !w.exits(then) || g != nil && g.Compound == nil {
		w.past(cond, positive, then, left)
	}
}

// forLoop walks a for or foreach. Its body, and a C-style loop's step, may run no times, so what they leave a
// variable joins what it held before. A foreach's variable is each element of its list in turn.
func (w *nodeWalk[N]) forLoop(n N, r int) {
	w.st.EnterScope("loop")
	var body, vars []N
	var list N
	hasList := false
	loopVar := ""
	cstyle, kind := n.Children(r) > 1 && n.Child(r, 1).Symbol() == "PERLY_PAREN_OPEN" && n.Children(r) == 11, maybe
	if cstyle {
		kind = w.runs(n.Child(r, 5), true)
	}
	for i := range n.Children(r) {
		c := n.Child(r, i)
		switch c.Symbol() {
		case "mblock", "cont":
			body = append(body, c)
			continue
		case "mexpr":
			list, hasList = c, true
		case "my_scalar", "my_var", "my_list_of_itervars":
			vars = append(vars, c)
			continue
		default:
			if _, _, ok := w.variable(c); ok && !cstyle {
				vars = append(vars, c)
				continue
			}
		}
		if cstyle && i == 8 {
			body = append([]N{c}, body...)
			continue
		}
		w.walk(c)
	}
	elem := types.Unknown
	if hasList && !cstyle {
		elem = w.elemType(list)
	}
	// The loop's variables are declared once its list is walked, which reads one of the same name around the loop: perl
	// 5.42.0 dies "Can't bless non-reference value" on `my $x; for my $x (bless $x, 'F') {}`.
	for _, v := range vars {
		if v.Symbol() == "scalar" {
			// perl localises a foreach's variable even when the loop does not declare it, so what the loop
			// gives it lives in the loop's scope and the variable outside is untouched.
			sigil, name, _ := w.variable(v)
			w.st.Define(Symbol{Name: sigil + name, Type: sigilTypes[sigil], Kind: SymVariable})
		} else {
			w.declareLoopVars(v)
		}
		if sigil, name, ok := w.variable(v); ok && sigil == "$" {
			loopVar = "$" + name
		}
		w.walk(v)
	}
	if hasList && !cstyle {
		if sigil, _, ok := w.variable(list); ok && sigil == "$" && loopVar == "" {
			// `foreach ($n)` runs once, with $_ another name of $n.
			loopVar = "$_"
			w.st.Define(Symbol{Name: loopVar, Type: types.Scalar, Kind: SymVariable})
		}
		if elem != types.Unknown && loopVar != "" {
			w.st.UpdateType(loopVar, oneElement(elem))
		}
	}
	defer w.enterLoop(kind, body...)()
	walk := func() { w.loopBlocks(body) }
	if cstyle {
		w.loopBody(n.Child(r, 5), true, walk)
	} else {
		w.repeated(nil, walk)
	}
	if hasList && !cstyle {
		w.noteLoopWrites(n, vars, body)
	}
	writes := hasList && !cstyle && w.writesAlias(n, cmp.Or(loopVar, "$_"), w.items(list)...)
	left, aliased := w.st.Lookup(loopVar)
	w.st.ExitScope()
	if writes {
		if _, _, one := w.variable(list); one && loopVar != "" {
			w.dropFacts(list) // aliasWritten says what the loop wrote
		} else {
			w.escape(w.items(list)...)
		}
	}
	if aliased && loopVar != "" {
		w.aliasWritten(list, left.Type)
	}
	if writes {
		w.openVars(w.items(list)...)
	}
}

// noteLoopWrites marks the foreach n in LoopVarWritten where body may write one of vars, or $_ where it has none.
func (w *nodeWalk[N]) noteLoopWrites(n N, vars, body []N) {
	var names []string
	for _, v := range vars {
		w.each(v, func(c N) {
			if sigil, name, ok := w.variable(c); ok {
				names = append(names, sigil+name)
			}
		})
	}
	if len(vars) == 0 {
		names = []string{"$_"}
	}
	for _, b := range body {
		written := w.writtenIn(b)
		wrote := slices.ContainsFunc(names, func(v string) bool { return written[v] })
		w.each(b, func(c N) {
			for r := range c.Readings() {
				wrote = wrote || len(vars) == 0 && nodeRules[ruleText(c.Rule(r))] == rPattern && w.rewrites(c) // `s///` alone
			}
			// a foreach over the variable, `for ($x) { s/1/2/ }`, may write it
			for r := range c.Readings() {
				var list N
				has := false
				switch kind := nodeRules[ruleText(c.Rule(r))]; {
				case kind == rModifier && c.Child(r, 1).Symbol() == "KW_FOR":
					list, has = c.Child(r, 2), true
				case kind == rFor:
					for i := range c.Children(r) {
						if c.Child(r, i).Symbol() == "mexpr" {
							list, has = c.Child(r, i), true // the C-style one has none
						}
					}
				}
				if !has {
					continue
				}
				w.each(list, func(v N) {
					sigil, name, ok := w.variable(v)
					wrote = wrote || ok && slices.Contains(names, sigil+name)
				})
			}
			// chomp writes each of its arguments, `\(@args = ($_))`, which writtenIn does not read
			name, args, ok := w.builtinCall(c)
			if ok && slices.ContainsFunc(w.core.builtin(name), func(s types.Signature) bool {
				return slices.ContainsFunc(s.Params, func(p types.Param) bool { return p.AliasEach })
			}) {
				wrote = wrote || len(args) == 0 && len(vars) == 0 || slices.ContainsFunc(args, func(a N) bool {
					sigil, v, ok := w.variable(a)
					return ok && slices.Contains(names, sigil+v)
				})
			}
		})
		if wrote {
			w.res.LoopVarWritten[n.ID()] = true
		}
	}
}

// declareLoopVars defines each scalar a foreach declares with `my`, or a catch.
func (w *nodeWalk[N]) declareLoopVars(n N) {
	if sigil, name, ok := w.variable(n); ok {
		sp := n.Span()
		w.st.Define(Symbol{Name: sigil + name, Type: sigilTypes[sigil], Kind: SymVariable,
			StartByte: uint32(sp.Start), EndByte: uint32(sp.End), decl: n.ID()})
		return
	}
	for r := range n.Readings() {
		for i := range n.Children(r) {
			if c := n.Child(r, i); c.Readings() > 0 {
				w.declareLoopVars(c)
			}
		}
	}
}

// modifier walks `X if C`, `X unless C`, `X while C`, `X until C`, `X for L` and `X when C`: C first, then X, which
// may not run, under what C proves where X does run. An X that always exits leaves what follows knowing C went the
// other way: after `return unless defined $x`, $x is defined. `do BLOCK while C` runs the block before C first, so C
// proves nothing there: perl 5.42.0 -w prints 6 for `my $x = 5; do { print $x + 1; $x = 3 } until defined $x`.
func (w *nodeWalk[N]) modifier(n N, r int) {
	x, kw, cond := n.Child(r, 0), n.Child(r, 1).Symbol(), n.Child(r, 2)
	w.walk(cond)
	if kw == "KW_FOR" {
		w.noteLoopWrites(n, nil, []N{x})
	}
	positive := kw != "KW_UNLESS" && kw != "KW_UNTIL"
	if kw != "KW_FOR" && kw != "KW_WHILE" && kw != "KW_UNTIL" {
		w.guarded(cond, positive, x)
		return
	}
	if _, rule := w.unwrap(x); rule == "termdo ::= KW_DO block" && kw != "KW_FOR" {
		defer w.enterLoop(noLoop, x)()
		w.walk(x) // the block runs at least once
		return
	}
	kind := maybe
	if kw != "KW_FOR" {
		kind = w.runs(cond, positive)
	}
	defer w.enterLoop(kind, x)()
	var narrow func() []string
	if kw != "KW_FOR" {
		narrow = func() []string { return w.narrowBy(cond, positive) }
	}
	w.repeated(narrow, func() { w.walk(x) })
	if kw == "KW_FOR" && w.writesAlias(x, "$_", w.items(cond)...) {
		w.escape(w.items(cond)...)
	}
}

// exits reports whether n always leaves the code around it: a statement of it is a return, or a call of a builtin or a
// sub a .tpm file declares to return nothing, as CORE.tpm does die and exit, and Carp.tpm croak. A node of several readings exits where every reading does,
// since exactly one of them is perl's.
func (w *nodeWalk[N]) exits(n N) bool {
	if n.Readings() == 0 {
		return false
	}
	for r := range n.Readings() {
		if !w.exitsReading(n, r) {
			return false
		}
	}
	return true
}

// neverReturns reports whether every one of sigs is declared to return nothing; false where there is none.
func neverReturns(sigs []types.Signature) bool {
	return len(sigs) > 0 && !slices.ContainsFunc(sigs, func(s types.Signature) bool { return s.Returns != types.None })
}

// exitsReading reports whether reading r of n always leaves the code around it, as exits says.
func (w *nodeWalk[N]) exitsReading(n N, r int) bool {
	rule := ruleText(n.Rule(r))
	switch {
	case rule == "stmtseq ::= stmtseq fullstmt":
		return w.exits(n.Child(r, 1)) || w.exits(n.Child(r, 0))
	case strings.HasPrefix(rule, "block ::=") || strings.HasPrefix(rule, "mblock ::="):
		return w.exits(n.Child(r, 2))
	case nodeRules[rule] == rBuiltin:
		name := strings.TrimPrefix(w.text(n.Child(r, 0)), "CORE::")
		if name == "return" {
			return true
		}
		return neverReturns(w.core.builtin(name))
	case nodeRules[rule] == rCall:
		name, _ := w.callParts(n, r)
		c, _ := w.callee(name, n.Span().Start)
		return neverReturns(c.sigs)
	}
	c, ok := w.only(n, r)
	return ok && w.exits(c)
}
