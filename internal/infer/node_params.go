// ABOUTME: AnalyzeNode's parameter types: a named sub's parameters, typed by what its body hands them to.
// ABOUTME: How a sub unpacks its parameters, and the builtin calls its body makes of them.

package infer

import (
	"strings"

	"tamarou.com/pvm/internal/types"
)

// recordParams records on the sub key the types of its parameters, as paramTypes infers them from body, its
// optsubbody or optsigsubbody, where one of them is known.
func (w *nodeWalk[N]) recordParams(key string, body N) {
	params := w.subParams(body)
	if len(params) == 0 {
		return
	}
	pts := w.paramTypes(body, params)
	for _, pt := range pts {
		if pt != types.Unknown {
			w.st.UpdateParamTypes(key, params, pts)
			return
		}
	}
}

// subParams is a sub's parameters: its signature's scalars, else the scalars `my (...) = @_` unpacks as its first
// statement, else the variables of the `my $v = shift` statements it opens with, else $_[0] where it reads that.
func (w *nodeWalk[N]) subParams(body N) []string {
	var sig []string
	w.each(body, func(n N) {
		for r := range n.Readings() {
			if strings.HasPrefix(ruleText(n.Rule(r)), "sigscalarelem ::=") {
				sig = append(sig, strings.Join(strings.Fields(w.text(n.Child(r, 1))), ""))
			}
		}
	})
	if len(sig) > 0 {
		return sig
	}
	stmts := w.statements(body)
	if len(stmts) == 0 {
		return nil
	}
	if params := w.unpacksArgs(stmts[0]); len(params) > 0 {
		return params
	}
	var params []string
	for _, s := range stmts {
		name := w.shiftParam(s)
		if name == "" {
			break
		}
		params = append(params, name)
	}
	if len(params) == 0 {
		w.each(body, func(n N) {
			if w.isArg0(n) {
				params = []string{"$_[0]"}
			}
		})
	}
	return params
}

// isArg0 reports whether n is `$_[0]`.
func (w *nodeWalk[N]) isArg0(n N) bool {
	u, rule := w.unwrap(n)
	sp := u.Span()
	return nodeRules[rule] == rSubscript && strings.Join(strings.Fields(string(w.src[sp.Start:sp.End])), "") == "$_[0]"
}

// assignment is the left and right of n where n is an assignment, `L = R`.
func (w *nodeWalk[N]) assignment(n N) (l, r N, ok bool) {
	u, rule := w.unwrap(n)
	if rule != "termbinop ::= term ASSIGNOP term" || w.text(u.Child(0, 1)) != "=" {
		return l, r, false
	}
	return u.Child(0, 0), u.Child(0, 2), true
}

// declared is the variables a `my` declares in n, and true, where n is one; otherwise n itself, and false.
func (w *nodeWalk[N]) declared(n N) (N, bool) {
	u, rule := w.unwrap(n)
	if strings.HasPrefix(rule, "myattrterm ::= KW_MY myterm") && w.text(u.Child(0, 0)) == "my" {
		return u.Child(0, 1), true
	}
	return n, false
}

// unpacksArgs is the scalars stmt assigns from @_, `my ($x, $y) = @_` or `($x, $y) = @_`, in order.
func (w *nodeWalk[N]) unpacksArgs(stmt N) []string {
	l, r, ok := w.assignment(stmt)
	if !ok {
		return nil
	}
	if sigil, name, ok := w.variable(r); !ok || sigil != "@" || name != "_" {
		return nil
	}
	l, _ = w.declared(l)
	items, ok := w.parenthesized(l)
	if !ok {
		return nil
	}
	var params []string
	for _, it := range items {
		if sigil, name, ok := w.variable(it); ok && sigil == "$" {
			params = append(params, "$"+name)
		}
	}
	return params
}

// shiftParam is the scalar stmt declares from a shift, `my $v = shift` or `my $v = shift @_`, "" where it is not one.
func (w *nodeWalk[N]) shiftParam(stmt N) string {
	l, r, ok := w.assignment(stmt)
	if !ok {
		return ""
	}
	v, my := w.declared(l)
	if !my {
		return ""
	}
	if name, _, ok := w.builtinCall(r); !ok || name != "shift" {
		return ""
	}
	if sigil, name, ok := w.variable(v); ok && sigil == "$" {
		return "$" + name
	}
	return ""
}

// paramTypes infers params' types from body: each is what the operators and builtins it is handed expect of it,
// every constraint intersected. One nothing constrains is Unknown.
func (w *nodeWalk[N]) paramTypes(body N, params []string) []types.Type {
	slot := make(map[string]int, len(params))
	constraints := make([]types.Type, len(params))
	for i, p := range params {
		slot[p], constraints[i] = i, types.Any
	}
	constrain := func(n N, expected types.Type) {
		if expected == types.Any {
			return
		}
		name := ""
		if sigil, v, ok := w.variable(n); ok {
			name = sigil + v
		} else if w.isArg0(n) {
			name = "$_[0]"
		}
		if i, ok := slot[name]; ok {
			constraints[i] &= expected
		}
	}
	w.each(body, func(n N) {
		for r := range n.Readings() {
			switch nodeRules[ruleText(n.Rule(r))] {
			case rBinop:
				l, rt := n.Child(r, 0), n.Child(r, 2)
				sigs := w.core.candidates(w.text(n.Child(r, 1)), "infix", w.shape(l)+w.shape(rt), w.ctx[n.ID()])
				if len(sigs) > 0 {
					constrain(l, builtinArgType(sigs, 0))
					constrain(rt, builtinArgType(sigs, 1))
				}
			case rBuiltin:
				name, args, _ := w.builtinCall(n)
				if sigs := w.core.builtin(name); len(sigs) > 0 {
					for i, a := range args {
						constrain(a, builtinArgType(sigs, i))
					}
				}
			}
		}
	})
	for i := range constraints {
		if constraints[i] == types.Any {
			constraints[i] = types.Unknown
		}
	}
	return constraints
}

// builtinCall is the name, without `CORE::`, and arguments of n where n is a call of a builtin.
func (w *nodeWalk[N]) builtinCall(n N) (string, []N, bool) {
	u, rule := w.unwrap(n)
	if nodeRules[rule] != rBuiltin {
		return "", nil, false
	}
	var args []N
	for i := 1; i < u.Children(0); i++ {
		switch c := u.Child(0, i); c.Symbol() {
		case "expr", "optexpr", "listexpr", "optlistexpr", "term":
			args = append(args, w.items(c)...)
		}
	}
	return strings.TrimPrefix(w.text(u.Child(0, 0)), "CORE::"), args, true
}

// succeeded is actual, the type of n, as a slot judges it when n is a call
// to a builtin: without the Undef CORE.tpm says it gives only when it
// fails, its Maybe[T] return. fileno is Int|Undef, undef for a closed handle,
// and perl 5.42 -w is silent on `fileno(STDOUT) . ">"`; read, getsockopt
// and prototype are the same. A builtin the file overrides is a user sub. `scalar` hands on its argument's result.
// A type that is only Undef, `undef()`'s, is kept, and so is anything
// that is no builtin's result. It is a second chance, never a rewrite: a Scalar or an
// Any satisfies a slot as it is.
//
// A call to a sub of this file whose every returned value is a builtin's
// result is judged so too: perl 5.42 -w is silent on `sub xfileno {
// return fileno $_[0] } xfileno(\*STDOUT) == 1`.
//
// Only a call's own result is judged so; a variable that holds one,
// `my $fd = fileno(STDOUT); $fd . ">"`, is still judged with its Undef.
func (w *nodeWalk[N]) succeeded(n N, actual types.Type) types.Type {
	if items, ok := w.parenthesized(n); ok && len(items) == 1 {
		return w.succeeded(items[0], actual)
	}
	name, args, ok := w.builtinCall(n)
	if !ok {
		return actual
	}
	if name == "scalar" && len(args) == 1 {
		return w.succeeded(args[0], actual)
	}
	if !w.core.failureUndef[name] || actual&^types.Undef == 0 {
		return actual
	}
	return actual &^ types.Undef
}
