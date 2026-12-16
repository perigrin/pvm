// ABOUTME: Tests Build and Narrow on branching lattices: toys forked by hand and perly forked where the lexer's readings part.
// ABOUTME: Each branch's own linear forest is held by the branching one, and each edge narrows by its own token.

package forest

import (
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/lexer"
)

// toyEdge is an edge from node from to node to of the toy's terminal name.
func toyEdge(tab *grammar.Tables, from, to int, name string) lex.Edge {
	return lex.Edge{From: from, To: to, Token: toyLattice(tab, []string{name}).Edges[0].Token}
}

// toyBranched is a lattice of n nodes, offsets their indexes, and edges.
func toyBranched(n int, edges ...lex.Edge) *lex.Lattice[lex.None] {
	l := &lex.Lattice[lex.None]{Edges: edges}
	for i := range n {
		l.Nodes = append(l.Nodes, lex.Node[lex.None]{Offset: i})
	}
	return l
}

// latticePaths is every path through l from node 0 to its last node, as edge indexes in order.
func latticePaths(l *lex.Lattice[lex.None]) [][]int {
	var out [][]int
	var walk func(at int, path []int)
	walk = func(at int, path []int) {
		if at == len(l.Nodes)-1 {
			out = append(out, slices.Clone(path))
			return
		}
		for k, e := range l.Edges {
			if e.From == at {
				walk(e.To, append(path, k))
			}
		}
	}
	walk(0, nil)
	return out
}

// branchLinear is path's edges as a linear lattice, and the node of l each of its nodes is.
func branchLinear(l *lex.Lattice[lex.None], path []int) (*lex.Lattice[lex.None], []int32) {
	lin := &lex.Lattice[lex.None]{Nodes: []lex.Node[lex.None]{l.Nodes[0]}}
	at := []int32{0}
	for i, k := range path {
		e := l.Edges[k]
		lin.Nodes = append(lin.Nodes, l.Nodes[e.To])
		lin.Edges = append(lin.Edges, lex.Edge{From: i, To: i + 1, Token: e.Token})
		at = append(at, int32(e.To))
	}
	return lin, at
}

// onNodes is a copy of f with each node's span moved onto the nodes at names.
func onNodes(f *Forest, at []int32) *Forest {
	c := f.Copy()
	for i := 1; i < len(c.Nodes); i++ {
		c.Nodes[i].From, c.Nodes[i].To = at[c.Nodes[i].From], at[c.Nodes[i].To]
	}
	return c
}

// holdsEveryBranch builds l's forest and fails t unless every path through l is accepted built linear and its forest,
// moved onto l's nodes, is held by the branching one (ForestSuperset); it is the branching forest.
func holdsEveryBranch(t *testing.T, name string, tab *grammar.Tables, l *lex.Lattice[lex.None], wantPaths int) *Forest {
	t.Helper()
	c, err := recognize.Recognize(recognize.New(tab, recognize.Options{}), l)
	if err != nil || !c.Accepted() {
		t.Fatalf("%s: the branching lattice: %v, accepted %v", name, err, err == nil && c.Accepted())
	}
	f := Build(tab, c, l)
	if f == nil {
		t.Fatalf("%s: Build made no forest of the branching lattice", name)
	}
	paths := latticePaths(l)
	if len(paths) != wantPaths {
		t.Fatalf("%s: %d paths through the lattice, want %d", name, len(paths), wantPaths)
	}
	for _, p := range paths {
		lin, at := branchLinear(l, p)
		lc, err := recognize.Recognize(recognize.New(tab, recognize.Options{}), lin)
		if err != nil || !lc.Accepted() {
			t.Fatalf("%s: branch %v built linear: %v, accepted %v", name, p, err, err == nil && lc.Accepted())
		}
		if diff, _ := ForestSuperset(f, onNodes(Build(tab, lc, lin), at)); diff != "" {
			t.Errorf("%s: the branching forest lacks branch %v's derivations: %s", name, p, diff)
		}
	}
	return f
}

// forkedLattice is src's lattice with the word at byte at read the plain way and each way in reads, beside each other:
// every reading's tokens are lexed from the start of src (lexer.Cursor.Fork), mapped, and laid on the plain reading's
// lattice from the first edge they part on to the first they agree on again, by terminal set and byte span. raw holds
// every reading's tokens, each edge's Token.Index into it.
func forkedLattice(t *testing.T, tab *grammar.Tables, src string, at int, reads ...lexer.Reading) (l *lex.Lattice[lex.None], raw []lexer.Token) {
	t.Helper()
	b := []byte(src)
	plain := lexer.Tokenize(b)
	k := slices.IndexFunc(plain, func(tk lexer.Token) bool { return tk.Start == at && tk.Kind == lexer.Word })
	if k < 0 {
		t.Fatalf("%q: no word at byte %d", src, at)
	}
	var lins []*lex.Lattice[lex.None]
	for _, s := range readingStreams(tab, b, k, at, reads) {
		lin := lex.Linear(s)
		for i := range lin.Edges {
			lin.Edges[i].Token.Index += len(raw)
		}
		raw = append(raw, s.Raw...)
		lins = append(lins, lin)
	}
	same := func(x, y lex.Edge) bool {
		return x.Token.TerminalSet == y.Token.TerminalSet && raw[x.Token.Index].Start == raw[y.Token.Index].Start && raw[x.Token.Index].End == raw[y.Token.Index].End
	}
	base := lins[0]
	nodes, edges := slices.Clone(base.Nodes), slices.Clone(base.Edges)
	// order numbers the nodes so every edge runs forward: the plain reading's in order, each branch's inner nodes
	// just before its rejoin, which may be the last node where a branch runs to the end.
	order := make([]int, len(nodes))
	for i := range order {
		order[i] = i
	}
	for _, alt := range lins[1:] {
		pre := 0
		for pre < len(alt.Edges) && pre < len(base.Edges) && same(alt.Edges[pre], base.Edges[pre]) {
			pre++
		}
		suf := 0
		for suf < len(alt.Edges)-pre && suf < len(base.Edges)-pre && same(alt.Edges[len(alt.Edges)-1-suf], base.Edges[len(base.Edges)-1-suf]) {
			suf++
		}
		region := alt.Edges[pre : len(alt.Edges)-suf]
		if len(region) == 0 {
			t.Fatalf("%q: reading %d lexes as the plain one does", src, len(edges))
		}
		prev, rejoin := pre, len(base.Edges)-suf
		var inner []int
		for i, e := range region {
			next := rejoin
			if i < len(region)-1 {
				nodes = append(nodes, alt.Nodes[e.To])
				next = len(nodes) - 1
				inner = append(inner, next)
			}
			edges = append(edges, lex.Edge{From: prev, To: next, Token: e.Token})
			prev = next
		}
		order = slices.Insert(order, slices.Index(order, rejoin), inner...)
	}
	renum := make([]int, len(nodes))
	l = &lex.Lattice[lex.None]{}
	for i, o := range order {
		renum[o] = i
		l.Nodes = append(l.Nodes, nodes[o])
	}
	for _, e := range edges {
		l.Edges = append(l.Edges, lex.Edge{From: renum[e.From], To: renum[e.To], Token: e.Token})
	}
	return l, raw
}

// readingStreams is src's stream read the plain way and each way in reads, from the word at byte at, the k-th of the
// plain lex's tokens (lexer.Cursor.Fork), each mapped as a whole file is.
func readingStreams(tab *grammar.Tables, src []byte, k, at int, reads []lexer.Reading) []*lex.Stream {
	var out []*lex.Stream
	for _, r := range append([]lexer.Reading{lexer.ReadDefault}, reads...) {
		c := lexer.NewCursor(src, lexer.StartState())
		for len(c.Tokens()) < k {
			c.Step()
		}
		f := c.Fork(at, r)
		for f.Step() {
		}
		s, _ := lex.Map(src, f.Tokens(), tab.Tokens)
		out = append(out, s)
	}
	return out
}

// TestForestBuildsBranchingLattice: on the toy rejoin lattice (one A or two Bs over one span) and on perly forked at
// a census point, `$x = foo / 25 ; # /;` read as a match and as a division, Build attaches every branch's
// derivation: each branch's forest built linear is held by the branching one.
func TestForestBuildsBranchingLattice(t *testing.T) {
	tab := toyTables(t, "S ::= X C", "X ::= A | B B")
	l := toyBranched(4, toyEdge(tab, 0, 2, "A"), toyEdge(tab, 0, 1, "B"), toyEdge(tab, 1, 2, "B"), toyEdge(tab, 2, 3, "C"))
	f := holdsEveryBranch(t, "the toy rejoin", tab, l, 2)
	if trees, _ := f.Derivations(f.Root, 10); len(trees) != 2 {
		t.Errorf("the toy rejoin: %d derivations, want A C and B B C", len(trees))
	}

	perly := committedTables(t)
	const src = "$x = foo / 25 ; # /;\n$y = 1;\n"
	pl, _ := forkedLattice(t, perly, src, strings.Index(src, "foo"), lexer.ReadOperator)
	holdsEveryBranch(t, "perly "+src, perly, pl, 2)
}

// TestForestBuildsUnequalLengthBranches: branches of unequal token counts build, so an edge's index is never read as
// its node: perly's `print foo <<EOF;` read as a heredoc (two tokens to the end) and as a shift (five), and a toy whose
// branches are one, two and three tokens over one span.
func TestForestBuildsUnequalLengthBranches(t *testing.T) {
	perly := committedTables(t)
	const src = "print foo <<EOF;\nab\nEOF\n"
	pl, _ := forkedLattice(t, perly, src, strings.Index(src, "foo"), lexer.ReadOperator)
	holdsEveryBranch(t, "perly "+src, perly, pl, 2)

	tab := toyTables(t, "S ::= X C", "X ::= A | B B | D D D")
	// Node 0 forks, 1 is inside B B, 2 and 3 inside D D D, 4 rejoins and 5 ends.
	l := toyBranched(6, toyEdge(tab, 0, 4, "A"), toyEdge(tab, 0, 1, "B"), toyEdge(tab, 1, 4, "B"),
		toyEdge(tab, 0, 2, "D"), toyEdge(tab, 2, 3, "D"), toyEdge(tab, 3, 4, "D"), toyEdge(tab, 4, 5, "C"))
	holdsEveryBranch(t, "the toy of three lengths", tab, l, 3)
}

// TestForestBuildsNestedBranches: a fork inside another branch builds every path: X is A, or B then Y, where Y is
// itself B or D E.
func TestForestBuildsNestedBranches(t *testing.T) {
	tab := toyTables(t, "S ::= X C", "X ::= A | B Y", "Y ::= B | D E")
	l := toyBranched(5, toyEdge(tab, 0, 3, "A"), toyEdge(tab, 0, 1, "B"), toyEdge(tab, 1, 3, "B"),
		toyEdge(tab, 1, 2, "D"), toyEdge(tab, 2, 3, "E"), toyEdge(tab, 3, 4, "C"))
	f := holdsEveryBranch(t, "the nested toy", tab, l, 3)
	if trees, _ := f.Derivations(f.Root, 10); len(trees) != 3 {
		t.Errorf("the nested toy: %d derivations, want A C, B B C and B D E C", len(trees))
	}
}

// TestForestBuildsUnrejoinedBranchToEOF: a branch that never rejoins, its last node not the lattice's last, builds
// without panic, the accepted path's derivation whole and nothing from the dead end.
func TestForestBuildsUnrejoinedBranchToEOF(t *testing.T) {
	tab := toyTables(t, "S ::= X C", "X ::= A | B B")
	// A C reaches node 4, the last; B B ends at node 3, which nothing leaves.
	l := toyBranched(5, toyEdge(tab, 0, 1, "A"), toyEdge(tab, 0, 2, "B"), toyEdge(tab, 2, 3, "B"), toyEdge(tab, 1, 4, "C"))
	f := holdsEveryBranch(t, "the unrejoined toy", tab, l, 1)
	trees, _ := f.Derivations(f.Root, 10)
	if len(trees) != 1 {
		t.Fatalf("the unrejoined toy: %d derivations, want A C alone", len(trees))
	}
	for _, lf := range leaves(trees[0]) {
		if lf.From == 2 || lf.To == 2 || lf.To == 3 {
			t.Errorf("the unrejoined toy: a leaf %+v from the dead branch", lf)
		}
	}
}

// TestForestBuildsOneEdgeBranches: a fork whose branches rejoin at the very next node, one edge each, builds both
// derivations: a toy's A or B, and perly's `foo { a => 1 };`, whose { the lexer reads as an anonymous hash's and as a
// block's.
func TestForestBuildsOneEdgeBranches(t *testing.T) {
	tab := toyTables(t, "S ::= X C", "X ::= A | B")
	l := toyBranched(3, toyEdge(tab, 0, 1, "A"), toyEdge(tab, 0, 1, "B"), toyEdge(tab, 1, 2, "C"))
	f := holdsEveryBranch(t, "the one-edge toy", tab, l, 2)
	if trees, _ := f.Derivations(f.Root, 10); len(trees) != 2 {
		t.Errorf("the one-edge toy: %d derivations, want A C and B C", len(trees))
	}

	perly := committedTables(t)
	const src = "foo { a => 1 };\n"
	pl, _ := forkedLattice(t, perly, src, 0, lexer.ReadBlock)
	if len(pl.Edges) != len(pl.Nodes) {
		t.Fatalf("%q: %d edges over %d nodes, want the plain lex's and one more", src, len(pl.Edges), len(pl.Nodes))
	}
	holdsEveryBranch(t, "perly "+src, perly, pl, 2)
}

// TestForestBuildsBranchAtFileStart: a fork at node 0, the file's first token, builds every branch: one A or two Bs,
// and one A or one B, from the first byte.
func TestForestBuildsBranchAtFileStart(t *testing.T) {
	tab := toyTables(t, "S ::= X C", "X ::= A | B B | D")
	l := toyBranched(4, toyEdge(tab, 0, 1, "B"), toyEdge(tab, 1, 2, "B"), toyEdge(tab, 0, 2, "A"), toyEdge(tab, 0, 2, "D"), toyEdge(tab, 2, 3, "C"))
	f := holdsEveryBranch(t, "the toy forked at 0", tab, l, 3)
	if trees, _ := f.Derivations(f.Root, 10); len(trees) != 3 {
		t.Errorf("the toy forked at 0: %d derivations, want B B C, A C and D C", len(trees))
	}
}

// TestForestRefusesSemicolonAtFork: Build refuses a lattice with a ; inserted at a node more than one edge leaves,
// since the ; is followed only by its }: S is a statement list in braces, and after `{ a` one branch reads `}` and the
// other `b }`.
func TestForestRefusesSemicolonAtFork(t *testing.T) {
	tab := toyTables(t, "S ::= PERLY_BRACE_OPEN L PERLY_BRACE_CLOSE", "L ::= T | L T", "T ::= A PERLY_SEMICOLON | B PERLY_SEMICOLON | A B PERLY_SEMICOLON")
	l := toyBranched(5, toyEdge(tab, 0, 1, "PERLY_BRACE_OPEN"), toyEdge(tab, 1, 2, "A"),
		toyEdge(tab, 2, 4, "PERLY_BRACE_CLOSE"), toyEdge(tab, 2, 3, "B"), toyEdge(tab, 3, 4, "PERLY_BRACE_CLOSE"))
	c, err := recognize.Recognize(recognize.New(tab, recognize.Options{}), l)
	if err != nil || !c.Accepted() || !slices.Contains(c.Inserted(), 2) {
		t.Fatalf("the forked lattice: %v, accepted %v, ; inserted at %v; want accepted with a ; at node 2", err, err == nil && c.Accepted(), c.Inserted())
	}
	if f := Build(tab, c, l); f != nil {
		t.Error("Build made a forest of a lattice with a ; inserted at a fork")
	}
}

// TestNarrowBranchingLattice: Narrow narrows each edge of a branching lattice by its own token: `$x = foo / 25 plus 1
// ; # /;` forked as a match and as a division, where only the division has `plus`, whose PLUGIN_* readings no
// library operator keeps. Every edge is narrowed as its reading's own linear stream narrows the token.
func TestNarrowBranchingLattice(t *testing.T) {
	tab := committedTables(t)
	const src = "$x = foo / 25 plus 1 ; # /;\n$y = 1 plus 2;\n"
	l, raw := forkedLattice(t, tab, src, strings.Index(src, "foo"), lexer.ReadOperator)
	want := map[[2]int]int{} // (raw start, un-narrowed set) to narrowed set, from each reading's own stream
	plugins := 0
	for _, p := range latticePaths(l) {
		lin, _ := branchLinear(l, p)
		s := &lex.Stream{Raw: raw}
		for _, e := range lin.Edges {
			s.Tokens = append(s.Tokens, e.Token)
		}
		nl, _ := narrow(tab, s, []byte(src), Scope{})
		for k, e := range lin.Edges {
			want[[2]int{raw[e.Token.Index].Start, e.Token.TerminalSet}] = nl.Edges[k].Token.TerminalSet
			if nl.Edges[k].Token.TerminalSet != e.Token.TerminalSet {
				plugins++
			}
		}
	}
	if plugins < 3 { // both readings' second plus, and the division's first
		t.Fatalf("%q: %d edges narrowed on the readings' own streams, want plus's three", src, plugins)
	}
	before := slices.Clone(l.Edges)
	narrowed, ok := narrowLattice(tab, l, raw, []byte(src), Scope{})
	if !ok {
		t.Fatalf("%q: narrowLattice narrowed nothing", src)
	}
	for k, e := range narrowed.Edges {
		w := want[[2]int{raw[e.Token.Index].Start, before[k].Token.TerminalSet}]
		if e.Token.TerminalSet != w {
			t.Errorf("%q: edge %d, %q from node %d, narrows to set %d, want %d", src, k, src[raw[e.Token.Index].Start:raw[e.Token.Index].End], e.From, e.Token.TerminalSet, w)
		}
		if e.From != before[k].From || e.To != before[k].To {
			t.Errorf("%q: edge %d moved from %d-%d to %d-%d", src, k, before[k].From, before[k].To, e.From, e.To)
		}
	}
}

// TestNarrowBranchesIndependent: narrowing one branch's edge leaves its sibling at the same byte unnarrowed: `1 plus
// 2;` with plus beside a sibling edge over the same bytes that reads it as a term, the sibling listed first, so edge
// 1 is the sibling and token 1 of the stream is plus.
func TestNarrowBranchesIndependent(t *testing.T) {
	tab := committedTables(t)
	const src = "1 plus 2;"
	s, _ := lex.Lex([]byte(src), tab.Tokens)
	term, _ := lex.Lex([]byte("plus 2;"), tab.Tokens)
	isPlugin := func(set int) bool {
		return slices.ContainsFunc(tab.TerminalSets[set], func(x int) bool { return strings.HasPrefix(tab.Symbols[x].Name, "PLUGIN_") })
	}
	plus, sibling := s.Tokens[1], lex.Token{Index: s.Tokens[1].Index, TerminalSet: term.Tokens[0].TerminalSet}
	if !isPlugin(plus.TerminalSet) || isPlugin(sibling.TerminalSet) || plus.TerminalSet == sibling.TerminalSet {
		t.Fatalf("%q: plus's set %d should admit a PLUGIN_* reading and the term reading's %d none", src, plus.TerminalSet, sibling.TerminalSet)
	}
	l := toyBranched(5, lex.Edge{From: 0, To: 1, Token: s.Tokens[0]}, lex.Edge{From: 1, To: 2, Token: sibling},
		lex.Edge{From: 1, To: 2, Token: plus}, lex.Edge{From: 2, To: 3, Token: s.Tokens[2]}, lex.Edge{From: 3, To: 4, Token: s.Tokens[3]})
	narrowed, ok := narrowLattice(tab, l, s.Raw, []byte(src), Scope{})
	if !ok {
		t.Fatalf("%q: nothing narrowed", src)
	}
	if got := narrowed.Edges[1].Token.TerminalSet; got != sibling.TerminalSet {
		t.Errorf("%q: the sibling edge's set became %d, want its own %d unnarrowed", src, got, sibling.TerminalSet)
	}
	if got := narrowed.Edges[2].Token.TerminalSet; got == plus.TerminalSet || isPlugin(got) {
		t.Errorf("%q: plus's edge kept set %d, want its PLUGIN_* readings narrowed away", src, got)
	}
}
