// ABOUTME: AnalyzeNode's call, sub, package and method rules: what a name means where it is called, as perl compiles it.
// ABOUTME: A call is typed from a lexical sub, an import the loader declares, a sub of this file, or the project index.

package infer

import (
	"strings"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/types"
)

// subReturns is what the returns of the sub being walked give: the join of their values, and whether every one is
// known.
type subReturns struct {
	t     types.Type
	known bool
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
		return types.Any, true
	case rSigVar:
		w.children(n, r)
		w.declareSigVar(n, r)
		return types.Unknown, true
	case rPackage:
		w.packageStmt(n, r)
		return types.Any, true
	case rField:
		w.children(n, r)
		w.declare(n.Child(r, 1))
		return types.Any, true
	case rUse:
		// What a use brings is the loader's, read before the parse; its list is not run here.
		return types.Any, true
	}
	return types.Unknown, false
}

// code walks f as code that runs when it is called, not where it is written: a sub's body or a block a call takes, in
// a scope and a frame of its own, so what it does to a variable around it is not kept, with returns of its own and
// the package in force where it is written. It is what f's returns give.
func (w *nodeWalk[N]) code(f func()) subReturns {
	saved, pkg := w.returns, w.pkg
	w.returns = &subReturns{known: true}
	w.st.PushFrame()
	w.st.EnterScope("sub")
	f()
	w.st.ExitScope()
	w.st.UndoFrame()
	rs := *w.returns
	w.returns, w.pkg = saved, pkg
	return rs
}

// returned records a return of the sub being walked whose arguments are args: its value is the last of them, as perl
// gives a list in scalar context, and undef where there is none. `sub r { return ("a", 2) }` makes `my $v = r()` 2 on
// perl 5.42.0.
func (w *nodeWalk[N]) returned(args []N) {
	if w.returns == nil {
		return
	}
	t := types.Undef
	if len(args) > 0 {
		t = w.lastValue(args[len(args)-1])
	}
	w.returns.t = types.Join(w.returns.t, t)
	w.returns.known = w.returns.known && t != types.Unknown
}

// lastValue is the type of the last value n gives: the last item of a parenthesized list, undef for `()`.
func (w *nodeWalk[N]) lastValue(n N) types.Type {
	if items, ok := w.parenthesized(n); ok {
		if len(items) == 0 {
			return types.Undef
		}
		n = items[len(items)-1]
	}
	return w.typeOf(n)
}

// implicitReturn is the type of what the sub whose body is body gives when it falls off its end, and whether it is
// known: its last statement's value where that is an expression, or what a closing if or unless gives, as
// branchesReturn says. A body that always exits falls off nothing, so adds
// nothing, and that is known; any other last statement, and an empty body, is not known.
func (w *nodeWalk[N]) implicitReturn(body N) (types.Type, bool) {
	n := body
	for n.Symbol() != "stmtseq" {
		if n.Readings() != 1 {
			return types.Unknown, false
		}
		next, found := n, false
		for i := range n.Children(0) {
			if c := n.Child(0, i); c.Readings() > 0 && c.Symbol() != "remember" && c.Symbol() != "optsubsignature" {
				next, found = c, true
			}
		}
		if !found {
			return types.Unknown, false
		}
		n = next
	}
	if w.exits(n) {
		return types.Unknown, true
	}
	if n.Readings() != 1 || ruleText(n.Rule(0)) != "stmtseq ::= stmtseq fullstmt" {
		return types.Unknown, false
	}
	s := n.Child(0, 1)
	if s.Readings() == 1 && ruleText(s.Rule(0)) == "fullstmt ::= barestmt" {
		if b := s.Child(0, 0); b.Readings() == 1 && b.Children(0) == 1 {
			if c := b.Child(0, 0); c.Readings() == 1 && nodeRules[ruleText(c.Rule(0))] == rIf {
				return w.branchesReturn(c.Child(0, 5), c.Child(0, 6))
			}
		}
	}
	for _, step := range []string{"fullstmt ::= barestmt", "barestmt ::= bare_statement_expression",
		"bare_statement_expression ::= sideff PERLY_SEMICOLON", "sideff ::= expr"} {
		if s.Readings() != 1 || ruleText(s.Rule(0)) != step {
			return types.Unknown, false
		}
		s = s.Child(0, 0)
	}
	items := w.items(s)
	if len(items) == 0 {
		return types.Unknown, false
	}
	t := w.lastValue(items[len(items)-1])
	return t, t != types.Unknown
}

// branchesReturn is what a closing if or unless, whose first branch is then and the rest els, gives when a sub falls
// off it: the join of what each branch's last statement gives, known where every one is and an else ends the chain.
// With no else, perl gives the condition's value, which is not known.
func (w *nodeWalk[N]) branchesReturn(then, els N) (types.Type, bool) {
	tt, tk := w.implicitReturn(then)
	if els.Readings() != 1 {
		return types.Unknown, false
	}
	var et types.Type
	var ek bool
	switch ruleText(els.Rule(0)) {
	case "else ::= KW_ELSE mblock":
		et, ek = w.implicitReturn(els.Child(0, 1))
	case "else ::= KW_ELSIF PERLY_PAREN_OPEN mexpr PERLY_PAREN_CLOSE mblock else":
		et, ek = w.branchesReturn(els.Child(0, 4), els.Child(0, 5))
	default:
		return types.Unknown, false
	}
	return types.Join(tt, et), tk && ek
}

// subDecl defines a named sub, by its qualified name in the package in force, or a lexical one (`my sub`) in the
// scope it is written in, and walks its body as code, its return type the join of what its returns and its last
// statement give where every one is known. A phaser and `sub f;` define nothing that is called by name.
func (w *nodeWalk[N]) subDecl(n N, r int) {
	var name string
	var body N
	lexical, method, hasBody := false, false, false
	for i := range n.Children(r) {
		c := n.Child(r, i)
		switch c.Symbol() {
		case "KW_MY":
			lexical = true
		case "sigsub_or_method_named":
			if c.Readings() == 1 {
				for j := range c.Children(0) {
					switch c.Child(0, j).Symbol() {
					case "KW_MY":
						lexical = true
					case "KW_METHOD_named":
						method = true
					}
				}
			}
		case "subname":
			name = w.text(c)
		case "optsubbody", "optsigsubbody":
			body, hasBody = c, true
		}
	}
	key := ""
	if name != "" {
		sp := n.Span()
		sym := Symbol{Type: types.Code, Kind: SymSubroutine, StartByte: uint32(sp.Start), EndByte: uint32(sp.End), decl: n.ID()}
		if lexical {
			key = "&" + name
			sym.Name = key
			w.st.Define(sym)
		} else {
			key = qualify(name, w.pkg)
			sym.Name = key
			w.st.put(scopedName{w.st.root, key}, sym)
		}
	}
	if !hasBody {
		return
	}
	pkg := w.pkg
	rs := w.code(func() {
		if method {
			w.st.Define(Symbol{Name: "$self", Type: types.Object, ClassType: pkg, Kind: SymVariable})
		}
		w.walk(body)
	})
	implicit, known := w.implicitReturn(body)
	if key == "" || !rs.known || !known {
		return
	}
	if ret := types.Join(rs.t, implicit); ret != types.Unknown {
		w.st.UpdateReturnType(key, ret)
	}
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
}

// packageStmt walks a package or class statement: `package NAME;` puts NAME in force to the end of the enclosing
// block, and `package NAME BLOCK` within its block only.
func (w *nodeWalk[N]) packageStmt(n N, r int) {
	name := w.text(n.Child(r, 1))
	block := false
	for i := range n.Children(r) {
		block = block || n.Child(r, i).Symbol() == "stmtseq"
	}
	if !block {
		w.children(n, r)
		w.pkg = name
		return
	}
	saved := w.pkg
	w.pkg = name
	w.st.EnterScope("block")
	w.children(n, r)
	w.st.ExitScope()
	w.pkg = saved
}

// call types a call of a sub by name: `f(...)`, `f LIST`, `&f(...)`, `&f`, a named unary or nullary sub, and a list
// operator taking a block, whose block is code the sub runs. A call through a code reference names no sub and has no
// type, nor has a name no rule types.
func (w *nodeWalk[N]) call(n N, r int) types.Type {
	rule := ruleText(n.Rule(r))
	name := ""
	var args []N
	switch {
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
	for i := range n.Children(r) {
		if c := n.Child(r, i); c.Symbol() == "block" {
			w.code(func() { w.walk(c) })
			w.res.Types[c.ID()] = types.CodeRef
		} else {
			w.walk(c)
		}
	}
	c, ok := w.callee(name, n.Span().Start)
	if !ok {
		return types.Unknown
	}
	return w.calleeReturns(c, n, args)
}

// calleeReturns is the type of the call n of c with args: the return of the candidate its arguments' types, shapes
// and context select from c's signatures, else what c's analysis inferred.
func (w *nodeWalk[N]) calleeReturns(c callee, n N, args []N) types.Type {
	if len(c.sigs) == 0 {
		return c.ret
	}
	argTypes := make([]types.Type, len(args))
	shapes := ""
	for i, a := range args {
		argTypes[i] = w.typeOf(a)
		shapes += w.shape(a)
	}
	return shapedCallReturns(c.sigs, argTypes, shapes, w.ctx[n.ID()])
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

// callee is what the sub name, called at byte pos, is as perl compiles the call: a lexical sub in scope; an import
// the loader declares there, typed by its .tpm or the analysis of the module exporting it; a sub this file defined
// before the call; a sub a loaded module defines, by its qualified name; or, for a qualified name, the sub of the
// module of its package the index finds. A name the loader could not read is none of these, so it is not typed.
func (w *nodeWalk[N]) callee(name string, pos int) (callee, bool) {
	if name == "" {
		return callee{}, false
	}
	qualified := strings.Contains(name, "::")
	if !qualified {
		if sym, ok := w.st.Lookup("&" + name); ok {
			return callee{ret: sym.ReturnType}, sym.ReturnType != types.Unknown
		}
		if d, ok := w.imported(name, pos); ok {
			if len(d.Signatures) > 0 {
				return callee{sigs: d.Signatures}, true
			}
			return w.opts.Index.sub(d.Module, qualify(name, d.Module))
		}
	}
	q := qualify(name, w.pkg)
	if sym, ok := w.st.Lookup(q); ok && sym.Kind == SymSubroutine {
		return callee{ret: sym.ReturnType}, sym.ReturnType != types.Unknown
	}
	module := ""
	if w.opts.Loaded != nil {
		for _, d := range w.opts.Loaded.Defined {
			if d.Name == q && d.Pos <= pos {
				if len(d.Signatures) > 0 {
					return callee{sigs: d.Signatures}, true
				}
				module = d.Module
			}
		}
	}
	if module == "" && qualified {
		module = q[:strings.LastIndex(q, "::")]
	}
	return w.opts.Index.sub(module, q)
}

// imported is the latest declaration the loader gives name before pos in the package in force, or lexically.
func (w *nodeWalk[N]) imported(name string, pos int) (load.Decl, bool) {
	var found load.Decl
	ok := false
	if w.opts.Loaded == nil {
		return found, false
	}
	for _, d := range w.opts.Loaded.Decls {
		if d.Name == name && d.Pos <= pos && (d.Lexical || d.Package == w.pkg) {
			found, ok = d, true
		}
	}
	return found, ok
}

// qualify is name in package pkg: `f` is `pkg::f`, `::f` is `main::f`, and a qualified name is itself.
func qualify(name, pkg string) string {
	switch {
	case strings.HasPrefix(name, "::"):
		return "main" + name
	case strings.Contains(name, "::"):
		return name
	}
	return pkg + "::" + name
}

// method types a method call, `INVOCANT->name(...)` or `name INVOCANT (...)`: `Class->new` is a blessed reference of
// Class, and a method of a class named, or of the class a variable's object was made by, is typed as the call of
// `Class::name`. A method named by a variable, an invocant of no known class, and `->&name` are not typed.
func (w *nodeWalk[N]) method(n N, r int) types.Type {
	w.children(n, r)
	rule := ruleText(n.Rule(r))
	var inv N
	var name string
	var args []N
	switch {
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
	default:
		return types.Unknown
	}
	if name == "" {
		return types.Unknown
	}
	class, named := w.classOf(inv)
	if named && name == "new" {
		w.class[n.ID()] = class
		return types.BlessedRef
	}
	if class == "" {
		return types.Unknown
	}
	c, ok := w.callee(class+"::"+name, n.Span().Start)
	if !ok {
		return types.Unknown
	}
	return w.calleeReturns(c, n, args)
}

// classOf is the class an invocant is: a class named by a bareword, and true; or the class the object a scalar holds
// was made by, "" where it is not known.
func (w *nodeWalk[N]) classOf(inv N) (string, bool) {
	u, rule := w.unwrap(inv)
	switch rule {
	case "term ::= BAREWORD", "indirob ::= BAREWORD":
		return strings.TrimSuffix(w.text(u), "::"), true
	}
	if sigil, name, ok := w.variable(inv); ok && sigil == "$" {
		if sym, ok := w.st.Lookup("$" + name); ok {
			return sym.ClassType, false
		}
	}
	return "", false
}
