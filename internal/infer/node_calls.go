// ABOUTME: AnalyzeNode's call, sub, package and method rules: what a name means where it is called, as perl compiles it.
// ABOUTME: A call is typed from a lexical sub, an import the loader declares, a sub of this file, or the project index.

package infer

import (
	"cmp"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/types"
)

// subReturns is what the returns of the sub being walked give: the join of their values, whether every one is known,
// and whether one gives an undef that is not only possible: `return undef` and a bare `return` do, and the value of a
// call of a sub a .tpm file declares Str|Undef does not, returned as it is or from a variable or a ternary.
type subReturns struct {
	t     types.Type
	known bool
	// undef is 1 + the byte where the first such undef is given, 0 where none is, and start that of a return.
	undef, start int
	// wantarray is whether the sub asks for its context, so which of its returns a list takes is not told apart.
	wantarray bool
	list      listReturn
}

// listReturn is what an expression, or a sub's returns, give a list: its items in order, none for `()` and a bare
// `return`. It does not say what the same expression gives one value, since perl runs a sub's return in the context of
// the call: on perl 5.42.0 `sub g { return } sub f { return (1, g()) }` makes `my $x = f()` undef and `my @l = f()` (1),
// and `return (1, @a)` makes `my $x = f()` the count of @a.
type listReturn []listItem

const unplaced = -1

// listItem is one item of a list, of type t, Unknown where that is not known: one value, or any number of them.
type listItem struct {
	t    types.Type
	many bool
	// undef is subReturns's of it, and short 1 + the byte where a list joined that ends before it is given, 0 for none.
	// Either is unplaced where the undef is certain, or the list may end, at a place that cannot be named.
	undef, short int
	// gap is whether one of the lists that end before the item has other items: one that has something may miss it.
	gap bool
}

// possible is whether the item's undef is only possible. A Scalar says that the value is not known, not that.
func (it listItem) possible() bool {
	return it.t&types.Undef != 0 && it.undef == 0 && !types.IsSubtype(types.Scalar, it.t)
}

// join is what two lists, of which perl takes one, give together, place by place. They are given at the bytes before
// atA and atB, 0 where that is not known.
func (a listReturn) join(b listReturn, atA, atB int) listReturn {
	if len(a) < len(b) {
		a, b, atB = b, a, atA
	}
	out := slices.Clone(a)
	for i := range out {
		if i >= len(b) {
			out[i].short, out[i].gap = cmp.Or(out[i].short, atB, unplaced), out[i].gap || len(b) > 0
			continue
		}
		x, y := a[i], b[i]
		out[i] = listItem{t: joinKnown(x.t, y.t), many: x.many || y.many, undef: cmp.Or(x.undef, y.undef), short: cmp.Or(x.short, y.short), gap: x.gap || y.gap}
	}
	return out
}

// joinKnown is what a value typed a or b is: where one of the two is not known it may be anything, a Scalar.
func joinKnown(a, b types.Type) types.Type {
	if (a == types.Unknown) != (b == types.Unknown) {
		return types.Join(types.Join(a, b), types.Scalar)
	}
	return types.Join(a, b)
}

// elem is what each item of the list may be, Unknown where that of none is known.
func (l listReturn) elem() types.Type {
	t := types.Unknown
	for i, it := range l {
		if i == 0 {
			t = it.t
		}
		t = joinKnown(t, it.t)
	}
	return t
}

// at is the item at place k: undef past the end, and a Scalar behind an item that may be any number of values, or where
// one of those may be a reference or not, since which of them it is depends on their count.
func (l listReturn) at(k int) listItem {
	for i, it := range l {
		switch {
		case it.many:
			t := elementValue(it.t)
			if i < len(l)-1 || t&types.Ref != 0 && t&^types.Ref != 0 {
				t = types.Scalar
			}
			return listItem{t: t}
		case i == k:
			if it.t == types.Unknown {
				it.t = types.Scalar
			}
			if it.short != 0 {
				it.t |= types.Undef
				it.undef = cmp.Or(it.undef, max(it.short, 0))
			}
			return it
		}
	}
	return listItem{t: types.Undef, undef: unplaced}
}

// undef is the undef of the first item that has one.
func (l listReturn) undef() int {
	for _, it := range l {
		if it.undef != 0 {
			return it.undef
		}
	}
	return 0
}

// notEmpty is the list where it is known to have an item: only one that has others may miss one.
func (l listReturn) notEmpty() listReturn {
	out := slices.Clone(l)
	for i := range out {
		if !out[i].gap {
			out[i].short = 0
		}
	}
	return out
}

// possible is the list with each undef in it only possible.
func (l listReturn) possible() listReturn {
	out := slices.Clone(l)
	for i := range out {
		out[i].undef, out[i].short = 0, min(out[i].short, -out[i].short)
	}
	return out
}

// from is what is left of the list from place k on, for the array that takes it.
func (l listReturn) from(k int) listReturn {
	for i, it := range l {
		if i == k || it.many {
			return l[i:]
		}
	}
	return nil
}

// join is what two returns, or the returns of two paths, give together. One known to be of no type is no return.
func (a subReturns) join(b subReturns) subReturns {
	wantarray := a.wantarray || b.wantarray
	switch {
	case a.known && a.t == types.Unknown:
		a = b
	case !b.known || b.t != types.Unknown:
		a = subReturns{t: types.Join(a.t, b.t), known: a.known && b.known, undef: cmp.Or(a.undef, b.undef), start: cmp.Or(a.start, b.start),
			list: a.list.join(b.list, a.start, b.start)}
	}
	a.wantarray = wantarray
	return a
}

// callRule types reading r of n where its kind is one of the call, sub, package and use rules, and reports whether it
// was.
func (w *nodeWalk[N]) callRule(kind nodeRule, n N, r int) (types.Type, bool) {
	switch kind {
	case rCall:
		return w.call(n, r), true
	case rMethod:
		return w.method(n, r), true
	case rSub:
		w.subDecl(n, r)
		if w.text(n.Child(r, 0)) == "BEGIN" {
			w.importBitwise(n.Span().End)
		}
		return types.Any, true
	case rSigVar:
		w.children(n, r)
		w.declareSigVar(n, r)
		return types.Unknown, true
	case rPackage:
		w.packageStmt(n, r)
		return types.Any, true
	case rField:
		// The walk meets the field's own name as a child, so it is declared first, and is no undeclared global. perl
		// 5.42.0 has it in force only after the initialiser and refuses `field $x = $x` under strict vars, which is
		// not found here.
		w.declare(n.Child(r, 1))
		w.children(n, r)
		return types.Any, true
	case rUse:
		// What a use brings is the loader's, read before the parse; its list is not run here. The strict pragma
		// it sets is read here, since strict decides no reading of the parse. The CST has the list, so it is walked for
		// its readings, and what the walk reports of it is dropped, as is all it does but declare a sub.
		w.useStrict(n, r)
		returns := w.returns
		w.returns = nil
		w.weighing = append(w.weighing, &readingFrame{seen: map[Diagnostic]bool{}})
		w.st.PushFrame()
		w.children(n, r)
		w.st.UndoFrameButSubs()
		w.weighing = w.weighing[:len(w.weighing)-1]
		w.returns = returns
		return types.Any, true
	}
	return types.Unknown, false
}

// code walks f, over body, as code that runs when it is called, not where it is written: a sub's body or a block a
// call takes, in a scope and a frame of its own, with returns of its own and the package in force where it is
// written. Its own variables keep the types it gives them. It reads a variable from around it as widenWritten says,
// and what it does to one is not kept, except that one it writes is widened after it. It is what f's returns give.
func (w *nodeWalk[N]) code(body N, f func()) subReturns {
	saved, pkg, strict, match, off, bitwise, elems, left := w.returns, w.pkg, w.strict, w.match, w.warningsOff, w.bitwise, w.elems, w.left
	defer func(was []string) { w.jumps = was }(w.jumps)
	defer func(was []string) { w.defined = was }(w.defined)
	defer func(was bool) { w.dead = was }(w.dead)
	w.elems, w.left, w.defined, w.dead = nil, nil, nil, false // the elements may be written, and the loops and evals over, when it is called
	w.returns, w.match = &subReturns{known: true}, ""
	w.st.PushFrame()
	w.st.EnterScope("sub")
	scope := w.st.current
	widened := w.widenWritten(body)
	f()
	w.st.ExitScope()
	w.st.UndoFrameIn(scope)
	w.blocks[body.Span().Start] = body.Span().End
	rs := *w.returns
	w.returns, w.pkg, w.strict, w.match, w.warningsOff, w.bitwise, w.elems, w.left = saved, pkg, strict, match, off, bitwise, elems, left
	for name := range w.writtenIn(body) {
		w.forgetElements(name)
	}
	// After the code a variable it writes holds what it held or what the code wrote, as it has run or not: perl
	// 5.42.0 -w prints 6 for `my $p = undef; sub w { $p = 5 } w(); print $p + 1`.
	// shortcut: flow-insensitive; reading the writes of the subs a call reaches would keep the
	// narrowed type where no call does.
	writes := w.assignedNames(body)
	for name, t := range widened {
		if writes[name] {
			w.st.UpdateType(name, t)
		}
	}
	return rs
}

// widenWritten shadows, in the scope just entered, each variable body
// reads from around it that an assignment anywhere in the file writes, at its sigil's type, since the code reads it
// at whatever value it holds when called; and returns those it shadowed. A variable nothing but its declaration
// assigns keeps its type: perl 5.42.0 -w warns on `my $p = undef; sub r { $p eq 'n' } r()`.
//
// shortcut: assignments are matched by name, not by the variable they resolve to, so a
// same-named variable elsewhere widens this one too; that only ever silences.
func (w *nodeWalk[N]) widenWritten(body N) map[string]types.Type {
	widened := map[string]types.Type{}
	w.each(body, func(n N) {
		sigil, name, ok := w.variable(n)
		if !ok {
			return
		}
		full := sigil + name
		typ, named := sigilTypes[sigil]
		if _, done := widened[full]; !named || done || !w.assigned[full] {
			return
		}
		if sym, ok := w.st.Lookup(full); ok && sym.Type != typ {
			sym.Type = typ
			w.st.Define(sym)
			widened[full] = typ
		}
	})
	return widened
}

// assignedNames is each variable an assignment in n writes, by name, and each
// variable an `our` in n declares. A `my` or `state` declaration's initialiser is not an assignment.
func (w *nodeWalk[N]) assignedNames(n N) map[string]bool {
	names := map[string]bool{}
	add := func(t N) {
		vars := []N{t}
		if items, ok := w.parenthesized(t); ok {
			vars = items
		}
		for _, v := range vars {
			if sigil, name, ok := w.variable(v); ok {
				names[sigil+name] = true
			}
		}
	}
	w.each(n, func(c N) {
		for r := range c.Readings() {
			rule := ruleText(c.Rule(r))
			switch {
			case rule == "termbinop ::= term ASSIGNOP term":
				if l, lrule := w.unwrap(c.Child(r, 0)); !strings.HasPrefix(lrule, "myattrterm ::= KW_MY") {
					add(l)
				}
			case rule == "myattrterm ::= KW_MY myterm" || rule == "myattrterm ::= KW_MY myterm attrlist":
				if w.text(c.Child(r, 0)) == "our" {
					add(c.Child(r, 1))
				}
			}
		}
	})
	return names
}

// each calls f on n and every node under it, through every reading, each once. The children of one reading share no
// byte, so only a node of several readings leads to one twice, or an empty node's place, and those alone are noted.
func (w *nodeWalk[N]) each(n N, f func(N)) {
	seen := map[cst.ID]bool{}
	var visit func(n N, shared bool)
	visit = func(n N, shared bool) {
		if sp := n.Span(); shared || sp.Start == sp.End {
			id := n.ID()
			if seen[id] {
				return
			}
			seen[id] = true
		}
		f(n)
		k := n.Readings()
		for r := range k {
			for i := range n.Children(r) {
				visit(n.Child(r, i), shared || k > 1)
			}
		}
	}
	visit(n, false)
}

// returned records n, a return of the sub being walked whose arguments are args: its value is the last of them, as perl
// gives a list in scalar context, and undef where there is none. `sub r { return ("a", 2) }` makes `my $v = r()` 2 on
// perl 5.42.0.
func (w *nodeWalk[N]) returned(n N, args []N) {
	if w.returns == nil {
		return
	}
	rs := subReturns{t: types.Undef, known: true, undef: 1 + n.Span().Start, start: 1 + n.Span().Start}
	if len(args) > 0 {
		rs = w.lastValue(args[len(args)-1])
		rs.list = w.itemsInList(args)
	}
	*w.returns = w.returns.join(rs)
}

// lastValue is what the last value n gives is as a return: the last item of a parenthesized list, undef for `()`.
func (w *nodeWalk[N]) lastValue(n N) subReturns {
	list := w.inList(n)
	if items, ok := w.parenthesized(n); ok {
		if len(items) == 0 {
			return subReturns{t: types.Undef, known: true, undef: 1 + n.Span().Start, start: 1 + n.Span().Start}
		}
		n = items[len(items)-1]
	}
	t := w.typeOf(n)
	return subReturns{t: t, known: t != types.Unknown, undef: w.undefGiven(n, t), start: 1 + n.Span().Start, list: list}
}

// undefGiven is 1 + the byte where the undef in t, n's type, is given, 0 where it has none or that is only possible.
func (w *nodeWalk[N]) undefGiven(n N, t types.Type) int {
	if t&types.Undef == 0 || w.markedPossibleUndef(n) {
		return 0
	}
	return cmp.Or(w.undefSource(n), 1+n.Span().Start)
}

// itemsInList is the list the items make. Behind one of a list that may end before it no place is known, so what may
// be missing is any number of values. So is a list past maxPlaces: subs that each return the one before twice double it.
func (w *nodeWalk[N]) itemsInList(items []N) (l listReturn) {
	for _, n := range items {
		next := w.inList(n)
		if i := slices.IndexFunc(l, func(it listItem) bool { return it.short != 0 }); i >= 0 && len(next) > 0 {
			l = l[:i].lump(l[i:])
		}
		if l = append(l, next...); len(l) > maxPlaces {
			l = l[:0].lump(l)
		}
	}
	return l
}

// maxPlaces is how many items of a list are told apart.
const maxPlaces = 64

// lump is the list with rest behind it as any number of values, each of a type one of rest has.
func (l listReturn) lump(rest listReturn) listReturn {
	return append(slices.Clone(l), listItem{t: rest.elem(), many: true, undef: rest.undef()})
}

// inList is what n, one item of a list, gives the list.
func (w *nodeWalk[N]) inList(n N) listReturn {
	if items, ok := w.parenthesized(n); ok {
		return w.itemsInList(items)
	}
	u, rule := w.unwrap(n)
	if l, ok := w.lists[u.ID()]; ok {
		return l
	}
	t := w.typeOf(n)
	own := listItem{t: t, undef: w.undefGiven(n, t)}
	switch nodeRules[rule] {
	case rTernary:
		yes, no := u.Child(0, 2), u.Child(0, 4)
		return w.inList(yes).join(w.inList(no), 1+yes.Span().Start, 1+no.Span().Start)
	case rBinop:
		if op := w.text(u.Child(0, 1)); own.undef != 0 && w.core.yieldsOperand(op) {
			l, rt := u.Child(0, 0), u.Child(0, 2)
			left := w.valueOf(l)
			if w.core.testsDefined(op) {
				left = lessUndef(left)
			}
			return listReturn{{t: left, undef: w.undefGiven(l, left)}}.join(w.inList(rt), 1+l.Span().Start, 1+rt.Span().Start)
		}
	case rWord:
		if rule == "term ::= QWLIST" {
			return slices.Repeat(listReturn{{t: types.Str}}, len(qwWords(w.text(u))))
		}
	}
	if own.many = w.flattens(n); own.many {
		own.t = w.ownElems(n)
	}
	return listReturn{own}
}

// qwWords is the words of the token text, `qw(a b)`.
func qwWords(text string) []string {
	text = strings.TrimSpace(strings.TrimPrefix(text, "qw"))
	if len(text) < 2 {
		return nil
	}
	return strings.Fields(text[1 : len(text)-1])
}

// emptyList is whether n certainly adds no element to a list: `()`, and a call whose sub gives an empty list.
func (w *nodeWalk[N]) emptyList(n N) bool { return len(w.inList(n)) == 0 }

// implicitReturn is what the sub whose body is body gives when it falls off its end, and whether it is known: its last statement's value where that is an expression, or what a closing if or unless gives, as
// branchesReturn says. A body that always exits falls off nothing, so adds
// nothing, and that is known; any other last statement, and an empty body, is not known.
func (w *nodeWalk[N]) implicitReturn(body N) subReturns {
	n, ok := w.stmtseq(body)
	if !ok {
		return subReturns{}
	}
	if w.exits(n) {
		return subReturns{known: true}
	}
	if n.Readings() != 1 || ruleText(n.Rule(0)) != "stmtseq ::= stmtseq fullstmt" {
		return subReturns{}
	}
	s := n.Child(0, 1)
	if s.Readings() == 1 && ruleText(s.Rule(0)) == "fullstmt ::= barestmt" {
		if b := s.Child(0, 0); b.Readings() == 1 && b.Children(0) == 1 {
			if c := b.Child(0, 0); c.Readings() == 1 && nodeRules[ruleText(c.Rule(0))] == rIf {
				return w.branchesReturn(c.Child(0, 5), c.Child(0, 6))
			}
		}
	}
	x, ok := w.expression(s)
	if !ok {
		return subReturns{}
	}
	items := w.items(x)
	if len(items) == 0 {
		return subReturns{}
	}
	rs := w.lastValue(items[len(items)-1])
	rs.list = w.itemsInList(items)
	return rs
}

// stmtseq is the statement sequence of body, a sub's body or a block, past its braces and signature.
func (w *nodeWalk[N]) stmtseq(body N) (N, bool) {
	n := body
	for n.Symbol() != "stmtseq" {
		if n.Readings() != 1 {
			return n, false
		}
		next, found := n, false
		for i := range n.Children(0) {
			if c := n.Child(0, i); c.Readings() > 0 && c.Symbol() != "remember" && c.Symbol() != "optsubsignature" {
				next, found = c, true
			}
		}
		if !found {
			return n, false
		}
		n = next
	}
	return n, true
}

// expression is the expression of the statement s, a fullstmt, where s is an expression statement.
func (w *nodeWalk[N]) expression(s N) (N, bool) {
	for _, step := range []string{"fullstmt ::= barestmt", "barestmt ::= bare_statement_expression",
		"bare_statement_expression ::= sideff PERLY_SEMICOLON", "sideff ::= expr"} {
		if s.Readings() != 1 || ruleText(s.Rule(0)) != step {
			return s, false
		}
		s = s.Child(0, 0)
	}
	return s, true
}

// statements is body's statements in order, each an expression statement's expression or the statement itself.
func (w *nodeWalk[N]) statements(body N) []N {
	n, ok := w.stmtseq(body)
	var out []N
	for ok && n.Readings() == 1 && ruleText(n.Rule(0)) == "stmtseq ::= stmtseq fullstmt" {
		x, _ := w.expression(n.Child(0, 1))
		out = append(out, x)
		n = n.Child(0, 0)
	}
	slices.Reverse(out)
	return out
}

// branchesReturn is what a closing if or unless, whose first branch is then and the rest els, gives when a sub falls
// off it: the join of what each branch's last statement gives, known where every one is and an else ends the chain.
// With no else, perl gives the condition's value, which is not known.
func (w *nodeWalk[N]) branchesReturn(then, els N) subReturns {
	rs := w.implicitReturn(then)
	if els.Readings() != 1 {
		return subReturns{}
	}
	switch ruleText(els.Rule(0)) {
	case "else ::= KW_ELSE mblock":
		return rs.join(w.implicitReturn(els.Child(0, 1)))
	case "else ::= KW_ELSIF PERLY_PAREN_OPEN mexpr PERLY_PAREN_CLOSE mblock else":
		return rs.join(w.branchesReturn(els.Child(0, 4), els.Child(0, 5)))
	}
	return subReturns{}
}

// subDecl defines a named sub, by its qualified name in the package in force, or a lexical one (`my sub`) in the
// scope it is written in, and walks its body as code, its return type the join of what its returns and its last
// statement give where every one is known. A phaser and `sub f;` define nothing that is called by name; `my sub f;`
// declares the lexical name.
func (w *nodeWalk[N]) subDecl(n N, r int) {
	h := w.subHead(n, r)
	name, proto, body, lexical, our, method, hasBody := h.name, h.proto, h.body, h.lexical, h.our, h.method, h.hasBody
	sp := n.Span()
	sym := Symbol{Name: "&" + name, Type: types.Code, Kind: SymSubroutine, StartByte: uint32(sp.Start), EndByte: uint32(sp.End),
		decl: n.ID(), proto: proto, parens: h.parens, body: hasBody, written: name}
	q, scope, key := qualify(name, w.pkg), w.st.current, sym.Name
	switch {
	case our:
		// `our sub f` is the package's f, by a lexical name too.
		lexical, sym.our = false, q
	case !lexical && !method:
		// `sub f` in the scope of a lexical f is that one, the package's an `our sub` names or a `my sub`.
		if s := w.st.scopeOf(sym.Name); s != nil {
			was := s.symbols[sym.Name]
			lexical, q, scope = was.our == "", was.our, s
			if lexical && !hasBody && (was.body || proto == "") {
				return // perl 5.42.0 keeps the prototype the `my sub` has
			}
			sym.was = &was
			if was.EndByte == sym.EndByte {
				sym.was = was.was // another reading of a node around it walked it already
			}
		}
	}
	if name != "" && !lexical {
		w.declareSub(declared{proto: proto, name: q, pos: sp.End, body: hasBody, parens: h.parens,
			// perl keeps the attribute of an earlier `sub f :lvalue;`.
			rvalue: !h.lvalue && !slices.ContainsFunc(w.subs[q], func(d declared) bool { return !d.rvalue })})
		if hasBody {
			own := sym
			own.Name, own.our, key = subSymbol(q), "", q
			w.st.put(scopedName{w.st.root, q}, own)
		}
	}
	defer w.st.Hoist()() // perl defines it where nothing runs too
	var rs subReturns
	if hasBody {
		pkg := w.pkg
		rs = w.code(body, func() {
			if method {
				w.st.Define(Symbol{Name: "$self", Type: types.Object, ClassType: pkg, Kind: SymVariable})
			}
			w.walk(body)
		})
	}
	if lexical || our {
		// Until the body ends, perl 5.42.0 has the name as it was declared before, if it was.
		w.st.put(scopedName{scope, sym.Name}, sym)
	}
	if !hasBody || name == "" {
		return
	}
	if !lexical {
		w.recordParams(key, body)
	}
	if h.prefixed {
		return
	}
	if rs = rs.join(w.implicitReturn(body)); rs.known && rs.t != types.Unknown {
		w.st.UpdateReturnType(key, rs.t)
		w.st.UpdatePossibleUndef(key, rs.t&types.Undef != 0 && rs.undef == 0)
		w.st.update(key, func(s *Symbol) { s.undefAt = rs.undef })
		if rs.wantarray && len(rs.list) > 0 {
			rs.list = slices.Repeat(listReturn{{t: rs.list.elem(), many: true, undef: rs.list.undef()}}, 2) // at no known place
		}
		w.st.update(key, func(s *Symbol) { s.list = rs.list })
	}
}

// subHead is what a sub declaration says before its body.
type subHead[N any] struct {
	name, proto string
	body        N
	// lexical is whether it is a `my`, `state` or `our sub`, and our the last.
	lexical, our, method, hasBody bool
	// parens is whether its prototype is the one in parentheses, which may be a signature, and lvalue whether it is
	// `:lvalue`.
	parens, lvalue bool
	// prefixed is whether a prefix keyword a module's declaration adds stands before it, so that a call of it does not
	// give what its body does.
	prefixed bool
}

// subHead reads reading r of n, a sub declaration.
func (w *nodeWalk[N]) subHead(n N, r int) (h subHead[N]) {
	var attr string
	for i := range n.Children(r) {
		c := n.Child(r, i)
		switch c.Symbol() {
		case "KW_SUB_named":
			h.prefixed = w.prefixed(c)
		case "KW_MY":
			h.lexical, h.our = true, w.text(c) == "our"
		case "sigsub_or_method_named":
			if c.Readings() == 1 {
				for j := range c.Children(0) {
					switch c.Child(0, j).Symbol() {
					case "KW_MY":
						h.lexical, h.our = true, w.text(c.Child(0, j)) == "our"
					case "KW_SUB_named_sig":
						h.prefixed = w.prefixed(c.Child(0, j))
					case "KW_METHOD_named":
						h.method = true
					}
				}
			}
		case "subname":
			h.name = colons(w.text(c))
		case "proto":
			h.proto = w.text(c)
		case "subattrlist":
			attr, h.lvalue = w.attrs(c)
		case "optsubbody", "optsigsubbody":
			h.body, h.hasBody = c, c.Readings() != 1 || !strings.HasSuffix(ruleText(c.Rule(0)), "PERLY_SEMICOLON")
		}
	}
	if h.prefixed {
		h.proto = "" // a signature, whatever the feature
	}
	if attr != "" {
		// perl 5.42.0 takes the attribute over a prototype in parentheses.
		h.proto = attr
	}
	h.parens = attr == ""
	return h
}

// prefixed is whether a declared prefix keyword stands before n, the word sub.
func (w *nodeWalk[N]) prefixed(n N) bool {
	l := w.opts.Loaded
	return l != nil && l.File != nil && l.File.Stream != nil && l.File.Stream.Prefixed(n.Span().Start)
}

// attrs is what a sub's attribute list n says of it: its prototype, `($$)` for `:prototype($$)`, "" where it gives none,
// and whether it is `:lvalue`.
func (w *nodeWalk[N]) attrs(n N) (proto string, lvalue bool) {
	w.each(n, func(a N) {
		for r := range a.Readings() {
			if !strings.HasPrefix(ruleText(a.Rule(r)), "attr ::= ATTRLIST") {
				continue
			}
			switch w.text(a.Child(r, 0)) {
			case "prototype":
				if a.Children(r) == 2 {
					proto = w.text(a.Child(r, 1))
				}
			case "lvalue":
				lvalue = true
			}
		}
	})
	return proto, lvalue
}

// declareSigVar defines the variable a signature's element names, `$x`, `$y = 1` or `@rest`, at its sigil's type;
// a placeholder, `$` or `@`, names none.
func (w *nodeWalk[N]) declareSigVar(n N, r int) {
	var leaf N
	switch ruleText(n.Rule(r)) {
	case "sigslurpelem ::= sigslurpsigil sigvar":
		leaf = n.Child(r, 0)
	default:
		leaf = n.Child(r, 1)
	}
	v := strings.Join(strings.Fields(w.text(leaf)), "")
	if len(v) < 2 {
		return
	}
	sp := leaf.Span()
	w.st.Define(Symbol{
		Name: v, Type: sigilTypes[v[:1]], Kind: SymVariable,
		StartByte: uint32(sp.Start), EndByte: uint32(sp.End), decl: leaf.ID(),
	})
	w.nameVar(n, v, sigilTypes[v[:1]])
}

// packageStmt walks a package or class statement: `package NAME;` puts NAME in force to the end of the enclosing
// block, and `package NAME BLOCK` within its block only.
func (w *nodeWalk[N]) packageStmt(n N, r int) {
	name := w.text(n.Child(r, 1))
	sp := n.Span()
	w.st.put(scopedName{w.st.current, packageKey + name}, Symbol{Name: name, Type: types.Unknown, Kind: SymPackage,
		StartByte: uint32(sp.Start), EndByte: uint32(sp.End), decl: n.ID()})
	block := false
	for i := range n.Children(r) {
		block = block || n.Child(r, i).Symbol() == "stmtseq"
	}
	if !block {
		w.children(n, r)
		w.pkg = name
		return
	}
	saved, strict, off, bitwise := w.pkg, w.strict, w.warningsOff, w.bitwise
	w.pkg = name
	w.st.EnterScope("block")
	w.children(n, r)
	w.st.ExitScope()
	w.blocks[n.Span().Start] = n.Span().End
	w.pkg, w.strict, w.warningsOff, w.bitwise = saved, strict, off, bitwise
}

// callParts is the sub the call reading r of n names, "" for a call through a code reference, and its arguments.
func (w *nodeWalk[N]) callParts(n N, r int) (name string, args []N) {
	switch rule := ruleText(n.Rule(r)); {
	case strings.HasPrefix(rule, "subscripted ::="):
	case strings.HasPrefix(rule, "term ::= amper"):
		name = w.amperName(n.Child(r, 0))
		if n.Children(r) == 4 {
			args = w.items(n.Child(r, 2))
		}
	case rule == "listop ::= LSTOPSUB startanonsub block optlistexpr":
		name = w.text(n.Child(r, 0))
		args = append([]N{n.Child(r, 2)}, w.items(n.Child(r, 3))...)
	default:
		name = w.text(n.Child(r, 0))
		if n.Children(r) == 2 {
			args = w.items(n.Child(r, 1))
		}
	}
	return name, args
}

// call types a call of a sub by name: `f(...)`, `f LIST`, `&f(...)`, `&f`, a named unary or nullary sub, and a list
// operator taking a block, whose block is code the sub runs. A call through a code reference names no sub and has no
// type, nor has a name no rule types.
func (w *nodeWalk[N]) call(n N, r int) types.Type {
	rule := ruleText(n.Rule(r))
	name, args := w.callParts(n, r)
	defer func() { // the sub may write them through its @_; one a .tpm declares is taken not to
		w.opens(n, r)
		if c, _ := w.callee(name, n.Span().Start); len(c.sigs) == 0 {
			w.escapeElems(args...)
			return
		}
		for _, a := range args {
			w.dropFacts(a)
		}
	}()
	for i := range n.Children(r) {
		if c := n.Child(r, i); c.Symbol() == "block" {
			w.code(c, func() { w.walk(c) })
			w.types[c.ID()] = types.CodeRef
		} else {
			w.walk(c)
		}
	}
	amper := strings.HasPrefix(rule, "term ::= amper") && w.amperWritten(n.Child(r, 0))
	if xsLoaders[name] {
		w.xs[w.pkg] = true
	}
	std := name == "STDIN" || name == "STDOUT" || name == "STDERR" // `print STDERR (1)`, a handle's
	if d, ok := w.declaredSub(name, n.Span().Start); name != "" && !std && !w.quoted[n.ID()] && (!ok || !amper && d.proto == "" && w.protoUnread(name, n.Span().Start)) {
		w.undeclared(n, name)
	}
	w.nameSub(n.Child(r, 0), name, n.Span().Start)
	if !amper && !w.checkPrototype(name, n, args) {
		return types.Unknown
	}
	return w.called(name, n, args, amper, amper && n.Children(r) == 1)
}

// xsLoaders are the subs and methods that load a package's C code.
var xsLoaders = map[string]bool{"XSLoader::load": true, "DynaLoader::bootstrap": true, "bootstrap": true, "bootstrap_inherit": true}

// protoUnread is whether the loader read that an import before byte pos brings the sub name, and not its prototype.
func (w *nodeWalk[N]) protoUnread(name string, pos int) bool {
	return w.opts.Loaded != nil && slices.ContainsFunc(w.unread(name, -1, pos), func(u load.Unread) bool { return u.Name != "" && !u.Supplied })
}

// called is the type of the call n of the sub name with args, checked against the signatures declared for it. With
// amper it is written with `&`, past its prototype, and with bare without parentheses too.
func (w *nodeWalk[N]) called(name string, n N, args []N, amper, bare bool) types.Type {
	c, ok := w.callee(name, n.Span().Start)
	if !ok {
		return types.Unknown
	}
	if amper {
		c.proto = ""
	}
	if len(c.sigs) > 0 {
		return w.declaredCall(name, c.proto, c.sigs, n, args, bare)
	}
	if c.possible {
		w.markPossibleUndef(n, c.ret)
	}
	w.lists[n.ID()], w.undefAt[n.ID()] = c.list, c.undefAt
	return c.ret
}

// amperWritten is whether the amper n is written with `&`, `&f`, which calls f past its prototype; `f(...)` is an
// amper written without one.
func (w *nodeWalk[N]) amperWritten(n N) bool {
	_, rule := w.unwrap(n)
	return rule == "amper ::= PERLY_AMPERSAND indirob"
}

// calleeReturns is the type of the method call n of c with args: the return of the candidate its arguments' types,
// shapes and context select from c's signatures, else what c's analysis inferred. A method's arguments are not
// checked: its candidates are matched against them without its invocant.
func (w *nodeWalk[N]) calleeReturns(c callee, n N, args []N) types.Type {
	if len(c.sigs) == 0 {
		w.markPossibleUndef(n, c.ret) // one path of the method gives it, and which one a call takes is not known
		w.lists[n.ID()] = c.list.possible()
		return c.ret
	}
	argTypes := make([]types.Type, len(args))
	shapes := ""
	for i, a := range args {
		argTypes[i] = w.typeOf(a)
		shapes += w.shape(a)
	}
	t := shapedCallReturns(c.sigs, argTypes, shapes, w.ctx[n.ID()])
	w.markPossibleUndef(n, t)
	return t
}

// amperName is the sub an amper names, `&f` or `f` before its parentheses, "" for `&$code`.
func (w *nodeWalk[N]) amperName(n N) string {
	u, rule := w.unwrap(n)
	switch rule {
	case "amper ::= PRIVATEREF":
		return w.text(u.Child(0, 0))
	case "amper ::= PERLY_AMPERSAND indirob":
		return w.text(u.Child(0, 1))
	}
	return ""
}

// callee is what the sub name, called at byte pos, is as perl compiles the call: a lexical sub in scope; the later of
// an import the loader declares there, typed by its .tpm or the analysis of the module exporting it, and a sub this
// file defined before the call; a sub a loaded module defines, by its qualified name; or, for a qualified name, the sub
// of the module of its package the index finds. A name the loader could not read is none of these, so it is not typed.
func (w *nodeWalk[N]) callee(name string, pos int) (callee, bool) {
	if name == "" {
		return callee{}, false
	}
	name = colons(name)
	qualified := strings.Contains(name, "::")
	q := qualify(name, w.pkg)
	if sym, ok := w.lexicalSub(name, pos); ok {
		if sym.our == "" {
			return callee{ret: sym.ReturnType, possible: sym.PossibleUndef, undefAt: sym.undefAt, list: sym.list}, sym.ReturnType != types.Unknown
		}
		name, q = sym.our, sym.our
	}
	own, defined := w.st.Lookup(q)
	if d, ok := w.imported(name, pos); ok && !(defined && own.Kind == SymSubroutine && int(own.StartByte) >= d.Pos) {
		if len(d.Signatures) > 0 {
			return callee{sigs: d.Signatures, proto: d.Prototype, module: d.Module}, true
		}
		c, ok := w.opts.Index.sub(d.Module, qualify(bareName(q), d.Module))
		c.module = d.Module
		return c, ok
	}
	if defined && own.Kind == SymSubroutine {
		if own.ReturnType&types.Undef != 0 && w.hidden.replaced[q] {
			return callee{}, false // which body it has is not known
		}
		return callee{ret: own.ReturnType, possible: own.PossibleUndef, undefAt: own.undefAt, list: own.list}, own.ReturnType != types.Unknown
	}
	module := ""
	if w.opts.Loaded != nil {
		for _, d := range w.opts.Loaded.Defined {
			if d.Name == q && d.Pos <= pos {
				if len(d.Signatures) > 0 {
					return callee{sigs: d.Signatures, proto: d.Prototype, module: d.Module}, true
				}
				module = d.Module
			}
		}
	}
	if module == "" && qualified {
		module = q[:strings.LastIndex(q, "::")]
	}
	c, ok := w.opts.Index.sub(module, q)
	c.module = module
	return c, ok
}

// imported is the latest declaration the loader gives name before pos: of the package's sub it names, whichever package
// the import or the BEGIN block is in, as `*main::f` is main's f, or lexically.
func (w *nodeWalk[N]) imported(name string, pos int) (load.Decl, bool) {
	var found load.Decl
	ok := false
	if w.opts.Loaded == nil {
		return found, false
	}
	q := qualify(name, w.pkg)
	for _, d := range w.opts.Loaded.Decls {
		if d.Pos <= pos && (d.Lexical && d.Name == name && !w.ended(d.Pos, pos) || !d.Lexical && qualify(colons(d.Name), d.Package) == q) {
			found, ok = d, true
		}
	}
	return found, ok
}

// ended is whether a block around byte from ended before byte pos, and with it what is lexical there.
func (w *nodeWalk[N]) ended(from, pos int) bool {
	for start, end := range w.blocks {
		if start < from && from < end && end <= pos {
			return true
		}
	}
	return false
}

// lexicalSub is the lexical sub name names at byte pos, as it was last declared before it.
func (w *nodeWalk[N]) lexicalSub(name string, pos int) (Symbol, bool) {
	sym, ok := w.st.Lookup("&" + name)
	for ok && int(sym.EndByte) > pos {
		if sym.was == nil {
			return Symbol{}, false
		}
		sym = *sym.was
	}
	return sym, ok
}

// subSymbol is the name the symbol of the sub qualify spells q has: `foo` for main::foo.
func subSymbol(q string) string { return strings.TrimPrefix(q, "main::") }

// qualify is name in package pkg, spelled one way: `f` is `pkg::f`, `::f` is `main::f`, and `main::A::f` and `::A::f`
// are `A::f`, since main's stash holds every other.
func qualify(name, pkg string) string {
	if !strings.Contains(name, "::") {
		name = pkg + "::" + name
	}
	name = strings.TrimPrefix(name, "::")
	for strings.HasPrefix(name, "main::") {
		name = name[len("main::"):]
	}
	if !strings.Contains(name, "::") {
		name = "main::" + name
	}
	return name
}

// bareName is a sub's name without its package.
func bareName(name string) string { return name[strings.LastIndex(name, ":")+1:] }

// methodParts is the invocant, the name, "" for one a variable gives, and the arguments of the method call reading r of n
// is, and none of them for `->&name`.
func (w *nodeWalk[N]) methodParts(n N, r int) (inv N, name string, args []N) {
	switch rule := ruleText(n.Rule(r)); {
	case strings.HasPrefix(rule, "listop ::= term ARROW methodname"):
		inv = n.Child(r, 0)
		if u, mr := w.unwrap(n.Child(r, 2)); mr == "methodname ::= METHCALL0" {
			name = w.text(u.Child(0, 0))
		}
		if n.Children(r) == 6 {
			args = w.items(n.Child(r, 4))
		}
	case strings.HasPrefix(rule, "listop ::= METHCALL"):
		// `name INVOCANT LIST` has three children, `name INVOCANT (LIST)` five.
		inv, name = n.Child(r, 1), w.text(n.Child(r, 0))
		args = w.items(n.Child(r, min(n.Children(r)-1, 3)))
	}
	return inv, name, args
}

// method types a method call, `INVOCANT->name(...)` or `name INVOCANT (...)`: `Class->new` is a blessed reference of
// Class, and a method of a class named, or of the class a variable's object was made by, is typed as the call of
// `Class::name`. A method named by a variable, an invocant of no known class, and `->&name` are not typed.
func (w *nodeWalk[N]) method(n N, r int) types.Type {
	w.children(n, r)
	inv, name, args := w.methodParts(n, r)
	defer func() {
		w.escapeElems(args...)
		w.opens(n, r)
	}()
	if name == "" {
		return types.Unknown
	}
	if xsLoaders[name] {
		w.xs[w.pkg] = true
	}
	class, named := w.classOf(inv)
	if named && name == "new" {
		w.class[n.ID()] = class
		return types.BlessedRef
	}
	full := class + "::" + name
	if strings.Contains(name, "::") {
		// A qualified method name is the sub it calls, whatever the invocant: `Foo->Bar::baz()` calls Bar::baz.
		full = name
	} else if class == "" {
		return types.Unknown
	}
	c, ok := w.callee(full, n.Span().Start)
	if !ok {
		return types.Unknown
	}
	return w.calleeReturns(c, n, args)
}

// classOf is the class an invocant is: a class named by a bareword, and true; or the class the object a scalar holds
// was made by, "" where it is not known.
func (w *nodeWalk[N]) classOf(inv N) (string, bool) {
	if word := w.text(inv); inv.Symbol() == "indirob" && word != "" && wordStart(word[0]) {
		return strings.TrimSuffix(word, "::"), true
	}
	if u, rule := w.unwrap(inv); rule == "term ::= BAREWORD" {
		return strings.TrimSuffix(w.text(u), "::"), true
	}
	if sigil, name, ok := w.variable(inv); ok && sigil == "$" {
		if sym, ok := w.st.Lookup("$" + name); ok {
			return sym.ClassType, false
		}
	}
	return "", false
}
