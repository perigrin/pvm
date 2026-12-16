// ABOUTME: The set-1626 observer (design §3, §5): no input's token carrying {HASHBRACK, PERLY_BRACE_OPEN} follows a completed indirob ::= scalar.
// ABOUTME: Over the in-tree corpus and set1626-inputs.txt, linear and branched; perl.git's half is in precedence_perlgit_test.go.

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
)

// set1626Inputs is the committed constructed inputs, each from a "### <name>" line to the next.
var set1626Inputs = filepath.Join("internal", "chart", "cmd", "ratchet", "testdata", "set1626-inputs.txt")

// pairCount is what a pairObserver saw: the tokens carrying its terminal set, the token positions whose chart set
// holds its rule completed, and of those the ones whose token carries the set, a completion right before it. gap is the
// fewest tokens from a completion to a later token carrying the set, -1 where none follows one.
type pairCount struct{ carrying, completions, reaching, gap int }

// pairObserver adds up, over the inputs it observes, the pairCount of rule and terminal set set.
type pairObserver struct {
	tab       *grammar.Tables
	r         *recognize.Recognizer
	rule, set int
	inputs    int
	pairCount
}

// newPairObserver names the rule by its text ("LHS ::= RHS") and the terminal set by its members, so a renumbered
// table cannot be observed by coincidence.
func newPairObserver(t *testing.T, tab *grammar.Tables, rule string, set ...string) *pairObserver {
	t.Helper()
	o := &pairObserver{tab: tab, r: recognize.New(tab, recognize.Options{}), rule: -1, set: -1}
	for r := range tab.Rules {
		if ruleText(tab, r) == rule {
			o.rule = r
		}
	}
	for id, members := range tab.TerminalSets {
		if setText(tab, members) == strings.Join(set, " ") {
			o.set = id
		}
	}
	if o.rule < 0 || o.set < 0 {
		t.Fatalf("rule %q is %d, terminal set {%s} is %d", rule, o.rule, strings.Join(set, " "), o.set)
	}
	return o
}

// observe recognizes src, adds what it holds and returns it.
func (o *pairObserver) observe(src []byte) (pairCount, error) {
	n := pairCount{gap: -1}
	s, _ := lex.Lex(src, o.tab.Tokens)
	c, err := recognize.Recognize(o.r, lex.Linear(s))
	if err != nil {
		return n, err
	}
	o.inputs++
	completed := func(it recognize.Item) bool { return slices.Contains(o.tab.States[it.State].Reduces, o.rule) }
	last := -1 // the latest position holding a completion
	for k, tk := range s.Tokens {
		if k < len(c.Sets) && slices.ContainsFunc(c.Sets[k].Items(), completed) {
			n.completions++
			last = k
		}
		if tk.TerminalSet != o.set {
			continue
		}
		n.carrying++
		if last == k {
			n.reaching++
		}
		if last >= 0 && (n.gap < 0 || k-last < n.gap) {
			n.gap = k - last
		}
	}
	o.carrying += n.carrying
	o.completions += n.completions
	o.reaching += n.reaching
	return n, nil
}

// TestSet1626NeverReachedCorpus: over every in-tree corpus file and every committed constructed input, no token
// carrying set 1626 follows a completed indirob ::= scalar. Reaching it is a design §7 stop, not a number to update.
func TestSet1626NeverReachedCorpus(t *testing.T) {
	t.Chdir("../../../..")
	files, srcs, err := corpus()
	if err != nil {
		t.Fatal(err)
	}
	o := newPairObserver(t, committedTables(t), "indirob ::= scalar", "HASHBRACK", "PERLY_BRACE_OPEN")
	for _, f := range files {
		if _, err := o.observe(srcs[f.Path]); err != nil {
			t.Fatalf("%s: %v", f.Path, err)
		}
	}
	nfiles := o.inputs
	inputs := constructedInputs(t)
	for _, in := range inputs {
		n, err := o.observe(in.src)
		if err != nil {
			t.Fatalf("%s: %v", in.name, err)
		}
		t.Logf("constructed input %q: set-1626 tokens: %d completions: %d nearest set-1626 token after a completion: %d",
			in.name, n.carrying, n.completions, n.gap)
		// An input probes set 1626 where it carries the set right after a completion of the rule, or as near as the
		// lexer allows: one or two tokens on (the fixture's header says why).
		if n.gap < 0 || n.gap > 2 {
			t.Errorf("constructed input %q: %d completions of indirob ::= scalar, %d set-1626 tokens, nearest %d after one; want 0 to 2",
				in.name, n.completions, n.carrying, n.gap)
		}
	}
	t.Logf("files: %d constructed inputs: %d tokens carrying set 1626: %d indirob ::= scalar completions: %d reaching set 1626: %d",
		nfiles, len(inputs), o.carrying, o.completions, o.reaching)
	if nfiles == 0 || len(inputs) < 14 || o.carrying == 0 || o.completions == 0 {
		t.Errorf("observed nothing: %d files, %d constructed inputs, %d tokens carrying set 1626, %d completions", nfiles,
			len(inputs), o.carrying, o.completions)
	}
	if o.reaching != 0 {
		t.Errorf("set 1626 reached %d times after indirob ::= scalar: a design §7 stop", o.reaching)
	}
}

// TestSet1626ObserverCountsAnOccurringPair: the observer counts a pair the corpus does reach, indirob ::= scalar
// before set 1626's neighbour {PERLY_BRACE_OPEN} ($$ref{key}, *$glob{IO}), over the corpus and in a constructed input,
// and counts nothing for a set no token carries after the rule, so its 0 for set 1626 is a count.
func TestSet1626ObserverCountsAnOccurringPair(t *testing.T) {
	t.Chdir("../../../..")
	files, srcs, err := corpus()
	if err != nil {
		t.Fatal(err)
	}
	o := newPairObserver(t, committedTables(t), "indirob ::= scalar", "PERLY_BRACE_OPEN")
	for _, f := range files {
		if _, err := o.observe(srcs[f.Path]); err != nil {
			t.Fatalf("%s: %v", f.Path, err)
		}
	}
	t.Logf("corpus: files: %d completions: %d reaching {PERLY_BRACE_OPEN}: %d", o.inputs, o.completions, o.reaching)
	if o.reaching == 0 {
		t.Error("the corpus's indirob ::= scalar before { counted 0")
	}
	for _, c := range []struct {
		src  string
		want bool
	}{{"my $r = {}; my $v = $$r{key};", true}, {"my $g = \\*STDOUT; my $io = *$g{IO};", true}, {"my $r = {}; my $v = $$r;", false}} {
		n, err := o.observe([]byte(c.src))
		t.Logf("%q: reaching {PERLY_BRACE_OPEN}: %d", c.src, n.reaching)
		if err != nil || (n.reaching > 0) != c.want {
			t.Errorf("%q: reaching %d, %v; want reached %t", c.src, n.reaching, err, c.want)
		}
	}
}

// constructedInput is one input of set1626Inputs.
type constructedInput struct {
	name string
	src  []byte
}

func constructedInputs(t *testing.T) []constructedInput {
	t.Helper()
	b, err := os.ReadFile(set1626Inputs)
	if err != nil {
		t.Fatal(err)
	}
	var ins []constructedInput
	for _, line := range strings.SplitAfter(string(b), "\n") {
		if name, ok := strings.CutPrefix(line, "### "); ok {
			ins = append(ins, constructedInput{name: strings.TrimSpace(name)})
		} else if len(ins) > 0 {
			ins[len(ins)-1].src = append(ins[len(ins)-1].src, line...)
		}
	}
	return ins
}

// ruleText is rule r as "LHS ::= RHS".
func ruleText(tab *grammar.Tables, r int) string {
	parts := []string{tab.Symbols[tab.Rules[r].LHS].Name, "::="}
	for _, x := range tab.Rules[r].RHS {
		parts = append(parts, tab.Symbols[x].Name)
	}
	return strings.Join(parts, " ")
}

// setText is a terminal set's member names, in id order.
func setText(tab *grammar.Tables, set []int) string {
	names := make([]string, len(set))
	for i, x := range set {
		names[i] = tab.Symbols[x].Name
	}
	return strings.Join(names, " ")
}

// branchCount is what a pairObserver saw on a branching lattice: the nodes where edges of different sets leave, those
// whose union holds every terminal of its set (a branched {), the nodes whose set holds its rule completed, and of
// those the ones whose lookahead, the union, holds every terminal of its set, which reach it.
type branchCount struct{ forks, union, completions, reaching int }

// observeLattice recognizes l, a lattice whose node k's lookahead is the union of the sets of the edges leaving it
// (recognize's Recognizer.lookahead), and returns what it holds.
func (o *pairObserver) observeLattice(l *lex.Lattice[lex.None]) (branchCount, error) {
	var n branchCount
	c, err := recognize.Recognize(o.r, l)
	if err != nil {
		return n, err
	}
	out := make([][]int, len(l.Nodes))
	for _, e := range l.Edges {
		if !slices.Contains(out[e.From], e.Token.TerminalSet) {
			out[e.From] = append(out[e.From], e.Token.TerminalSet)
		}
	}
	members := o.tab.TerminalSets[o.set]
	holds := func(sets []int) bool {
		return !slices.ContainsFunc(members, func(x int) bool {
			return !slices.ContainsFunc(sets, func(s int) bool { return slices.Contains(c.Terminals(s), x) })
		})
	}
	completed := func(it recognize.Item) bool { return slices.Contains(o.tab.States[it.State].Reduces, o.rule) }
	for k, sets := range out {
		union := holds(sets)
		if len(sets) > 1 {
			n.forks++
			if union {
				n.union++
			}
		}
		if k < len(c.Sets) && c.Sets[k] != nil && slices.ContainsFunc(c.Sets[k].Items(), completed) {
			n.completions++
			if union {
				n.reaching++
			}
		}
	}
	return n, nil
}

// observeBranched is observeLattice over src's lattice with every branch point's readings beside the plain lex
// (chart.BranchLattice, un-narrowed as observe's lattice is), and how many points src has.
func (o *pairObserver) observeBranched(name string, src []byte) (branchCount, int, error) {
	f := chart.CensusFile(name, src)
	_, br := chart.BranchLattice(o.tab, lex.Linear, f.Source, f)
	n, err := o.observeLattice(br)
	return n, len(f.Points), err
}

// branchedBraces are inputs whose user word before a { is a branch point, its { a block on one reading and a hash on
// another, after a completed indirob ::= scalar where the grammar has one: the branched { of A13.
var branchedBraces = []string{
	"print $fh foo { a => 1 };",
	"print {$fh} foo { a => 1 };",
	"my $x = $$r; foo { a => 1 };",
	"exec $prog foo { a => 1 } if 0;",
	"my @s = sort $by foo { a => 1 };",
	"print $Foo::fh foo { a => 1 };",
	"foo { a => 1 }; bar { b => 2 };",
}

// pointFiles is the files a corpus's points file (testdata/branching/points/<corpus>.txt) lists, each once: the
// files with a branch point. Every other file's branched lattice is its linear one.
func pointFiles(t *testing.T, corpus string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("internal", "chart", "testdata", "branching", "points", corpus+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if name, _, _ := strings.Cut(l, "\t"); !strings.HasPrefix(l, "#") && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// TestSet1626UnreachedOnBranchingLattices: TestSet1626NeverReachedCorpus's claim on branching lattices (A13). At a
// fork the recognizer's lookahead is the union of the sets leaving the node, and a branched {'s union is set 1626's
// terminals, so the claim is that no node holding a
// completed indirob ::= scalar has a union holding both. Observed over every T1 file with a branch point (the census's
// points/t1.txt; a file with none has its linear lattice, which TestSet1626NeverReachedCorpus observes), every
// constructed input and branchedBraces, each with its points read every way. Every branched {'s fork has a union
// holding set 1626 (the plain lex's set 1626 beside the block reading's {PERLY_BRACE_OPEN}), and the observer counts:
// a lattice whose { after `print $fh` is PERLY_BRACE_OPEN on one edge and HASHBRACK on another reaches it. Reaching it is a design §7 stop.
func TestSet1626UnreachedOnBranchingLattices(t *testing.T) {
	t.Chdir("../../../..")
	o := newPairObserver(t, committedTables(t), "indirob ::= scalar", "HASHBRACK", "PERLY_BRACE_OPEN")
	var total branchCount
	add := func(n branchCount) {
		total.forks, total.union, total.completions, total.reaching = total.forks+n.forks, total.union+n.union,
			total.completions+n.completions, total.reaching+n.reaching
	}
	files := pointFiles(t, "t1")
	for _, name := range files {
		src, err := os.ReadFile(filepath.Join(t1Dir(), name))
		if err != nil {
			t.Fatal(err)
		}
		n, points, err := o.observeBranched(name, src)
		if err != nil || points == 0 {
			t.Fatalf("T1/%s: %d points, %v", name, points, err)
		}
		add(n)
	}
	ins := constructedInputs(t)
	for _, b := range branchedBraces {
		ins = append(ins, constructedInput{name: "branched: " + b, src: []byte(b)})
	}
	for _, in := range ins {
		n, points, err := o.observeBranched(in.name, in.src)
		if err != nil {
			t.Fatalf("%s: %v", in.name, err)
		}
		t.Logf("%q: points %d forks %d holding set 1626 %d completions %d reaching %d", in.name, points, n.forks, n.union,
			n.completions, n.reaching)
		if strings.HasPrefix(in.name, "branched: ") && n.union == 0 {
			t.Errorf("%q: no fork's union holds set 1626", in.name)
		}
		add(n)
	}
	t.Logf("T1 point files: %d inputs: %d forks: %d whose union holds set 1626: %d completions: %d reaching set 1626: %d",
		len(files), len(ins), total.forks, total.union, total.completions, total.reaching)
	if len(files) == 0 || total.union == 0 || total.completions == 0 {
		t.Errorf("observed nothing: %d files, %d forks whose union holds set 1626, %d completions", len(files), total.union, total.completions)
	}
	if total.reaching != 0 {
		t.Errorf("set 1626 reached %d times after indirob ::= scalar on a branching lattice: a design §7 stop", total.reaching)
	}

	// The control: `print $fh { a => 1 };`, its { also read as HASHBRACK on an edge of its own.
	const src = "print $fh { a => 1 };"
	s, _ := lex.Lex([]byte(src), o.tab.Tokens)
	l := lex.Linear(s)
	e := l.Edges[slices.IndexFunc(l.Edges, func(e lex.Edge) bool { return s.Raw[e.Token.Index].Start == strings.Index(src, "{") })]
	e.Token.TerminalSet = recognize.SetID(o.tab, []int{slices.IndexFunc(o.tab.Symbols, func(x grammar.TableSymbol) bool { return x.Name == "HASHBRACK" })})
	l.Edges = append(l.Edges, e)
	if n, err := o.observeLattice(l); err != nil || n.union != 1 || n.reaching != 1 {
		t.Errorf("the control %q split at its {: %+v, %v; want one fork holding set 1626, reached", src, n, err)
	}
}
