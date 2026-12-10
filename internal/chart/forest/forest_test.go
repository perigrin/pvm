// ABOUTME: Tests the forest against a brute-force enumerator over toy grammars' rules, and over perly.y on a corpus sample.
// ABOUTME: Leo on and off give one forest, a slipper ; is a zero-width leaf, refused charts have none, enumeration is bounded.

package forest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/prectab"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/parse"
)

// toyTables is the tables of a toy grammar, one string per statement:
// "LHS ::= alt | alt", symbols space-separated, an empty alternative empty,
// `X*` a sequence. A symbol no statement defines is a terminal. Its terminal
// sets are the empty set at id 0, then one singleton set per terminal.
func toyTables(t *testing.T, statements ...string) *grammar.Tables {
	t.Helper()
	g := &grammar.Grammar{}
	defined := map[string]bool{}
	for _, st := range statements {
		lhs, rhs, _ := strings.Cut(st, "::=")
		lhs = strings.TrimSpace(lhs)
		defined[lhs] = true
		for _, alt := range strings.Split(rhs, "|") {
			r := grammar.Rule{LHS: lhs}
			for _, w := range strings.Fields(alt) {
				if base, ok := strings.CutSuffix(w, "*"); ok {
					r.Seq, w = grammar.Star, base
				}
				r.RHS = append(r.RHS, grammar.Symbol{Kind: grammar.Name, Text: w})
			}
			g.G1 = append(g.G1, r)
		}
	}
	seen := map[string]bool{}
	for _, r := range g.G1 {
		for _, sym := range r.RHS {
			if !defined[sym.Text] && !seen[sym.Text] {
				seen[sym.Text] = true
				g.G0 = append(g.G0, grammar.Rule{LHS: sym.Text})
			}
		}
	}
	tab, err := grammar.BuildTables(g)
	if err != nil {
		t.Fatal(err)
	}
	tab.TerminalSets = [][]int{{}}
	for id, s := range tab.Symbols {
		if s.Terminal {
			tab.TerminalSets = append(tab.TerminalSets, []int{id})
		}
	}
	return tab
}

// toyLattice is words as a linear lattice of singleton terminal sets; a word
// that is no terminal gets the empty set.
func toyLattice(tab *grammar.Tables, words []string) *lex.Lattice[lex.None] {
	l := &lex.Lattice[lex.None]{Nodes: make([]lex.Node[lex.None], len(words)+1)}
	for i, w := range words {
		id := max(0, slices.IndexFunc(tab.TerminalSets, func(s []int) bool { return len(s) == 1 && tab.Symbols[s[0]].Name == w }))
		l.Edges = append(l.Edges, lex.Edge{From: i, To: i + 1, Token: lex.Token{TerminalSet: id}})
	}
	return l
}

// symbol is the id of the symbol named name.
func symbol(tab *grammar.Tables, name string) int {
	return slices.IndexFunc(tab.Symbols, func(s grammar.TableSymbol) bool { return s.Name == name })
}

// brute counts the derivations of sym over words[i:j] from the grammar's
// rules alone, no chart code: every tree whose leaves are those words, in
// which no (symbol, span) sits inside itself.
func brute(tab *grammar.Tables, words []string, sym, i, j int, path map[[3]int]bool) int {
	if tab.Symbols[sym].Terminal {
		if j == i+1 && words[i] == tab.Symbols[sym].Name {
			return 1
		}
		// toke.c's zero-width ;: exactly before a } and at end of input.
		if i == j && tab.Symbols[sym].Name == "PERLY_SEMICOLON" && (i == len(words) || words[i] == "PERLY_BRACE_CLOSE") {
			return 1
		}
		return 0
	}
	k := [3]int{sym, i, j}
	if path[k] {
		return 0
	}
	path[k] = true
	defer delete(path, k)
	n := 0
	for _, r := range tab.Rules {
		if r.LHS == sym {
			n += bruteSeq(tab, words, r.RHS, i, j, path)
		}
	}
	return n
}

// bruteSeq counts the ways rhs derives words[i:j].
func bruteSeq(tab *grammar.Tables, words []string, rhs []int, i, j int, path map[[3]int]bool) int {
	if len(rhs) == 0 {
		if i == j {
			return 1
		}
		return 0
	}
	n := 0
	for k := i; k <= j; k++ {
		if a := brute(tab, words, rhs[0], i, k, path); a > 0 {
			n += a * bruteSeq(tab, words, rhs[1:], k, j, path)
		}
	}
	return n
}

// checkTree reports how t is not a derivation of its grammar over l: a rule
// whose LHS is not the node's symbol, children that are not the rule's RHS
// or do not cover the span in order, a leaf no token or inserted ; admits,
// or a (symbol, span) inside itself.
func checkTree(tab *grammar.Tables, l *lex.Lattice[lex.None], inserted []int, t *Tree, path map[[3]int]bool) error {
	k := [3]int{t.Sym, t.From, t.To}
	if path[k] {
		return fmt.Errorf("%s over %d-%d sits inside itself", tab.Symbols[t.Sym].Name, t.From, t.To)
	}
	if tab.Symbols[t.Sym].Terminal {
		if t.Rule != -1 || t.Kids != nil {
			return fmt.Errorf("leaf %s has a rule or children", tab.Symbols[t.Sym].Name)
		}
		if t.From == t.To {
			if tab.Symbols[t.Sym].Name != "PERLY_SEMICOLON" || !slices.Contains(inserted, t.From) {
				return fmt.Errorf("zero-width leaf %s at %d, where no ; was inserted", tab.Symbols[t.Sym].Name, t.From)
			}
			return nil
		}
		if t.To != t.From+1 || !slices.Contains(tab.TerminalSets[l.Edges[t.From].Token.TerminalSet], t.Sym) {
			return fmt.Errorf("leaf %s over %d-%d matches no token", tab.Symbols[t.Sym].Name, t.From, t.To)
		}
		return nil
	}
	if t.Rule < 0 {
		return fmt.Errorf("%s over %d-%d has no derivation", tab.Symbols[t.Sym].Name, t.From, t.To)
	}
	r := tab.Rules[t.Rule]
	if r.LHS != t.Sym || len(r.RHS) != len(t.Kids) {
		return fmt.Errorf("%s over %d-%d uses rule %d with %d children", tab.Symbols[t.Sym].Name, t.From, t.To, t.Rule, len(t.Kids))
	}
	path[k] = true
	defer delete(path, k)
	at := t.From
	for i, kid := range t.Kids {
		if kid.Sym != r.RHS[i] || kid.From != at {
			return fmt.Errorf("rule %d's child %d is %s from %d, want %s from %d", t.Rule, i, tab.Symbols[kid.Sym].Name, kid.From, tab.Symbols[r.RHS[i]].Name, at)
		}
		if err := checkTree(tab, l, inserted, kid, path); err != nil {
			return err
		}
		at = kid.To
	}
	if at != t.To {
		return fmt.Errorf("rule %d's children end at %d, not %d", t.Rule, at, t.To)
	}
	return nil
}

// cycle is a node reachable from f's root that is its own descendant
// through Alts, Left or Right, or 0 where the forest is acyclic: an
// iterative depth-first search, a node grey while on the path.
func cycle(f *Forest) int32 {
	const grey, black = 1, 2
	colour := make([]int8, len(f.Nodes))
	type frame struct {
		n, alt int32 // the Alt whose child is visited next
		right  bool  // its Right, else its Left
	}
	stack := []frame{{n: f.Root, alt: f.Nodes[f.Root].Alt}}
	colour[f.Root] = grey
	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		if top.alt == 0 {
			colour[top.n] = black
			stack = stack[:len(stack)-1]
			continue
		}
		a := f.Alts[top.alt]
		kid := a.Left
		if top.right {
			kid, top.alt = a.Right, a.Next
		}
		top.right = !top.right
		switch {
		case kid == 0 || colour[kid] == black:
		case colour[kid] == grey:
			return kid
		default:
			colour[kid] = grey
			stack = append(stack, frame{n: kid, alt: f.Nodes[kid].Alt})
		}
	}
	return 0
}

// handForest is an empty forest to build by hand: only the placeholders.
func handForest() *Forest { return &Forest{Nodes: make([]Node, 1), Alts: make([]Alt, 1)} }

// TestForestCycleCheck: cycle finds a cycle of two nodes and a self-loop,
// and none in a shared but acyclic forest.
func TestForestCycleCheck(t *testing.T) {
	f := handForest()
	a, b, c := f.newNode(Node{Sym: 0}), f.newNode(Node{Sym: 0}), f.newNode(Node{Sym: 1})
	f.Root = a
	f.add(a, Alt{Left: c, Right: b})
	f.add(b, Alt{Right: a})
	if cycle(f) == 0 {
		t.Error("a two-node cycle went unseen")
	}
	f.Nodes[b].Alt = 0
	f.add(b, Alt{Right: b})
	if cycle(f) == 0 {
		t.Error("a self-loop went unseen")
	}
	f.Nodes[b].Alt = 0
	f.add(b, Alt{Left: c, Right: c})
	if n := cycle(f); n != 0 {
		t.Errorf("an acyclic forest sharing a node has a cycle at %+v", f.Nodes[n])
	}
}

// treeText is t as text, to tell two derivations apart.
func treeText(t *Tree) string {
	var b strings.Builder
	fmt.Fprintf(&b, "(%d %d %d-%d", t.Sym, t.Rule, t.From, t.To)
	for _, k := range t.Kids {
		b.WriteString(" " + treeText(k))
	}
	return b.String() + ")"
}

// leaves is t's leaves, in order.
func leaves(t *Tree) []*Tree {
	if t.Kids == nil && t.Rule == -1 {
		return []*Tree{t}
	}
	var out []*Tree
	for _, k := range t.Kids {
		out = append(out, leaves(k)...)
	}
	return out
}

// dump is everything reachable from f's root, one line per node with its
// alternatives, sorted, so two forests compare as text.
func dump(f *Forest) string {
	if f == nil {
		return "no forest"
	}
	key := func(i int32) string {
		if i == 0 {
			return "-"
		}
		n := f.Nodes[i]
		return fmt.Sprintf("%d/%d.%d@%d-%d", n.Sym, n.Rule, n.Dot, n.From, n.To)
	}
	seen := make([]bool, len(f.Nodes))
	var lines []string
	work := []int32{f.Root}
	for len(work) > 0 {
		n := work[len(work)-1]
		work = work[:len(work)-1]
		if n == 0 || seen[n] {
			continue
		}
		seen[n] = true
		var alts []string
		for x := f.Nodes[n].Alt; x != 0; x = f.Alts[x].Next {
			a := f.Alts[x]
			alts = append(alts, fmt.Sprintf("%d:%s,%s", a.Rule, key(a.Left), key(a.Right)))
			work = append(work, a.Left, a.Right)
		}
		sort.Strings(alts)
		lines = append(lines, key(n)+" "+strings.Join(alts, " "))
	}
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}

// optionSets are the recognizer's options a forest must not depend on.
var optionSets = []recognize.Options{{}, {NoLeo: true}, {NoLookahead: true}, {NoLeo: true, NoLookahead: true}, {NoCache: true}}

// toyForest recognizes words under opts and builds the forest; nil where the chart refuses.
func toyForest(t *testing.T, tab *grammar.Tables, words []string, opts recognize.Options) (*Forest, *recognize.Chart, *lex.Lattice[lex.None]) {
	t.Helper()
	l := toyLattice(tab, words)
	c, err := recognize.Recognize(recognize.NewNoPrecedence(tab, opts), l)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Accepted() {
		return nil, c, l
	}
	return Build(tab, c, l), c, l
}

// inputs is every string of up to n of words.
func inputs(words []string, n int) [][]string {
	out := [][]string{nil}
	for prev := out; n > 0; n-- {
		var next [][]string
		for _, p := range prev {
			for _, w := range words {
				next = append(next, append(slices.Clone(p), w))
			}
		}
		out, prev = append(out, next...), next
	}
	return out
}

// forestToys are left and right recursion, nullable chains, ambiguity, a
// cycle, and right recursion Leo memoizes beside ambiguity. Like slipperToys,
// they declare no levels, so precedence judges nothing over them:
// TestBruteForceJudgedOverLeveledToy brute-forces a toy that has levels.
var forestToys = []struct {
	name  string
	rules []string
	words []string
	n     int
}{
	{"left recursion", []string{"S ::= S A | A"}, []string{"A", "B"}, 5},
	{"right recursion", []string{"S ::= A S | A"}, []string{"A", "B"}, 6},
	{"nullable chain", []string{"S ::= X Y Z", "X ::= Y", "Y ::= Z |", "Z ::= A |"}, []string{"A", "B"}, 4},
	{"ambiguity", []string{"S ::= S S | A"}, []string{"A", "B"}, 6},
	{"cycle", []string{"S ::= S | T | A", "T ::= S B | S"}, []string{"A", "B"}, 4},
	{"nullable right recursion", []string{"S ::= A S | B S |"}, []string{"A", "B"}, 5},
	{"Leo beside ambiguity", []string{"S ::= U U T | N V", "T ::= A", "U ::= V | T U", "V ::= V N | B | V S S", "N ::= C*"}, []string{"A", "B", "C"}, 5},
}

// TestForestFromChart: the forest built from a recognized chart agrees with
// a brute-force enumerator over the grammar's rules on toy grammars, under
// every option, and is the same forest with Leo on and off; on perly.y a
// slipper ; is a zero-width leaf, and over the corpus sample each file has
// a forest exactly where the chart accepts it, one of whose derivations has
// the file's tokens as its leaves, in order.
func TestForestFromChart(t *testing.T) {
	t.Run("toys", func(t *testing.T) {
		chains := 0
		for _, toy := range forestToys {
			tab := toyTables(t, toy.rules...)
			for _, words := range inputs(toy.words, toy.n) {
				want := brute(tab, words, tab.Start, 0, len(words), map[[3]int]bool{})
				var first string
				for i, opts := range optionSets {
					f, c, l := toyForest(t, tab, words, opts)
					if (f != nil) != (want > 0) {
						t.Fatalf("%s %q %+v: forest %v, %d derivations by brute force", toy.name, words, opts, f != nil, want)
					}
					if i == 0 {
						first = dump(f)
					} else if got := dump(f); got != first {
						t.Errorf("%s %q: the forest under %+v differs from the one under %+v:\n%s\nwant\n%s", toy.name, words, opts, optionSets[0], got, first)
					}
					if f == nil {
						continue
					}
					trees, cut := f.Derivations(f.Root, want+1)
					if cut {
						t.Errorf("%s %q %+v: enumeration cut short below its limit", toy.name, words, opts)
					}
					distinct := map[string]bool{}
					for _, tr := range trees {
						if err := checkTree(tab, l, c.Inserted(), tr, map[[3]int]bool{}); err != nil {
							t.Fatalf("%s %q %+v: %v", toy.name, words, opts, err)
						}
						distinct[treeText(tr)] = true
					}
					if len(trees) != want || len(distinct) != want {
						t.Errorf("%s %q %+v: %d derivations, %d distinct; brute force counts %d", toy.name, words, opts, len(trees), len(distinct), want)
					}
					if opts == (recognize.Options{}) {
						for pos := range c.Sets {
							for sym := range tab.Symbols {
								if _, _, _, ok := c.LeoLink(pos, sym); ok {
									chains++
								}
							}
						}
					}
				}
			}
		}
		if chains == 0 {
			t.Error("no toy input made a Leo memo, so the forest's Leo expansion went untested")
		}
	})

	t.Run("slipper leaf", func(t *testing.T) {
		tab := committedTables(t)
		semi := symbol(tab, "PERLY_SEMICOLON")
		for _, src := range []string{"{ 1 }", "use strict", "if ($x) { print 1 }\n"} {
			f, c, l := perlForest(t, tab, src, recognize.Options{})
			if f == nil {
				t.Fatalf("%q: no forest", src)
			}
			trees, _ := f.Derivations(f.Root, 1)
			if len(trees) != 1 {
				t.Fatalf("%q: %d derivations, want 1", src, len(trees))
			}
			if err := checkTree(tab, l, c.Inserted(), trees[0], map[[3]int]bool{}); err != nil {
				t.Fatalf("%q: %v", src, err)
			}
			if !slices.ContainsFunc(leaves(trees[0]), func(lf *Tree) bool { return lf.Sym == semi && lf.From == lf.To }) {
				t.Errorf("%q: the derivation has no zero-width ; leaf; inserted at %v", src, c.Inserted())
			}
		}
		// The inserted ; is no extra null statement beside a written one.
		if f, _ := Parse(tab, []byte("{ 1; }"), Scope{}); f == nil {
			t.Error("{ 1; }: no forest")
		} else if trees, cut := f.Derivations(f.Root, 10); len(trees) != 1 || cut {
			t.Errorf("{ 1; }: %d derivations, cut %v; want exactly one", len(trees), cut)
		}
	})

	// A cache hit at node j runs no completion, so the side table holds no
	// memo for a chain whose top j's set holds; the forest must not read it.
	t.Run("Leo off on cached sets", func(t *testing.T) {
		tab := committedTables(t)
		var src strings.Builder
		for _, name := range []string{"new", "make", "build", "clone"} {
			fmt.Fprintf(&src, "sub %s { my ($class, %%args) = @_; my $self = {%%args}; return bless($self, $class); }\n", name)
		}
		on, c, _ := perlForest(t, tab, src.String(), recognize.Options{})
		off, _, _ := perlForest(t, tab, src.String(), recognize.Options{NoLeo: true})
		if on == nil || dump(on) != dump(off) {
			t.Errorf("subs returning bless(...): the forest with Leo on (%v) differs from the one with it off", on != nil)
		}
		if !slices.Contains(c.Cached, true) {
			t.Error("no node was served by the transition cache, so the case is not exercised")
		}
	})

	t.Run("corpus sample", func(t *testing.T) {
		tab := committedTables(t)
		accepted := 0
		for _, p := range samplePaths(t) {
			src, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			f, c, l := perlForest(t, tab, string(src), recognize.Options{})
			if (f != nil) != c.Accepted() {
				t.Fatalf("%s: forest %v where the chart's verdict is %v", p, f != nil, c.Accepted())
			}
			root, err := parse.ParseFileFrom(p, filepath.Join("..", "testdata", "guacamole", "stubs"))
			if err != nil {
				t.Fatal(err)
			}
			// perl refuses the feature-gated snippets with their feature on, which recognition cannot see and resolve does
			gated := filepath.Base(filepath.Dir(p)) == "feature-gated"
			// and a refused snippet recognition accepts by reading a word as a library operator, none of which is in scope
			refused := strings.HasSuffix(filepath.Base(filepath.Dir(p)), "-refused")
			if g, ref := Parse(tab, src, Scope{Imports: rdImports(parse.Imports(root))}); (g != nil) != (c.Accepted() && !gated) && !(refused && g == nil && ref.Reason == "scope") {
				t.Fatalf("%s: Parse gives forest %v (%+v) where the chart's verdict is %v", p, g != nil, ref, c.Accepted())
			}
			if f == nil {
				continue
			}
			accepted++
			checkYield(t, p, tab, f, c, l)
			if n := cycle(f); n != 0 {
				t.Errorf("%s: the forest has a cycle through node %d over %d-%d", p, f.Nodes[n].Sym, f.Nodes[n].From, f.Nodes[n].To)
			}
			if p == samplePaths(t)[0] {
				continue // std5k.pl: its Leo-off forest is checked by the toys' and smaller files' agreement
			}
			off, _, _ := perlForest(t, tab, string(src), recognize.Options{NoLeo: true})
			if dump(off) != dump(f) {
				t.Errorf("%s: the forest with Leo off differs from the one with it on", p)
			}
		}
		if accepted == 0 {
			t.Error("the chart accepted no file of the sample")
		}
	})
}

// checkYield fails t unless one derivation of f is a derivation of the
// grammar over l whose non-zero-width leaves are every token, in order.
func checkYield(t *testing.T, name string, tab *grammar.Tables, f *Forest, c *recognize.Chart, l *lex.Lattice[lex.None]) {
	t.Helper()
	trees, _ := f.Derivations(f.Root, 1)
	if len(trees) != 1 {
		t.Fatalf("%s: %d derivations, want 1", name, len(trees))
	}
	if err := checkTree(tab, l, c.Inserted(), trees[0], map[[3]int]bool{}); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	var at []int
	for _, lf := range leaves(trees[0]) {
		if lf.From != lf.To {
			at = append(at, lf.From)
		}
	}
	if len(at) != len(l.Edges) || slices.ContainsFunc(at, func(i int) bool { return at[i] != i }) {
		t.Errorf("%s: the derivation's leaves start at %v, want each of the %d tokens in order", name, at, len(l.Edges))
	}
}

// perlForest lexes src, recognizes it under opts, and builds the forest; nil where the chart refuses.
func perlForest(t *testing.T, tab *grammar.Tables, src string, opts recognize.Options) (*Forest, *recognize.Chart, *lex.Lattice[lex.None]) {
	t.Helper()
	s, _ := lex.Lex([]byte(src), tab.Tokens)
	l := lex.Linear(s)
	c, err := recognize.Recognize(recognize.New(tab, opts), l)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Accepted() {
		return nil, c, l
	}
	return Build(tab, c, l), c, l
}

// TestForestRefusedChartHasNoForest: a file the chart refuses gets a
// refusal naming the byte of the token it is refused at, or the end of the
// file, and no forest, never a partial one.
func TestForestRefusedChartHasNoForest(t *testing.T) {
	tab := committedTables(t)
	for _, want := range []struct {
		src string
		Refusal
	}{
		{"my $x = ;\n", Refusal{8, "grammar"}},
		{"print 1;\n$h{1;};\n", Refusal{13, "grammar"}},
		{"if ($x) {\n", Refusal{10, "grammar"}},
		{"1 +", Refusal{3, "grammar"}},
		{"print <<EOT;\nno terminator\n", Refusal{6, "lex-unmapped"}},
	} {
		f, ref := Parse(tab, []byte(want.src), Scope{})
		if f != nil {
			t.Errorf("%q: a forest of %v for a refused file", want.src, f.Root)
		}
		if ref != want.Refusal {
			t.Errorf("%q: refusal %+v, want %+v", want.src, ref, want.Refusal)
		}
	}
	f, ref := Parse(tab, []byte("my $x = 1;\n"), Scope{})
	if f == nil || ref != (Refusal{}) {
		t.Errorf("my $x = 1;: forest %v, refusal %+v; want a forest and no refusal", f != nil, ref)
	}
}

// TestParseRefusalMatchesRecognition: Parse refuses each refused port
// snippet where and why the reviewed list (the package chart's
// recognizeSource rule) says: "table" there is Parse's lex-unmapped.
func TestParseRefusalMatchesRecognition(t *testing.T) {
	tab := committedTables(t)
	data, err := os.ReadFile(filepath.Join("..", "testdata", "port", "refused-where.txt"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	for _, line := range lines {
		var name, by string
		var at int
		if _, err := fmt.Sscanf(line, "%s %s %d", &name, &by, &at); err != nil {
			t.Fatalf("refused-where.txt: %q: %v", line, err)
		}
		src, err := os.ReadFile(filepath.Join("..", "testdata", "port", name))
		if err != nil {
			t.Fatal(err)
		}
		want := Refusal{Byte: at, Reason: map[string]string{"table": "lex-unmapped", "grammar": "grammar"}[by]}
		if f, ref := Parse(tab, src, Scope{}); f != nil || ref != want {
			t.Errorf("%s: forest %v, refusal %+v; want none and %+v", name, f != nil, ref, want)
		}
	}
	if len(lines) < 300 {
		t.Errorf("refused-where.txt has %d lines; the port's refused snippets are over 300", len(lines))
	}
}

// TestParseRefusalUnmappedAfterDeadSet: an unmapped token past the first
// dead set does not move the refusal; one at the dead set is lex-unmapped.
func TestParseRefusalUnmappedAfterDeadSet(t *testing.T) {
	tab := committedTables(t)
	for _, c := range []struct {
		src      string
		unmapped int
		want     Refusal
	}{
		{"my $x = ;\nprint <<EOT;\n", 16, Refusal{8, "grammar"}},
		{"print <<EOT;\nno terminator\n", 6, Refusal{6, "lex-unmapped"}},
	} {
		if _, u := lex.Lex([]byte(c.src), tab.Tokens); u != c.unmapped {
			t.Fatalf("%q: first unmapped byte %d, want %d", c.src, u, c.unmapped)
		}
		if f, ref := Parse(tab, []byte(c.src), Scope{}); f != nil || ref != c.want {
			t.Errorf("%q: forest %v, refusal %+v; want none and %+v", c.src, f != nil, ref, c.want)
		}
	}
}

// TestForestEnumerationBounded: enumerating a highly ambiguous, cyclic and
// nullable toy's derivations stops at the limit, however many there are;
// and on a diamond of unit-rule cycles, whose dead ends grow exponentially
// with its depth, it stops at its step budget and says it was cut short.
func TestForestEnumerationBounded(t *testing.T) {
	tab := toyTables(t, "S ::= S S | S | A |")
	f, _, _ := toyForest(t, tab, slices.Repeat([]string{"A"}, 40), recognize.Options{})
	if f == nil {
		t.Fatal("no forest")
	}
	for _, limit := range []int{1, 7, 500} {
		if got, cut := f.Derivations(f.Root, limit); len(got) != limit || !cut {
			t.Errorf("Derivations(%d) gave %d, cut %v", limit, len(got), cut)
		}
	}

	const k = 28
	rules := []string{"A1 ::= A2 | B2 | X"}
	for i := 2; i < k; i++ {
		rules = append(rules, fmt.Sprintf("A%d ::= A%d | B%d", i, i+1, i+1), fmt.Sprintf("B%d ::= A%d | B%d", i, i+1, i+1))
	}
	rules = append(rules, fmt.Sprintf("A%d ::= A1", k), fmt.Sprintf("B%d ::= A1", k))
	f, _, _ = toyForest(t, toyTables(t, rules...), []string{"X"}, recognize.Options{})
	if f == nil {
		t.Fatal("diamond: no forest")
	}
	start := time.Now()
	got, cut := f.Derivations(f.Root, 10)
	if d := time.Since(start); d > 2*time.Second || len(got) > 1 || len(got) == 0 && !cut {
		t.Errorf("diamond of depth %d: %d derivations, cut %v, in %v; want at most its one, or a cut, within 2s", k, len(got), cut, d)
	}
}

// TestForestLinearLatticesOnly: build refuses a lattice that branches, which
// it would misread (shortcut in build), and builds the linear one beside it.
func TestForestLinearLatticesOnly(t *testing.T) {
	tab := toyTables(t, "S ::= X C", "X ::= A | B B")
	set := func(name string) lex.Token { return toyLattice(tab, []string{name}).Edges[0].Token }
	branched := &lex.Lattice[lex.None]{Nodes: make([]lex.Node[lex.None], 4), Edges: []lex.Edge{
		{From: 0, To: 2, Token: set("A")}, {From: 0, To: 1, Token: set("B")}, {From: 1, To: 2, Token: set("B")}, {From: 2, To: 3, Token: set("C")},
	}}
	c, err := recognize.Recognize(recognize.New(tab, recognize.Options{}), branched)
	if err != nil || !c.Accepted() {
		t.Fatalf("the branched lattice: %v, accepted %v", err, err == nil && c.Accepted())
	}
	if f := Build(tab, c, branched); f != nil {
		t.Error("build made a forest of a branched lattice")
	}
	if f, _, _ := toyForest(t, tab, []string{"B", "B", "C"}, recognize.Options{}); f == nil {
		t.Error("build refused the linear lattice B B C")
	}
}

// TestForestRightRecursionLinear: the forest's work (facts recorded and
// splits tried) and size grow linearly in a right recursion Leo keeps linear
// for the recognizer, if-elsif chains and runs of !, and in the left
// recursion of a statement sequence.
func TestForestRightRecursionLinear(t *testing.T) {
	tab := committedTables(t)
	for name, src := range map[string]func(n int) string{
		"elsif":      func(n int) string { return "if ($x) { 1 }" + strings.Repeat(" elsif ($x) { 1 }", n) + "\n" },
		"!":          func(n int) string { return strings.Repeat("!", n) + "$x;\n" },
		"statements": func(n int) string { return strings.Repeat("$x = 1;\n", n) }, // left recursion
	} {
		var steps, size [2]int
		for i, n := range []int{400, 800} {
			f, _, _ := perlForest(t, tab, src(n), recognize.Options{})
			if f == nil {
				t.Fatalf("%s × %d: no forest", name, n)
			}
			steps[i], size[i] = f.steps, len(f.Nodes)
		}
		if steps[1] > 5*steps[0]/2 || size[1] > 5*size[0]/2 {
			t.Errorf("%s: doubling the chain took the forest's work from %d to %d and its size from %d to %d, want at most 2.5×", name, steps[0], steps[1], size[0], size[1])
		}
	}
}

// TestForestDegenerateFiles: an empty file, one of comments only and one
// that is only ; each have a forest, a derivation of which has their tokens
// as its leaves, a ; the slipper inserted counted where one is used.
func TestForestDegenerateFiles(t *testing.T) {
	tab := committedTables(t)
	for _, src := range []string{"", "# only a comment\n# and another\n", ";", ";;\n", "{ }"} {
		f, c, l := perlForest(t, tab, src, recognize.Options{})
		if f == nil {
			t.Fatalf("%q: no forest", src)
		}
		if g, ref := Parse(tab, []byte(src), Scope{}); g == nil {
			t.Fatalf("%q: Parse refuses it: %+v", src, ref)
		}
		checkYield(t, fmt.Sprintf("%q", src), tab, f, c, l)
	}
}

// committedTables is the committed grammar's tables, generated once for the package's tests, none of which writes them.
func committedTables(t testing.TB) *grammar.Tables {
	t.Helper()
	committed.Do(func() {
		g, ref, err := grammar.Committed()
		if err == nil {
			committed.tab, err = grammar.Generate(g, ref)
		}
		committed.err = err
	})
	if committed.err != nil {
		t.Fatal(committed.err)
	}
	return committed.tab
}

var committed struct {
	sync.Once
	tab *grammar.Tables
	err error
}

// samplePaths is the corpus sample: std5k.pl, every port snippet, and every
// 24th Guacamole case in name order.
func samplePaths(t *testing.T) []string {
	t.Helper()
	chart := filepath.Join("..", "testdata")
	paths := []string{filepath.Join(chart, "std5k.pl")}
	port, _ := filepath.Glob(filepath.Join(chart, "port", "*", "*.pl"))
	cases, _ := filepath.Glob(filepath.Join(chart, "guacamole", "parses", "*.pl"))
	paths = append(paths, port...)
	for i := 0; i < len(cases); i += 24 {
		paths = append(paths, cases[i])
	}
	if len(port) == 0 || len(cases) == 0 {
		t.Fatalf("the sample found %d port snippets and %d Guacamole cases", len(port), len(cases))
	}
	return paths
}

// slipperToys name PERLY_SEMICOLON and PERLY_BRACE_CLOSE, so the recognizer
// gives them the slipper. Each is statement lists in braces with ;-terminated
// statements: a right-recursive list (Leo), a nullable before the ;, a
// nullable after it, a null statement.
var slipperToys = []struct {
	name  string
	rules []string
}{
	{"block", []string{"P ::= L", "L ::= L ST |", "ST ::= A PERLY_SEMICOLON | LB L PERLY_BRACE_CLOSE"}},
	{"right-recursive list", []string{"P ::= L", "L ::= ST L |", "ST ::= A PERLY_SEMICOLON | LB L PERLY_BRACE_CLOSE"}},
	{"nullable before ;", []string{"P ::= L", "L ::= L ST |", "ST ::= A N PERLY_SEMICOLON | LB L PERLY_BRACE_CLOSE", "N ::= C |"}},
	{"nullable after ;", []string{"P ::= L", "L ::= L ST |", "ST ::= A PERLY_SEMICOLON N | LB L PERLY_BRACE_CLOSE", "N ::= C |"}},
	{"null statement", []string{"P ::= L", "L ::= L ST |", "ST ::= A PERLY_SEMICOLON | PERLY_SEMICOLON | LB L PERLY_BRACE_CLOSE"}},
}

var slipperWords = []string{"A", "C", "LB", "PERLY_SEMICOLON", "PERLY_BRACE_CLOSE"}

// slipperTrees is the derivations of words under tab and opts, each checked
// against the grammar, or nil where the chart refuses.
func slipperTrees(t *testing.T, tab *grammar.Tables, words []string, opts recognize.Options) ([]*Tree, *recognize.Chart) {
	t.Helper()
	f, c, l := toyForest(t, tab, words, opts)
	if f == nil {
		return nil, c
	}
	trees, cut := f.Derivations(f.Root, 1<<16)
	if cut {
		t.Fatalf("%q %+v: enumeration cut short", words, opts)
	}
	for _, tr := range trees {
		if err := checkTree(tab, l, c.Inserted(), tr, map[[3]int]bool{}); err != nil {
			t.Fatalf("%q %+v: %v", words, opts, err)
		}
	}
	return trees, c
}

// slipperToy is the tables of the toy named name.
func slipperToy(t *testing.T, name string) *grammar.Tables {
	t.Helper()
	for _, toy := range slipperToys {
		if toy.name == name {
			return toyTables(t, toy.rules...)
		}
	}
	t.Fatalf("no slipper toy %q", name)
	return nil
}

// TestForestSlipperBruteForce: on toys naming both terminals, over every
// input up to five words, the forest's derivations, under every recognizer
// option, are a multiset equal to a brute force that admits a zero-width ;
// exactly before } and at end of input: none missing, none extra.
func TestForestSlipperBruteForce(t *testing.T) {
	for _, toy := range slipperToys {
		tab := toyTables(t, toy.rules...)
		for _, words := range inputs(slipperWords, 5) {
			want := brute(tab, words, tab.Start, 0, len(words), map[[3]int]bool{})
			for _, opts := range optionSets {
				trees, _ := slipperTrees(t, tab, words, opts)
				seen := map[string]bool{}
				for _, tr := range trees {
					if text := treeText(tr); seen[text] {
						t.Fatalf("%s %q %+v: derivation %s counted twice", toy.name, words, opts, text)
					} else {
						seen[text] = true
					}
				}
				if len(trees) != want {
					t.Fatalf("%s %q %+v: %d derivations, brute force counts %d", toy.name, words, opts, len(trees), want)
				}
			}
		}
	}
}

// TestForestSlipperToysExercised: the toys reach the slipper. Each case has
// a non-zero brute-force count and a derivation with a zero-width ; leaf,
// Leo on and off; the right-recursive one makes a Leo memo with Leo on.
func TestForestSlipperToysExercised(t *testing.T) {
	for _, tc := range []struct{ name, toy, words string }{
		{"before }", "block", "LB A PERLY_BRACE_CLOSE"},
		{"end of input", "block", "A"},
		{"right-recursive list, Leo", "right-recursive list", "A PERLY_SEMICOLON A PERLY_SEMICOLON A"},
		{"after the nullable before ;", "nullable before ;", "LB A PERLY_BRACE_CLOSE"},
		{"after the nullable after ;", "nullable after ;", "LB A PERLY_BRACE_CLOSE"},
	} {
		tab := slipperToy(t, tc.toy)
		words := strings.Fields(tc.words)
		if brute(tab, words, tab.Start, 0, len(words), map[[3]int]bool{}) == 0 {
			t.Errorf("%s: brute force counts none", tc.name)
		}
		for _, opts := range []recognize.Options{{}, {NoLeo: true}} {
			trees, c := slipperTrees(t, tab, words, opts)
			if len(trees) == 0 || !slices.ContainsFunc(leaves(trees[0]), func(lf *Tree) bool { return lf.From == lf.To }) {
				t.Errorf("%s %+v: no derivation with a zero-width ; leaf (%d derivations)", tc.name, opts, len(trees))
			}
			if len(c.Inserted()) == 0 {
				t.Errorf("%s %+v: the slipper inserted nowhere", tc.name, opts)
			}
			if tc.toy == "right-recursive list" && !opts.NoLeo {
				memos := 0
				for pos := range c.Sets {
					for sym := range tab.Symbols {
						if _, _, _, ok := c.LeoLink(pos, sym); ok {
							memos++
						}
					}
				}
				if memos == 0 {
					t.Errorf("%s: no Leo memo, so the list went untested with Leo on", tc.name)
				}
			}
		}
	}
}

// TestForestSlipperRefusesMisplacedInsert: two statements with nothing
// between them mid-block would need a ; away from } and end of input; the
// chart refuses them and the enumerator counts none, Leo on and off.
func TestForestSlipperRefusesMisplacedInsert(t *testing.T) {
	for _, name := range []string{"block", "right-recursive list"} {
		tab := slipperToy(t, name)
		for _, src := range []string{"LB A A PERLY_SEMICOLON PERLY_BRACE_CLOSE", "A A PERLY_SEMICOLON"} {
			words := strings.Fields(src)
			if n := brute(tab, words, tab.Start, 0, len(words), map[[3]int]bool{}); n != 0 {
				t.Errorf("%s %q: brute force counts %d", name, src, n)
			}
			for _, opts := range []recognize.Options{{}, {NoLeo: true}} {
				if trees, c := slipperTrees(t, tab, words, opts); c.Accepted() || len(trees) != 0 {
					t.Errorf("%s %q %+v: accepted %v, %d derivations", name, src, opts, c.Accepted(), len(trees))
				}
			}
		}
	}
}

// TestForestSlipperNoDoubleCount: an explicit ; before } is not an inserted
// one as well: `LB A ; RB` has exactly one derivation, Leo on and off.
func TestForestSlipperNoDoubleCount(t *testing.T) {
	for _, name := range []string{"block", "right-recursive list"} {
		tab := slipperToy(t, name)
		words := strings.Fields("LB A PERLY_SEMICOLON PERLY_BRACE_CLOSE")
		for _, opts := range []recognize.Options{{}, {NoLeo: true}} {
			if trees, _ := slipperTrees(t, tab, words, opts); len(trees) != 1 {
				t.Errorf("%s %+v: %d derivations, want 1", name, opts, len(trees))
			}
		}
	}
}

// TestBuildRefusedChartIsNil: a chart that does not accept has no forest, so
// Build returns nil rather than a forest with no root.
func TestBuildRefusedChartIsNil(t *testing.T) {
	tab := committedTables(t)
	for _, src := range []string{"my $x = ;\n", "sub {", "1 +", "}"} {
		s, _ := lex.Lex([]byte(src), tab.Tokens)
		l := lex.Linear(s)
		c, err := recognize.Recognize(recognize.New(tab, recognize.Options{}), l)
		if err != nil || c.Accepted() {
			t.Fatalf("%q: %v, accepted %v; want a refusing chart", src, err, err == nil && c.Accepted())
		}
		if f := Build(tab, c, l); f != nil {
			t.Errorf("%q: Build of a refused chart = %+v, want nil", src, f)
		}
	}
}

// leveledToyName is the fuzz oracle's toy with levels (recognize's
// FuzzRecognize), a committed bison toy that passes prectab.Feasible.
const leveledToyName = "mixed"

// TestBruteForceJudgedOverLeveledToy: the brute-force outside reference, judged.
// Over the toy with levels, on every input of up to three of its terminals and
// on each of bison's sentences of it, the no-precedence chart's forest holds
// every derivation brute force counts; the derivations ConstrainReference keeps
// of it, an outside judge, are those of the forest Build makes of the judged
// recognizer's chart in the explicit form, and the two charts' acceptance
// follows. It logs the derivations precedence refused, and requires some.
func TestBruteForceJudgedOverLeveledToy(t *testing.T) {
	ty := loadToy(t, leveledToyName)
	tab, p := ty.tab, ty.prec
	if _, err := prectab.Feasible(p); err != nil {
		t.Fatalf("the %s toy is not feasible: %v", leveledToyName, err)
	}
	judged, err := recognize.NewJudged(tab, p, recognize.Options{})
	if err != nil {
		t.Fatal(err)
	}
	var terms []string
	for _, s := range tab.Symbols {
		if s.Terminal {
			terms = append(terms, s.Name)
		}
	}
	all := inputs(terms, 3)
	for _, s := range ty.sentences {
		all = append(all, s.words)
	}
	kept, refused := 0, 0
	for _, words := range all {
		want := brute(tab, words, tab.Start, 0, len(words), map[[3]int]bool{})
		plain, _, l := toyForest(t, tab, words, recognize.Options{})
		if (plain != nil) != (want > 0) {
			t.Fatalf("%q: the no-precedence forest %v, %d derivations by brute force", words, plain != nil, want)
		}
		var outside []string
		if plain != nil && plain.ConstrainReference(p) {
			outside = derivationTexts(t, plain, want)
		}
		c, err := recognize.Recognize(judged, l)
		if err != nil {
			t.Fatal(err)
		}
		var inside []string
		if c.Accepted() {
			f := Build(tab, c, l)
			inside = derivationTexts(t, f, want)
			trees, _ := f.Derivations(f.Root, want+1)
			for _, tr := range trees {
				if err := checkTree(tab, l, c.Inserted(), tr, map[[3]int]bool{}); err != nil {
					t.Fatalf("%q: %v", words, err)
				}
			}
		}
		if !slices.Equal(inside, outside) {
			t.Errorf("%q: the judged chart's forest has %d derivations, ConstrainReference keeps %d of brute force's %d", words, len(inside), len(outside), want)
		}
		kept, refused = kept+len(outside), refused+want-len(outside)
	}
	t.Logf("inputs: %d", len(all))
	t.Logf("kept derivations: %d", kept)
	t.Logf("refused derivations: %d", refused)
	if kept == 0 || refused == 0 {
		t.Errorf("kept %d and refused %d derivations; want both non-zero", kept, refused)
	}
}

// derivationTexts is f's derivations from its root, as sorted text, at most
// limit; more than limit, or a cut enumeration, fails t.
func derivationTexts(t *testing.T, f *Forest, limit int) []string {
	t.Helper()
	trees, cut := f.Derivations(f.Root, limit+1)
	if cut || len(trees) > limit {
		t.Fatalf("%d derivations (cut %v), more than brute force's %d", len(trees), cut, limit)
	}
	var out []string
	for _, tr := range trees {
		out = append(out, treeText(tr))
	}
	slices.Sort(out)
	return out
}
