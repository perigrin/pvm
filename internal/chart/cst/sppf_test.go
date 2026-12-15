// ABOUTME: Tests the SPPF view: reads allocate nothing, readings are flat over grammar rules, spans are the source's bytes.
// ABOUTME: Also the edge cases: an empty reading, readings that never repeat, children that tile their node in order.

package cst

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
)

// sources are the snippets the walks read: a heredoc and trivia between tokens, an ambiguity perl leaves to the
// grammar, rules long enough to be binarised through rule-position nodes, an inserted ;, and empty rules.
var sources = []string{
	"# lead\nmy $before = <<\"EOT\" . <<'TWO';\nbody one $x\nEOT\nbody two\nTWO\n  my $after = 2; # tail\n",
	"Foo::bar { a => 1 };",
	"{ Foo::bar { a => 1 }; Foo::bar { b => 2 }; }",
	"sub f ($x, $y = 2) { return $x ? $y : -$x }\nif ($a) { 1 } elsif ($b) { 2 } else { 3 }\n",
	"for my $i (1 .. 3) { print $i, \"\\n\" } { 1 }",
	"",
}

// view parses src over the embedded tables and is its SPPF; it fails the test where src is refused.
func view(t testing.TB, src string) *SPPF {
	t.Helper()
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	f, ref := forest.Parse(tab, []byte(src), forest.Scope{})
	if f == nil {
		t.Fatalf("%q refused: %+v", src, ref)
	}
	return NewSPPF(perly(t), tab, f)
}

// committed is the committed grammar, loaded once for the package's tests.
var committed = sync.OnceValues(func() (*grammar.Grammar, error) {
	g, _, err := grammar.Committed()
	return g, err
})

// perly is the committed grammar, perly.y's, that the embedded tables are built from.
func perly(t testing.TB) *grammar.Grammar {
	t.Helper()
	g, err := committed()
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// nodes is every node reachable from s's root through readings' children, each once, root first.
func nodes(s *SPPF) []SPPFNode {
	seen := map[int32]bool{}
	var out []SPPFNode
	var walk func(n SPPFNode)
	walk = func(n SPPFNode) {
		if seen[n.n] {
			return
		}
		seen[n.n] = true
		out = append(out, n)
		for r := range n.Readings() {
			for i := range n.Children(r) {
				walk(n.Child(r, i))
			}
		}
	}
	walk(s.Root())
	return out
}

// read reads everything n gives through the interface, and is a sum of it so nothing is optimised away.
func read[N Node[N]](n N) int {
	sum := len(n.Symbol()) + n.Span().End + int(n.ID().Start) + int(n.Marks())
	for r := range n.Readings() {
		sum += len(n.Rule(r))
		for i := range n.Children(r) {
			sum += n.Child(r, i).Span().Start
		}
	}
	return sum
}

// TestSPPFNoAllocPerRead: reading every node, reading and child of a forest, through Node, allocates nothing.
func TestSPPFNoAllocPerRead(t *testing.T) {
	for _, src := range sources {
		s := view(t, src)
		ns := nodes(s)
		if len(ns) < 2 && src != "" {
			t.Fatalf("%q: a walk reached %d nodes", src, len(ns))
		}
		sum := 0
		if allocs := testing.AllocsPerRun(20, func() {
			for _, n := range ns {
				sum += read(n)
			}
		}); allocs != 0 {
			t.Errorf("%q: reading its %d nodes allocates %v times a run, want 0", src, len(ns), allocs)
		}
		if sum == 0 && src != "" {
			t.Errorf("%q: the reads summed to 0", src)
		}
	}
}

// TestSPPFNoRulePositionNodeVisible: every node a walk reaches is a symbol node of the forest, and every reading is a
// grammar rule whose children are as many as its right-hand side's symbols, each child's symbol the symbol there.
func TestSPPFNoRulePositionNodeVisible(t *testing.T) {
	positions := 0
	for _, src := range sources {
		s := view(t, src)
		for _, nd := range s.f.Nodes[1:] {
			if nd.Sym < 0 {
				positions++
			}
		}
		for _, n := range nodes(s) {
			if nd := s.f.Nodes[n.n]; nd.Sym < 0 {
				t.Fatalf("%q: a walk reaches rule-position node %d (rule %d, dot %d)", src, n.n, nd.Rule, nd.Dot)
			}
			for r := range n.Readings() {
				for i := range n.Children(r) {
					if c := n.Child(r, i); s.f.Nodes[c.n].Sym < 0 {
						t.Fatalf("%q: %q's child %d is rule-position node %d", src, n.Rule(r), i, c.n)
					}
				}
				x, _ := n.reading(r)
				rule := s.tab.Rules[s.f.Alts[x].Rule]
				if s.tab.Symbols[rule.LHS].Name != n.Symbol() || n.Children(r) != len(rule.RHS) {
					t.Fatalf("%q: %s's reading %d is %q with %d children", src, n.Symbol(), r, n.Rule(r), n.Children(r))
				}
				for i, x := range rule.RHS {
					if got := n.Child(r, i).Symbol(); got != s.tab.Symbols[x].Name {
						t.Errorf("%q: %q's child %d is %s, want %s", src, n.Rule(r), i, got, s.tab.Symbols[x].Name)
					}
				}
			}
		}
	}
	if positions == 0 {
		t.Fatal("no forest the walks read has a rule-position node, so none could have been exposed")
	}
}

// TestSPPFNamesFromGrammar: every symbol and rule name a walk yields is one the committed grammar writes: a symbol on
// one of its rules, and a rule as written with its perly.y line, "LHS ::= RHS ... # perly.y:N"; and no two of the
// committed tables' rules share a name, though two of perly.go's rules share a text.
func TestSPPFNamesFromGrammar(t *testing.T) {
	g, _, err := grammar.Committed()
	if err != nil {
		t.Fatal(err)
	}
	symbols, rules := map[string]bool{}, map[string]bool{}
	for _, r := range g.G1 {
		if r.Seq != grammar.NotSeq {
			t.Fatalf("%s is a sequence rule, which this referee does not name", r.LHS)
		}
		symbols[r.LHS] = true
		var rhs []string
		for _, x := range r.RHS {
			symbols[x.Text] = true
			rhs = append(rhs, x.Text)
		}
		line, _, _ := strings.Cut(r.Cite, ",")
		rules[r.LHS+" ::= "+strings.Join(rhs, " ")+" # "+line] = true
	}
	names := map[string]bool{}
	for _, name := range view(t, "").rules {
		if names[name] {
			t.Errorf("two of the committed tables' rules are named %q", name)
		}
		names[name] = true
	}
	seen := 0
	for _, src := range sources {
		for _, n := range nodes(view(t, src)) {
			if !symbols[n.Symbol()] {
				t.Errorf("%q: symbol %q is on no rule of the committed grammar", src, n.Symbol())
			}
			for r := range n.Readings() {
				seen++
				if !rules[n.Rule(r)] {
					t.Errorf("%q: rule %q is not in the committed grammar", src, n.Rule(r))
				}
			}
		}
	}
	if seen == 0 {
		t.Fatal("the walks read no reading")
	}
}

// TestSPPFByteSpans: every node's span is its bytes in the source: inside it, starting and ending on a token's byte
// rather than trivia, the root's from the first token to the last, a token's leaf its own text, a heredoc's body in
// no leaf, and an empty node at the start of the token after it.
func TestSPPFByteSpans(t *testing.T) {
	src := sources[0]
	s := view(t, src)
	texts := map[string]bool{}
	for _, n := range nodes(s) {
		sp := n.Span()
		if sp.Start < 0 || sp.End < sp.Start || sp.End > len(src) {
			t.Fatalf("%s spans %d..%d in %d bytes", n.Symbol(), sp.Start, sp.End, len(src))
		}
		text := src[sp.Start:sp.End]
		texts[text] = true
		if sp.Start == sp.End {
			if rest := src[sp.Start:]; rest != "" && strings.TrimLeft(rest, " \n") != rest {
				t.Errorf("empty %s stands at %d, in trivia before %q", n.Symbol(), sp.Start, rest)
			}
			continue
		}
		if strings.TrimSpace(text) != text || strings.HasPrefix(text, "#") {
			t.Errorf("%s spans %q, which starts or ends in trivia", n.Symbol(), text)
		}
		if n.Readings() == 0 && strings.Contains(text, "body") {
			t.Errorf("leaf %s spans %q, inside a heredoc's body", n.Symbol(), text)
		}
	}
	root := s.Root().Span()
	if want := src[strings.Index(src, "my") : strings.LastIndex(src, ";")+1]; src[root.Start:root.End] != want {
		t.Errorf("the root spans %q, want %q", src[root.Start:root.End], want)
	}
	for _, want := range []string{"$before", `<<"EOT"`, `<<"EOT" . <<'TWO'`, "my $after = 2", "2", ";"} {
		if !texts[want] {
			t.Errorf("no node spans %q", want)
		}
	}
}

// TestSPPFChildrenTileSpanInOrder: each reading's children follow one another in source order, each starting at the
// lattice node the one before ends at, the first non-empty one at its node's start and the last at its end, through
// readings whose rules are binarised through rule-position nodes. The tiling is of the non-empty children: a
// zero-width child stands at the start of the token after it whatever reading holds it, so one at a reading's end
// may stand past the trivia after its node's span (README.md); it is held only to source order here.
func TestSPPFChildrenTileSpanInOrder(t *testing.T) {
	long := 0
	for _, src := range sources {
		s := view(t, src)
		for _, n := range nodes(s) {
			nd, sp := s.f.Nodes[n.n], n.Span()
			for r := range n.Readings() {
				if n.Children(r) >= 3 {
					long++
				}
				at, end, first := nd.From, sp.Start, true
				for i := range n.Children(r) {
					c := n.Child(r, i)
					cn, cs := s.f.Nodes[c.n], c.Span()
					if cn.From != at || cs.Start < end {
						t.Fatalf("%q: %q's child %d (%s, %d..%d) does not follow the one before (to %d, byte %d)", src, n.Rule(r), i, c.Symbol(), cs.Start, cs.End, at, end)
					}
					if cs.Start < cs.End {
						if first && cs.Start != sp.Start {
							t.Errorf("%q: %q's first child starts at %d, its node at %d", src, n.Rule(r), cs.Start, sp.Start)
						}
						first, end = false, cs.End
					}
					at = cn.To
				}
				if at != nd.To || !first && end != sp.End {
					t.Errorf("%q: %q's children end at node %d byte %d, its node at %d byte %d", src, n.Rule(r), at, end, nd.To, sp.End)
				}
			}
		}
	}
	if long == 0 {
		t.Fatal("no reading the walks read has three children, so none was binarised")
	}
}

// TestSPPFEmptyReading: a reading of an empty rule has no children, and its node an empty span at its position; reading
// it panics nowhere.
func TestSPPFEmptyReading(t *testing.T) {
	empty := 0
	for _, src := range sources {
		for _, n := range nodes(view(t, src)) {
			for r := range n.Readings() {
				if x, _ := n.reading(r); len(n.s.tab.Rules[n.s.f.Alts[x].Rule].RHS) != 0 {
					continue
				}
				empty++
				if sp := n.Span(); n.Children(r) != 0 || sp.Start != sp.End {
					t.Errorf("%q: %q has %d children over %d..%d", src, n.Rule(r), n.Children(r), sp.Start, sp.End)
				}
				_ = read(n)
			}
		}
	}
	if empty == 0 {
		t.Fatal("the walks read no empty reading")
	}
}

// TestSPPFReadingsNoDuplicates: no node has two readings of one rule over the same children, an ambiguity perl leaves
// to the grammar is more than one reading of some node, and a rule position divided two ways is two readings; over the
// snippets and every T1_CORPUS file the chart accepts.
func TestSPPFReadingsNoDuplicates(t *testing.T) {
	ambiguous := 0
	check := func(s *SPPF, src string) {
		for _, n := range nodes(s) {
			seen := map[string]bool{}
			for r := range n.Readings() {
				key := n.Rule(r)
				for i := range n.Children(r) {
					key += "\x00" + strconv.Itoa(int(n.Child(r, i).n))
				}
				if seen[key] {
					t.Errorf("%q: %s has reading %q twice over the same children", src, n.Symbol(), n.Rule(r))
				}
				seen[key] = true
			}
			if n.Readings() > 1 {
				ambiguous++
			}
		}
	}
	for _, src := range sources {
		check(view(t, src), src)
	}
	eachCorpusView(t, check)
	if ambiguous == 0 {
		t.Fatal("no node the walks read has two readings")
	}
	// No perl input in the corpora divides a rule's first symbols two ways, so a toy does: S ::= X X z over a a a z
	// splits its rule position after X X at a | a a and at a a | a, two readings of S's one alternative.
	s := toyView(t, []string{"S ::= X X z", "X ::= a", "X ::= a a"}, "a", "a", "a", "z")
	root := s.Root()
	var got []string
	for r := range root.Readings() {
		reading := root.Rule(r) + ":"
		for i := range root.Children(r) {
			c := s.f.Nodes[root.Child(r, i).n]
			reading += fmt.Sprintf(" %s(%d,%d)", s.tab.Symbols[c.Sym].Name, c.From, c.To)
		}
		got = append(got, reading)
	}
	slices.Sort(got)
	if want := []string{"S ::= X X z: X(0,1) X(1,3) z(3,4)", "S ::= X X z: X(0,2) X(2,3) z(3,4)"}; !slices.Equal(got, want) {
		t.Errorf("the toy's root reads %q, want %q", got, want)
	}
}

// toyView is the SPPF of a toy grammar's rules, "LHS ::= RHS", the first's LHS the start, over words, each a terminal;
// it fails the test where the words are refused. Its forest has no spans, so no node's Span is read.
func toyView(t *testing.T, rules []string, words ...string) *SPPF {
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
	for _, w := range words {
		if !lhs[w] && !slices.ContainsFunc(g.G0, func(r grammar.Rule) bool { return r.LHS == w }) {
			g.G0 = append(g.G0, grammar.Rule{LHS: w})
		}
	}
	tab, err := grammar.BuildTables(g)
	if err != nil {
		t.Fatal(err)
	}
	tab.TerminalSets = [][]int{{}}
	l := &lex.Lattice[lex.None]{Nodes: make([]lex.Node[lex.None], len(words)+1)}
	for i, w := range words {
		tab.TerminalSets = append(tab.TerminalSets, []int{slices.IndexFunc(tab.Symbols, func(s grammar.TableSymbol) bool { return s.Name == w })})
		l.Edges = append(l.Edges, lex.Edge{From: i, To: i + 1, Token: lex.Token{TerminalSet: i + 1}})
	}
	c, err := recognize.Recognize(recognize.NewNoPrecedence(tab, recognize.Options{}), l)
	if err != nil || !c.Accepted() {
		t.Fatalf("the toy refuses %q: %v", words, err)
	}
	return NewSPPF(g, tab, forest.Build(tab, c, l))
}
