// ABOUTME: When an undef a variable was given stops being certain: a call, an alias or a `defer` may have replaced it.
// ABOUTME: Such a variable is open, a Scalar of which nothing is reported; what the code that ran does is not followed.

package infer

import (
	"cmp"
	"regexp"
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
	// replaced is the qualified name of each sub the file defines twice, or whose glob it assigns to: which of them a call
	// finds is not known.
	replaced map[string]bool
	// handle is just past the first `open(my $h, ">", \$buf)`, whose handle writes $buf later; 0 for none.
	handle int
	// jumps is whether a sub or a block given to a call has a jump that leaves the loop its caller is in.
	jumps bool
}

// turn is what a turn of the loop whose body ends at end may write out of sight, as opensIn gathers it.
type turn struct {
	end    int
	opened []scopedName
}

// placed is a span, a declaration, or a use of a scalar: a write out of sight, or with ref a reference taken. One with
// pkg starts a package, and one with code gives the sub of that name a body, or with ref another.
type placed struct {
	cst.Span
	name, pkg, code string
	sub, decl, ref  bool
}

// findOutOfSight fills w.hidden from the whole file.
func (w *nodeWalk[N]) findOutOfSight() {
	h := outOfSight{inSub: map[int]bool{}, taken: map[int]int{}, global: map[string]bool{}, ours: map[int]bool{}, replaced: map[string]bool{}}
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
			case rPackage:
				all = append(all, placed{Span: c.Span(), pkg: w.text(c.Child(r, 1))})
			case rSub:
				h.jumps = h.jumps || w.jumpsOutOf(c, r)
				all = append(all, placed{Span: c.Span(), sub: true})
				if h := w.subHead(c, r); h.hasBody && h.name != "" && !h.lexical && !h.method {
					all = append(all, placed{Span: c.Span(), code: h.name})
				}
			case rAnonSub:
				h.jumps = h.jumps || w.jumpsOutOf(c, r)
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
			case rBuiltin:
				if name, _, _ := w.builtinCall(c); name == "open" && w.givesCode(c) && h.handle == 0 {
					h.handle = c.Span().End
				}
			case rCall:
				_, args := w.callParts(c, r)
				for _, a := range args { // the sub may write each
					scalars(false)(a)
				}
				for i := range c.Children(r) {
					if b := c.Child(r, i); b.Symbol() == "block" {
						h.jumps = h.jumps || w.jumpsOut(b)
						all = append(all, placed{Span: b.Span(), sub: true})
					}
				}
			case rAssign:
				w.each(c.Child(r, 0), func(g N) {
					if name, ok := w.globName(g); ok {
						all = append(all, placed{Span: g.Span(), code: name, ref: true})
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
	var around, packages []placed
	defined := map[string]int{} // by where the last body of each starts, since each reading of a node has it
	for _, p := range all {
		around = slices.DeleteFunc(around, func(a placed) bool { return a.End <= p.Start })
		end := len(w.src)
		if len(around) > 0 {
			end = around[len(around)-1].End
		}
		switch {
		case p.pkg != "":
			if w.src[p.End-1] != '}' { // `package P;` is in force to the end of the block around it
				p.End = end
			}
			packages = append(packages, p)
		case p.code != "":
			pkg := "main"
			for _, k := range packages {
				if p.Start < k.End {
					pkg = k.pkg
				}
			}
			q := qualify(colons(p.code), pkg)
			at, twice := defined[q]
			if p.ref || twice && at != p.Start {
				h.replaced[q] = true
			}
			if !p.ref {
				defined[q] = p.Start
			}
		case p.name == "":
			around = append(around, p)
		case p.decl:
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

// globName is the name of the glob n is, `*f` or `*main::f`.
func (w *nodeWalk[N]) globName(n N) (string, bool) {
	if n.Readings() == 0 || nodeRules[ruleText(n.Rule(0))] != rGlob {
		return "", false
	}
	sp := n.Child(0, 1).Span()
	return strings.Trim(string(w.src[sp.Start:sp.End]), "{} "), true
}

// open leaves each scalar in force that which picks a Scalar where it is certain to hold undef, or does on one path:
// what it holds is not known from here on. While opensIn asks, it only notes each.
func (w *nodeWalk[N]) open(which func(name string, sym Symbol) bool) {
	for s := w.st.current; s != nil; s = s.parent {
		for name, sym := range s.symbols {
			if name[0] != '$' || !w.certainUndef(sym) || !which(name[1:], sym) {
				continue
			}
			if w.turn != nil {
				w.turn.opened = append(w.turn.opened, scopedName{s, name})
			} else {
				sym.opened, sym.Type, sym.undefAt, sym.ClassType, sym.earlierTurn, sym.carried = sym.Type, types.Scalar, 0, "", 0, false
				w.st.set(scopedName{s, name}, sym)
			}
		}
	}
}

// certainUndef is whether sym, a variable, holds an undef that is more than possible.
func (w *nodeWalk[N]) certainUndef(sym Symbol) bool {
	return sym.Kind == SymVariable && sym.Type&types.Undef != 0 && !types.IsSubtype(types.Scalar, sym.Type) && !w.onlyPossible(sym)
}

// opens opens what reading r of n, a call, a builtin, an assignment or a pattern, may write out of sight once it has run.
func (w *nodeWalk[N]) opens(n N, r int) {
	end := n.Span().End
	switch nodeRules[ruleText(n.Rule(r))] {
	case rCall:
		name, args := w.callParts(n, r)
		if c, _ := w.callee(name, n.Span().Start); len(c.sigs) > 0 { // one a .tpm declares is taken not to write its arguments
			if w.givesCode(n) || slices.ContainsFunc(args, w.holdsRef) {
				w.openCall(end)
			}
			return
		}
		if !w.readsArgs(name, n.Span().Start) {
			w.openVars(args...)
		}
		w.openCall(end)
	case rMethod:
		_, _, args := w.methodParts(n, r)
		w.openVars(args...)
		w.openCall(end)
	case rAssign:
		l := n.Child(r, 0)
		if u, rule := w.unwrap(l); strings.HasPrefix(rule, "myattrterm ::= KW_MY") {
			l = u.Child(0, 1)
		}
		w.openWritten(l)
	case rPattern:
		if text := w.text(n); evaluates(text) {
			w.openText(text, end)
		}
	case rBuiltin:
		w.opensBuiltin(n, r)
	}
}

// codeBlock is a block a string interpolates that is more than a name or a variable: `@{[f()]}`.
var codeBlock = regexp.MustCompile(`[@$]\{\s*[^\s\w^$}][^}]*`)

// opensBuiltin is opens for a builtin: what `sort NAME` calls, a string for eval or one that interpolates code runs, a
// reference given to it is to, or it writes through a reference or in another package.
func (w *nodeWalk[N]) opensBuiltin(n N, r int) {
	head, end := n.Child(r, 0), n.Span().End
	if head.Symbol() == "FUNC" && n.Children(r) == 1 {
		for _, code := range codeBlock.FindAllString(w.text(head), -1) {
			w.openText(code, end)
		}
		return
	}
	name, args, _ := w.builtinCall(n)
	if name == "sort" {
		for i := range n.Children(r) {
			if c := n.Child(r, i); c.Symbol() == "indirob" {
				w.openCall(c.Span().Start)
			}
		}
	}
	if w.runsText(n, args) {
		if w.turn == nil {
			w.jump("last", anyLoop)
		}
		w.open(func(string, Symbol) bool { return true })
	}
	for i, a := range args {
		if u, rule := w.unwrap(a); nodeRules[rule] == rRefgen {
			w.openVars(u.Child(0, 1))
		}
		if slices.Contains(w.core.writes[name], i) && strings.HasPrefix(string(w.src[a.Span().Start:a.Span().End]), "$") {
			w.openWritten(a)
		}
	}
	if w.hidden.handle > 0 && w.hidden.handle < end {
		w.open(func(_ string, sym Symbol) bool {
			at := int(sym.StartByte)
			taken, ok := w.hidden.taken[at]
			return w.hidden.inSub[at] || ok && taken < w.hidden.handle
		})
	}
}

// opensIn is each scalar that code of body, a loop's, may write out of sight, which a turn finds as the one before left it.
func (w *nodeWalk[N]) opensIn(body []N) []scopedName {
	certain := false
	for s := w.st.current; s != nil && !certain; s = s.parent {
		for name, sym := range s.symbols {
			certain = certain || name[0] == '$' && w.certainUndef(sym)
		}
	}
	if !certain || len(body) == 0 {
		return nil
	}
	t, around := &turn{end: body[len(body)-1].Span().End}, w.turn
	w.turn = t
	for _, b := range body {
		w.openNames(w.writtenIn(b))
		w.each(b, func(c N) {
			for r := range c.Readings() {
				w.opens(c, r)
			}
		})
	}
	w.turn = around
	return t.opened
}

// holdsRef is whether n names a variable that holds a reference, or a hash, which may hold one: to what a sub writes, or
// to the sub.
func (w *nodeWalk[N]) holdsRef(n N) (found bool) {
	w.each(n, func(c N) {
		if sigil, name, ok := w.variable(c); ok && !found {
			sym, held := w.st.Lookup(sigil + name)
			found = sigil == "%" || held && sigil == "$" && sym.Type != types.Unknown && types.IsSubtype(sym.Type, types.Ref)
		}
	})
	return found
}

// openCall opens each scalar a call at byte pos may write unseen: one a sub writes or holds a reference to, a package's
// that a sub may write by any name, and one a reference was taken to before.
func (w *nodeWalk[N]) openCall(pos int) {
	if w.turn != nil {
		pos = w.turn.end // a turn before took each reference of the body
	}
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
	w.openNames(names)
}

// openNames opens each scalar of names, which have their sigils.
func (w *nodeWalk[N]) openNames(names map[string]bool) {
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
			global[scalarName(name)] = true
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
	if w.turn != nil {
		pos = w.turn.end
	}
	w.open(func(name string, sym Symbol) bool {
		at := int(sym.StartByte)
		taken, ok := w.hidden.taken[at]
		return w.hidden.ours[at] && global[scalarName(name)] || deref && (w.hidden.inSub[at] || ok && taken < pos)
	})
}

// readsArgs is whether the sub name, called at byte pos, is one of this file that leaves what it is given as it is:
// nothing in its body may write its @_, as mayWrite says, or hands it to a block by $_.
func (w *nodeWalk[N]) readsArgs(name string, pos int) bool {
	q := qualify(colons(name), w.pkg)
	body, own := w.fileSubs()[q]
	if _, lexical := w.lexicalSub(name, pos); !own || lexical || w.hidden.replaced[q] {
		return false
	}
	if _, imported := w.imported(name, pos); imported || w.mayWrite(body, "@_") { // shortcut: `sub f :lvalue { $_[0] }` is missed
		return false
	}
	reads := true
	w.each(body, func(c N) {
		if name, args, ok := w.builtinCall(c); ok {
			reads = reads && !w.runsText(c, args)
			if _, lists := w.core.blockFirst(strings.TrimPrefix(name, "CORE::")); lists {
				reads = reads && !slices.ContainsFunc(args, func(a N) bool { return slices.Contains(w.holders(a), "@_") })
			}
		}
	})
	return reads
}

// runsText is whether n, a call of a builtin given args, is an eval of a string that may write something.
func (w *nodeWalk[N]) runsText(n N, args []N) bool {
	if name, _, _ := w.builtinCall(n); name != "eval" {
		return false
	}
	u, _ := w.unwrap(n)
	return u.Child(0, u.Children(0)-1).Symbol() != "block" && !(len(args) == 1 && w.writesNone(args[0]))
}

// writesNone is whether the string n, which eval runs, is written out and has no code that writes.
func (w *nodeWalk[N]) writesNone(n N) bool {
	code, ok := w.literalContent(n)
	if text := string(w.src[n.Span().Start:n.Span().End]); !ok && strings.HasPrefix(text, `"`) { // one that only escapes is a string that interpolates to the lexer
		code = strings.NewReplacer(`\$`, "$", `\@`, "@").Replace(text)
		ok = !strings.ContainsAny(strings.NewReplacer(`\$`, "", `\@`, "").Replace(text), "$@")
	}
	return ok && !w.mayCall(code) && !assigns(code)
}

// word is a bare word of code, with the sigil before a variable's.
var word = regexp.MustCompile(`[$@%&]?[A-Za-z_][\w:]*`)

// mayCall is whether code, text no parse has read, may call a sub, or a builtin that writes what it is given.
// shortcut: by its characters, so a word in a string of it counts; parse the text when more of it matters.
func (w *nodeWalk[N]) mayCall(code string) bool {
	return strings.ContainsAny(code, "&(") || strings.Contains(code, "->") || slices.ContainsFunc(word.FindAllString(code, -1), func(v string) bool {
		_, own := w.fileSubs()[qualify(colons(v), w.pkg)]
		return own || len(w.core.writes[v]) > 0 || aliasedSlot(w.core.builtin(v), 0)
	})
}

// assigns is whether code, text no parse has read, may assign to a variable.
func assigns(code string) bool {
	return strings.Contains(code, "=") || strings.Contains(code, "++") || strings.Contains(code, "--")
}

// evaluates is whether the pattern text holds code: `s/a/f()/e`, `/a(?{ f() })/`.
func evaluates(text string) bool {
	flags := text[len(strings.TrimRight(text, "abcdefghijklmnopqrstuvwxyz")):]
	return quoteOp(text) == "s" && strings.Contains(flags, "e") || strings.Contains(text, "(?{") || strings.Contains(text, "(??{")
}

// named is a scalar in code no parse has read.
var named = regexp.MustCompile(`\$\{?\s*([\w:]+)`)

// openText opens what code at byte pos, text no parse has read, may write.
func (w *nodeWalk[N]) openText(code string, pos int) {
	if w.mayCall(code) {
		w.openCall(pos)
	}
	if !assigns(code) {
		return
	}
	names := map[string]bool{}
	for _, m := range named.FindAllStringSubmatch(code, -1) {
		names[scalarName(m[1])] = true
	}
	w.open(func(name string, _ Symbol) bool { return names[scalarName(name)] })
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
