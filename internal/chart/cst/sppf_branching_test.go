// ABOUTME: Tests the SPPF view over a branching lattice's forest: every branch's readings show through Node, by bytes.
// ABOUTME: Spans and Joins are by edge there, so a span read by lattice node would name the wrong bytes.

package cst

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
)

// toyEdge is a toy token: its terminal, the nodes it joins and its bytes.
type toyEdge struct {
	from, to   int
	word       string
	start, end int
}

// toyLatticeView is the SPPF of a toy grammar's rules (as toyView takes them) over a lattice of the node offsets and
// edges given, with Spans by edge and, where branching, Joins, as parseBranches sets them; it fails the test where the
// lattice is refused.
func toyLatticeView(t *testing.T, rules []string, offsets []int, edges []toyEdge, branching bool) *SPPF {
	t.Helper()
	g := &grammar.Grammar{}
	lhs := map[string]bool{}
	for _, st := range rules {
		l, rhs, _ := strings.Cut(st, " ::= ")
		r := grammar.Rule{LHS: l}
		for _, w := range strings.Fields(rhs) {
			r.RHS = append(r.RHS, grammar.Symbol{Kind: grammar.Name, Text: w})
		}
		lhs[l], g.G1 = true, append(g.G1, r)
	}
	for _, r := range g.G1 { // every symbol no rule defines is a terminal
		for _, x := range r.RHS {
			if !lhs[x.Text] && !slices.ContainsFunc(g.G0, func(r grammar.Rule) bool { return r.LHS == x.Text }) {
				g.G0 = append(g.G0, grammar.Rule{LHS: x.Text})
			}
		}
	}
	tab, err := grammar.BuildTables(g)
	if err != nil {
		t.Fatal(err)
	}
	tab.TerminalSets = [][]int{{}}
	l := &lex.Lattice[lex.None]{}
	for _, o := range offsets {
		l.Nodes = append(l.Nodes, lex.Node[lex.None]{Offset: o})
	}
	var spans []forest.Span
	var joins [][2]int32
	for _, e := range edges {
		tab.TerminalSets = append(tab.TerminalSets, []int{slices.IndexFunc(tab.Symbols, func(s grammar.TableSymbol) bool { return s.Name == e.word })})
		l.Edges = append(l.Edges, lex.Edge{From: e.from, To: e.to, Token: lex.Token{TerminalSet: len(tab.TerminalSets) - 1}})
		spans = append(spans, forest.Span{Start: int32(e.start), End: int32(e.end)})
		joins = append(joins, [2]int32{int32(e.from), int32(e.to)})
	}
	c, err := recognize.Recognize(recognize.NewNoPrecedence(tab, recognize.Options{}), l)
	if err != nil || !c.Accepted() {
		t.Fatalf("the toy refuses its lattice: %v", err)
	}
	f := forest.Build(tab, c, l)
	if f == nil {
		t.Fatal("Build made no forest of the toy lattice")
	}
	f.Spans = spans
	if branching {
		f.Joins = joins
	}
	return NewSPPF(g, tab, f)
}

// readingsByBytes is every reading a walk of s reaches, as its node's symbol and bytes, its rule, and its children's
// symbols and bytes.
func readingsByBytes(s *SPPF) []string {
	var out []string
	for _, n := range nodes(s) {
		for r := range n.Readings() {
			line := fmt.Sprintf("%s %v %s:", n.Symbol(), n.Span(), n.Rule(r))
			for i := range n.Children(r) {
				c := n.Child(r, i)
				line += fmt.Sprintf(" %s%v", c.Symbol(), c.Span())
			}
			out = append(out, line)
		}
	}
	slices.Sort(out)
	return out
}

// TestSPPFViewOnBranchingLattice: the view over a branching lattice's forest shows every branch's readings, each node
// at its bytes and none at a lattice node. Bytes `aa  z;`: `aa` is one a or two bs, a fork at node 0 rejoining at node
// 2, then an empty E, edges numbered out of node order and nodes away from their bytes, so a span read by node, or
// by edge as if edge k ran from node k, names the wrong bytes. Each path read as a linear lattice of its own is viewed beside it: every
// reading it shows, the branching view shows at the same bytes.
func TestSPPFViewOnBranchingLattice(t *testing.T) {
	rules := []string{"S ::= X E z semi", "X ::= a", "X ::= b b", "E ::= "}
	offsets := []int{0, 1, 2, 5, 6}
	a, b1, b2 := toyEdge{0, 2, "a", 0, 2}, toyEdge{0, 1, "b", 0, 1}, toyEdge{1, 2, "b", 1, 2}
	z, semi := toyEdge{2, 3, "z", 4, 5}, toyEdge{3, 4, "semi", 5, 6}
	br := toyLatticeView(t, rules, offsets, []toyEdge{z, b2, a, semi, b1}, true)
	got := readingsByBytes(br)
	t.Logf("branching view: %q", got)
	for _, p := range [][]toyEdge{{a, z, semi}, {b1, b2, z, semi}} {
		var lin []toyEdge
		var offs []int
		for k, e := range p {
			if k == 0 {
				offs = append(offs, offsets[e.from])
			}
			offs = append(offs, offsets[e.to])
			lin = append(lin, toyEdge{k, k + 1, e.word, e.start, e.end})
		}
		for _, r := range readingsByBytes(toyLatticeView(t, rules, offs, lin, false)) {
			if !slices.Contains(got, r) {
				t.Errorf("the branching view lacks the branch's reading %q", r)
			}
		}
	}
	for _, want := range []string{"S {0 6} S ::= X E z semi: X{0 2} E{4 4} z{4 5} semi{5 6}", "X {0 2} X ::= a: a{0 2}", "X {0 2} X ::= b b: b{0 1} b{1 2}"} {
		if !slices.Contains(got, want) {
			t.Errorf("the branching view lacks %q", want)
		}
	}
	// No span is a lattice node's: every start is an edge's first byte and every end an edge's last.
	for _, n := range nodes(br) {
		sp := n.Span()
		if sp.Start == sp.End {
			continue // an empty node's position: the E reading above holds it
		}
		if !slices.ContainsFunc(br.f.Spans, func(s forest.Span) bool { return int(s.Start) == sp.Start }) ||
			!slices.ContainsFunc(br.f.Spans, func(s forest.Span) bool { return int(s.End) == sp.End }) {
			t.Errorf("%s spans %v, not an edge's bytes", n.Symbol(), sp)
		}
	}
}
