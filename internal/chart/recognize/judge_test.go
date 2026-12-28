// ABOUTME: Tests the judged recognizer's reduce side: its two precedence sources, the verdict per completion and
// ABOUTME: parent state, the vacuous case, refusal records beside the sets, Leo crossing a refusal, and the prune.

package recognize

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/prectab"
)

// mustJudged is NewJudged(tab, p, opts), failing tb on its error.
func mustJudged(tb testing.TB, tab *grammar.Tables, p *prectab.Precedence, opts Options) *Recognizer {
	tb.Helper()
	r, err := NewJudged(tab, p, opts)
	if err != nil {
		tb.Fatal(err)
	}
	return r
}

// precToy is a toy's tables and the Precedence of levels over them, rulePrec naming the first rules' %prec tokens
// ("" for none, the rest none) and refused the rules bison's states hold that the tables lack.
func precToy(tb testing.TB, levels []grammar.Level, rulePrec []string, refused []grammar.Rule, statements ...string) (*grammar.Tables, *prectab.Precedence) {
	tb.Helper()
	tab := toyTables(tb, statements...)
	p, err := prectab.NewPrecedence(tab, levels, append(rulePrec, make([]string, len(tab.Rules)-len(rulePrec))...), refused)
	if err != nil {
		tb.Fatal(err)
	}
	return tab, p
}

// opToy is S ::= E | Q X, Q ::= NUM, E ::= E PLUS NUM %prec PLUS | E PLUS NUM TIMES NUM | E TIMES NUM %prec TIMES |
// NUM, PLUS below TIMES, both left: the state after E PLUS NUM shifts TIMES, which wins, so E PLUS NUM completes
// before PLUS and is refused before TIMES. X follows Q, never E.
func opToy(tb testing.TB) (*grammar.Tables, *prectab.Precedence) {
	return precToy(tb, []grammar.Level{{N: 1, Assoc: "left", Tokens: []string{"PLUS"}}, {N: 2, Assoc: "left", Tokens: []string{"TIMES"}}},
		[]string{"", "", "", "PLUS", "TIMES", "TIMES"}, nil,
		"S ::= E | Q X", "Q ::= NUM", "E ::= E PLUS NUM | E PLUS NUM TIMES NUM | E TIMES NUM | NUM")
}

// symbolID is the id of the symbol named name, -1 for none.
func symbolID(tab *grammar.Tables, name string) int {
	return slices.IndexFunc(tab.Symbols, func(s grammar.TableSymbol) bool { return s.Name == name })
}

// opLattice is NUM PLUS NUM, a token whose set is next's terminals, then NUM: node 3 is where E PLUS NUM completes
// from node 0, before that token. The set is appended to tab's.
func opLattice(tab *grammar.Tables, next ...string) *lex.Lattice[lex.None] {
	l := tokens(tab, "NUM", "PLUS", "NUM", "NUM", "NUM")
	var set []int
	for _, n := range next {
		set = append(set, symbolID(tab, n))
	}
	slices.Sort(set)
	l.Edges[3].Token.TerminalSet = len(tab.TerminalSets)
	tab.TerminalSets = append(tab.TerminalSets, set)
	return l
}

// opNode3 is the judged chart of opToy's opLattice(next) at node 3: its items, and whether a completion was refused
// there; and the no-precedence chart's items there.
func opNode3(t *testing.T, opts Options, next ...string) (judged []Item, refused bool, plain []Item) {
	t.Helper()
	tab, p := opToy(t)
	l := opLattice(tab, next...)
	c := mustRecognize(t, mustJudged(t, tab, p, opts), l)
	u := mustRecognize(t, NewNoPrecedence(tab, opts), l)
	return c.Sets[3].Items(), c.RefusedAt(3), u.Sets[3].Items()
}

// TestReduceSideRefusesForbiddenCompletion: a completion forbidden before every terminal of the lookahead that can
// follow its LHS is refused, recorded, and advances no parent, on opToy and on perly.y's 1 + 2 * 3;, while one
// allowed is kept; and each of perly.y's six parent-dependent pairs is judged by the parent state it completes into,
// refused under some and kept under others, as V1's parentForbid has it, also through the indirob toy's sentences.
func TestReduceSideRefusesForbiddenCompletion(t *testing.T) {
	t.Run("toy", func(t *testing.T) {
		judged, refused, plain := opNode3(t, Options{}, "TIMES")
		if !refused || len(judged) >= len(plain) {
			t.Errorf("before TIMES: refused %v, %d items judged and %d not; want a refusal and fewer items", refused, len(judged), len(plain))
		}
		judged, refused, plain = opNode3(t, Options{}, "PLUS")
		if refused || !slices.Equal(judged, plain) {
			t.Errorf("before PLUS: refused %v, items %v judged and %v not; want none refused, the same items", refused, judged, plain)
		}
	})
	t.Run("perly", func(t *testing.T) {
		tab := committedTables(t)
		s, _ := lex.Lex([]byte("1 + 2 * 3;"), tab.Tokens)
		l := lex.Linear(s)
		c := mustRecognize(t, mustJudged(t, tab, nil, Options{}), l)
		u := mustRecognize(t, NewNoPrecedence(tab, Options{}), l)
		if !c.Accepted() || !c.RefusedAt(3) || len(c.Sets[3].Items()) >= len(u.Sets[3].Items()) {
			t.Errorf("1 + 2 * 3;: accepted %v, a refusal at node 3 (before *) %v, %d items there judged and %d not; want accepted, refused, fewer",
				c.Accepted(), c.RefusedAt(3), len(c.Sets[3].Items()), len(u.Sets[3].Items()))
		}
	})
	t.Run("parent-pairs", func(t *testing.T) {
		tab := committedTables(t)
		r := mustJudged(t, tab, nil, Options{})
		j, p := r.judge, r.judge.p
		pairs, both := 0, 0
		for k, v := range p.ReduceAt {
			if v != 2 {
				continue
			}
			pairs++
			rule, term := k/p.NT, k%p.NT
			lhs := tab.Rules[rule].LHS
			la := r.g.bitsOf([]int{term})
			follows := r.g.follow[lhs].intersects(la)
			kept, refused := 0, 0
			for s := range tab.States {
				pi := j.parentItem(s, lhs)
				if pi < 0 {
					continue
				}
				got, _ := j.verdict(rule, r.g.follow[lhs], la, pi)
				// Where the terminal cannot follow the LHS the completion is refused vacuously, whatever the parent.
				if want := !follows || !p.ReducesFree(rule, term, pi); got != want {
					t.Errorf("%s before %s under state %d: refused %v, want %v", tab.Symbols[lhs].Name, tab.Symbols[term].Name, s, got, want)
				}
				if got {
					refused++
				} else {
					kept++
				}
			}
			t.Logf("rule %d (%s) before %s, in FOLLOW %v: refused under %d parent states, kept under %d", rule, tab.Symbols[lhs].Name, tab.Symbols[term].Name, follows, refused, kept)
			if follows {
				both++
				if refused == 0 || kept == 0 {
					t.Errorf("rule %d before %s: refused under %d parent states, kept under %d; want some of each", rule, tab.Symbols[term].Name, refused, kept)
				}
			}
		}
		if both == 0 {
			t.Error("no parent-dependent pair's terminal can follow its LHS, so no parent state decides one")
		}
		if pairs != 6 {
			t.Errorf("%d parent-dependent pairs on perly.y; want 6", pairs)
		}
	})
	t.Run("indirob-toy", func(t *testing.T) {
		tab, p := fixtureToy(t, "indirob")
		indirob := symbolID(tab, "indirob")
		r := mustJudged(t, tab, p, Options{})
		for _, tc := range []struct {
			words   string
			refused bool
		}{{"LSTOP VAR LB NUM RB", true}, {"SNAIL VAR LB NUM RB", false}} {
			c := mustRecognize(t, r, tokens(tab, strings.Fields(tc.words)...))
			got := false
			for _, it := range c.Sets[1].Items() {
				got = got || c.Refused(2, indirob, 1, it.State)
			}
			if got != tc.refused || !c.Accepted() {
				t.Errorf("%s: indirob from node 1 refused before LB %v, accepted %v; want refused %v, accepted", tc.words, got, c.Accepted(), tc.refused)
			}
		}
	})
}

// fixtureToy loads the committed toy fixture name (testdata/precedence/toys) as tables and their Precedence.
func fixtureToy(t testing.TB, name string) (*grammar.Tables, *prectab.Precedence) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "testdata", "precedence", "toys", name+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	var levels []grammar.Level
	var statements, rulePrec []string
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		switch {
		case len(f) > 1 && f[0] == "level":
			levels = append(levels, grammar.Level{N: len(levels) + 1, Assoc: f[1], Tokens: f[2:]})
		case len(f) > 1 && f[0] == "rule":
			lhs, rhs, _ := strings.Cut(strings.Join(f[2:], " "), ":")
			rhs, prec, _ := strings.Cut(rhs, "%prec")
			statements = append(statements, lhs+" ::= "+rhs)
			rulePrec = append(rulePrec, strings.TrimSpace(prec))
		}
	}
	return precToy(t, levels, rulePrec, nil, statements...)
}

// TestReduceSideMixedVerdictSetKept: E PLUS NUM before {PLUS, TIMES}, forbidden before TIMES and allowed before PLUS,
// both in FOLLOW(E), is kept: nothing refused, and the set the no-precedence recognizer builds.
func TestReduceSideMixedVerdictSetKept(t *testing.T) {
	judged, refused, plain := opNode3(t, Options{}, "PLUS", "TIMES")
	if refused || !slices.Equal(judged, plain) {
		t.Errorf("before {PLUS, TIMES}: refused %v, items %v judged and %v not; want none refused, the same items", refused, judged, plain)
	}
	if _, refused, _ := opNode3(t, Options{}, "TIMES"); !refused {
		t.Error("before TIMES alone the completion is not refused, so the mixed set's keeping proves nothing")
	}
}

// TestReduceSideIgnoresTerminalsOutsideFollow: E PLUS NUM before {TIMES, X}, X outside FOLLOW(E), is refused as
// before TIMES alone: a terminal that cannot follow E does not save it.
func TestReduceSideIgnoresTerminalsOutsideFollow(t *testing.T) {
	judged, refused, _ := opNode3(t, Options{}, "TIMES", "X")
	alone, _, _ := opNode3(t, Options{}, "TIMES")
	if !refused || !slices.Equal(judged, alone) {
		t.Errorf("before {TIMES, X}: refused %v, items %v; want refused, as before TIMES alone, %v", refused, judged, alone)
	}
}

// TestReduceSideNoFollowingTerminal pins the vacuous case: before X, which cannot follow E, no terminal of the set
// can follow the completion's LHS, and the rule holds vacuously, so the completion is refused, with lookahead and
// with NoLookahead alike, and recorded nowhere (no parent advances over E there from any origin, so Build has
// nothing to pair). Without precedence, NoLookahead completes it, so the case is live.
func TestReduceSideNoFollowingTerminal(t *testing.T) {
	with, recWith, _ := opNode3(t, Options{}, "X")
	without, recWithout, plain := opNode3(t, Options{NoLookahead: true}, "X")
	if !slices.Equal(with, without) || recWith || recWithout {
		t.Errorf("before X: items %v with lookahead, %v without, records %v and %v; want the same items, no records", with, without, recWith, recWithout)
	}
	if len(plain) <= len(without) {
		t.Errorf("before X under NoLookahead: %d items without precedence, %d judged; want the completion refused", len(plain), len(without))
	}
}

// TestRefusalRecordsOutsideSetIdentity: on one recognizer, node 3 of NUM PLUS NUM before TIMES and before X holds the
// same items, E PLUS NUM's completion refused before both, by precedence before TIMES, which records it, and
// vacuously before X, which does not: the two nodes share one interned *Set while their records differ.
func TestRefusalRecordsOutsideSetIdentity(t *testing.T) {
	tab, p := opToy(t)
	r := mustJudged(t, tab, p, Options{})
	a := mustRecognize(t, r, opLattice(tab, "TIMES"))
	b := mustRecognize(t, r, opLattice(tab, "X"))
	if a.RefusedAt(3) == b.RefusedAt(3) {
		t.Fatalf("records at node 3: %v before TIMES, %v before X; want them to differ", a.RefusedAt(3), b.RefusedAt(3))
	}
	if a.Sets[3] != b.Sets[3] || !b.Interned[3] {
		t.Errorf("node 3 before TIMES and before X differ only in their records but do not share one interned set")
	}
}

// TestRefusalRecordsServedByCache: a cache hit serves the records its storing node kept, so a warm recognizer's
// chart refuses where a cold one does.
func TestRefusalRecordsServedByCache(t *testing.T) {
	tab, p := opToy(t)
	l := opLattice(tab, "TIMES")
	r := mustJudged(t, tab, p, Options{})
	mustRecognize(t, r, l)
	warm := mustRecognize(t, r, l)
	if !warm.Cached[3] || !warm.RefusedAt(3) {
		t.Errorf("node 3 on a warm recognizer: cached %v, records %v; want served from the cache with its records", warm.Cached[3], warm.RefusedAt(3))
	}
}

// powToy is S ::= E | E T NUM, E ::= NUM POW E | NUM, POW right below T left, with E ::= E T NUM in bison's states
// but not the tables (a refused rule): the state after NUM POW E shifts T there, so E ::= NUM POW E is refused
// before T, while the chart's set after POW holds one item awaiting E, a Leo item. A Leo chain up NUM POW NUM POW
// NUM before T crosses that refused completion.
func powToy(tb testing.TB) (*grammar.Tables, *prectab.Precedence) {
	name := func(s string) grammar.Symbol { return grammar.Symbol{Kind: grammar.Name, Text: s} }
	return precToy(tb, []grammar.Level{{N: 1, Assoc: "right", Tokens: []string{"POW"}}, {N: 2, Assoc: "left", Tokens: []string{"T"}}},
		nil, []grammar.Rule{{LHS: "E", RHS: []grammar.Symbol{name("E"), name("T"), name("NUM")}}},
		"S ::= E | E T NUM", "E ::= NUM POW E | NUM")
}

// TestLeoCrossesRefusedCompletion: on powToy, the judged recognizer with Leo and without agree on acceptance,
// Expected and the refusal records at every node, with lookahead and without, over inputs whose Leo chains are
// taken and one whose chain crosses a refused completion. It logs both counts and requires both non-zero.
func TestLeoCrossesRefusedCompletion(t *testing.T) {
	tab, p := powToy(t)
	steps, crossed := 0, 0
	for _, in := range []string{"NUM POW NUM POW NUM T NUM", "NUM POW NUM POW NUM", "NUM POW NUM POW NUM POW NUM", "NUM T NUM", "NUM POW NUM T NUM"} {
		l := tokens(tab, strings.Fields(in)...)
		for _, noLA := range []bool{false, true} {
			on := mustJudged(t, tab, p, Options{NoLookahead: noLA})
			off := mustJudged(t, tab, p, Options{NoLookahead: noLA, NoLeo: true})
			a, b := mustRecognize(t, on, l), mustRecognize(t, off, l)
			steps, crossed = steps+on.leoSteps, crossed+on.leoRefused
			if a.Accepted() != b.Accepted() {
				t.Errorf("%s, lookahead off %v: accepted %v with Leo, %v without", in, noLA, a.Accepted(), b.Accepted())
			}
			for pos := range a.Sets {
				x, _ := a.Expected(pos)
				y, _ := b.Expected(pos)
				if !slices.Equal(x, y) || !slices.Equal(recordsAt(a, pos), recordsAt(b, pos)) {
					t.Errorf("%s, lookahead off %v, node %d: Expected %v and records %v with Leo, %v and %v without", in, noLA, pos, x, recordsAt(a, pos), y, recordsAt(b, pos))
				}
			}
		}
	}
	t.Logf("leo steps: %d", steps)
	t.Logf("refused completions crossed: %d", crossed)
	if steps == 0 || crossed == 0 {
		t.Errorf("leo steps %d, refused completions crossed %d; want both non-zero", steps, crossed)
	}
}

// recordsAt is c's refusal records at node pos.
func recordsAt(c *Chart, pos int) []refusal {
	if c.refused == nil {
		return nil
	}
	return c.refused[pos]
}

// TestJudgedOverLevellessTablesRecognizesAsBefore: tables that are not perly.y's declare no levels, so the derived
// form judges nothing by that fact: over package recognize's level-less toy grammars and FuzzRecognize's seeds'
// grammars, under every Options combination, NewJudged with no precedence gives no error and the no-precedence
// recognizer's sets, Expected and acceptance at every node.
func TestJudgedOverLevellessTablesRecognizesAsBefore(t *testing.T) {
	type input struct {
		tab *grammar.Tables
		l   *lex.Lattice[lex.None]
	}
	same := func(t *testing.T, ins []input) {
		t.Helper()
		for _, in := range ins {
			for _, o := range []Options{{}, {NoLookahead: true}, {NoLeo: true}, {NoCache: true}, {NoLookahead: true, NoLeo: true}} {
				r, err := NewJudged(in.tab, nil, o)
				if err != nil {
					t.Fatalf("NewJudged: %v", err)
				}
				a, b := mustRecognize(t, r, in.l), mustRecognize(t, NewNoPrecedence(in.tab, o), in.l)
				if a.Accepted() != b.Accepted() {
					t.Fatalf("%v under %+v: accepted %v judged, %v not", in.l.Edges, o, a.Accepted(), b.Accepted())
				}
				for pos := range a.Sets {
					x, _ := a.Expected(pos)
					y, _ := b.Expected(pos)
					if !slices.Equal(a.Sets[pos].Items(), b.Sets[pos].Items()) || !slices.Equal(x, y) {
						t.Fatalf("%v under %+v, node %d: items %v and Expected %v judged, %v and %v not", in.l.Edges, o, pos, a.Sets[pos].Items(), x, b.Sets[pos].Items(), y)
					}
				}
			}
		}
		t.Logf("%d inputs", len(ins))
	}
	t.Run("recognize-toys", func(t *testing.T) {
		var ins []input
		for _, toy := range agreeToys {
			tab := toyTables(t, toy.rules...)
			words := [][]string{nil}
			for n := 0; n < len(words); n++ {
				if len(words[n]) < 4 {
					for _, w := range toy.words {
						words = append(words, append(slices.Clone(words[n]), slip.Replace(w)))
					}
				}
			}
			for _, w := range words {
				ins = append(ins, input{tab, tokens(tab, w...)})
			}
		}
		for _, g := range [][]string{rightRec, leoChainGrammar} {
			tab := toyTables(t, g...)
			for _, w := range []string{"A A A A A", "A A B A", "B A B A", "A C A"} {
				ins = append(ins, input{tab, tokens(tab, strings.Fields(w)...)})
			}
		}
		same(t, ins)
	})
	t.Run("fuzz-seeds", func(t *testing.T) {
		stmt := toyStmt(t)
		var ins []input
		for _, src := range fuzzSeeds {
			ins = append(ins, input{stmt, fuzzLattice(stmt, src)})
		}
		// FuzzRecognize's seeded grammar, on its seeded input A B A.
		g, err := buildToy(fuzzGrammar("\x00\x03\x01\x04\x02\x02\x01\x03\x02\x01\x01\x01\x01\x03\x01\x01\x00"))
		if err != nil {
			t.Fatal(err)
		}
		ins = append(ins, input{g, tokens(g, "T0", "T1", "T0")})
		same(t, ins)
	})
}

// TestJudgedJudgesCopyOfCommittedTables: the derived form decides perly.y by content, not by pointer: a copy of the
// committed tables and tables regenerated from grammar.Committed() are each judged with perly.y's precedence, their
// sets on the perly.y sample equal to the committed value's judged sets and different from the no-precedence
// recognizer's at some node.
func TestJudgedJudgesCopyOfCommittedTables(t *testing.T) {
	tab, files := corpusSample(t)
	sets := func(r *Recognizer) [][]Item {
		var out [][]Item
		for _, f := range files {
			c := mustRecognize(t, r, f.l)
			for _, s := range c.Sets {
				out = append(out, slices.Clone(s.Items()))
			}
		}
		return out
	}
	want := sets(mustJudged(t, tab, nil, Options{}))
	plain := sets(NewNoPrecedence(tab, Options{}))
	cp := *tab
	g, ref, err := grammar.Committed()
	if err != nil {
		t.Fatal(err)
	}
	regen, err := grammar.Generate(g, ref)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		tab  *grammar.Tables
	}{{"copy", &cp}, {"regenerated", regen}} {
		t.Run(tc.name, func(t *testing.T) {
			got := sets(mustJudged(t, tc.tab, nil, Options{}))
			differ := 0
			for i := range got {
				if !slices.Equal(got[i], plain[i]) {
					differ++
				}
				if !slices.Equal(got[i], want[i]) {
					t.Fatalf("%s: set %d differs from the committed value's judged set", tc.name, i)
				}
			}
			t.Logf("%s: %d sets, %d differing from the no-precedence recognizer's", tc.name, len(got), differ)
			if differ == 0 {
				t.Errorf("%s: judged as the no-precedence recognizer: nothing judged", tc.name)
			}
		})
	}
	// Rule for rule includes the RHS: perly.y's rule count and LHSes with one RHS symbol renamed are not perly.y's.
	t.Run("rhs-differs", func(t *testing.T) {
		other := cp
		other.Rules = slices.Clone(tab.Rules)
		r := slices.IndexFunc(other.Rules, func(r grammar.BNFRule) bool { return len(r.RHS) > 0 })
		other.Rules[r].RHS = append([]int{other.Rules[r].LHS}, other.Rules[r].RHS[1:]...)
		if d := deriveJudgement(&other); d.j != nil || d.err != nil {
			t.Errorf("rule %d's RHS changed: judged %v, error %v; want neither", r, d.j != nil, d.err)
		}
	})
}

// TestJudgedRefusesFailedDerivationOnPerlyTables: with the derivation of perly.y's precedence forced to fail through
// its grammar.Derived hook (prectab.Parsed), as TestPrecedenceGenerationErrorRefusesEveryFile forces it, the derived
// form returns that error from NewJudged and from Recognize for every input of the perly.y sample, and never judges
// nothing; the no-precedence recognizer over the same value still accepts the sample's files.
func TestJudgedRefusesFailedDerivationOnPerlyTables(t *testing.T) {
	_, files := corpusSample(t)
	g, ref, err := grammar.Committed()
	if err != nil {
		t.Fatal(err)
	}
	tab, err := grammar.Generate(g, ref) // its own value, whose precedence the forced error stands as
	if err != nil {
		t.Fatal(err)
	}
	forced := errors.New("forced: perly.y's precedence failed to derive")
	grammar.Derived(tab, func(*grammar.Tables) prectab.Parsed { return prectab.Parsed{Err: forced} })
	r, err := NewJudged(tab, nil, Options{})
	if err != forced {
		t.Fatalf("NewJudged's error %v; want the forced one", err)
	}
	accepted := 0
	for _, f := range files {
		if _, err := Recognize(r, f.l); err != forced {
			t.Fatalf("%s: Recognize's error %v; want the forced one", f.name, err)
		}
		if mustRecognize(t, NewNoPrecedence(tab, Options{}), f.l).Accepted() {
			accepted++
		}
	}
	if accepted == 0 {
		t.Error("the no-precedence recognizer accepts no file of the sample over the forced value")
	}
}

// depLeoToy is S ::= a B t, B ::= c B | c Z | b, Z ::= b t, b below t: after c the set holds one item awaiting B,
// B ::= c . B, a Leo item, beside Z ::= . b t, so the state after b there shifts t and B ::= b is refused before t
// under that parent, while after a, under S ::= a . B t, it is kept: a parent-dependent completion whose Leo
// item's parent state refuses it.
func depLeoToy(tb testing.TB) (*grammar.Tables, *prectab.Precedence) {
	return precToy(tb, []grammar.Level{{N: 1, Assoc: "left", Tokens: []string{"b"}}, {N: 2, Assoc: "left", Tokens: []string{"t"}}},
		nil, nil, "S ::= a B t", "B ::= c B | c Z | b", "Z ::= b t")
}

// TestLeoTakesNoParentDependentCompletion: on depLeoToy's a c b t, completing B ::= b from node 2 before t is
// parent-dependent, node 2 holds a Leo memo for B, and its one item is the parent that refuses it. The judged
// recognizer with Leo and without agree on acceptance (refused), Expected and records at every node, with lookahead
// and without: Leo is never taken over a completion whose verdict needs the parent.
func TestLeoTakesNoParentDependentCompletion(t *testing.T) {
	tab, p := depLeoToy(t)
	B := symbolID(tab, "B")
	r := slices.IndexFunc(tab.Rules, func(r grammar.BNFRule) bool { return r.LHS == B && len(r.RHS) == 1 }) // B ::= b
	if p.ReduceAt[r*p.NT+symbolID(tab, "t")] != 2 {
		t.Fatal("B ::= b before t is not parent-dependent")
	}
	l := tokens(tab, "a", "c", "b", "t")
	for _, noLA := range []bool{false, true} {
		on := mustJudged(t, tab, p, Options{NoLookahead: noLA})
		off := mustJudged(t, tab, p, Options{NoLookahead: noLA, NoLeo: true})
		a, b := mustRecognize(t, on, l), mustRecognize(t, off, l)
		if a.memoAt(2, B) == nil {
			t.Fatalf("lookahead off %v: node 2 holds no Leo memo for B, so the case is not Leo's", noLA)
		}
		if !b.RefusedAt(3) {
			t.Fatalf("lookahead off %v: without Leo nothing is refused at node 3, so B ::= b is not refused under the Leo item", noLA)
		}
		if a.Accepted() || b.Accepted() {
			t.Errorf("lookahead off %v: accepted %v with Leo, %v without; want both refused", noLA, a.Accepted(), b.Accepted())
		}
		for pos := range a.Sets {
			x, _ := a.Expected(pos)
			y, _ := b.Expected(pos)
			if !slices.Equal(x, y) || !slices.Equal(recordsAt(a, pos), recordsAt(b, pos)) || !slices.Equal(a.Sets[pos].Items(), b.Sets[pos].Items()) {
				t.Errorf("lookahead off %v, node %d: items %v, Expected %v, records %v with Leo; %v, %v, %v without", noLA, pos,
					a.Sets[pos].Items(), x, recordsAt(a, pos), b.Sets[pos].Items(), y, recordsAt(b, pos))
			}
		}
	}
}

// noRefusedRuleToy is S ::= E, E ::= E PLUS NUM | E PLUS NUM TIMES NUM | E TIMES NUM | M PLUS NUM %prec HIGH | NUM,
// PLUS below TIMES below HIGH, and its lattice {NUM M} PLUS NUM TIMES NUM: E over 0 to 3 completes as E PLUS NUM,
// refused before TIMES, in the state it shares with E PLUS NUM . TIMES NUM (forest's TestBuildReadsNoRefusedRule).
func noRefusedRuleToy(t *testing.T) (*grammar.Tables, *prectab.Precedence, *lex.Lattice[lex.None]) {
	t.Helper()
	tab, p := precToy(t, []grammar.Level{{N: 1, Assoc: "left", Tokens: []string{"PLUS"}}, {N: 2, Assoc: "left", Tokens: []string{"TIMES"}},
		{N: 3, Assoc: "left", Tokens: []string{"HIGH"}}}, []string{"", "PLUS", "TIMES", "TIMES", "HIGH", ""}, nil,
		"S ::= E", "E ::= E PLUS NUM | E PLUS NUM TIMES NUM | E TIMES NUM | M PLUS NUM | NUM")
	l := tokens(tab, "NUM", "PLUS", "NUM", "TIMES", "NUM")
	l.Edges[0].Token.TerminalSet = len(tab.TerminalSets)
	tab.TerminalSets = append(tab.TerminalSets, slices.Sorted(slices.Values([]int{symbolID(tab, "NUM"), symbolID(tab, "M")})))
	return tab, p, l
}

// TestPruneKeepsItemWithTransition: on noRefusedRuleToy the item E PLUS NUM . from node 0, refused before TIMES
// at node 3, is not dead, because its state still shifts TIMES (E PLUS NUM . TIMES NUM): it stays in node 3's set,
// and the TIMES scan advances it into node 4's.
func TestPruneKeepsItemWithTransition(t *testing.T) {
	tab, p, l := noRefusedRuleToy(t)
	r := mustJudged(t, tab, p, Options{})
	c := mustRecognize(t, r, l)
	if !c.Accepted() {
		t.Fatal("the judged chart refuses {NUM M} PLUS NUM TIMES NUM")
	}
	e, times := symbolID(tab, "E"), symbolID(tab, "TIMES")
	// M PLUS NUM advances the same parents, so no per-parent record stands: the verdict itself says E PLUS NUM is
	// refused before TIMES.
	la := newBitset(r.g.eof + 1)
	la.set(times)
	i := slices.IndexFunc(c.Sets[3].Items(), func(it Item) bool {
		return it.Dist == 3 && slices.Contains(tab.States[it.State].Reduces, 1)
	})
	if i < 0 {
		t.Fatalf("node 3 %v: no item completing E PLUS NUM from node 0; the prune removed an item whose state shifts", c.Sets[3].Items())
	}
	st := c.Sets[3].Items()[i].State
	refused, _ := r.judge.verdict(1, r.g.follow[e], la, -1)
	k := slices.IndexFunc(tab.States[st].Transitions, func(tr grammar.Transition) bool { return tr.Symbol == times })
	if !refused || k < 0 {
		t.Fatalf("E PLUS NUM from node 0 at node 3: refused %v, its state %d shifts TIMES %v; want both", refused, st, k >= 0)
	}
	target := tab.States[st].Transitions[k].Target
	if !slices.ContainsFunc(c.Sets[4].Items(), func(it Item) bool { return it.State == target && it.Dist == 4 }) {
		t.Errorf("node 4 %v: TIMES did not advance node 3's E PLUS NUM . TIMES NUM into state %d from node 0", c.Sets[4].Items(), target)
	}
}

// fixtureSentences is the terminals of each sentence of the committed toy fixture name.
func fixtureSentences(t *testing.T, name string) (out [][]string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "testdata", "precedence", "toys", name+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if f := strings.Split(line, "\t"); len(f) == 3 && !strings.HasPrefix(line, "#") {
			out = append(out, strings.Fields(f[2]))
		}
	}
	return out
}

// accepting reports whether the last set of c holds the accepting item: the start symbol completed from node 0.
func accepting(c *Chart) bool {
	last := len(c.Sets) - 1
	return c.Sets[last] != nil && slices.ContainsFunc(c.Sets[last].Items(), func(it Item) bool {
		return it.Dist == last && slices.Contains(c.r.g.lhs[it.State], c.r.tab.Start)
	})
}

// TestPruneKeepsAcceptingItem: the accepting item has no parent to be refused into, so it is never dead: on every
// sentence of every toy fixture Feasible passes, and on every samplePaths file, the judged recognizer accepts some,
// and each it accepts other than through the slipper's closure holds the accepting item in its last set.
func TestPruneKeepsAcceptingItem(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join("..", "testdata", "precedence", "toys"))
	if err != nil {
		t.Fatal(err)
	}
	check := func(what string, c *Chart) bool {
		if !c.Accepted() {
			return false
		}
		if !c.slipAccepted && !accepting(c) {
			t.Errorf("%s: accepted, and its last set %v holds no accepting item", what, c.Sets[len(c.Sets)-1].Items())
		}
		return true
	}
	toys := 0
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".txt")
		tab, p := fixtureToy(t, name)
		if _, err := prectab.Feasible(p); err != nil {
			continue
		}
		toys++
		r, accepted, words := mustJudged(t, tab, p, Options{}), 0, fixtureSentences(t, name)
		for _, w := range words {
			if check(name+" "+strings.Join(w, " "), mustRecognize(t, r, tokens(tab, w...))) {
				accepted++
			}
		}
		if accepted == 0 {
			t.Errorf("%s: the judged recognizer accepts none of %d sentences", name, len(words))
		}
	}
	tab := committedTables(t)
	r, accepted, paths := New(tab, Options{}), 0, samplePaths(t)
	for _, p := range paths {
		s, _ := lex.Lex(readFile(t, p), tab.Tokens)
		if check(p, mustRecognize(t, r, lex.Linear(s))) {
			accepted++
		}
	}
	t.Logf("%d toys; the judged recognizer accepts %d of %d sample files", toys, accepted, len(paths))
	if toys == 0 || accepted == 0 {
		t.Errorf("%d toys, %d sample files accepted; want some of each", toys, accepted)
	}
}

// TestPruneDoesNotLeakAcrossInputs: one long-lived judged recognizer recognizes `_ - $h{1} - $fh;`, which prunes
// (node 6 loses the item completing UNIOPSUB term from node 0), then every samplePaths file, and each later chart's
// sets, Inserted and sampled Expected equal a fresh recognizer's on the same input. Expected, at each node of the
// first chart, answers the same twice. Each builder's dead list is its own: Recognize makes one per node, and
// Expected's, which allowed reuses per candidate, resets it with its items.
func TestPruneDoesNotLeakAcrossInputs(t *testing.T) {
	tab := committedTables(t)
	const src = "_ - $h{1} - $fh;"
	s, _ := lex.Lex([]byte(src), tab.Tokens)
	r := New(tab, Options{})
	first := mustRecognize(t, r, lex.Linear(s))
	uniop := slices.IndexFunc(tab.Rules, func(r grammar.BNFRule) bool {
		return len(r.RHS) == 2 && tab.Symbols[r.RHS[0]].Name == "UNIOPSUB" && tab.Symbols[r.LHS].Name == "term"
	})
	if !first.Accepted() || slices.ContainsFunc(first.Sets[6].Items(), func(it Item) bool {
		return it.Dist == 6 && slices.Contains(tab.States[it.State].Reduces, uniop)
	}) {
		t.Fatalf("%q: accepted %v, node 6 %v; want accepted, the UNIOPSUB term item pruned", src, first.Accepted(), first.Sets[6].Items())
	}
	digest := func(c *Chart) string {
		h := sha256.New()
		factsOf(c).write(h)
		return fmt.Sprintf("%x", h.Sum(nil))
	}
	paths := samplePaths(t)
	for _, p := range paths {
		s, _ := lex.Lex(readFile(t, p), tab.Tokens)
		l := lex.Linear(s)
		if got, want := digest(mustRecognize(t, r, l)), digest(mustRecognize(t, New(tab, Options{}), l)); got != want {
			t.Errorf("%s: the long-lived recognizer's chart digests %s, a fresh one's %s", p, got, want)
		}
	}
	t.Logf("%d sample files after %q, each against a fresh recognizer", len(paths), src)
	for pos := range first.Sets {
		a, errA := first.Expected(pos)
		b, errB := first.Expected(pos)
		if !slices.Equal(a, b) || (errA == nil) != (errB == nil) {
			t.Errorf("%q node %d: Expected %v (%v), then %v (%v)", src, pos, a, errA, b, errB)
		}
	}
}

// seedToy is S ::= E | E T NUM, E ::= NUM POW NUM %prec POW | NUM, POW below T, with E ::= NUM POW NUM T NUM in
// bison's states but not the tables (a refused rule): bison's state after NUM POW NUM shifts T, which wins, so
// E ::= NUM POW NUM is refused before T into every parent, while the tables' state, entered by the terminal NUM,
// reduces it and has no transitions. On NUM POW NUM T NUM its item at node 3 is a scanned seed meeting the prune's
// other three conditions.
func seedToy(tb testing.TB) (*grammar.Tables, *prectab.Precedence) {
	name := func(s string) grammar.Symbol { return grammar.Symbol{Kind: grammar.Name, Text: s} }
	return precToy(tb, []grammar.Level{{N: 1, Assoc: "left", Tokens: []string{"POW"}}, {N: 2, Assoc: "left", Tokens: []string{"T"}}},
		[]string{"", "", "POW"}, []grammar.Rule{{LHS: "E", RHS: []grammar.Symbol{name("NUM"), name("POW"), name("NUM"), name("T"), name("NUM")}}},
		"S ::= E | E T NUM", "E ::= NUM POW NUM | NUM")
}

// lhsToy is S ::= A T NUM | B U NUM | Y NUM, A ::= NUM P Y %prec P, B ::= NUM P Y %prec P, Y ::= NUM, P below T
// and U, with A ::= NUM P Y T NUM a refused rule (in bison's states, not the tables'), and with bRefused
// B ::= NUM P Y U NUM another: bison's state after NUM P Y shifts T, so A is refused before T, and with bRefused it
// shifts U, so B is refused before U. The tables' state after NUM P Y, entered by Y, reduces both A and B and has
// no transitions.
func lhsToy(tb testing.TB, bRefused bool) (*grammar.Tables, *prectab.Precedence) {
	name := func(s string) grammar.Symbol { return grammar.Symbol{Kind: grammar.Name, Text: s} }
	refused := []grammar.Rule{{LHS: "A", RHS: []grammar.Symbol{name("NUM"), name("P"), name("Y"), name("T"), name("NUM")}}}
	if bRefused {
		refused = append(refused, grammar.Rule{LHS: "B", RHS: []grammar.Symbol{name("NUM"), name("P"), name("Y"), name("U"), name("NUM")}})
	}
	return precToy(tb, []grammar.Level{{N: 1, Assoc: "left", Tokens: []string{"P"}}, {N: 2, Assoc: "left", Tokens: []string{"T", "U"}}},
		[]string{"", "", "", "P", "P"}, refused, "S ::= A T NUM | B U NUM | Y NUM", "A ::= NUM P Y", "B ::= NUM P Y", "Y ::= NUM")
}

// lhsLattice is NUM P NUM, a token that may be T or U, then NUM: node 3 holds lhsToy's item reducing A and B from
// node 0, before a lookahead that can follow both.
func lhsLattice(tab *grammar.Tables) *lex.Lattice[lex.None] {
	l := tokens(tab, "NUM", "P", "NUM", "T", "NUM")
	l.Edges[3].Token.TerminalSet = len(tab.TerminalSets)
	tab.TerminalSets = append(tab.TerminalSets, slices.Sorted(slices.Values([]int{symbolID(tab, "T"), symbolID(tab, "U")})))
	return l
}

// holdsReduce reports whether the set at pos holds an item from node 0 whose state reduces rule.
func holdsReduce(c *Chart, pos, rule int) bool { return holdsFrom(c, pos, 0, rule) }

// TestPruneNeverRemovesScannedSeed: on seedToy's NUM POW NUM T NUM, the item completing E ::= NUM POW NUM from
// node 0 at node 3 is refused into every parent, advances none and its state has no transitions, but a scan made it
// (judge.completed is false of its state), so the judged chart keeps it in node 3's set.
func TestPruneNeverRemovesScannedSeed(t *testing.T) {
	tab, p := seedToy(t)
	r := mustJudged(t, tab, p, Options{})
	c := mustRecognize(t, r, tokens(tab, "NUM", "POW", "NUM", "T", "NUM"))
	keep := mustRecognize(t, mustJudged(t, tab, p, Options{NoPrune: true}), tokens(tab, "NUM", "POW", "NUM", "T", "NUM"))
	const rule = 2 // E ::= NUM POW NUM
	i := slices.IndexFunc(keep.Sets[3].Items(), func(it Item) bool {
		return it.Dist == 3 && slices.Contains(tab.States[it.State].Reduces, rule)
	})
	if i < 0 {
		t.Fatalf("NoPrune's node 3 %v: no item completing E ::= NUM POW NUM from node 0", keep.Sets[3].Items())
	}
	st := keep.Sets[3].Items()[i].State
	if r.judge.completed[st] || len(tab.States[st].Transitions) != 0 || !keep.RefusedAt(3) {
		t.Fatalf("state %d: completed %v, %d transitions, refused at node 3 %v; want a scanned seed, none, a refusal",
			st, r.judge.completed[st], len(tab.States[st].Transitions), keep.RefusedAt(3))
	}
	if !holdsReduce(c, 3, rule) {
		t.Errorf("node 3 %v: the judged chart pruned the scanned seed completing E ::= NUM POW NUM from node 0", c.Sets[3].Items())
	}
}

// TestPruneJudgesPerLHS: on lhsToy's lhsLattice, node 3's item from node 0 reduces A and B and has no
// transitions, and A is refused into every parent. Where B ::= NUM P Y advances S ::= B . U NUM, the item stays;
// where B is refused too, it is pruned.
func TestPruneJudgesPerLHS(t *testing.T) {
	for _, bRefused := range []bool{false, true} {
		tab, p := lhsToy(t, bRefused)
		c := mustRecognize(t, mustJudged(t, tab, p, Options{}), lhsLattice(tab))
		if c.Accepted() == bRefused || !c.RefusedAt(3) {
			t.Fatalf("B refused %v: accepted %v, refused at node 3 %v; want accepted only where B advances, and a refusal", bRefused, c.Accepted(), c.RefusedAt(3))
		}
		if got := holdsReduce(c, 3, 3); got == bRefused {
			t.Errorf("B refused %v: node 3 %v holds the item reducing A and B from node 0: %v, want %v", bRefused, c.Sets[3].Items(), got, !bRefused)
		}
	}
}

// pinnedLHS is the toys that pin the prune's other two advancing paths: lhsToy's shape, a state after NUM P Y
// reducing A (refused before T by the refused rule A ::= NUM P Y T NUM) and B, reached from node 1, before a token
// that may be T or U, the input l. Its rules pinA and pinB are A ::= NUM P Y and B ::= NUM P Y.
type pinnedLHS struct {
	tab *grammar.Tables
	p   *prectab.Precedence
	l   *lex.Lattice[lex.None]
}

const pinA, pinB = 3, 4

// pinLattice is words as tokens, the token at node 4 one that may be T or U.
func pinLattice(tab *grammar.Tables, words string) *lex.Lattice[lex.None] {
	l := tokens(tab, strings.Fields(words)...)
	l.Edges[4].Token.TerminalSet = len(tab.TerminalSets)
	tab.TerminalSets = append(tab.TerminalSets, slices.Sorted(slices.Values([]int{symbolID(tab, "T"), symbolID(tab, "U")})))
	return l
}

// pinToy is a pinnedLHS over statements, whose rules 3 and 4 are A ::= NUM P Y and B ::= NUM P Y, both %prec P.
func pinToy(t *testing.T, words string, statements ...string) pinnedLHS {
	t.Helper()
	name := func(s string) grammar.Symbol { return grammar.Symbol{Kind: grammar.Name, Text: s} }
	tab, p := precToy(t, []grammar.Level{{N: 1, Assoc: "left", Tokens: []string{"P"}}, {N: 2, Assoc: "left", Tokens: []string{"T", "U"}}},
		[]string{"", "", "", "P", "P"}, []grammar.Rule{{LHS: "A", RHS: []grammar.Symbol{name("NUM"), name("P"), name("Y"), name("T"), name("NUM")}}},
		statements...)
	return pinnedLHS{tab: tab, p: p, l: pinLattice(tab, words)}
}

// holdsFrom reports whether the set at pos holds an item from origin whose state reduces rule.
func holdsFrom(c *Chart, pos, origin, rule int) bool {
	return c.Sets[pos] != nil && slices.ContainsFunc(c.Sets[pos].Items(), func(it Item) bool {
		return pos-it.Dist == origin && slices.Contains(c.r.tab.States[it.State].Reduces, rule)
	})
}

// checkPinned is the assertion both pinning toys share: at node 4 the item reducing A and B from node 1 has A
// refused and B completed into the item at node 1 awaiting it, which advances (the parent, from node 0, past B);
// the judged chart keeps the item, holds the parent advanced, accepts, and builds at every node the set NoPrune
// builds, so Build has the item to pair with the parent's B.
func checkPinned(t *testing.T, pt pinnedLHS, c, keep *Chart, parent int) {
	t.Helper()
	if !keep.RefusedAt(4) || !holdsFrom(keep, 4, 1, pinA) {
		t.Fatalf("NoPrune's node 4 %v: refused %v; want A refused there and the item reducing A and B from node 1", keep.Sets[4].Items(), keep.RefusedAt(4))
	}
	if !slices.ContainsFunc(c.Sets[4].Items(), func(it Item) bool { return it.State == parent && it.Dist == 4 }) {
		t.Fatalf("node 4 %v: B's completion from node 1 did not advance its parent into state %d from node 0", c.Sets[4].Items(), parent)
	}
	if !holdsFrom(c, 4, 1, pinB) {
		t.Errorf("node 4 %v: the prune removed the item reducing A and B from node 1, though B advanced a parent", c.Sets[4].Items())
	}
	if !c.Accepted() || !keep.Accepted() {
		t.Errorf("accepted %v with the prune, %v with NoPrune; want both", c.Accepted(), keep.Accepted())
	}
	for pos := range c.Sets {
		if !slices.Equal(c.Sets[pos].Items(), keep.Sets[pos].Items()) {
			t.Errorf("node %d: items %v with the prune, %v with NoPrune", pos, c.Sets[pos].Items(), keep.Sets[pos].Items())
		}
	}
}

// TestPruneKeepsLeoAdvancedItem: S ::= R U NUM, R ::= Q A T NUM | Q B, B ::= NUM P Y | Q R. After Q the set holds
// one item awaiting B, R ::= Q . B, a Leo item (B derives R at its right edge), so on Q NUM P NUM {T U} NUM B's
// completion from node 1 takes the Leo memo there and advances R ::= Q B . through it alone, while A is refused
// before T: the item reducing both is not dead.
func TestPruneKeepsLeoAdvancedItem(t *testing.T) {
	pt := pinToy(t, "Q NUM P NUM T NUM", "S ::= R U NUM", "R ::= Q A T NUM | Q B", "A ::= NUM P Y", "B ::= NUM P Y | Q R", "Y ::= NUM")
	r := mustJudged(t, pt.tab, pt.p, Options{})
	c := mustRecognize(t, r, pt.l)
	keep := mustRecognize(t, mustJudged(t, pt.tab, pt.p, Options{NoPrune: true}), pt.l)
	m := c.memoAt(1, symbolID(pt.tab, "B"))
	if m == nil || r.leoSteps == 0 {
		t.Fatalf("node 1 memo for B %v, Leo steps %d; want B's completion taken through a memo", m, r.leoSteps)
	}
	checkPinned(t, pt, c, keep, m.top[0])
}

// TestPruneKeepsBranchSetAdvancedItem: lhsToy behind an X, S ::= X A T NUM | X B U NUM | X Y NUM, on
// X NUM P NUM {T U} NUM with a NUM edge from node 0 to node 2 beside it. Node 1 is inside that edge, so its set is a
// branch set, with no core, and B's completion from node 1 advances S ::= X . B U NUM through the branch-set loop
// alone (B is not last there, so no Leo memo), while A is refused before T: the item reducing both is not dead.
func TestPruneKeepsBranchSetAdvancedItem(t *testing.T) {
	pt := pinToy(t, "X NUM P NUM T NUM", "S ::= X A T NUM | X B U NUM | X Y NUM", "A ::= NUM P Y", "B ::= NUM P Y", "Y ::= NUM")
	pt.l.Edges = append(pt.l.Edges, toyEdge(pt.tab, 0, 2, "NUM"))
	c := mustRecognize(t, mustJudged(t, pt.tab, pt.p, Options{}), pt.l)
	keep := mustRecognize(t, mustJudged(t, pt.tab, pt.p, Options{NoPrune: true}), pt.l)
	if c.Sets[1] == nil || c.Sets[1].core != nil || c.memoAt(1, symbolID(pt.tab, "B")) != nil {
		t.Fatalf("node 1's set %v: want a branch set, with no core and no Leo memo for B", c.Sets[1])
	}
	x, ok := transition(pt.tab, 0, symbolID(pt.tab, "X"))
	parent, ok2 := transition(pt.tab, x, symbolID(pt.tab, "B"))
	if !ok || !ok2 {
		t.Fatal("no state after X B")
	}
	checkPinned(t, pt, c, keep, parent)
}

// TestPruneKeepsItemWithNoRefusal: on lhsToy's NUM P NUM NUM, the lookahead NUM follows neither A nor B, so node
// 3's item reducing both from node 0 is neither refused nor advances any parent, and it stays.
func TestPruneKeepsItemWithNoRefusal(t *testing.T) {
	tab, p := lhsToy(t, true)
	c := mustRecognize(t, mustJudged(t, tab, p, Options{}), tokens(tab, "NUM", "P", "NUM", "NUM"))
	if c.RefusedAt(3) {
		t.Fatalf("node 3 holds a refusal; want none")
	}
	if !holdsReduce(c, 3, 3) {
		t.Errorf("node 3 %v: the item reducing A and B from node 0, refused nowhere, was pruned", c.Sets[3].Items())
	}
}

// pruneCase is an input, the recognizers that judge it with the prune and with NoPrune, and its lattice.
type pruneCase struct {
	what      string
	def, keep *Recognizer
	l         *lex.Lattice[lex.None]
}

// pruneCases is the toys' inputs and `_ - $h{1} - $fh;` on perly, whose node 6 loses an item to the prune.
func pruneCases(t *testing.T) []pruneCase {
	var out []pruneCase
	add := func(tab *grammar.Tables, p *prectab.Precedence, extra *lex.Lattice[lex.None], ins ...string) {
		def, keep := mustJudged(t, tab, p, Options{}), mustJudged(t, tab, p, Options{NoPrune: true})
		for _, in := range ins {
			out = append(out, pruneCase{in, def, keep, tokens(tab, strings.Fields(in)...)})
		}
		if extra != nil {
			out = append(out, pruneCase{"NUM P NUM {T U} NUM", def, keep, extra})
		}
	}
	tab, p := seedToy(t)
	add(tab, p, nil, "NUM POW NUM T NUM", "NUM POW NUM", "NUM T NUM")
	for _, b := range []bool{false, true} {
		tab, p := lhsToy(t, b)
		add(tab, p, lhsLattice(tab), "NUM P NUM T NUM", "NUM P NUM U NUM", "NUM P NUM NUM", "NUM NUM")
	}
	tab = committedTables(t)
	const src = "_ - $h{1} - $fh;"
	s, _ := lex.Lex([]byte(src), tab.Tokens)
	out = append(out, pruneCase{src, New(tab, Options{}), New(tab, Options{NoPrune: true}), lex.Linear(s)})
	return out
}

// TestPruneLeavesExpectedUnchanged: on pruneCases, at every node whose set the prune shrank, Expected is the same
// with the prune and with NoPrune, through both its closures: the candidate closure of the pruned set rebuilds
// every item NoPrune keeps there, and allowed's seeds, the scanned kernels, are the same in both sets.
func TestPruneLeavesExpectedUnchanged(t *testing.T) {
	pruned := 0
	for _, pc := range pruneCases(t) {
		a, b := mustRecognize(t, pc.def, pc.l), mustRecognize(t, pc.keep, pc.l)
		for pos := range a.Sets {
			x, y := a.Sets[pos].Items(), b.Sets[pos].Items()
			if slices.Equal(x, y) {
				continue
			}
			pruned++
			seeds := func(items []Item) []Item {
				return slices.DeleteFunc(slices.Clone(items), func(it Item) bool {
					return a.r.judge.completed[it.State] || a.r.tab.States[it.State].Predicted
				})
			}
			if !slices.Equal(seeds(x), seeds(y)) {
				t.Errorf("%s node %d: scanned kernels %v with the prune, %v with NoPrune", pc.what, pos, seeds(x), seeds(y))
			}
			cb := builder{r: a.r, c: a, pos: pos}
			for _, it := range x {
				cb.add(it.State, pos-it.Dist, it.Ctx)
			}
			cb.complete(nil)
			closed := slices.Clone(cb.relative())
			for _, it := range y {
				if !slices.Contains(closed, it) {
					t.Errorf("%s node %d: the candidate closure of the pruned set lacks %+v, which NoPrune keeps", pc.what, pos, it)
				}
			}
			e, errE := a.Expected(pos)
			f, errF := b.Expected(pos)
			if !slices.Equal(e, f) || (errE == nil) != (errF == nil) {
				t.Errorf("%s node %d: Expected %v (%v) with the prune, %v (%v) with NoPrune", pc.what, pos, e, errE, f, errF)
			}
		}
	}
	t.Logf("pruned nodes compared: %d", pruned)
	if pruned == 0 {
		t.Error("no node was pruned; the comparison is vacuous")
	}
}

// TestNoPruneKeepsDeadItem: on `_ - $h{1} - $fh;`, NoPrune's chart holds, at node 6, the item completing
// UNIOPSUB term from node 0, and the default chart does not, so a comparison against NoPrune is not a chart
// against itself.
func TestNoPruneKeepsDeadItem(t *testing.T) {
	tab := committedTables(t)
	const src = "_ - $h{1} - $fh;"
	s, _ := lex.Lex([]byte(src), tab.Tokens)
	l := lex.Linear(s)
	uniop := slices.IndexFunc(tab.Rules, func(r grammar.BNFRule) bool {
		return len(r.RHS) == 2 && tab.Symbols[r.RHS[0]].Name == "UNIOPSUB" && tab.Symbols[r.LHS].Name == "term"
	})
	def, keep := mustRecognize(t, New(tab, Options{}), l), mustRecognize(t, New(tab, Options{NoPrune: true}), l)
	if holdsReduce(def, 6, uniop) || !holdsReduce(keep, 6, uniop) {
		t.Errorf("node 6: the UNIOPSUB term item from node 0 is in the default chart %v, in NoPrune's %v; want only NoPrune's",
			holdsReduce(def, 6, uniop), holdsReduce(keep, 6, uniop))
	}
}

// TestNoPruneKeepsAcceptance: over every sentence of every toy fixture Feasible passes, pruneCases and
// samplePaths, the judged recognizer accepts the same with the prune and with NoPrune.
func TestNoPruneKeepsAcceptance(t *testing.T) {
	same := func(what string, def, keep *Recognizer, l *lex.Lattice[lex.None]) bool {
		a, b := mustRecognize(t, def, l).Accepted(), mustRecognize(t, keep, l).Accepted()
		if a != b {
			t.Errorf("%s: accepted %v with the prune, %v with NoPrune", what, a, b)
		}
		return a
	}
	entries, err := os.ReadDir(filepath.Join("..", "testdata", "precedence", "toys"))
	if err != nil {
		t.Fatal(err)
	}
	n, accepted := 0, 0
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".txt")
		tab, p := fixtureToy(t, name)
		if _, err := prectab.Feasible(p); err != nil {
			continue
		}
		def, keep := mustJudged(t, tab, p, Options{}), mustJudged(t, tab, p, Options{NoPrune: true})
		for _, w := range fixtureSentences(t, name) {
			n++
			if same(name+" "+strings.Join(w, " "), def, keep, tokens(tab, w...)) {
				accepted++
			}
		}
	}
	for _, pc := range pruneCases(t) {
		n++
		if same(pc.what, pc.def, pc.keep, pc.l) {
			accepted++
		}
	}
	tab := committedTables(t)
	def, keep := New(tab, Options{}), New(tab, Options{NoPrune: true})
	for _, p := range samplePaths(t) {
		s, _ := lex.Lex(readFile(t, p), tab.Tokens)
		n++
		if same(p, def, keep, lex.Linear(s)) {
			accepted++
		}
	}
	t.Logf("%d inputs, %d accepted", n, accepted)
	if accepted == 0 || accepted == n {
		t.Errorf("%d of %d inputs accepted; want some accepted and some not", accepted, n)
	}
}

// TestExpectedStableAcrossCalls: on `_ - $h{1} - $fh;`, with NoCache so that no memo answers, Expected at a pruned
// node i, then at each node j, then at i again gives the same answer at i: allowed's builder leaves no dead list
// behind for a later candidate or call.
func TestExpectedStableAcrossCalls(t *testing.T) {
	tab := committedTables(t)
	const src = "_ - $h{1} - $fh;"
	s, _ := lex.Lex([]byte(src), tab.Tokens)
	l := lex.Linear(s)
	c := mustRecognize(t, New(tab, Options{NoCache: true}), l)
	keep := mustRecognize(t, New(tab, Options{NoCache: true, NoPrune: true}), l)
	pruned := 0
	for i := range c.Sets {
		if slices.Equal(c.Sets[i].Items(), keep.Sets[i].Items()) {
			continue
		}
		pruned++
		for j := range c.Sets {
			a, errA := c.Expected(i)
			c.Expected(j)
			b, errB := c.Expected(i)
			if !slices.Equal(a, b) || (errA == nil) != (errB == nil) {
				t.Errorf("node %d: Expected %v (%v), then after node %d %v (%v)", i, a, errA, j, b, errB)
			}
		}
	}
	if pruned == 0 {
		t.Error("no node was pruned; the check is vacuous")
	}
}

// sameSetBuilder is a builder for the node pos of the committed tables' judged recognizer, holding one item of state
// st from origin and judged dead, as complete would leave it at set close.
func sameSetBuilder(t *testing.T, predicted bool, pos, origin int) (*builder, [3]int) {
	t.Helper()
	tab := committedTables(t)
	r := New(tab, Options{})
	st := slices.IndexFunc(tab.States, func(s grammar.State) bool { return s.Predicted == predicted })
	if st < 0 {
		t.Fatalf("no state with Predicted %v", predicted)
	}
	it := [3]int{st, origin, 0}
	return &builder{r: r, pos: pos, items: [][3]int{it}, dead: []int{0}}, it
}

// TestPruneSameSetCase: a dead item whose origin is the node being built, and that was not predicted there, is a
// broken invariant (decision §6.3): handed one, a node's own builder reports it at set close rather than pruning it.
// Over samplePaths the judged recognizer reports none.
func TestPruneSameSetCase(t *testing.T) {
	b, it := sameSetBuilder(t, false, 5, 5)
	if err := b.prune(); err == nil {
		t.Errorf("a dead kernel item %v from node 5, at node 5: prune reported nothing", it)
	}
	tab := committedTables(t)
	r := New(tab, Options{})
	paths := samplePaths(t)
	for _, p := range paths {
		s, _ := lex.Lex(readFile(t, p), tab.Tokens)
		if _, err := Recognize(r, lex.Linear(s)); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
	t.Logf("%d sample files, none reporting a same-set dead item", len(paths))
}

// TestPruneSameSetIgnoresPredicted: the assertion fires on the broken invariant only. A node's own builder handed a
// predicted item from the node, judged dead, reports nothing; one handed a dead item from an earlier node prunes it
// and reports nothing.
func TestPruneSameSetIgnoresPredicted(t *testing.T) {
	for _, c := range []struct {
		what      string
		predicted bool
		origin    int
	}{{"a predicted item from node 5", true, 5}, {"a kernel item from node 2", false, 2}} {
		b, it := sameSetBuilder(t, c.predicted, 5, c.origin)
		if err := b.prune(); err != nil {
			t.Errorf("%s, %v, at node 5: %v; want no report", c.what, it, err)
		}
		if len(b.items) != 0 {
			t.Errorf("%s, %v, at node 5: items %v after the prune; want it pruned", c.what, it, b.items)
		}
	}
}

// TestPruneSameSetSkipsSlipper: on `{ 1; }`, the slipper inserts a ; before the }, and its closure completes kernel
// items whose origin is the node it closes at (the empty statement after `1;`). That closure stores no set and
// prunes nothing, so the judged recognizer accepts with no report.
func TestPruneSameSetSkipsSlipper(t *testing.T) {
	tab := committedTables(t)
	const src = "{ 1; }"
	s, _ := lex.Lex([]byte(src), tab.Tokens)
	c, err := Recognize(New(tab, Options{}), lex.Linear(s))
	if err != nil {
		t.Fatalf("%q: %v", src, err)
	}
	if !c.Accepted() || len(c.Inserted()) == 0 {
		t.Errorf("%q: accepted %v, ; inserted at %v; want accepted through the slipper", src, c.Accepted(), c.Inserted())
	}
}

// TestSettledLooksAtOriginsItems: a run of undeclared words and + refuses as many completions at a node as its set has
// items, and settled goes through the items of a refusal's own origin only, not all of them (issue a46cedca).
func TestSettledLooksAtOriginsItems(t *testing.T) {
	tab, err := loadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	looked := func(n int) int {
		r := New(tab, Options{})
		s, _ := lex.Lex([]byte(strings.Repeat("foo + ", n)+"1;"), tab.Tokens)
		if !mustRecognize(t, r, lex.Linear(s)).Accepted() {
			t.Fatalf("%d words: not accepted", n)
		}
		return r.settledItems
	}
	few, many := looked(20), looked(40)
	if few == 0 || many > 5*few {
		t.Errorf("settled looked at %d items for 20 words and %d for 40, want some and at most about 4 times as many", few, many)
	}
}
