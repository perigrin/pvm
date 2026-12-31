// ABOUTME: What an editor asks of an analysis by byte: the type there, where the name there is declared, and the outline.
// ABOUTME: A name's declaration is the one in scope where perl compiles it, so two subs' `$k` are told apart.

package flow

import (
	"bytes"
	"cmp"
	"regexp"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/types"
)

// SymbolKind is what a declaration declares.
type SymbolKind uint8

const (
	SymVariable SymbolKind = iota
	SymSubroutine
	SymPackage
)

// Symbol is a name that the file declares, and the bytes of its declaration.
type Symbol struct {
	Name               string
	Kind               SymbolKind
	StartByte, EndByte uint32

	full string // of a package's sub
}

func symbol(name string, kind SymbolKind, at cst.Span) Symbol {
	return Symbol{Name: name, Kind: kind, StartByte: uint32(at.Start), EndByte: uint32(at.End)}
}

// naming is what a node names: a variable, `@a` for the `$a` of `$a[0]`, or a sub. at is where that is declared, empty
// where nothing in the file declares it. sub is the full name of a package's sub, which may be declared after the call.
type naming struct {
	name, sub string
	at        cst.Span
	declares  bool // it is the declaration itself
}

func (n naming) variable() bool { return n.name != "" && strings.IndexByte("$@%", n.name[0]) >= 0 }

// declaredAt notes that n declares name.
func (c *compiler) declaredAt(n node, name string, kind SymbolKind) {
	c.declares[n] = symbol(name, kind, n.Span())
	c.named[n] = naming{name: name, at: n.Span(), declares: true}
}

// nameVariable notes that n names the variable name.
func (c *compiler) nameVariable(n node, name string) {
	c.named[n] = naming{name: name}
	if x := c.find(name); x != nil {
		c.named[n] = naming{name: name, at: x.at}
	}
}

// nameSub notes that n names the sub name in a call.
func (c *compiler) nameSub(n node, name string) {
	named := naming{name: name, sub: qualify(colons(name), c.pkg)}
	if x := c.find("&" + colons(name)); x != nil {
		named.at, named.sub = x.at, ""
		if x.ours {
			named.sub = x.sub
		}
	}
	c.named[n] = named
}

// tokenNames find the variable in the one token that `$#a`, `$#{a}` or `$#$r` is, and `<$fh>`: its sigil, "" for an
// array's, and its name.
var tokenNames = []*regexp.Regexp{
	regexp.MustCompile(`^\$#\s*\{?\s*(\$?)\$*([\w:']+)`),
	regexp.MustCompile(`^<(\$)(\w+)>$`),
}

// nameInToken notes the variable that n, one token, has in it.
func (c *compiler) nameInToken(n node) {
	if at := c.src[n.Span().Start:]; bytes.HasPrefix(at, []byte("$#")) || bytes.HasPrefix(at, []byte("<$")) {
		s := c.text(n)
		for _, form := range tokenNames {
			if m := form.FindStringSubmatch(s); m != nil {
				c.nameVariable(n, cmp.Or(m[1], "@")+m[2])
			}
		}
	}
}

// valued is the symbols whose type is that of a value written there. A statement's, a list's or a declaration's says
// nothing of the word under the cursor.
var valued = map[string]bool{
	"term": true, "termbinop": true, "termdo": true, "termeqop": true, "termrelop": true, "termunop": true, "myterm": true,
	"scalar": true, "ary": true, "hsh": true, "arylen": true, "subscripted": true, "listop": true, "anonymous": true,
	"eqopchain": true, "relopchain": true, "amper": true, "star": true,
}

// left is the readings of n that are left.
func (c *compiler) left(n node) []int {
	if n.Readings() == 1 {
		return []int{0}
	}
	return c.kept[n]
}

// at is the values over byte off, the innermost last, and the innermost name there. Where the readings of a node put
// different nodes over off, it ends at what all of them hold.
func (c *compiler) at(root node, off int) (values []cst.Span, named naming) {
	n := root
	for {
		m, ok := c.named[n]
		switch sym := n.Symbol(); {
		case ok && !m.variable(): // the value of a call is of all of it
		case sym == "stmtseq" || sym == "subsignature": // in a sub's body, past the value the sub is
			values, named = nil, naming{}
		case valued[sym], ok, is(n, "expr ::= expr ANDOP expr", "expr ::= expr OROP expr"):
			values = append(values, n.Span())
		}
		if ok {
			named = m
		}
		next, found := n, false
		for _, r := range c.left(n) {
			over := slices.IndexFunc(kids(n, r), func(k node) bool { return k.Span().Start <= off && off < k.Span().End })
			if over < 0 || found && n.Child(r, over) != next {
				return values, named
			}
			next, found = n.Child(r, over), true
		}
		if !found {
			return values, named
		}
		n = next
	}
}

// TypeAt is the type of the innermost value written over byte off, as the code around it finds it: false where there
// is none, and where no run comes to it. That of an array or a hash is what it is, on the name of `$a[0]` too, that of a
// declaration what may be put there, and that of a call which was not read any value.
func (a *Analysis) TypeAt(off int) (string, bool) {
	values, named := a.names.at(a.SPPF.Root(), off)
	switch {
	case strings.HasPrefix(named.name, "@"):
		return "Array", true
	case strings.HasPrefix(named.name, "%"):
		return "Hash", true
	case named.declares:
		return Scalar.String(), true
	case a.GaveUp():
		return "", false
	}
	for _, v := range slices.Backward(values) {
		if t, met, reached := a.typeOf(v); met {
			return t.String(), reached
		}
	}
	return "", false
}

// typeOf is the type of what bytes v say. met is whether the program has it at all, and reached whether a run comes to it.
func (a *Analysis) typeOf(v cst.Span) (t Type, met, reached bool) {
	for _, x := range a.run.values {
		if x.start != v.Start || x.end != v.End {
			continue
		}
		met = true
		if x.kind == resultOf && x.is == 0 {
			x.block = a.run.ops[x.op].block // what follows a die is another one
		}
		if !a.run.reached(x.block) {
			continue
		}
		reached = true
		got := one(x.is)
		switch {
		case x.is != 0:
		case x.kind == literal:
			got = one(x.fixed.members())
		case x.kind == variable:
			got = single(a.run.before(x.block, x.at, x.v).value)
		default:
			got = a.run.result(x.op)
		}
		if x.keep != everything && x.is == 0 {
			got = single(a.run.scalar(got).of(got.Members & x.keep))
		}
		t = join(t, got)
	}
	if t.Members != Void {
		t.Members &^= Void
	}
	return only(t), met, reached
}

// only is t, or the value that it has where it is a list of one.
func only(t Type) Type {
	if t.list != nil && t.list.rest.none() && len(t.list.at) == 1 && t.list.sure == 1 {
		return single(t.list.at[0])
	}
	return t
}

// DefinitionAt is the declaration, in this file, of the variable or sub named over byte off. A string, a here-document
// and a pattern are one token each, so a variable in one is not found.
func (a *Analysis) DefinitionAt(off int) (Symbol, bool) {
	_, named := a.names.at(a.SPPF.Root(), off)
	if named.sub != "" {
		for _, s := range slices.Backward(a.Outline()) {
			if s.full == named.sub {
				return s, true
			}
		}
		return Symbol{}, false
	}
	kind := SymSubroutine
	if named.variable() {
		kind = SymVariable
	}
	return symbol(named.name, kind, named.at), named.at != cst.Span{}
}

// Outline is each declaration in the file once, in the order of the source, a sub by the name its declaration writes.
func (a *Analysis) Outline() []Symbol {
	var out []Symbol
	seen := map[node]bool{}
	var visit func(n node)
	visit = func(n node) {
		if seen[n] {
			return
		}
		seen[n] = true
		if s, ok := a.names.declares[n]; ok {
			out = append(out, s)
		}
		for _, r := range a.names.left(n) {
			for _, k := range kids(n, r) {
				visit(k)
			}
		}
	}
	visit(a.SPPF.Root())
	slices.SortFunc(out, func(x, y Symbol) int {
		return cmp.Or(cmp.Compare(x.StartByte, y.StartByte), cmp.Compare(x.EndByte, y.EndByte), cmp.Compare(x.Name, y.Name))
	})
	return slices.Compact(out)
}

// --- what the warning on a loop that changes its array asks ---

// Settled is the reading of n that perl takes, or one that says the same.
func (a *Analysis) Settled(n cst.SPPFNode) (reading int, ok bool) {
	reading, ok = a.settled[n]
	return reading, ok || n.Readings() == 1
}

// NameOf is the variable or the sub that n names, and where that is declared: empty where nothing in the file declares it.
func (a *Analysis) NameOf(n cst.SPPFNode) (name string, at cst.Span) {
	m := a.names.named[n]
	return m.name, m.at
}

// NeverReturns is whether n is a call that never comes back, by what is declared of it: one of die, or a `return`.
func (a *Analysis) NeverReturns(n cst.SPPFNode) bool { return a.names.never[n] }

// leaves notes that n calls name, which sigs declare, where that never comes back.
func (c *compiler) leaves(n node, name string, sigs []types.Signature) {
	comesBack := func(s types.Signature) bool { return s.Returns != types.None }
	if name == "return" || len(sigs) > 0 && !slices.ContainsFunc(sigs, comesBack) {
		c.never[n] = true
	}
}

// WritesLoopVar is whether something in the foreach loop n may write its variable by name, or by that of a loop over it.
func (a *Analysis) WritesLoopVar(n cst.SPPFNode) bool {
	in := func(op *Op) bool { return n.Span().Start <= op.Start && op.End <= n.Span().End }
	var own []varID
	for id := range a.run.ops {
		if op := &a.run.ops[id]; op.Kind == opTurn && op.Start == n.Span().Start && op.End == n.Span().End {
			own = append(own, op.writes...)
		}
	}
	names := func(v varID) bool { return slices.Contains(own, v) }
	return len(own) == 0 || a.GaveUp() || slices.ContainsFunc(a.run.ops, func(op Op) bool {
		return in(&op) && op.Kind != opTurn && slices.ContainsFunc(op.writes, func(v varID) bool {
			return names(v) || slices.ContainsFunc(a.run.vars[v].standsFor.vars, names)
		})
	})
}
