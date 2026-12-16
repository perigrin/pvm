// ABOUTME: SPPF, the Node view over a forest's arrays: nothing allocated per read, rule-position nodes flattened away.
// ABOUTME: Spans come from the forest's token spans; identity follows a node's symbol and bytes across edits.

package cst

import (
	"fmt"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
)

// SPPF is a view over a forest forest.Parse returned: its nodes are the forest's symbol nodes, read in place.
type SPPF struct {
	tab   *grammar.Tables
	f     *forest.Forest
	rules ruleNames
	edits []Edit // the edits from generation 0's source to this one's, oldest first
}

// ruleNames is each rule's name, by rule id, made once per tables.
type ruleNames []string

// NewSPPF is the view over f, a forest forest.Parse returned over tab, in generation 0. tab is g's tables, rule for
// rule, and names its rules by g's RuleKeys; it panics where they are not, so no rule is ever named by a guess. The
// names are made once per tables, from the first g given.
func NewSPPF(g *grammar.Grammar, tab *grammar.Tables, f *forest.Forest) *SPPF {
	return &SPPF{tab: tab, f: f, rules: grammar.Derived(tab, func(tab *grammar.Tables) ruleNames { return namesOf(g, tab) })}
}

// Edited is the view over f, the forest over the same grammar of the source after e, one generation on from s. A
// node e leaves wholly before or after it keeps the identity its bytes had in s.
func (s *SPPF) Edited(f *forest.Forest, e Edit) *SPPF {
	return &SPPF{tab: s.tab, f: f, rules: s.rules, edits: append(slices.Clip(s.edits), e)}
}

// Root is the node of the whole file.
func (s *SPPF) Root() SPPFNode { return SPPFNode{s, s.f.Root} }

// namesOf is tab's rules' names, g's RuleKeys: each rule's text, "LHS ::= RHS ...", and " # perly.y:N" where it cites
// perly.y. It panics unless key r's text is tab's rule r's, for every rule, and every key is a different name.
func namesOf(g *grammar.Grammar, tab *grammar.Tables) ruleNames {
	keys := grammar.RuleKeys(g)
	if len(keys) != len(tab.Rules) {
		panic(fmt.Sprintf("cst: the grammar has %d rules and its tables %d", len(keys), len(tab.Rules)))
	}
	seen := map[string]bool{}
	for r, rule := range tab.Rules {
		var rhs []string
		for _, x := range rule.RHS {
			rhs = append(rhs, tab.Symbols[x].Name)
		}
		text := tab.Symbols[rule.LHS].Name + " ::= " + strings.Join(rhs, " ")
		if k, _, _ := strings.Cut(keys[r], " # "); k != text {
			panic(fmt.Sprintf("cst: the grammar's rule %d is %q and its tables' %q", r, keys[r], text))
		}
		if seen[keys[r]] {
			panic(fmt.Sprintf("cst: two of the grammar's rules are named %q", keys[r]))
		}
		seen[keys[r]] = true
	}
	return keys
}

// SPPFNode is a node of an SPPF: the view, and the index of a symbol node in its forest.
type SPPFNode struct {
	s *SPPF
	n int32
}

var _ Node[SPPFNode] = SPPFNode{}

// Symbol is the node's symbol's name.
func (n SPPFNode) Symbol() string { return n.s.tab.Symbols[n.s.f.Nodes[n.n].Sym].Name }

// Span is the node's bytes: its first token's start to its last token's end, or, where it is empty, the start of the
// token after it, or the end of the last where none follows. On a linear lattice edge k runs from node k, so a node
// reads Forest.Spans by its nodes; on a branching one (Forest.Joins) it reads the edges its tokens are.
func (n SPPFNode) Span() Span {
	nd, spans := &n.s.f.Nodes[n.n], n.s.f.Spans
	if n.s.f.Joins != nil {
		return n.s.branchSpan(n.n)
	}
	if nd.From == nd.To {
		at := 0
		switch {
		case int(nd.From) < len(spans):
			at = int(spans[nd.From].Start)
		case len(spans) > 0:
			at = int(spans[len(spans)-1].End)
		}
		return Span{at, at}
	}
	return Span{int(spans[nd.From].Start), int(spans[nd.To-1].End)}
}

// branchSpan is Span on a branching lattice: from the edge of the node's first token to that of its last, each found
// along the node's first derivation, since the edges leaving one node may be different tokens; an empty node is at
// the start of an edge leaving its node, or the end of one entering it where none leaves.
func (s *SPPF) branchSpan(n int32) Span {
	f := s.f
	if nd := f.Nodes[n]; nd.From == nd.To {
		for _, end := range []int{0, 1} { // an edge leaving the node, else one entering it
			if k := slices.IndexFunc(f.Joins, func(j [2]int32) bool { return j[end] == nd.From }); k >= 0 {
				if end == 0 {
					return Span{int(f.Spans[k].Start), int(f.Spans[k].Start)}
				}
				return Span{int(f.Spans[k].End), int(f.Spans[k].End)}
			}
		}
		return Span{}
	}
	return Span{int(f.Spans[s.edgeAt(n, true)].Start), int(f.Spans[s.edgeAt(n, false)].End)}
}

// edgeAt is the edge of the first token (or the last) on n's first derivation, n not empty.
// shortcut: two edges joining the same two nodes are taken to span the same bytes, as two readings of one token do;
// read the leaf's terminal against the edges' sets if a lexer ever forks into two tokens over one pair of nodes.
func (s *SPPF) edgeAt(n int32, first bool) int {
	f := s.f
	for {
		nd := f.Nodes[n]
		if nd.Alt == 0 { // a token's leaf
			return slices.Index(f.Joins, [2]int32{nd.From, nd.To})
		}
		a := f.Alts[nd.Alt]
		near, far := a.Left, a.Right
		if !first {
			near, far = far, near
		}
		if near == 0 || f.Nodes[near].From == f.Nodes[near].To {
			near = far
		}
		n = near
	}
}

// ID is the node's symbol and bytes, carried back through the view's edits, newest first, to the generation of the
// last edit that touched them: one the node lies wholly before leaves its bytes alone, and one it lies wholly after
// shifts them back. An empty node at an edit's boundary is touched by it, so no two nodes share an identity.
func (n SPPFNode) ID() ID {
	sp := n.Span()
	start, end := sp.Start, sp.End
	g := len(n.s.edits)
	for ; g > 0; g-- {
		e := n.s.edits[g-1]
		if end < e.Start || end == e.Start && start < end {
			continue
		}
		if start > e.NewEnd || start == e.NewEnd && start < end {
			start, end = start-(e.NewEnd-e.OldEnd), end-(e.NewEnd-e.OldEnd)
			continue
		}
		break
	}
	return ID{Gen: int32(g), Sym: n.s.f.Nodes[n.n].Sym, Start: int32(start), End: int32(end)}
}

// Marks is none: a forest is built only for a file the chart accepts.
func (n SPPFNode) Marks() Marks { return 0 }

// Readings is the ways down the node's alternatives and the rule-position nodes before each one's last symbol.
func (n SPPFNode) Readings() int {
	f, c := n.s.f, 0
	for x := f.Nodes[n.n].Alt; x != 0; x = f.Alts[x].Next {
		c += n.s.ways(x, n.s.width(x))
	}
	return c
}

// Rule is reading r's rule's name.
func (n SPPFNode) Rule(r int) string {
	x, _ := n.reading(r)
	return n.s.rules[n.s.f.Alts[x].Rule]
}

// Children is the number of symbols on reading r's rule's right-hand side.
func (n SPPFNode) Children(r int) int {
	x, _ := n.reading(r)
	return n.s.width(x)
}

// Child is reading r's i-th child: the last symbol's node of the alternative, or of the rule-position node's
// alternative, that covers the rule's first i+1 symbols on reading r's way down.
func (n SPPFNode) Child(r, i int) SPPFNode {
	s := n.s
	x, o := n.reading(r)
	w := s.width(x)
	if i < 0 || i >= w {
		panic(fmt.Sprintf("cst: child %d of a reading with %d children", i, w))
	}
	for ; ; w-- {
		a := s.f.Alts[x]
		switch {
		case i == w-1:
			return SPPFNode{s, a.Right}
		case w == 2:
			return SPPFNode{s, a.Left}
		}
		for x = s.f.Nodes[a.Left].Alt; ; x = s.f.Alts[x].Next { // a.Left is the rule position after w-1 symbols
			if c := s.ways(x, w-1); o >= c {
				o -= c
				continue
			}
			break
		}
	}
}

// reading is reading r's alternative of the node and its way down that alternative's rule positions.
func (n SPPFNode) reading(r int) (alt int32, way int) {
	f := n.s.f
	for x := f.Nodes[n.n].Alt; x != 0; x = f.Alts[x].Next {
		c := n.s.ways(x, n.s.width(x))
		if r >= 0 && r < c {
			return x, r
		}
		r -= c
	}
	panic(fmt.Sprintf("cst: reading %d of a node with %d", r, n.Readings()))
}

// width is the number of symbols on alternative x's rule's right-hand side.
func (s *SPPF) width(x int32) int { return len(s.tab.Rules[s.f.Alts[x].Rule].RHS) }

// ways is how many ways down alternative x go, x covering its rule's first w symbols: one where its Left is a symbol
// or none, else the ways down each alternative of its Left, the rule position after w-1 symbols.
func (s *SPPF) ways(x int32, w int) int {
	if w < 3 {
		return 1
	}
	c := 0
	for y := s.f.Nodes[s.f.Alts[x].Left].Alt; y != 0; y = s.f.Alts[y].Next {
		c += s.ways(y, w-1)
	}
	return c
}
