// ABOUTME: Tests the judged recognizer's forest with no Constrain: Build over pruned sets, extras beside V1's, and the differential
// ABOUTME: (judged recognizer then Build) against V1 over the toys Feasible passes and seeds 4 and 44.

package forest

import (
	"fmt"
	"maps"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/prectab"
	"tamarou.com/pvm/internal/chart/recognize"
)

// deadContextToy is S ::= X END1 | Q X END2, X ::= X T X | C T A | X U | C U | P X | A, with T and U below P, which
// binds tighter than both, the infix T and the postfix U. After a token that is both P and Q, X is predicted under
// P's real top, which forbids the shift of T after X . T X and of U after X . U, and under none, Q's, which forbids
// nothing; C T A and C U shift their T and U under either.
func deadContextToy(t *testing.T) (*grammar.Tables, *prectab.Precedence) {
	return pinnedToy(t, []grammar.Level{{N: 1, Assoc: "left", Tokens: []string{"T", "U"}}, {N: 2, Assoc: "right", Tokens: []string{"P"}}},
		make([]string, 8), "S ::= X END1 | Q X END2", "X ::= X T X | C T A | X U | C U | P X | A")
}

// deadContextLattice is words with {P Q} first and {A C} second: the two sets are appended to tab's.
func deadContextLattice(tab *grammar.Tables, words string) *lex.Lattice[lex.None] {
	l := toyLattice(tab, strings.Fields(words))
	for i, set := range map[int][]string{0: {"P", "Q"}, 1: {"A", "C"}} {
		ids := []int{symbol(tab, set[0]), symbol(tab, set[1])}
		slices.Sort(ids)
		l.Edges[i].Token.TerminalSet = len(tab.TerminalSets)
		tab.TerminalSets = append(tab.TerminalSets, ids)
	}
	return l
}

// TestBuildKeepsAlternativeOfDeadContext: on deadContextToy's {P Q} {A C} T A END1, X over 1 to 4 completes under
// Q's context, none, as X T X and as C T A, and under P's real top as C T A only, the shift of T after X . T X
// refused. Q's parent chain dies at END1, so V1 keeps C T A there alone. Build has no walk by context (the
// 2026-11-28 ruling "Accept, rewrite test"): it attaches both, the live rule and the one completed under the context
// whose parent chain died, so V1's live rule, perl's reading, is never removed, and the forest holds V1's with the
// extras counted: X T X's alternative on X and the one on its rule position X T . X, a node V1 never reaches. On
// {P Q} {A C} U END1 the same holds of X over 1 to 3, X U and C U, with X U's alternative the one extra, where X . U
// stands under P's top too and only the shift of U is refused.
func TestBuildKeepsAlternativeOfDeadContext(t *testing.T) {
	for _, tc := range []struct {
		words      string
		to         int
		dead, live []string // the rules' right-hand sides
		extra      int      // the alternatives the dead rule adds: on X, and on its rule position where it has one
	}{
		{"P A T A END1", 4, []string{"X", "T", "X"}, []string{"C", "T", "A"}, 2},
		{"P A U END1", 3, []string{"X", "U"}, []string{"C", "U"}, 1},
	} {
		t.Run(strings.Join(tc.dead, "-"), func(t *testing.T) {
			tab, p := deadContextToy(t)
			if _, err := prectab.Feasible(p); err != nil {
				t.Fatalf("the toy is not feasible: %v", err)
			}
			l := deadContextLattice(tab, tc.words)
			r, err := recognize.NewJudged(tab, p, recognize.Options{})
			if err != nil {
				t.Fatal(err)
			}
			c, err := recognize.Recognize(r, l)
			if err != nil || !c.Accepted() {
				t.Fatalf("the judged chart refuses %s (%v)", tc.words, err)
			}
			rule := func(rhs []string) int {
				return slices.IndexFunc(tab.Rules, func(r grammar.BNFRule) bool {
					return slices.EqualFunc(r.RHS, rhs, func(x int, n string) bool { return tab.Symbols[x].Name == n })
				})
			}
			dead, live := rule(tc.dead), rule(tc.live)
			// The chart completes X over 1 to to by the dead rule under one context only, and by the live one under two.
			ctxs := func(rule int) (out []int) {
				for _, it := range c.Sets[tc.to].Items() {
					if it.Dist == tc.to-1 && slices.Contains(tab.States[it.State].Reduces, rule) {
						out = append(out, it.Ctx)
					}
				}
				return out
			}
			t.Logf("X over 1 to %d: %v under contexts %v, %v under %v", tc.to, tc.dead, ctxs(dead), tc.live, ctxs(live))
			if len(ctxs(dead)) != 1 || len(ctxs(live)) != 2 || !slices.Contains(ctxs(live), ctxs(dead)[0]) {
				t.Fatalf("X over 1 to %d: %v under contexts %v, %v under %v; want the first under one, the second under it and another",
					tc.to, tc.dead, ctxs(dead), tc.live, ctxs(live))
			}
			v1, err := V1ToyForest(tab, l, p)
			if err != nil || v1 == nil {
				t.Fatalf("V1 refuses %s (%v)", tc.words, err)
			}
			f := Build(tab, c, l)
			x := NodeKey{Sym: int32(symbol(tab, "X")), Rule: -1, Dot: 0, From: 1, To: int32(tc.to)}
			rules := func(f *Forest) (out []int32) {
				alts, _ := reachableAlts(f)
				for _, a := range alts[x] {
					out = append(out, a.Rule)
				}
				slices.Sort(out)
				return out
			}
			if got, want := rules(v1), []int32{int32(live)}; !slices.Equal(got, want) {
				t.Fatalf("V1 keeps rules %v on X over 1 to %d; want %v's %v alone", got, tc.to, tc.live, want)
			}
			if got, want := rules(f), slices.Sorted(slices.Values([]int32{int32(live), int32(dead)})); !slices.Equal(got, want) {
				t.Errorf("Build attaches rules %v to X over 1 to %d; want %v's %d and %v's %d both", got, tc.to, tc.live, live, tc.dead, dead)
			}
			d, extra := ForestSuperset(f, v1)
			t.Logf("extras: alternatives=%d", extra)
			if d != "" || extra != tc.extra {
				t.Errorf("the judged forest against V1's: %q, %d extras; want it to hold V1's, with %d extras", d, extra, tc.extra)
			}
		})
	}
}

// TestBuildReadsNoRefusedRule: in `_ - $h{1} - $fh;` the term over `_ - $h{1}` before the second - completes as
// termbinop and as UNIOPSUB term, `_(- $h{1})`, whose reduction V1 forbids before ADDOP, the one terminal of that
// token that can follow a term. The judged recognizer refuses that completion into every parent, and its item, which
// awaits nothing, is dead and pruned from node 6's set, so Build keeps termbinop alone on the term, as V1 does: this
// half stays strict, the prune's own tripwire. On a toy chart where no item carries a context, the refused rule's
// item stands in a state that still shifts, so Build keeps its alternative as a counted extra beside V1's (the
// 2026-12-05 ruling "Same as the six").
func TestBuildReadsNoRefusedRule(t *testing.T) {
	tab := committedTables(t)
	const src = "_ - $h{1} - $fh;"
	s, _ := lex.Lex([]byte(src), tab.Tokens)
	l := lex.Linear(s)
	r, err := recognize.NewJudged(tab, nil, recognize.Options{})
	if err != nil {
		t.Fatal(err)
	}
	c, err := recognize.Recognize(r, l)
	if err != nil || !c.Accepted() {
		t.Fatalf("%q: the judged chart refuses it (%v)", src, err)
	}
	rule := func(lhs string, rhs ...string) int {
		return slices.IndexFunc(tab.Rules, func(r grammar.BNFRule) bool {
			return tab.Symbols[r.LHS].Name == lhs && slices.EqualFunc(r.RHS, rhs, func(x int, n string) bool { return tab.Symbols[x].Name == n })
		})
	}
	uniop, termbinop := rule("term", "UNIOPSUB", "term"), rule("term", "termbinop")
	if uniop < 0 || termbinop < 0 {
		t.Fatalf("perly has no term ::= UNIOPSUB term (%d) or term ::= termbinop (%d)", uniop, termbinop)
	}
	if slices.ContainsFunc(c.Sets[6].Items(), func(it recognize.Item) bool {
		return it.Dist == 6 && slices.Contains(tab.States[it.State].Reduces, uniop)
	}) {
		t.Fatalf("node 6 %v: an item completing UNIOPSUB term from node 0 stands; want it pruned", c.Sets[6].Items())
	}
	key := NodeKey{Sym: int32(symbol(tab, "term")), Rule: -1, Dot: 0, From: 0, To: 6}
	alts, _ := reachableAlts(Build(tab, c, l))
	if len(alts[key]) != 1 || int(alts[key][0].Rule) != termbinop {
		t.Errorf("Build keeps %+v on the term over 0 to 6; want termbinop's rule %d alone, never UNIOPSUB term's %d", alts[key], termbinop, uniop)
	}
	v1, _ := V1Forest(tab, []byte(src), Scope{})
	if d := ForestDiff(Build(tab, c, l), v1); d != "" {
		t.Errorf("%q: the judged forest differs from V1's: %s", src, d)
	}

	// Where no item carries a context: on S ::= E, E ::= E PLUS NUM | E PLUS NUM TIMES NUM | E TIMES NUM |
	// M PLUS NUM %prec HIGH | NUM, PLUS below TIMES below HIGH, and {NUM M} PLUS NUM TIMES NUM, E over 0 to 3
	// completes as E PLUS NUM, refused before TIMES, and as M PLUS NUM, kept, and V1 keeps the second alone. E PLUS NUM's
	// item shares its state with E PLUS NUM . TIMES NUM, which shifts TIMES, so it is not dead and stays, and Build
	// keeps its rule as two extras, on E and on its rule position E PLUS . NUM.
	ttab, tp := pinnedToy(t, []grammar.Level{{N: 1, Assoc: "left", Tokens: []string{"PLUS"}}, {N: 2, Assoc: "left", Tokens: []string{"TIMES"}},
		{N: 3, Assoc: "left", Tokens: []string{"HIGH"}}}, []string{"", "PLUS", "TIMES", "TIMES", "HIGH", ""},
		"S ::= E", "E ::= E PLUS NUM | E PLUS NUM TIMES NUM | E TIMES NUM | M PLUS NUM | NUM")
	tl := toyLattice(ttab, strings.Fields("NUM PLUS NUM TIMES NUM"))
	tl.Edges[0].Token.TerminalSet = len(ttab.TerminalSets)
	ttab.TerminalSets = append(ttab.TerminalSets, slices.Sorted(slices.Values([]int{symbol(ttab, "NUM"), symbol(ttab, "M")})))
	tr, err := recognize.NewJudged(ttab, tp, recognize.Options{})
	if err != nil {
		t.Fatal(err)
	}
	tc, err := recognize.Recognize(tr, tl)
	if err != nil || !tc.Accepted() {
		t.Fatalf("the toy's judged chart refuses {NUM M} PLUS NUM TIMES NUM (%v)", err)
	}
	for i, s := range tc.Sets {
		if slices.ContainsFunc(s.Items(), func(it recognize.Item) bool { return it.Ctx != 0 }) {
			t.Fatalf("the toy's node %d %v carries a context", i, s.Items())
		}
	}
	tv1, err := V1ToyForest(ttab, tl, tp)
	if err != nil || tv1 == nil {
		t.Fatalf("V1 refuses the toy's {NUM M} PLUS NUM TIMES NUM (%v)", err)
	}
	ek := NodeKey{Sym: int32(symbol(ttab, "E")), Rule: -1, Dot: 0, From: 0, To: 3}
	talts, _ := reachableAlts(Build(ttab, tc, tl))
	if !slices.ContainsFunc(talts[ek], func(a altKey) bool { return a.Rule == 4 }) || !slices.ContainsFunc(talts[ek], func(a altKey) bool { return a.Rule == 1 }) {
		t.Errorf("Build keeps %+v on the toy's E over 0 to 3; want V1's M PLUS NUM, rule 4, and E PLUS NUM, rule 1, beside it", talts[ek])
	}
	d, extra := ForestSuperset(Build(ttab, tc, tl), tv1)
	t.Logf("the toy's extras: alternatives=%d", extra)
	if d != "" || extra != 2 {
		t.Errorf("the toy's judged forest against V1's: %q, %d extras; want it to hold V1's, with E PLUS NUM's rule 1 two extras", d, extra)
	}
}

// judgedCandidate swaps the differential's candidates for the judged recognizer's, with no Constrain, for the rest
// of t.
func judgedCandidate(t *testing.T) {
	t.Helper()
	src0, toy0 := CandidateForest, CandidateToyForest
	t.Cleanup(func() { CandidateForest, CandidateToyForest = src0, toy0 })
	CandidateForest, CandidateToyForest = JudgedForest, JudgedToyForest
}

// TestForestEqualityJudgedRecognizer: the judged recognizer's forest with no Constrain, the judged recognizer then
// Build, holds V1's on every sentence of every toy Feasible accepts, under the toy's own precedence, and on every
// seed-4 and seed-44 sentence: a superset check under the 2026-11-28 ruling (ForestSuperset), the same verdict and
// every V1 node and alternative in V1's order. Each logs how many it compared of how many it loaded, and each toy and
// seed its extras, counted and never failed on. The toys Feasible refuses
// are excepted: the judged constructor refuses each with Feasible's error, so they are judged by Constrain over the
// no-precedence recognizer, V1's own path. Each candidate recognizes with the recognizer it takes from
// reduceSideRecognizer, perly.y's precedence derived for a source and the toy's own for a toy.
func TestForestEqualityJudgedRecognizer(t *testing.T) {
	t.Run("candidate-is-judged", func(t *testing.T) {
		er := loadToy(t, "emptyred")
		marker, feasErr := recognize.NewJudged(er.tab, er.prec, recognize.Options{})
		if feasErr == nil {
			t.Fatal("emptyred's judged recognizer has no error to mark it")
		}
		var got []*prectab.Precedence
		rec0 := reduceSideRecognizer
		t.Cleanup(func() { reduceSideRecognizer = rec0 })
		reduceSideRecognizer = func(_ *grammar.Tables, p *prectab.Precedence) (*recognize.Recognizer, error) {
			got = append(got, p)
			return marker, nil
		}
		if f, ref := JudgedForest(committedTables(t), []byte("1 + 2 * 3;"), Scope{}); f != nil || ref.Reason != feasErr.Error() {
			t.Errorf("JudgedForest with the marker: forest %v, refusal %q; want none, the marker's %q: it recognizes with another recognizer", f != nil, ref.Reason, feasErr)
		}
		ty := loadToy(t, "indirob")
		if f, err := JudgedToyForest(ty.tab, toyLattice(ty.tab, strings.Fields("VAR")), ty.prec); f != nil || err != feasErr {
			t.Errorf("JudgedToyForest with the marker: forest %v, error %v; want none, the marker's: it recognizes with another recognizer", f != nil, err)
		}
		if len(got) != 2 || got[0] != nil || got[1] != ty.prec {
			t.Errorf("the judged candidates handed reduceSideRecognizer %v; want nil, then the toy's precedence %p", got, ty.prec)
		}
	})
	judgedCandidate(t)
	toys, refused := feasibleToys(t)
	t.Logf("toys Feasible refuses, judged by Constrain over the no-precedence recognizer: %v", refused)
	if !slices.Equal(refused, []string{"empty", "emptyred", "ladder", "nonassoc", "prefix"}) {
		t.Errorf("toys Feasible refuses: %v; want [empty emptyred ladder nonassoc prefix]", refused)
	}
	for _, name := range refused {
		ty := loadToy(t, name)
		_, feasErr := prectab.Feasible(ty.prec)
		if _, err := recognize.NewJudged(ty.tab, ty.prec, recognize.Options{}); err == nil || err.Error() != feasErr.Error() {
			t.Errorf("%s: the judged constructor's error %v; want Feasible's %v", name, err, feasErr)
		}
		accepted := 0
		for _, s := range ty.sentences {
			if f, err := V1ToyForest(ty.tab, toyLattice(ty.tab, s.words), ty.prec); err == nil && f != nil {
				accepted++
			}
		}
		if accepted == 0 {
			t.Errorf("%s: Constrain over the no-precedence recognizer accepts none of %d sentences", name, len(ty.sentences))
		}
	}
	loaded, compared := 0, 0
	for _, name := range slices.Sorted(maps.Keys(toys)) {
		n, accepted, diffs, ex := toyDiffs(t, toys[name], true)
		t.Logf("%s: extras: inputs=%d alternatives=%d", name, ex.inputs, ex.alts)
		loaded += len(toys[name].sentences)
		compared += n
		if accepted == 0 || accepted == n {
			t.Errorf("%s: V1 accepts %d of %d sentences; want some of each verdict", name, accepted, n)
		}
		reportDiffs(t, name, n, diffs)
	}
	t.Logf("toys: compared %d of %d sentences", compared, loaded)
	if compared == 0 || compared != loaded {
		t.Errorf("compared %d of %d toy sentences; want every one, and some", compared, loaded)
	}
	tab := committedTables(t)
	for _, seed := range []struct {
		name string
		srcs []string
	}{{"4", operatorSentences()}, {"44", chainSentences()}} {
		compared, accepted, diffs, ex := sentenceDiffs(tab, seed.srcs, true)
		t.Logf("seed %s: compared %d of %d sentences, V1 accepts %d", seed.name, compared, len(seed.srcs), accepted)
		t.Logf("seed %s: extras: inputs=%d alternatives=%d", seed.name, ex.inputs, ex.alts)
		if compared == 0 || compared != len(seed.srcs) || accepted == 0 || accepted == compared {
			t.Errorf("seed %s: compared %d of %d, V1 accepts %d; want every one, and some of each verdict", seed.name, compared, len(seed.srcs), accepted)
		}
		reportDiffs(t, "seed "+seed.name, compared, diffs)
	}
}

// TestForestEqualityJudgedCandidateNeverConstrains: counted by Constrain's own hook, the judged candidates enter
// Constrain no time over inputs whose charts accept, toys and sources, and V1's side over the same inputs enters it
// once per input its chart accepts, so the judged differential never compares V1 with itself.
func TestForestEqualityJudgedCandidateNeverConstrains(t *testing.T) {
	tab := committedTables(t)
	srcs := []string{"1 + 2 * 3;", "foo -$x * $y;", "do $f || 1;", "$a <=> $b <=> $c;", "print $fh [];", unionShortcutInput}
	ty := loadToy(t, "mixed")
	sentences := ty.sentences[:40]
	accepted, n0 := 0, constrainEntries.Load()
	for _, src := range srcs {
		if f, _ := JudgedForest(tab, []byte(src), Scope{}); f != nil {
			accepted++
		}
	}
	for _, s := range sentences {
		f, err := JudgedToyForest(ty.tab, toyLattice(ty.tab, s.words), ty.prec)
		if err != nil {
			t.Fatal(err)
		}
		if f != nil {
			accepted++
		}
	}
	cand := constrainEntries.Load() - n0
	charts, n1 := 0, constrainEntries.Load()
	for _, src := range srcs {
		s, _ := lex.Lex([]byte(src), tab.Tokens)
		if c, err := recognize.Recognize(V1Recognizer(tab), lex.Linear(s)); err == nil && c.Accepted() {
			charts++
		}
		V1Forest(tab, []byte(src), Scope{})
	}
	for _, s := range sentences {
		l := toyLattice(ty.tab, s.words)
		if c, err := recognize.Recognize(V1Recognizer(ty.tab), l); err == nil && c.Accepted() {
			charts++
		}
		if _, err := V1ToyForest(ty.tab, l, ty.prec); err != nil {
			t.Fatal(err)
		}
	}
	v1 := constrainEntries.Load() - n1
	t.Logf("over %d inputs: the judged candidates accepted %d and entered Constrain %d times; V1's charts accepted %d and V1 entered Constrain %d times",
		len(srcs)+len(sentences), accepted, cand, charts, v1)
	if accepted == 0 || cand != 0 {
		t.Errorf("the judged candidates accepted %d inputs and entered Constrain %d times; want some accepted, and no entry", accepted, cand)
	}
	if charts == 0 || v1 != int64(charts) {
		t.Errorf("V1's side entered Constrain %d times over %d inputs its charts accept; want one each", v1, charts)
	}
}

// buildAllocsPerTokenBound is the most heap allocations Build may make per lexer token over the judged charts of
// samplePaths. Five runs once the prune replaced the walk by context read 0.3451 each (11328 over 32829 tokens);
// the bound is that plus 7.2% headroom, within the 5 to 10% the V2 postmortem's cost rule asks for. Before the prune
// it was 0.43, over the walk's 0.4293.
const buildAllocsPerTokenBound = 0.37

// TestBuildAllocsPerTokenBoundedJudged: Build's allocations per token over the sample's judged charts, recognition
// outside the count, are some, so the count is live, and stay within buildAllocsPerTokenBound.
func TestBuildAllocsPerTokenBoundedJudged(t *testing.T) {
	tab := committedTables(t)
	r := recognize.New(tab, recognize.Options{})
	type built struct {
		c *recognize.Chart
		l *lex.Lattice[lex.None]
	}
	var charts []built
	tokens := 0
	for _, p := range samplePaths(t) {
		src, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		s, _ := lex.Lex(src, tab.Tokens)
		l := lex.Linear(s)
		c, err := recognize.Recognize(r, l)
		if err != nil {
			t.Fatal(err)
		}
		if c.Accepted() {
			charts = append(charts, built{c, l})
			tokens += len(l.Edges)
		}
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for _, b := range charts {
		Build(tab, b.c, b.l)
	}
	runtime.ReadMemStats(&after)
	mallocs := after.Mallocs - before.Mallocs
	per := float64(mallocs) / float64(tokens)
	t.Logf("%d Build allocations over %d tokens of %d charts: %.4f per token", mallocs, tokens, len(charts), per)
	if mallocs == 0 || per > buildAllocsPerTokenBound {
		t.Errorf("%.4f Build allocations per token; want some, and at most the bound %v", per, buildAllocsPerTokenBound)
	}
}

// TestPruneHoldsUnderEveryOption: under each of the eight combinations of NoCache, NoLookahead and NoLeo, the judged
// recognizer then Build accepts what it accepts under the default options, and holds V1's forest (ForestSuperset),
// over every sentence of every toy Feasible passes and over samplePaths. A Leo memo that pointed through a pruned
// item would show as an alternative missing with Leo on and not with NoLeo.
func TestPruneHoldsUnderEveryOption(t *testing.T) {
	var all []recognize.Options
	for i := range 8 {
		all = append(all, recognize.Options{NoCache: i&1 != 0, NoLookahead: i&2 != 0, NoLeo: i&4 != 0})
	}
	check := func(what string, v1 *Forest, cand func(recognize.Options) *Forest) {
		def := cand(all[0]) != nil
		for _, o := range all {
			f := cand(o)
			if f != nil != def {
				t.Errorf("%s under %+v: accepted %v; the default options %v", what, o, f != nil, def)
			}
			if d, _ := ForestSuperset(f, v1); d != "" {
				t.Errorf("%s under %+v: the judged forest does not hold V1's: %s", what, o, d)
			}
		}
	}
	toys, _ := feasibleToys(t)
	sentences := 0
	for _, name := range slices.Sorted(maps.Keys(toys)) {
		ty := toys[name]
		rs := map[recognize.Options]*recognize.Recognizer{}
		for _, o := range all {
			r, err := recognize.NewJudged(ty.tab, ty.prec, o)
			if err != nil {
				t.Fatal(err)
			}
			rs[o] = r
		}
		for _, s := range ty.sentences {
			l := toyLattice(ty.tab, s.words)
			v1, err := V1ToyForest(ty.tab, l, ty.prec)
			if err != nil {
				t.Fatal(err)
			}
			check(name+" "+strings.Join(s.words, " "), v1, func(o recognize.Options) *Forest {
				c, err := recognize.Recognize(rs[o], l)
				if err != nil || !c.Accepted() {
					return nil
				}
				return Build(ty.tab, c, l)
			})
			sentences++
		}
	}
	tab := committedTables(t)
	rs := map[recognize.Options]*recognize.Recognizer{}
	for _, o := range all {
		rs[o] = recognize.New(tab, o)
	}
	paths, accepted := samplePaths(t), 0
	for _, p := range paths {
		src, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		v1, _ := V1Forest(tab, src, Scope{})
		if v1 != nil {
			accepted++
		}
		check(p, v1, func(o recognize.Options) *Forest {
			f, _, _ := builtStream(tab, rs[o], src, Scope{})
			return f
		})
	}
	t.Logf("%d toys, %d sentences, %d sample files (V1 accepts %d), %d option sets", len(toys), sentences, len(paths), accepted, len(all))
	if len(toys) == 0 || sentences == 0 || accepted == 0 {
		t.Errorf("%d toys, %d sentences, %d sample files V1 accepts; want some of each", len(toys), sentences, accepted)
	}
}

// TestPruneHoldsExtrasDown: over the seed-44 sentences, the judged recognizer's forest with the prune carries extras
// beside V1's in fewer sentences than the one built under NoPrune, and neither side lacks a V1 alternative. Under
// NoPrune Build reads the dead items the prune removes, so its forest is not the one from before the prune. It sets
// no bound on either count: the check is relative, so a prune that stops firing fails it.
func TestPruneHoldsExtrasDown(t *testing.T) {
	tab := committedTables(t)
	rec := func(o recognize.Options) *recognize.Recognizer {
		r, err := recognize.NewJudged(tab, nil, o)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	pruned, keep := rec(recognize.Options{}), rec(recognize.Options{NoPrune: true})
	var withExtras [2]int
	var diffs [2][]string
	for _, src := range chainSentences() {
		v1, _ := V1Forest(tab, []byte(src), Scope{})
		for i, r := range []*recognize.Recognizer{pruned, keep} {
			f, _, _ := builtStream(tab, r, []byte(src), Scope{})
			d, extra := ForestSuperset(f, v1)
			if d != "" {
				diffs[i] = append(diffs[i], fmt.Sprintf("%q: %s", src, d))
			}
			if extra > 0 {
				withExtras[i]++
			}
		}
	}
	for i, side := range []string{"pruned", "NoPrune"} {
		reportDiffs(t, side, len(chainSentences()), diffs[i])
	}
	t.Logf("extras: pruned %d noprune %d", withExtras[0], withExtras[1])
	if withExtras[1] <= withExtras[0] {
		t.Errorf("sentences with extras: %d pruned, %d under NoPrune; want more under NoPrune", withExtras[0], withExtras[1])
	}
}
