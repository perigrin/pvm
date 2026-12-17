// ABOUTME: Tests resolve, ChartRefusal, the readings count and SubjectFacts on branching lattices, perly forked by hand.
// ABOUTME: Each branch is read from its own tokens, positions are bytes, and the branches meet only where the forest shares them.

package forest

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/lexer"
)

// forkedBranches is forkedLattice's lattice of src forked at byte at, its raw tokens, and its branches: each reading's
// own stream, and the lattice edge each of its tokens is, found by walking the lattice from node 0 along edges of the
// token's set and bytes.
func forkedBranches(t *testing.T, tab *grammar.Tables, src string, at int, reads ...lexer.Reading) (*lex.Lattice[lex.None], []lexer.Token, []Branch) {
	t.Helper()
	l, raw := forkedLattice(t, tab, src, at, reads...)
	k := slices.IndexFunc(lexer.Tokenize([]byte(src)), func(tk lexer.Token) bool { return tk.Start == at && tk.Kind == lexer.Word })
	var bs []Branch
	for _, s := range readingStreams(tab, []byte(src), k, at, reads) {
		b, node := Branch{Stream: s}, 0
		for _, tk := range s.Tokens {
			rt := s.Raw[tk.Index]
			e := slices.IndexFunc(l.Edges, func(e lex.Edge) bool {
				r := raw[e.Token.Index]
				return e.From == node && e.Token.TerminalSet == tk.TerminalSet && r.Start == rt.Start && r.End == rt.End
			})
			if e < 0 {
				t.Fatalf("%q: no edge from node %d for the token at byte %d", src, node, rt.Start)
			}
			b.Edges, node = append(b.Edges, e), l.Edges[e].To
		}
		if node != len(l.Nodes)-1 {
			t.Fatalf("%q: a reading's walk ends at node %d of %d", src, node, len(l.Nodes))
		}
		bs = append(bs, b)
	}
	return l, raw, bs
}

// parseForked parses the forked lattice of src with parseBranches under no scope.
func parseForked(t *testing.T, tab *grammar.Tables, src string, at int, reads ...lexer.Reading) (*Forest, Refusal, *lex.Lattice[lex.None], []Branch) {
	t.Helper()
	l, raw, bs := forkedBranches(t, tab, src, at, reads...)
	f, ref := parseBranches(tab, recognize.New(tab, recognize.Options{}), l, raw, bs, []byte(src), Scope{})
	return f, ref, l, bs
}

// branchAlone is b parsed as a linear file of its own, as Parse parses one: its forest resolved, Spans set and
// readings counted, or nil and its refusal.
func branchAlone(tab *grammar.Tables, b Branch, src string) (*Forest, Refusal) {
	r := recognize.New(tab, recognize.Options{})
	l, narrowed := narrowLattice(tab, lex.Linear(b.Stream), b.Stream.Raw, []byte(src), Scope{})
	c, err := recognize.Recognize(r, l)
	if err != nil {
		return nil, Refusal{Reason: err.Error()}
	}
	if !c.Accepted() {
		unmapped := -1
		if k := slices.IndexFunc(b.Stream.Tokens, func(t lex.Token) bool { return t.TerminalSet == 0 }); k >= 0 {
			unmapped = b.Stream.Raw[b.Stream.Tokens[k].Index].Start
		}
		return nil, ChartRefusal(tab, r, c, b.Stream, l, len(src), unmapped, narrowed)
	}
	f := Build(tab, c, l)
	f.Spans = make([]Span, len(l.Edges))
	for k, e := range l.Edges {
		f.Spans[k] = Span{int32(b.Stream.Raw[e.Token.Index].Start), int32(b.Stream.Raw[e.Token.Index].End)}
	}
	if at := resolve(tab, f, b.Stream, []byte(src), Scope{}); at >= 0 {
		return nil, Refusal{Byte: at, Reason: "scope"}
	}
	f.Readings = f.CountReadings(tab)
	return f, Refusal{}
}

// leafNames is the terminals of the leaves derivations of f's root hold from token k to k+1.
func leafNames(tab *grammar.Tables, f *Forest, k int) []string {
	trees, _ := f.Derivations(f.Root, 1000)
	var out []string
	for _, tr := range trees {
		for _, lf := range leaves(tr) {
			if lf.From == k && lf.To == k+1 && !slices.Contains(out, tab.Symbols[lf.Sym].Name) {
				out = append(out, tab.Symbols[lf.Sym].Name)
			}
		}
	}
	slices.Sort(out)
	return out
}

// tokenAt is the index of b's token starting at byte at, or -1.
func tokenAt(b Branch, at int) int {
	return slices.IndexFunc(b.Stream.Tokens, func(t lex.Token) bool { return b.Stream.Raw[t.Index].Start == at })
}

// TestResolveBranchingLattice: resolve reads a branching lattice branch by branch: `sub baz ($) {}`, then `$x =
// Foo::foo / 25 ; baz $y; # /;` forked as a match and as a division, where only the division reads `baz $y`, which
// resolve reads as baz's call and not as `$y->baz`: each branch's projection of the resolved forest is that branch's
// own linear forest resolved, and resolve drops a reading on some branch, so the test reads what resolve did.
func TestResolveBranchingLattice(t *testing.T) {
	tab := committedTables(t)
	const src = "sub baz ($) {}\n$x = Foo::foo / 25 ; baz $y; # /;\n$z = 1;\n"
	f, ref, l, bs := parseForked(t, tab, src, strings.Index(src, "Foo::foo"), lexer.ReadOperator)
	if f == nil {
		t.Fatalf("%q refused: %+v", src, ref)
	}
	dropped := false
	for i, b := range bs {
		alone, ref := branchAlone(tab, b, src)
		if alone == nil {
			t.Fatalf("%q: branch %d alone refused: %+v", src, i, ref)
		}
		p, _ := project(tab, f, l, b)
		if p == nil {
			t.Fatalf("%q: branch %d has no derivation in the resolved forest", src, i)
		}
		if diff, _ := ForestSuperset(p, alone); diff != "" {
			t.Errorf("%q: branch %d's projection lacks its resolved derivations: %s", src, i, diff)
		}
		if diff, _ := ForestSuperset(alone, p); diff != "" {
			t.Errorf("%q: branch %d's projection holds derivations its own resolve drops: %s", src, i, diff)
		}
		unresolved, _ := branchAloneUnresolved(tab, b, src)
		if a, _ := unresolved.Derivations(unresolved.Root, 1000); len(a) > func() int { d, _ := alone.Derivations(alone.Root, 1000); return len(d) }() {
			dropped = true
		}
	}
	if !dropped {
		t.Errorf("%q: resolve dropped no reading on any branch", src)
	}
}

// branchAloneUnresolved is branchAlone's forest before resolve.
func branchAloneUnresolved(tab *grammar.Tables, b Branch, src string) (*Forest, bool) {
	l, _ := narrowLattice(tab, lex.Linear(b.Stream), b.Stream.Raw, []byte(src), Scope{})
	c, err := recognize.Recognize(recognize.New(tab, recognize.Options{}), l)
	if err != nil || !c.Accepted() {
		return nil, false
	}
	return Build(tab, c, l), true
}

// TestResolveBranchDeclarationDoesNotLeak: `Foo::bar / 1; sub foo; # / ; foo $y;` forked at Foo::bar, a qualified name
// resolve keeps every reading of: read as a division, one branch declares foo and comments the rest out; read as a
// match, the other holds the declaration inside its pattern and goes on to `foo $y`, where foo is undeclared, so
// toke.c reads `$y->foo` and resolve keeps the method's readings. Were the declaration to leak, foo would be a
// declared sub's call there and the method's readings dropped. On 5.42.0, `foo $y;` deparses to `$y->foo;` and `sub
// foo; foo $y;` to `foo($y);`.
func TestResolveBranchDeclarationDoesNotLeak(t *testing.T) {
	tab := committedTables(t)
	const src = "Foo::bar / 1; sub foo; # / ; foo $y;\n"
	f, ref, l, bs := parseForked(t, tab, src, 0, lexer.ReadOperator)
	if f == nil {
		t.Fatalf("%q refused: %+v", src, ref)
	}
	matched := bs[0] // ReadDefault: bar's / opens a pattern
	k := tokenAt(matched, strings.LastIndex(src, "foo"))
	if k < 0 {
		t.Fatalf("%q: the match branch has no token at the last foo", src)
	}
	p, _ := project(tab, f, l, matched)
	if p == nil {
		t.Fatalf("%q: the match branch has no derivation", src)
	}
	if got := leafNames(tab, p, k); !slices.Contains(got, "METHCALL0") && !slices.Contains(got, "METHCALL") {
		t.Errorf("%q: the match branch reads foo as %v, want a method's reading: the other branch's sub foo leaked", src, got)
	}
	if tokenAt(bs[1], strings.LastIndex(src, "foo")) >= 0 {
		t.Fatalf("%q: the division branch reads the last foo, want it commented out", src)
	}
}

// TestChartRefusalBranchingLattice: the refusal point is per branch: `$x = foo / 25 ; # / ) ;` then `)` read as a match
// dies at the first ), and as a division at the second, a line on; each branch alone is refused where it dies, and the
// lattice as the branch that read furthest is.
func TestChartRefusalBranchingLattice(t *testing.T) {
	tab := committedTables(t)
	const src = "$x = foo / 25 ; # / ) ;\n)\n"
	f, ref, _, bs := parseForked(t, tab, src, strings.Index(src, "foo"), lexer.ReadOperator)
	if f != nil {
		t.Fatalf("%q accepted, want refused", src)
	}
	want := []int{strings.Index(src, ")"), strings.LastIndex(src, ")")}
	for i, b := range bs {
		if _, r := branchAlone(tab, b, src); r.Byte != want[i] || r.Reason != "grammar" {
			t.Errorf("%q: branch %d alone refused %+v, want grammar at byte %d", src, i, r, want[i])
		}
	}
	if ref.Byte != want[1] || ref.Reason != "grammar" {
		t.Errorf("%q: refused %+v, want the division's: grammar at byte %d", src, ref, want[1])
	}
}

// TestChartRefusalAllBranchesDieBytePosition: where every branch dies the file is refused at a byte on a branch, the
// start of the token it died at, never that token's index: after a comment long enough that no token's index is a
// byte a token starts at.
func TestChartRefusalAllBranchesDieBytePosition(t *testing.T) {
	tab := committedTables(t)
	const src = "# a comment long enough to move every byte past every token index\n$x = foo / 25 ; # / ) ;\n)\n"
	f, ref, _, bs := parseForked(t, tab, src, strings.Index(src, "foo"), lexer.ReadOperator)
	if f != nil {
		t.Fatalf("%q accepted, want refused", src)
	}
	if want := strings.LastIndex(src, ")"); ref.Byte != want {
		t.Errorf("%q: refused at byte %d (%+v), want %d, the second )'s", src, ref.Byte, ref, want)
	}
	died := false
	for _, b := range bs {
		k := tokenAt(b, ref.Byte)
		died = died || k >= 0 && k != ref.Byte
	}
	if !died {
		t.Errorf("%q: byte %d starts no branch's token, or is its index", src, ref.Byte)
	}
}

// TestChartRefusalOneBranchDiesFileAccepted: a file one branch parses is accepted however its sibling dies: `$x = foo
// / 25 ; # / ) ;` read as a match dies at the ), and as a division the rest of the line is a comment.
func TestChartRefusalOneBranchDiesFileAccepted(t *testing.T) {
	tab := committedTables(t)
	const src = "$x = foo / 25 ; # / ) ;\n$y = 1;\n"
	f, ref, _, bs := parseForked(t, tab, src, strings.Index(src, "foo"), lexer.ReadOperator)
	if f == nil || ref.Reason != "" {
		t.Fatalf("%q refused %+v, want accepted", src, ref)
	}
	if alone, r := branchAlone(tab, bs[0], src); alone != nil || r.Byte != strings.Index(src, ")") {
		t.Errorf("%q: the match branch alone refused %+v, want refused at the )", src, r)
	}
	if alone, r := branchAlone(tab, bs[1], src); alone == nil {
		t.Errorf("%q: the division branch alone refused %+v, want accepted", src, r)
	}
}

// branchReadings is the readings the branches alone give, met on l: each branch's statements are parsed alone
// (branchAlone) and their derivations moved onto l's nodes, a statement one lattice span over, and a reading two
// branches give alike, one. A statement collapsing on its own is counted as one reading.
func branchReadings(t *testing.T, tab *grammar.Tables, l *lex.Lattice[lex.None], bs []Branch, src string) Readings {
	t.Helper()
	stmt := grammar.Derived(tab, buildFactsGrammar).fullstmt
	at := map[[2]int]map[string]bool{}
	for i, b := range bs {
		alone, ref := branchAlone(tab, b, src)
		if alone == nil {
			t.Fatalf("%q: branch %d alone refused: %+v", src, i, ref)
		}
		node := []int{0}
		for _, e := range b.Edges {
			node = append(node, l.Edges[e].To)
		}
		var key func(tr *Tree) string
		key = func(tr *Tree) string {
			out := fmt.Sprintf("(%d %d %d %d", tr.Sym, tr.Rule, node[tr.From], node[tr.To])
			for _, k := range tr.Kids {
				out += " " + key(k)
			}
			return out + ")"
		}
		seen := make([]bool, len(alone.Nodes))
		var walk func(n int32)
		walk = func(n int32) {
			if n == 0 || seen[n] {
				return
			}
			seen[n] = true
			nd := alone.Nodes[n]
			if int(nd.Sym) == stmt && nd.To > nd.From {
				span := [2]int{node[nd.From], node[nd.To]}
				if at[span] == nil {
					at[span] = map[string]bool{}
				}
				trees, cut := alone.Derivations(n, CollapseAbove+1)
				if cut || len(trees) > CollapseAbove {
					at[span]["collapsed"] = true
				}
				for _, tr := range trees {
					at[span][key(tr)] = true
				}
			}
			for x := nd.Alt; x != 0; x = alone.Alts[x].Next {
				walk(alone.Alts[x].Left)
				walk(alone.Alts[x].Right)
			}
		}
		walk(alone.Root)
	}
	var r Readings
	for _, ds := range at {
		r.Statements++
		if ds["collapsed"] {
			r.Collapsed++
			r.Total++
			continue
		}
		r.Total += uint64(len(ds))
	}
	return r
}

// TestReadingsCountBranchingLattice: the readings sum over the branches: `$x = Foo::foo / 25 ; # /;` forked as a match
// and as a division is one statement over the fork, whose readings are both branches'; and `foo { a => 1 };` forked
// as a block and as an anonymous hash, where the plain lex's { admits both and the forked one the block alone, so a
// reading both branches give is one.
func TestReadingsCountBranchingLattice(t *testing.T) {
	tab := committedTables(t)
	for _, c := range []struct {
		src  string
		at   int
		read lexer.Reading
	}{
		{"$x = Foo::foo / 25 ; # /;\n", 5, lexer.ReadOperator},
		{"foo { a => 1 };\n", 0, lexer.ReadBlock},
	} {
		f, ref, l, bs := parseForked(t, tab, c.src, c.at, c.read)
		if f == nil {
			t.Fatalf("%q refused: %+v", c.src, ref)
		}
		if want := branchReadings(t, tab, l, bs, c.src); f.Readings != want || want.Statements == 0 {
			t.Errorf("%q: readings %+v, want %+v, the branches'", c.src, f.Readings, want)
		}
	}
}

// TestReadingsCountSharedSpanNotDoubled: a statement before the fork and one after the rejoin are each one node,
// counted once, and the statement over the fork is one, its readings both branches': `$w = 1;`, then `$x = Foo::foo /
// 25 ; # /;` forked as a match and as a division, then `$y = 1;`, three statements of four readings in all, where
// each branch alone counts three statements of its own.
func TestReadingsCountSharedSpanNotDoubled(t *testing.T) {
	tab := committedTables(t)
	const src = "$w = 1;\n$x = Foo::foo / 25 ; # /;\n$y = 1;\n"
	f, ref, l, bs := parseForked(t, tab, src, strings.Index(src, "Foo::foo"), lexer.ReadOperator)
	if f == nil {
		t.Fatalf("%q refused: %+v", src, ref)
	}
	for i, b := range bs {
		if alone, _ := branchAlone(tab, b, src); alone == nil || alone.Readings.Statements != 3 {
			t.Fatalf("%q: branch %d alone counts %+v, want three statements", src, i, alone)
		}
	}
	want := branchReadings(t, tab, l, bs, src)
	if want.Statements != 3 {
		t.Fatalf("%q: the branches meet in %d statements, want 3", src, want.Statements)
	}
	if f.Readings != want {
		t.Errorf("%q: readings %+v, want %+v: the shared statements once", src, f.Readings, want)
	}
}

// TestSubjectFactsBranchingLattice: SubjectFacts reads each branch's facts: `$x = Foo::foo / 25 ; $l = <STDIN>; # /;`
// read as a division holds a readline site the match's pattern hides, so the site is the division branch's alone and
// Unresolved, and `$m = <STDIN>;` after the rejoin is every branch's and decided.
func TestSubjectFactsBranchingLattice(t *testing.T) {
	tab := committedTables(t)
	const src = "$x = Foo::foo / 25 ; $l = <STDIN>; # /;\n$m = <STDIN>;\n"
	f, ref, l, bs := parseForked(t, tab, src, strings.Index(src, "Foo::foo"), lexer.ReadOperator)
	if f == nil {
		t.Fatalf("%q refused: %+v", src, ref)
	}
	facts := branchFacts(tab, f, l, bs, []byte(src), "t.pl", Scope{})
	var reads []string
	for _, cs := range facts.CallSites {
		if cs.Kind == "readline" {
			reads = append(reads, fmt.Sprintf("%d %s", cs.Line, map[bool]string{true: "unresolved", false: "decided"}[cs.Unresolved]))
		}
	}
	if want := []string{"1 unresolved", "2 decided"}; !slices.Equal(reads, want) {
		t.Errorf("%q: readline sites %q, want %q", src, reads, want)
	}
}

// TestSubjectFactsPositionsAfterUnequalBranch: a branch of more tokens than its sibling moves no site after it: `print
// Foo::foo <<EOF;` read as a heredoc and as a shift, whose `1; EOF ;` are more tokens, then `$l = <STDIN>;` on both,
// whose site is one, decided, at the byte <STDIN> starts at.
func TestSubjectFactsPositionsAfterUnequalBranch(t *testing.T) {
	tab := committedTables(t)
	const src = "print Foo::foo <<EOF;\n1;\nEOF\n;$l = <STDIN>;\n"
	f, ref, l, bs := parseForked(t, tab, src, strings.Index(src, "Foo::foo"), lexer.ReadOperator)
	if f == nil {
		t.Fatalf("%q refused: %+v", src, ref)
	}
	at := strings.Index(src, "<STDIN>")
	if a, b := tokenAt(bs[0], at), tokenAt(bs[1], at); a < 0 || b < 0 || a == b {
		t.Fatalf("%q: <STDIN> is token %d on one branch and %d on the other, want both, unequal", src, a, b)
	}
	_, sites, _, ok := branchSites(tab, f, l, bs, []byte(src), "t.pl", Scope{})
	if !ok {
		t.Fatalf("%q: no sites", src)
	}
	var reads []factSite
	for _, st := range sites {
		if st.Kind == "readline" {
			reads = append(reads, st)
		}
	}
	if len(reads) != 1 || reads[0].Byte != at || reads[0].Unresolved || reads[0].Line != 4 {
		t.Errorf("%q: readline sites %+v, want one, decided, at byte %d on line 4", src, reads, at)
	}
}

// TestSubjectFactsPositionsAreBytesOnLinear: on a linear lattice every site stands at the byte Parse's Spans give its
// token, never at the token's index: after a comment long enough that no index is a span's start, each site's byte
// starts a span, and a call's starts its name.
func TestSubjectFactsPositionsAreBytesOnLinear(t *testing.T) {
	tab := committedTables(t)
	const src = "# a comment long enough to move every byte past every token index\nsub f (\\@) {}\nmy $l = <STDIN>; f(@x); f @y; my $r = \\@x;\n"
	f, s, ref := parseStream(tab, recognize.New(tab, recognize.Options{}), []byte(src), Scope{})
	if f == nil {
		t.Fatalf("%q refused: %+v", src, ref)
	}
	_, sites, _, ok := subjectSites(tab, f, s, []byte(src), "t.pl", Scope{})
	if !ok || len(sites) < 3 {
		t.Fatalf("%q: sites %+v, want a readline, calls and a reference", src, sites)
	}
	for _, st := range sites {
		k := slices.IndexFunc(f.Spans, func(sp Span) bool { return int(sp.Start) == st.Byte })
		switch {
		case k < 0 || k == st.Byte:
			t.Errorf("%q: site %+v stands at byte %d, which starts no span or is its token's index", src, st, st.Byte)
		case st.Name != "" && !strings.HasPrefix(src[st.Byte:], st.Name):
			t.Errorf("%q: call site %+v at byte %d, which is %q", src, st, st.Byte, src[st.Byte:f.Spans[k].End])
		}
	}
}

// TestSubjectFactsBranchPrototypes: a prototype is reported only where every branch declares it alike: `sub a ($)` and
// `sub d ($)` before the fork are both branches', and `$x = Foo::foo / 25 ; sub d (\@) {} sub g ($) {} # /;` read as a
// division redeclares d and declares g, which the match's pattern hides, so d's branches disagree, g is one branch's,
// and both are left out, never one branch's.
func TestSubjectFactsBranchPrototypes(t *testing.T) {
	tab := committedTables(t)
	const src = "sub a ($) {}\nsub d ($) {}\n$x = Foo::foo / 25 ; sub d (\\@) {} sub g ($) {} # /;\n"
	f, ref, l, bs := parseForked(t, tab, src, strings.Index(src, "Foo::foo"), lexer.ReadOperator)
	if f == nil {
		t.Fatalf("%q refused: %+v", src, ref)
	}
	for i, b := range bs {
		p, _ := project(tab, f, l, b)
		if p == nil {
			t.Fatalf("%q: branch %d holds no derivation", src, i)
		}
		ps, _, _, _ := subjectSites(tab, p, b.Stream, []byte(src), "t.pl", Scope{})
		if want := []map[string]string{{"a": "$", "d": "$"}, {"a": "$", "d": "\\@", "g": "$"}}[i]; !maps.Equal(ps, want) {
			t.Fatalf("%q: branch %d alone declares %v, want %v", src, i, ps, want)
		}
	}
	facts := branchFacts(tab, f, l, bs, []byte(src), "t.pl", Scope{})
	if want := map[string]string{"a": "$"}; !maps.Equal(facts.Prototypes, want) {
		t.Errorf("%q: prototypes %v, want %v", src, facts.Prototypes, want)
	}
}

// TestParseBranchesNoBranchHoldsDerivation: branches that miss every path the chart accepted are an error with its
// reason, never a forest resolve left untouched: `$x = foo / 25 ; # / ) ;` accepted as a division, given only the
// match's branch, which dies at the ).
func TestParseBranchesNoBranchHoldsDerivation(t *testing.T) {
	tab := committedTables(t)
	const src = "$x = foo / 25 ; # / ) ;\n$y = 1;\n"
	l, raw, bs := forkedBranches(t, tab, src, strings.Index(src, "foo"), lexer.ReadOperator)
	if f, ref := parseBranches(tab, recognize.New(tab, recognize.Options{}), l, raw, bs, []byte(src), Scope{}); f == nil {
		t.Fatalf("%q with both branches refused %+v, want accepted", src, ref)
	}
	f, ref := parseBranches(tab, recognize.New(tab, recognize.Options{}), l, raw, bs[:1], []byte(src), Scope{})
	if f != nil || ref.Reason != "forest: no branch holds a derivation of the accepted lattice" {
		t.Errorf("%q with the match's branch alone: forest %v, refusal %+v, want the no-derivation error", src, f != nil, ref)
	}
}

// TestChartRefusalNoBranchRefused: a refused lattice whose branches refuse none of it is an error with its reason,
// never a refusal with none: `$x = foo / 25 ; # / ) ;\n)` given no branch.
func TestChartRefusalNoBranchRefused(t *testing.T) {
	tab := committedTables(t)
	const src = "$x = foo / 25 ; # / ) ;\n)\n"
	l, raw, _ := forkedBranches(t, tab, src, strings.Index(src, "foo"), lexer.ReadOperator)
	f, ref := parseBranches(tab, recognize.New(tab, recognize.Options{}), l, raw, nil, []byte(src), Scope{})
	if f != nil || ref.Reason != "forest: the lattice is refused but no branch is" {
		t.Errorf("%q with no branch: forest %v, refusal %+v, want the no-branch error", src, f != nil, ref)
	}
}

// TestChartRefusalBranchErrorNotOvertaken: a branch's internal error is the refusal, never overtaken by a branch that
// dies later: the match's branch, its own first token's set made one past the tables' so ChartRefusal's rerun errs,
// before the division, which dies at the last ).
func TestChartRefusalBranchErrorNotOvertaken(t *testing.T) {
	tab := committedTables(t)
	const src = "$x = foo / 25 ; # / ) ;\n)\n"
	l, raw, bs := forkedBranches(t, tab, src, strings.Index(src, "foo"), lexer.ReadOperator)
	s := *bs[0].Stream
	s.Tokens = slices.Clone(s.Tokens)
	s.Tokens[0].TerminalSet = 1 << 20
	bs[0].Stream = &s
	f, ref := parseBranches(tab, recognize.New(tab, recognize.Options{}), l, raw, bs, []byte(src), Scope{})
	if f != nil || grammarRefusal(ref) || !strings.HasPrefix(ref.Reason, "recognize:") {
		t.Errorf("%q: forest %v, refusal %+v, want the match branch's recognize error", src, f != nil, ref)
	}
}

// TestParseBranchesJoinsEachEdge: parseBranches' forest carries, for each lattice edge, its bytes (Spans) and the
// nodes it joins (Joins), which the consumer API's view reads a node's bytes through: `$x = foo / 25 ; # /;` forked
// as a match and as a division.
func TestParseBranchesJoinsEachEdge(t *testing.T) {
	tab := committedTables(t)
	const src = "$x = foo / 25 ; # /;\n"
	f, ref, l, _ := parseForked(t, tab, src, strings.Index(src, "foo"), lexer.ReadOperator)
	if f == nil {
		t.Fatalf("%q refused: %+v", src, ref)
	}
	if len(f.Joins) != len(l.Edges) || len(f.Spans) != len(l.Edges) {
		t.Fatalf("%d edges, %d Joins, %d Spans", len(l.Edges), len(f.Joins), len(f.Spans))
	}
	for k, e := range l.Edges {
		if f.Joins[k] != [2]int32{int32(e.From), int32(e.To)} {
			t.Errorf("edge %d joins %d to %d, Joins says %v", k, e.From, e.To, f.Joins[k])
		}
	}
}

// TestResolveBranchesCarryGaps: on a branching lattice each live branch's loader gaps reach the forest, once. With
// every package open from byte 1 and nothing recorded, the qualified name Foo::foo read on the branch that keeps it a
// division is a gap at byte 1.
func TestResolveBranchesCarryGaps(t *testing.T) {
	tab := committedTables(t)
	const src = "sub baz ($) {}\n$x = Foo::foo / 25 ; baz $y; # /;\n$z = 1;\n"
	l, raw, bs := forkedBranches(t, tab, src, strings.Index(src, "Foo::foo"), lexer.ReadOperator)
	f, ref := parseBranches(tab, recognize.New(tab, recognize.Options{}), l, raw, bs, []byte(src), Scope{Loaded: &Loaded{Opened: 1}})
	if f == nil {
		t.Fatalf("%q refused: %+v", src, ref)
	}
	if want := []Gap{{Pos: 1, Name: "Foo::foo"}}; !slices.Equal(f.Gaps, want) {
		t.Errorf("%q: gaps %+v, want %+v", src, f.Gaps, want)
	}
}
