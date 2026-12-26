// ABOUTME: When an undef a variable was given stops being certain: a call, an alias or a `defer` may have replaced it.
// ABOUTME: Such a variable is open, a Scalar of which nothing is reported; what the code that ran does is not followed.

package infer

import (
	"cmp"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/types"
)

// outOfSight is the scalars that code may write where the walk does not see it, by where each is declared.
type outOfSight struct {
	// inSub is those a sub or a block given to a call writes, or takes a reference to, from around it.
	inSub map[int]bool
	// taken is where the first reference to each other is taken.
	taken map[int]int
	// global is the bare names of the package variables a sub writes, and of what else no declaration here explains.
	global map[string]bool
	// ours is where an `our` declares each.
	ours map[int]bool
	// globs is the bare name of each glob the file assigns to.
	globs map[string]bool
}

// placed is a span, a declaration, or a use of a scalar: a write out of sight, or with ref a reference taken.
type placed struct {
	cst.Span
	name           string
	sub, decl, ref bool
}

// findOutOfSight fills w.hidden from the whole file.
func (w *nodeWalk[N]) findOutOfSight() {
	h := outOfSight{inSub: map[int]bool{}, taken: map[int]int{}, global: map[string]bool{}, ours: map[int]bool{}, globs: map[string]bool{}}
	var all []placed
	scalars := func(ref bool) func(N) {
		return func(n N) {
			w.each(n, func(c N) {
				if sigil, name, ok := w.variable(c); ok && sigil == "$" && w.aggregate[c.ID()] == "" {
					all = append(all, placed{Span: c.Span(), name: name, ref: ref})
				}
			})
		}
	}
	w.writes(w.root, scalars(false))
	w.each(w.root, func(c N) {
		if c.Symbol() == "my_scalar" { // a foreach's, or a catch's
			if _, name, ok := w.variable(c); ok {
				all = append(all, placed{Span: c.Span(), name: name, decl: true})
			}
		}
		for r := range c.Readings() {
			switch nodeRules[ruleText(c.Rule(r))] {
			case rBlock, rFor, rIf, rWhile:
				all = append(all, placed{Span: c.Span()})
			case rSub, rAnonSub:
				all = append(all, placed{Span: c.Span(), sub: true})
			case rMy:
				vars := []N{c.Child(r, 1)}
				if items, ok := w.parenthesized(c.Child(r, 1)); ok {
					vars = items
				}
				for _, v := range vars {
					if sigil, name, ok := w.variable(v); ok && sigil == "$" {
						all = append(all, placed{Span: v.Span(), name: name, decl: true})
						if w.text(c.Child(r, 0)) == "our" {
							h.ours[v.Span().Start] = true
						}
					}
				}
			case rSigVar:
				if v := strings.Join(strings.Fields(w.text(c.Child(r, 1))), ""); len(v) > 1 && v[0] == '$' {
					all = append(all, placed{Span: c.Child(r, 1).Span(), name: v[1:], decl: true})
				}
			case rRefgen:
				scalars(true)(c.Child(r, 1))
			case rCall:
				_, args := w.callParts(c, r)
				for _, a := range args {
					scalars(true)(a)
				}
				for i := range c.Children(r) {
					if b := c.Child(r, i); b.Symbol() == "block" {
						all = append(all, placed{Span: b.Span(), sub: true})
					}
				}
			case rAssign:
				w.each(c.Child(r, 0), func(g N) {
					if name, ok := w.globName(g); ok {
						h.globs[name] = true
					}
				})
			}
		}
	})
	slices.SortStableFunc(all, func(a, b placed) int {
		decl := 0 // a `my` is in force for its own assignment here
		if a.decl != b.decl {
			decl = 1
			if a.decl {
				decl = -1
			}
		}
		return cmp.Or(a.Start-b.Start, b.End-a.End, decl)
	})
	type decl struct{ at, end int }
	decls := map[string][]decl{}
	var around []placed
	for _, p := range all {
		around = slices.DeleteFunc(around, func(a placed) bool { return a.End <= p.Start })
		switch {
		case p.name == "":
			around = append(around, p)
		case p.decl:
			end := len(w.src)
			if len(around) > 0 {
				end = around[len(around)-1].End
			}
			decls[p.name] = append(decls[p.name], decl{p.Start, end})
		default:
			sub := -1 // where the innermost sub around the use starts
			for _, a := range around {
				if a.sub {
					sub = a.Start
				}
			}
			at := -1
			for _, d := range slices.Backward(decls[p.name]) {
				if p.Start < d.end {
					at = d.at
					break
				}
			}
			switch {
			case at < 0 || h.ours[at]:
				if sub >= 0 || p.ref {
					h.global[scalarName(p.name)] = true
				}
			case at < sub:
				h.inSub[at] = true
			case p.ref:
				if _, seen := h.taken[at]; !seen {
					h.taken[at] = p.Start
				}
			}
		}
	}
	w.hidden = h
}

// scalarName is the bare name of the package scalar name.
func scalarName(name string) string { return bareName(strings.ReplaceAll(name, "'", "::")) }

// globName is the bare name of the glob n is, `*f` or `*main::f`.
func (w *nodeWalk[N]) globName(n N) (string, bool) {
	if n.Readings() == 0 || nodeRules[ruleText(n.Rule(0))] != rGlob {
		return "", false
	}
	sp := n.Child(0, 1).Span()
	return scalarName(strings.Trim(string(w.src[sp.Start:sp.End]), "{} ")), true
}

// open leaves each scalar in force that which picks a Scalar where it is certain to hold undef, or does on one path:
// what it holds is not known from here on.
func (w *nodeWalk[N]) open(which func(name string, sym Symbol) bool) {
	for s := w.st.current; s != nil; s = s.parent {
		for name, sym := range s.symbols {
			if name[0] == '$' && w.certainUndef(sym) && which(name[1:], sym) {
				sym.Type, sym.undefAt, sym.ClassType, sym.earlierTurn = types.Scalar, 0, "", 0
				w.st.set(scopedName{s, name}, sym)
			}
		}
	}
}

// certainUndef is whether sym, a variable, holds an undef that is more than possible.
func (w *nodeWalk[N]) certainUndef(sym Symbol) bool {
	return sym.Kind == SymVariable && sym.Type&types.Undef != 0 && !types.IsSubtype(types.Scalar, sym.Type) && !w.onlyPossible(sym)
}

// openCall opens each scalar a call at byte pos may write unseen: one a sub writes or holds a reference to, a package's
// that a sub may write by any name, and one a reference was taken to before.
func (w *nodeWalk[N]) openCall(pos int) {
	w.open(func(name string, sym Symbol) bool {
		at := int(sym.StartByte)
		taken, ok := w.hidden.taken[at]
		return w.hidden.inSub[at] || ok && taken < pos || w.hidden.ours[at] && w.hidden.global[scalarName(name)]
	})
}

// openVars opens each scalar among ns, which something may have written through another name.
func (w *nodeWalk[N]) openVars(ns ...N) {
	names := map[string]bool{}
	for _, n := range ns {
		for _, h := range w.holders(w.assignedVar(n)) {
			names[h] = true
		}
	}
	if len(names) > 0 {
		w.open(func(name string, _ Symbol) bool { return names["$"+name] })
	}
}

// openWritten opens what an assignment to l may write under another name: the package's scalar that a variable or a glob
// names, or, through a reference, any that one was taken to.
func (w *nodeWalk[N]) openWritten(l N) {
	global, deref := map[string]bool{}, false
	items, list := w.parenthesized(l)
	if !list {
		items = []N{l}
	}
	for _, i := range items {
		u, rule := w.unwrap(i)
		if name, ok := w.globName(u); ok {
			global[name] = true
		} else if sigil, name, ok := w.variable(w.assignedVar(i)); ok {
			if sym, held := w.st.Lookup(sigil + name); sigil == "$" && (!held || w.hidden.ours[int(sym.StartByte)]) {
				global[scalarName(name)] = true
			}
		} else if nodeRules[rule] != rSubscript {
			deref = true
		}
	}
	if len(global) == 0 && !deref {
		return
	}
	pos := l.Span().Start
	w.open(func(name string, sym Symbol) bool {
		at := int(sym.StartByte)
		taken, ok := w.hidden.taken[at]
		return w.hidden.ours[at] && global[scalarName(name)] || deref && (w.hidden.inSub[at] || ok && taken < pos)
	})
}

// givesCode is whether the call n is given code or a reference, by which a sub a .tpm declares may
// write what it is not given: `first(sub { ... }, @l)`, `GetOptions('x' => \$x)`.
func (w *nodeWalk[N]) givesCode(n N) (found bool) {
	w.each(n, func(c N) {
		for r := range c.Readings() {
			switch nodeRules[ruleText(c.Rule(r))] {
			case rAnonSub, rRefgen, rBlock:
				found = true
			}
		}
	})
	return found
}

// mayLeave is whether code of n before byte at may leave it: a call, which may die, or a statement that does.
func (w *nodeWalk[N]) mayLeave(n N, at int) (found bool) {
	w.each(n, func(c N) {
		if found || c.Span().Start >= at {
			return
		}
		for r := range c.Readings() {
			switch nodeRules[ruleText(c.Rule(r))] {
			case rCall, rMethod, rLoopex:
				found = true
			case rBuiltin:
				name, _, _ := w.builtinCall(c)
				found = found || name == "require" || name == "do" || w.exits(c)
			}
		}
	})
	return found
}

// leftEarly walks body, the block of an eval or a try, by walk, and gives what each variable held before it that the
// body gives a certain undef only after code that may leave it.
func (w *nodeWalk[N]) leftEarly(body N, walk func()) map[scopedName]Symbol {
	w.st.PushFrame()
	walk()
	early := map[scopedName]Symbol{}
	sp := body.Span()
	for v, was := range w.st.Touched() {
		if !v.scope.open || v.name[0] != '$' || !w.certainUndef(v.scope.symbols[v.name]) || w.certainUndef(was) {
			continue
		}
		at := v.scope.symbols[v.name].undefAt - 1
		if at < sp.Start || at >= sp.End {
			at = sp.End
		}
		if w.mayLeave(body, at) {
			early[v] = was
		}
	}
	w.st.PopFrame()
	return early
}
