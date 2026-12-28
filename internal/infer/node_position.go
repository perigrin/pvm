// ABOUTME: What an editor asks of an analysis by byte: the type there, where the name there is declared, and the file's outline.
// ABOUTME: A name's declaration is the one in scope where the walk read it, so two subs' `$k` are told apart.

package infer

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/types"
)

// nodeName is what a node that names something names: a variable, `@a` for the `$a` of `$a[0]`, or a sub.
type nodeName struct {
	name string
	// typ is the type of a variable the node's own type is not: an aggregate an element is taken of.
	typ types.Type
	// decl is where the variable or lexical sub is declared, empty where nothing in the file declares it.
	decl cst.Span
	// sub is the qualified name of a package's sub, which may be declared after the call.
	sub string
}

// nameVar notes that n names the variable name, of type typ where n's own type is another's.
func (w *nodeWalk[N]) nameVar(n N, name string, typ types.Type) {
	w.names[n.ID()] = nodeName{name: strings.TrimSuffix(name, pendingMark), typ: typ, decl: w.st.declaration(name)}
}

// nameSub notes that n names the sub name in a call at byte pos.
func (w *nodeWalk[N]) nameSub(n N, name string, pos int) {
	if name == "" {
		return
	}
	named := nodeName{name: name, sub: qualify(colons(name), w.pkg)}
	if sym, ok := w.lexicalSub(name, pos); ok {
		named.sub, named.decl = sym.our, cst.Span{Start: int(sym.StartByte), End: int(sym.EndByte)}
	}
	w.names[n.ID()] = named
}

// arylenName and readlineName find the variable in the one token `$#a`, `$#{a}` or `$#$r` is, and `<$fh>`: its
// sigil, "" for an array's, and its name.
var (
	arylenName   = regexp.MustCompile(`^\$#\s*\{?\s*(\$?)\$*([\w:']+)`)
	readlineName = regexp.MustCompile(`^<(\$)(\w+)>$`)
)

// nameToken notes that n, one token, names the variable form finds in it.
func (w *nodeWalk[N]) nameToken(n N, form *regexp.Regexp) {
	if m := form.FindStringSubmatch(w.text(n)); m != nil {
		w.nameVar(n, cmp.Or(m[1], "@")+m[2], types.Unknown)
	}
}

// declaration is where the variable name the scopes in force hold is declared. A symbol with no span is what a guard or
// a loop makes of one declared further out.
func (st *SymbolTable) declaration(name string) cst.Span {
	for _, s := range slices.Backward(st.holders[name]) {
		if sym := s.symbols[name]; sym.EndByte > 0 {
			return cst.Span{Start: int(sym.StartByte), End: int(sym.EndByte)}
		}
	}
	return cst.Span{}
}

// valued is the symbols whose type is that of a value written there. A statement's, a list's or a declaration's says
// nothing of the word under the cursor.
var valued = map[string]bool{
	"term": true, "termbinop": true, "termdo": true, "termeqop": true, "termrelop": true, "termunop": true, "myterm": true,
	"scalar": true, "ary": true, "hsh": true, "arylen": true, "subscripted": true, "listop": true, "anonymous": true,
	"eqopchain": true, "relopchain": true, "amper": true, "star": true, "sigscalarelem": true, "sigslurpelem": true,
}

// at is the type of the innermost value over byte off and the innermost name there. Where the readings of a node are not
// settled and put different nodes over off, it is the innermost both hold.
func (a *NodeFileAnalysis) at(off int) (t types.Type, named nodeName) {
	n := a.SPPF.Root()
	for {
		id := n.ID()
		switch sym := n.Symbol(); {
		case sym == "stmtseq" || sym == "subsignature": // in a sub's body, past the value the sub is
			t, named = types.Unknown, nodeName{}
		case valued[sym] && a.Types[id] != types.Unknown:
			t = a.Types[id]
		}
		if m, ok := a.names[id]; ok {
			named, t = m, cmp.Or(m.typ, t)
		}
		readings := a.Kept[id]
		if r, ok := a.Settled[id]; ok {
			readings = []int{r}
		} else if n.Readings() == 1 {
			readings = []int{0}
		}
		next, found := n, false
		for _, r := range readings {
			c, ok := childOver(n, r, off)
			if !ok || found && c.ID() != next.ID() {
				return t, named
			}
			next, found = c, true
		}
		if !found {
			return t, named
		}
		n = next
	}
}

// childOver is the child of reading r of n over byte off.
func childOver(n cst.SPPFNode, r, off int) (cst.SPPFNode, bool) {
	for i := range n.Children(r) {
		c := n.Child(r, i)
		if sp := c.Span(); sp.Start <= off && off < sp.End {
			return c, true
		}
	}
	return n, false
}

// TypeAt is the type of the innermost value written over byte off, false where none is known. On the name of `$a[0]` or
// `$h{k}` it is the array's or the hash's.
func (a *NodeFileAnalysis) TypeAt(off int) (types.Type, bool) {
	t, _ := a.at(off)
	return t, t != types.Unknown
}

// DefinitionAt is the declaration, in this file, of the variable or sub named over byte off. A string, a here-document
// and a pattern are one token each, so a variable in one is not found.
func (a *NodeFileAnalysis) DefinitionAt(off int) (Symbol, bool) {
	_, named := a.at(off)
	if named.sub != "" {
		sym, ok := a.Symbols.root.symbols[named.sub]
		return sym, ok && sym.Kind == SymSubroutine
	}
	sym := Symbol{Name: named.name, Kind: SymVariable, StartByte: uint32(named.decl.Start), EndByte: uint32(named.decl.End)}
	if t, ok := sigilTypes[named.name[:min(1, len(named.name))]]; ok {
		sym.Type = t
	} else {
		sym.Type, sym.Kind = types.Code, SymSubroutine
	}
	return sym, named.decl != cst.Span{}
}

// Outline is each declaration in the file once, in source order, a sub by the name its declaration writes.
func (a *NodeFileAnalysis) Outline() []Symbol {
	syms := slices.DeleteFunc(append(a.Symbols.AllSymbols(), a.Symbols.replaced...), func(s Symbol) bool { return s.EndByte == 0 })
	for i := range syms {
		syms[i].Name = strings.TrimSuffix(cmp.Or(syms[i].written, syms[i].Name), pendingMark) // `my $x = my $x` keeps one
	}
	slices.SortFunc(syms, func(x, y Symbol) int {
		return cmp.Or(cmp.Compare(x.StartByte, y.StartByte), cmp.Compare(x.EndByte, y.EndByte), cmp.Compare(x.Name, y.Name))
	})
	return slices.CompactFunc(syms, func(x, y Symbol) bool {
		return x.Name == y.Name && x.StartByte == y.StartByte && x.EndByte == y.EndByte
	})
}

// NameOf is the variable n names and where the walk found it declared: empty where nothing in the file declares it.
func (a *NodeFileAnalysis) NameOf(n cst.SPPFNode) (string, cst.Span) {
	m := a.names[n.ID()]
	return m.name, m.decl
}

// Unwrap, Items, Parenthesized and RuleText are how the walk reads a parse's shape, for a pass of its own over it: see
// unwrap, items, parenthesized and ruleText.
func Unwrap(n cst.SPPFNode) (cst.SPPFNode, string)        { return shapes.unwrap(n) }
func Items(n cst.SPPFNode) []cst.SPPFNode                 { return shapes.items(n) }
func Parenthesized(n cst.SPPFNode) ([]cst.SPPFNode, bool) { return shapes.parenthesized(n) }
func RuleText(name string) string                         { return ruleText(name) }

// shapes is a walk that walks nothing: unwrap, items and parenthesized read the parse alone.
var shapes = &nodeWalk[cst.SPPFNode]{}
