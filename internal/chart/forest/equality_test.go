// ABOUTME: Tests the forest-equality differential and its superset check: perturbed or missing forests reported, extras counted.
// ABOUTME: Runs the candidate against V1's pipeline over the toys, seeds 4 and 44, and a union-shortcut fixture.

package forest

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/prectab"
	"tamarou.com/pvm/internal/chart/recognize"
)

// perturbationForest is an ambiguous toy forest with rule-position nodes: S ::= S S S | S S | A over four A's.
func perturbationForest(t *testing.T) *Forest {
	t.Helper()
	tab := toyTables(t, "S ::= S S S | S S | A")
	f, _, _ := toyForest(t, tab, []string{"A", "A", "A", "A"}, recognize.Options{})
	if f == nil {
		t.Fatal("the chart refuses A A A A")
	}
	return f
}

// reachableNodes is the indexes of f's nodes reachable from its root.
func reachableNodes(f *Forest) []int32 {
	seen := make([]bool, len(f.Nodes))
	var out []int32
	work := []int32{f.Root}
	for len(work) > 0 {
		n := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, n)
		for a := f.Nodes[n].Alt; a != 0; a = f.Alts[a].Next {
			for _, c := range []int32{f.Alts[a].Left, f.Alts[a].Right} {
				if c != 0 {
					work = append(work, c)
				}
			}
		}
	}
	return out
}

// dropAlt unlinks alternative a from node n's list.
func dropAlt(f *Forest, n, a int32) {
	p := &f.Nodes[n].Alt
	for *p != a {
		p = &f.Alts[*p].Next
	}
	*p = f.Alts[a].Next
}

// findDrop is a reachable node of f and one of its alternatives whose removal leaves the reachable node count
// unchanged (same), or lowers it (!same).
func findDrop(t *testing.T, f *Forest, same bool) (int32, int32) {
	t.Helper()
	before := len(reachableNodes(f))
	for _, n := range reachableNodes(f) {
		alts := keptAlts(f, int(n))
		if len(alts) < 2 {
			continue
		}
		for _, a := range alts {
			g := f.Copy()
			dropAlt(g, n, a)
			if (len(reachableNodes(g)) == before) == same {
				return n, a
			}
		}
	}
	t.Fatalf("no reachable node with an alternative whose removal keeps the node count same=%v", same)
	return 0, 0
}

// renumbered is f with its nodes and alternatives stored in reverse order, every index remapped.
func renumbered(f *Forest) *Forest {
	g := &Forest{Nodes: make([]Node, len(f.Nodes)), Alts: make([]Alt, len(f.Alts))}
	node := func(n int32) int32 { return map0(n, len(f.Nodes)) }
	alt := func(a int32) int32 { return map0(a, len(f.Alts)) }
	g.Root = node(f.Root)
	for n, nd := range f.Nodes[1:] {
		nd.Alt = alt(nd.Alt)
		g.Nodes[node(int32(n+1))] = nd
	}
	for a, x := range f.Alts[1:] {
		x.Left, x.Right, x.Next = node(x.Left), node(x.Right), alt(x.Next)
		g.Alts[alt(int32(a+1))] = x
	}
	return g
}

// map0 is index i of n reversed, 0 (none) kept: 1 becomes n-1.
func map0(i int32, n int) int32 {
	if i == 0 {
		return 0
	}
	return int32(n) - i
}

// TestForestEqualityDetectsPerturbation: ForestDiff reports each kind of difference through the comparison that
// owns it, and reports nothing for equal forests, a renumbered forest or a change no root derivation reaches.
func TestForestEqualityDetectsPerturbation(t *testing.T) {
	base := perturbationForest(t)
	reports := func(t *testing.T, cand, v1 *Forest, want string) {
		t.Helper()
		if d := ForestDiff(cand, v1); !strings.Contains(d, want) {
			t.Errorf("ForestDiff = %q, want a report containing %q", d, want)
		}
	}
	quiet := func(t *testing.T, cand, v1 *Forest) {
		t.Helper()
		if d := ForestDiff(cand, v1); d != "" {
			t.Errorf("ForestDiff = %q, want no difference", d)
		}
	}

	t.Run("equal", func(t *testing.T) { quiet(t, base.Copy(), base.Copy()) })

	t.Run("drop-alternative", func(t *testing.T) {
		g := base.Copy()
		n, a := findDrop(t, g, true)
		dropAlt(g, n, a)
		reports(t, g, base, "keeps")
		reports(t, base, g, "keeps")
	})

	t.Run("reorder-alternatives", func(t *testing.T) {
		g := base.Copy()
		reach := reachableNodes(g)
		n := slices.IndexFunc(reach, func(n int32) bool { return len(keptAlts(g, int(n))) >= 2 })
		if n < 0 {
			t.Fatal("no reachable node with two alternatives")
		}
		m := reach[n]
		alts := keptAlts(g, int(m))
		g.Nodes[m].Alt = 0
		for _, a := range alts { // add puts each first, so the list ends reversed
			g.Nodes[m].Alt, g.Alts[a].Next = a, g.Nodes[m].Alt
		}
		if slices.Equal(keptAlts(g, int(m)), alts) {
			t.Fatal("the alternatives were not reordered")
		}
		reports(t, g, base, "keeps")
	})

	t.Run("add-reachable-node", func(t *testing.T) {
		g := base.Copy()
		leaf := g.Nodes[g.Alts[g.Nodes[g.Root].Alt].Right]
		leaf.From, leaf.To, leaf.Alt = 100, 101, 0 // a span no node of base has
		x := g.newNode(leaf)
		g.add(g.Root, Alt{Rule: g.Alts[g.Nodes[g.Root].Alt].Rule, Right: x})
		reports(t, g, base, "reachable in the candidate only")
	})

	t.Run("remove-reachable-node", func(t *testing.T) {
		g := base.Copy()
		n, a := findDrop(t, g, false)
		dropAlt(g, n, a)
		reports(t, g, base, "reachable in V1 only")
	})

	t.Run("flip-accept", func(t *testing.T) {
		reports(t, nil, base, "the candidate refuses")
		reports(t, base, nil, "V1 refuses")
	})

	t.Run("rule-position", func(t *testing.T) {
		reach := reachableNodes(base)
		at := slices.IndexFunc(reach, func(n int32) bool { return base.Nodes[n].Sym < 0 })
		if at < 0 {
			t.Fatal("no reachable rule-position node")
		}
		n := reach[at]
		other := base.Nodes[n].Rule + 1 // any other rule
		for name, change := range map[string]func(*Node){
			"rule": func(nd *Node) { nd.Rule = other },
			"dot":  func(nd *Node) { nd.Dot-- },
		} {
			g := base.Copy()
			change(&g.Nodes[n])
			if g.Nodes[n].Sym != base.Nodes[n].Sym || g.Nodes[n].From != base.Nodes[n].From || g.Nodes[n].To != base.Nodes[n].To {
				t.Fatalf("%s: the symbol or span moved", name)
			}
			if d := ForestDiff(g, base); !strings.Contains(d, "reachable") {
				t.Errorf("%s changed on node %d: ForestDiff = %q, want the node reported", name, n, d)
			}
		}
	})

	t.Run("renumbered-nodes-equal", func(t *testing.T) {
		g := renumbered(base)
		if g.Root == base.Root {
			t.Fatalf("the root kept index %d", g.Root)
		}
		quiet(t, g, base)
		quiet(t, base, g)
	})

	t.Run("unreachable-node-ignored", func(t *testing.T) {
		g := base.Copy()
		x := g.newNode(Node{Sym: g.Nodes[g.Root].Sym, Rule: -1, From: 0, To: g.Nodes[g.Root].To + 1})
		g.add(x, Alt{Rule: g.Alts[g.Nodes[g.Root].Alt].Rule, Left: g.Root, Right: g.Root})
		if slices.Contains(reachableNodes(g), x) {
			t.Fatal("the added node is reachable")
		}
		quiet(t, g, base)
	})

	tab := committedTables(t)
	sides := func(t *testing.T, src string) (cand, v1 *Forest) {
		t.Helper()
		cand, _ = CandidateForest(tab, []byte(src), Scope{})
		v1, _ = V1Forest(tab, []byte(src), Scope{})
		return cand, v1
	}

	t.Run("empty-input", func(t *testing.T) {
		cand, v1 := sides(t, "")
		if v1 == nil {
			t.Fatal("V1 refuses the empty input")
		}
		quiet(t, cand, v1)
	})

	t.Run("both-refuse", func(t *testing.T) {
		for _, src := range []string{"1 +;", "1 .. 2 .. 3;"} { // refused by the chart, and by Constrain
			cand, v1 := sides(t, src)
			if cand != nil || v1 != nil {
				t.Fatalf("%q: candidate forest %v, V1 forest %v; want both refused", src, cand != nil, v1 != nil)
			}
			quiet(t, cand, v1)
		}
	})
}

// rootAltsForest is a forest whose root, symbol 5 over 0..2, keeps alts in order. Node 2 is symbol 7 over 0..1, node 3
// symbol 8 over 1..2, and node 4 symbol 9 over 1..2 with one alternative of its own, reachable only where an
// alternative names it.
func rootAltsForest(alts ...Alt) *Forest {
	f := &Forest{
		Root:  1,
		Nodes: []Node{{}, {Sym: 5, To: 2}, {Sym: 7, To: 1}, {Sym: 8, From: 1, To: 2}, {Sym: 9, From: 1, To: 2, Alt: 1}},
		Alts:  []Alt{{}, {Rule: 6, Right: 3}},
	}
	for _, a := range slices.Backward(alts) { // add puts each first
		f.add(1, a)
	}
	return f
}

// handAlt is rule r's alternative over nodes 2 and 3; extraNodeAlt reaches node 4 instead of 3.
func handAlt(r int32) Alt { return Alt{Rule: r, Left: 2, Right: 3} }

var extraNodeAlt = Alt{Rule: 1, Left: 2, Right: 4}

// TestForestSupersetReportsMissingAlternative: ForestSuperset reports a candidate missing a V1 alternative, a V1
// node unreachable in it, V1's alternatives out of V1's order, or a differing verdict; and nothing for a forest
// against its own copy.
func TestForestSupersetReportsMissingAlternative(t *testing.T) {
	base := perturbationForest(t)
	reports := func(t *testing.T, cand, v1 *Forest, want string) {
		t.Helper()
		if d, _ := ForestSuperset(cand, v1); !strings.Contains(d, want) {
			t.Errorf("ForestSuperset = %q, want a report containing %q", d, want)
		}
	}
	t.Run("own-copy", func(t *testing.T) {
		if d, x := ForestSuperset(base.Copy(), base); d != "" || x != 0 {
			t.Errorf("ForestSuperset = %q, %d; want no difference and no extra", d, x)
		}
	})
	t.Run("drop-alternative", func(t *testing.T) {
		g := base.Copy()
		n, a := findDrop(t, g, true)
		dropAlt(g, n, a)
		reports(t, g, base, "lacks")
	})
	t.Run("unreachable-node", func(t *testing.T) {
		g := base.Copy()
		n, a := findDrop(t, g, false)
		dropAlt(g, n, a)
		reports(t, g, base, "reachable in V1 only")
	})
	t.Run("out-of-order", func(t *testing.T) {
		reports(t, rootAltsForest(handAlt(2), handAlt(1)), rootAltsForest(handAlt(1), handAlt(2)), "lacks")
	})
	t.Run("verdict", func(t *testing.T) {
		reports(t, nil, base, "the candidate refuses")
		reports(t, base, nil, "V1 refuses")
	})
}

// TestForestSupersetCountsExtraAlternative: a candidate holding one alternative V1 lacks, or one extra reachable
// node, is no difference, and its extras are counted, an extra node's own alternatives included.
func TestForestSupersetCountsExtraAlternative(t *testing.T) {
	quiet := func(t *testing.T, cand, v1 *Forest, want int) {
		t.Helper()
		if d, x := ForestSuperset(cand, v1); d != "" || x != want {
			t.Errorf("ForestSuperset = %q, %d; want no difference and %d extras", d, x, want)
		}
	}
	v1 := rootAltsForest(handAlt(1), handAlt(2))
	t.Run("extra-alternative", func(t *testing.T) { quiet(t, rootAltsForest(handAlt(1), handAlt(2), handAlt(3)), v1, 1) })
	t.Run("extra-node", func(t *testing.T) { quiet(t, rootAltsForest(handAlt(1), handAlt(2), extraNodeAlt), v1, 2) })
	t.Run("extra-leaf", func(t *testing.T) {
		base := perturbationForest(t)
		g := base.Copy()
		leaf := g.Nodes[g.Alts[g.Nodes[g.Root].Alt].Right]
		leaf.From, leaf.To, leaf.Alt = 100, 101, 0 // a span no node of base has
		g.add(g.Root, Alt{Rule: g.Alts[g.Nodes[g.Root].Alt].Rule, Right: g.newNode(leaf)})
		quiet(t, g, base, 1)
	})
}

// TestForestSupersetExtraDoesNotMaskMissing: a candidate that adds one alternative and drops a different V1
// alternative, so each node holds as many as V1's, is a difference.
func TestForestSupersetExtraDoesNotMaskMissing(t *testing.T) {
	if d, _ := ForestSuperset(rootAltsForest(handAlt(1), handAlt(3)), rootAltsForest(handAlt(1), handAlt(2))); d == "" {
		t.Error("an extra in place of a V1 alternative: no difference reported")
	}
}

// TestForestSupersetReportsReorderedAlternatives: two of V1's alternatives swapped at one node is a difference; an
// extra inserted between two V1 alternatives, V1's order kept, is not, and counts one.
func TestForestSupersetReportsReorderedAlternatives(t *testing.T) {
	v1 := rootAltsForest(handAlt(1), handAlt(2), handAlt(3))
	if d, _ := ForestSuperset(rootAltsForest(handAlt(1), handAlt(3), handAlt(2)), v1); d == "" {
		t.Error("two V1 alternatives swapped: no difference reported")
	}
	if d, x := ForestSuperset(rootAltsForest(handAlt(1), handAlt(4), handAlt(2), handAlt(3)), v1); d != "" || x != 1 {
		t.Errorf("an extra between V1 alternatives: ForestSuperset = %q, %d; want no difference and 1 extra", d, x)
	}
}

// TestForestSupersetDuplicateDoesNotSubstitute: a candidate that holds one V1 alternative twice, in place of another
// V1 alternative, is a difference.
func TestForestSupersetDuplicateDoesNotSubstitute(t *testing.T) {
	if d, _ := ForestSuperset(rootAltsForest(handAlt(1), handAlt(1), handAlt(3)), rootAltsForest(handAlt(1), handAlt(2), handAlt(3))); d == "" {
		t.Error("a V1 alternative held twice in place of another: no difference reported")
	}
}

// TestForestSupersetIsDirectional: a candidate holding one extra is no difference from V1's forest, but V1's
// forest against that candidate is, so an argument swap at a call site is caught.
func TestForestSupersetIsDirectional(t *testing.T) {
	v1, cand := rootAltsForest(handAlt(1), handAlt(2)), rootAltsForest(handAlt(1), handAlt(2), handAlt(3))
	if d, _ := ForestSuperset(cand, v1); d != "" {
		t.Errorf("ForestSuperset(cand, v1) = %q, want no difference", d)
	}
	if d, _ := ForestSuperset(v1, cand); d == "" {
		t.Error("ForestSuperset(v1, cand): no difference reported")
	}
}

// TestForestSupersetVerdicts: both refused is no difference and no extra; a candidate refusing where V1 accepts, or
// accepting where V1 refuses, is a difference. Refusals are nil forests, and none panics.
func TestForestSupersetVerdicts(t *testing.T) {
	f := rootAltsForest(handAlt(1))
	for _, c := range []struct {
		name      string
		cand, v1  *Forest
		different bool
	}{{"both-refuse", nil, nil, false}, {"candidate-refuses", nil, f, true}, {"v1-refuses", f, nil, true}, {"both-accept", f.Copy(), f, false}} {
		d, x := ForestSuperset(c.cand, c.v1)
		if (d != "") != c.different || x != 0 {
			t.Errorf("%s: ForestSuperset = %q, %d; want a difference %v and no extra", c.name, d, x, c.different)
		}
	}
}

// TestForestSupersetDifferentialCatchesDroppedAlternative: a real seed-44 sentence whose judged forest has an
// ambiguous reachable node, run through sentenceDiffs in superset mode with the candidate swapped for a copy of that
// forest, is reported with one alternative dropped from the copy and not with the copy whole.
func TestForestSupersetDifferentialCatchesDroppedAlternative(t *testing.T) {
	tab := committedTables(t)
	var src string
	var judged *Forest
	var n int32
	for _, s := range chainSentences() {
		f, _ := CandidateForest(tab, []byte(s), Scope{})
		if f == nil {
			continue
		}
		reach := reachableNodes(f)
		if i := slices.IndexFunc(reach, func(n int32) bool { return len(keptAlts(f, int(n))) >= 2 }); i >= 0 {
			src, judged, n = s, f, reach[i]
			break
		}
	}
	if judged == nil {
		t.Fatal("no seed-44 sentence with an ambiguous reachable node")
	}
	cand0 := CandidateForest
	t.Cleanup(func() { CandidateForest = cand0 })
	var cand *Forest
	CandidateForest = func(*grammar.Tables, []byte, Scope) (*Forest, Refusal) { return cand, Refusal{} }

	cand = judged.Copy()
	if _, _, diffs, _ := sentenceDiffs(tab, []string{src}, true); len(diffs) != 0 {
		t.Fatalf("%q whole: %v; want no difference", src, diffs)
	}
	cand = judged.Copy()
	dropAlt(cand, n, keptAlts(cand, int(n))[0])
	if _, _, diffs, _ := sentenceDiffs(tab, []string{src}, true); len(diffs) != 1 {
		t.Errorf("%q with an alternative of node %d dropped: %v; want it reported", src, n, diffs)
	}
}

// precedenceRefusals are three inputs V1 refuses only by precedence: recognition accepts each and Parse refuses it
// as precedence (measured at e3432c0f).
var precedenceRefusals = []struct{ name, src string }{
	{"indirob", "print $fh [];"},
	{"nceqop-chain", "$a <=> $b <=> $c;"},
	{"dotdot-chain", "1 .. 2 .. 3;"},
}

// TestForestEqualityV1SideRecognizesPrecedenceRefusals: the V1 side's chart accepts each input V1 refuses only by
// precedence, and its own Constrain refuses it, so a V1 side whose recognizer judged precedence would refuse at
// the chart, as grammar, and fail here.
func TestForestEqualityV1SideRecognizesPrecedenceRefusals(t *testing.T) {
	tab := committedTables(t)
	for _, in := range precedenceRefusals {
		t.Run(in.name, func(t *testing.T) {
			s, _ := lex.Lex([]byte(in.src), tab.Tokens)
			c, err := recognize.Recognize(V1Recognizer(tab), lex.Linear(s))
			if err != nil {
				t.Fatal(err)
			}
			if !c.Accepted() {
				t.Errorf("%q: the V1 recognizer's chart refuses it", in.src)
			}
			if f, ref := V1Forest(tab, []byte(in.src), Scope{}); f != nil || ref.Reason != "precedence" {
				t.Errorf("%q: V1Forest = (forest %v, %+v), want no forest and a precedence refusal", in.src, f != nil, ref)
			}
		})
	}
}

// TestForestEqualityV1SideRunsOldPipeline: V1Forest enters its own LibraryOperators and Constrain once per input the
// chart accepts, and V1ToyForest its own Constrain once per toy sentence the chart accepts, counted through the V1
// side's stage hooks, so a V1 side wired to production's output, which never passes those hooks, fails.
func TestForestEqualityV1SideRunsOldPipeline(t *testing.T) {
	libs, cons := 0, 0
	lib0, con0 := v1LibraryOperators, v1Constrain
	t.Cleanup(func() { v1LibraryOperators, v1Constrain = lib0, con0 })
	v1LibraryOperators = func(tab *grammar.Tables, f *Forest, s *lex.Stream, src []byte, scope Scope) int {
		libs++
		return lib0(tab, f, s, src, scope)
	}
	v1Constrain = func(f *Forest, p *prectab.Precedence) bool {
		cons++
		return con0(f, p)
	}

	tab := committedTables(t)
	srcs := []string{"1;", "$x = 1 + 2 * 3;", "f(1, 2);", "print $fh [];", "1 .. 2 .. 3;"}
	accepted := 0
	for _, src := range srcs {
		if f, _ := V1Forest(tab, []byte(src), Scope{}); f != nil {
			accepted++
		}
	}
	if libs != len(srcs) || cons != len(srcs) {
		t.Errorf("over %d inputs the chart accepts: LibraryOperators entered %d times, Constrain %d; want %d each", len(srcs), libs, cons, len(srcs))
	}
	if accepted == 0 || accepted == len(srcs) {
		t.Errorf("V1Forest accepted %d of %d; want some accepted and some refused by Constrain", accepted, len(srcs))
	}

	ty := loadToy(t, "ladder")
	cons = 0
	for _, s := range ty.sentences[:20] {
		if _, err := V1ToyForest(ty.tab, toyLattice(ty.tab, s.words), ty.prec); err != nil {
			t.Fatal(err)
		}
	}
	want := 0
	for _, s := range ty.sentences[:20] {
		if f, _, _ := toyForest(t, ty.tab, s.words, recognize.Options{}); f != nil {
			want++
		}
	}
	if want == 0 || cons != want {
		t.Errorf("V1ToyForest entered Constrain %d times over %d ladder sentences the chart accepts; want one each", cons, want)
	}
}

// extras is how many compared inputs' candidate forests hold alternatives V1's lacks, and how many in all.
type extras struct{ inputs, alts int }

func (e *extras) add(n int) {
	if n > 0 {
		e.inputs++
		e.alts += n
	}
}

// compareForests is ForestSuperset's report on cand against v1 where superset is set, the 2026-11-28 ruling's
// differentials, and ForestDiff's, with no extras, where it is not.
func compareForests(cand, v1 *Forest, superset bool) (string, int) {
	if superset {
		return ForestSuperset(cand, v1)
	}
	return ForestDiff(cand, v1), 0
}

// toyDiffs compares the candidate's forest of each of ty's sentences with V1's under ty's precedence, by
// ForestSuperset where superset is set and ForestDiff where it is not: how many it compared, how many V1 accepts,
// each difference, and the extras.
func toyDiffs(t *testing.T, ty toy, superset bool) (compared, accepted int, diffs []string, ex extras) {
	t.Helper()
	for _, s := range ty.sentences {
		l := toyLattice(ty.tab, s.words)
		cand, err := CandidateToyForest(ty.tab, l, ty.prec)
		if err != nil {
			t.Fatalf("%v: candidate: %v", s.words, err)
		}
		v1, err := V1ToyForest(ty.tab, l, ty.prec)
		if err != nil {
			t.Fatalf("%v: V1: %v", s.words, err)
		}
		compared++
		if v1 != nil {
			accepted++
		}
		d, x := compareForests(cand, v1, superset)
		if d != "" {
			diffs = append(diffs, strings.Join(s.words, " ")+": "+d)
		}
		ex.add(x)
	}
	return compared, accepted, diffs, ex
}

// sentenceDiffs compares the candidate's forest of each source with V1's under the empty scope, by ForestSuperset
// where superset is set and ForestDiff where it is not: how many it compared, how many V1 accepts, each difference,
// and the extras.
func sentenceDiffs(tab *grammar.Tables, srcs []string, superset bool) (compared, accepted int, diffs []string, ex extras) {
	for _, src := range srcs {
		cand, _ := CandidateForest(tab, []byte(src), Scope{})
		v1, _ := V1Forest(tab, []byte(src), Scope{})
		compared++
		if v1 != nil {
			accepted++
		}
		d, x := compareForests(cand, v1, superset)
		if d != "" {
			diffs = append(diffs, fmt.Sprintf("%q: %s", src, d))
		}
		ex.add(x)
	}
	return compared, accepted, diffs, ex
}

// reportDiffs fails t with the first ten of diffs and their count over compared.
func reportDiffs(t *testing.T, what string, compared int, diffs []string) {
	t.Helper()
	for _, d := range diffs[:min(10, len(diffs))] {
		t.Errorf("%s %s", what, d)
	}
	if len(diffs) > 0 {
		t.Errorf("%s: %d of %d forests differ from V1's", what, len(diffs), compared)
	}
}

// TestForestEqualityToys: on every toy fixture sentence, the candidate's toy forest under the toy's own precedence
// equals V1's. It logs how many it compared of how many it loaded, and requires each toy to have sentences V1
// accepts and sentences it refuses, so the comparison is not of refusals alone.
func TestForestEqualityToys(t *testing.T) {
	loaded, compared := 0, 0
	for _, name := range toyNames {
		ty := loadToy(t, name)
		n, accepted, diffs, _ := toyDiffs(t, ty, false)
		loaded += len(ty.sentences)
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
}

// TestForestEqualityGeneratedSentences: decision §2's seed-4 and seed-44 generated sentences, the candidate's
// forest against V1's on each, a superset check under the 2026-11-28 ruling (ForestSuperset): the same verdict, and
// every V1 node and alternative held in V1's order. Each seed logs how many it compared of how many it generated
// and its extras, counted and never failed on, and requires sentences V1 accepts and sentences it refuses.
func TestForestEqualityGeneratedSentences(t *testing.T) {
	tab := committedTables(t)
	for _, seed := range []struct {
		name string
		srcs []string
	}{{"4", operatorSentences()}, {"44", chainSentences()}} {
		t.Logf("seed %s: %d sentences", seed.name, len(seed.srcs))
		compared, accepted, diffs, ex := sentenceDiffs(tab, seed.srcs, true)
		t.Logf("seed %s: compared %d of %d sentences, V1 accepts %d", seed.name, compared, len(seed.srcs), accepted)
		t.Logf("seed %s: extras: inputs=%d alternatives=%d", seed.name, ex.inputs, ex.alts)
		if compared == 0 || compared != len(seed.srcs) {
			t.Errorf("seed %s: compared %d of %d; want every one, and some", seed.name, compared, len(seed.srcs))
		}
		if accepted == 0 || accepted == compared {
			t.Errorf("seed %s: V1 accepts %d of %d; want some of each verdict", seed.name, accepted, compared)
		}
		reportDiffs(t, "seed "+seed.name, compared, diffs)
	}
}

// TestForestEqualityHarnessesUseCandidate: the candidates never enter the V1 side's stages, so neither is the V1
// side under another name; and with the candidate swapped for one that refuses everything, the toy and sentence
// loops report every input V1 accepts, so neither compares V1 with itself.
func TestForestEqualityHarnessesUseCandidate(t *testing.T) {
	t.Run("candidates-are-not-v1", func(t *testing.T) {
		entries := 0
		lib0, con0 := v1LibraryOperators, v1Constrain
		t.Cleanup(func() { v1LibraryOperators, v1Constrain = lib0, con0 })
		v1LibraryOperators = func(tab *grammar.Tables, f *Forest, s *lex.Stream, src []byte, scope Scope) int {
			entries++
			return lib0(tab, f, s, src, scope)
		}
		v1Constrain = func(f *Forest, p *prectab.Precedence) bool {
			entries++
			return con0(f, p)
		}
		tab := committedTables(t)
		accepted := 0
		for _, src := range []string{"1;", "$x = 1 + 2 * 3;", "print $fh [];"} {
			if f, _ := CandidateForest(tab, []byte(src), Scope{}); f != nil {
				accepted++
			}
		}
		ty := loadToy(t, "ladder")
		for _, s := range ty.sentences[:20] {
			f, err := CandidateToyForest(ty.tab, toyLattice(ty.tab, s.words), ty.prec)
			if err != nil {
				t.Fatal(err)
			}
			if f != nil {
				accepted++
			}
		}
		if accepted == 0 {
			t.Fatal("the candidates accepted nothing, so a V1 stage had nothing to enter")
		}
		if entries != 0 {
			t.Errorf("the candidates entered the V1 side's LibraryOperators or Constrain %d times; want none", entries)
		}
	})

	t.Run("loops-report-a-refusing-candidate", func(t *testing.T) {
		src0, toy0 := CandidateForest, CandidateToyForest
		t.Cleanup(func() { CandidateForest, CandidateToyForest = src0, toy0 })
		CandidateForest = func(*grammar.Tables, []byte, Scope) (*Forest, Refusal) { return nil, Refusal{Reason: "test"} }
		CandidateToyForest = func(*grammar.Tables, *lex.Lattice[lex.None], *prectab.Precedence) (*Forest, error) { return nil, nil }

		if _, accepted, diffs, _ := sentenceDiffs(committedTables(t), []string{"1;", "$x = 1 + 2;", "1 +;"}, false); accepted != 2 || len(diffs) != accepted {
			t.Errorf("sentences: V1 accepts %d, %d reported; want 2 accepted and each reported", accepted, len(diffs))
		}
		if _, accepted, diffs, _ := toyDiffs(t, loadToy(t, "ladder"), false); accepted == 0 || len(diffs) != accepted {
			t.Errorf("toys: V1 accepts %d, %d reported; want each accepted sentence reported", accepted, len(diffs))
		}
	})
}

// contextAltSets is, for each node of f, the alternatives each of its contexts keeps on its own under V1's
// judgement by p, in the order of the node's list: a context is eval's (the terminal after the node, its spine top,
// its parent item), and what it keeps is mark's choice over every first terminal it was marked with. Constrain
// keeps the union of a node's sets (its shortcut:); this reads them apart. f is not changed.
func contextAltSets(f *Forest, p *prectab.Precedence) map[int32][][]int32 {
	j := newJudgement(f, p)
	if len(j.eval(f.Root, p.Tab.EOF, rootTop, -1)) == 0 {
		return nil
	}
	j.mark(f.Root, p.Tab.EOF, rootTop, -1, -1)
	out := map[int32][][]int32{}
	for n := range f.Nodes {
		type ctx struct{ t, top, pi int32 }
		var order []ctx
		sets := map[ctx][]int32{}
		for e := j.markAt[n]; e != 0; e = j.marks[e].next {
			m := j.marks[e]
			k := ctx{m.t, m.top, m.pi}
			if _, ok := sets[k]; !ok {
				order = append(order, k)
				sets[k] = []int32{}
			}
			keep := func(x int32) bool { return m.first < 0 || x == m.first }
			for a := f.Nodes[n].Alt; a != 0; a = f.Alts[a].Next { // mark's loop, without marking
				r, mm, at := j.alt(int32(n), a, m.top)
				if f.Nodes[n].Sym >= 0 && !p.ReducesFree(r, int(m.t), m.pi) {
					continue
				}
				if !slices.Contains(sets[k], a) && slices.ContainsFunc(j.seq(a, r, mm, int(m.t), at, nil), keep) {
					sets[k] = append(sets[k], a)
				}
			}
		}
		for _, k := range order {
			out[int32(n)] = append(out[int32(n)], sets[k])
		}
	}
	return out
}

// shortcutNode is the first node of f at which two contexts keep two different non-empty sets of alternatives
// under p, with every context's set there and how many distinct non-empty sets they hold; -1 where there is none.
func shortcutNode(f *Forest, p *prectab.Precedence) (n int32, sets [][]int32, distinct int) {
	all := contextAltSets(f, p)
	for _, n := range slices.Sorted(maps.Keys(all)) {
		var seen [][]int32
		for _, s := range all[n] {
			if len(s) > 0 && !slices.ContainsFunc(seen, func(d []int32) bool { return sameAlts(d, s) }) {
				seen = append(seen, s)
			}
		}
		if len(seen) >= 2 {
			return n, all[n], len(seen)
		}
	}
	return -1, nil, 0
}

// unionDiff is where judged, Constrain's judgement of a copy of built, keeps on some node other than the union of
// that node's contexts' sets in built under p, in the node's order; "" where it keeps the union on every node.
func unionDiff(built, judged *Forest, p *prectab.Precedence) string {
	all := contextAltSets(built, p)
	for n := range built.Nodes {
		var union []int32
		for _, a := range keptAlts(built, n) {
			if slices.ContainsFunc(all[int32(n)], func(s []int32) bool { return slices.Contains(s, a) }) {
				union = append(union, a)
			}
		}
		if !slices.Equal(keptAlts(judged, n), union) {
			return fmt.Sprintf("node %d: Constrain keeps %v, the union of its contexts' sets is %v", n, keptAlts(judged, n), union)
		}
	}
	return ""
}

// sameAlts is whether a and b hold the same alternatives, in any order.
func sameAlts(a, b []int32) bool {
	return len(a) == len(b) && !slices.ContainsFunc(a, func(x int32) bool { return !slices.Contains(b, x) })
}

// unionShortcutInput is a constructed input on which V1 keeps a node's alternatives under two contexts with two
// different non-empty sets, the union Constrain's shortcut: takes (C5): the term over `isa my $m | 1` keeps one
// alternative in one context and two in the other. No corpus file exercises it.
const unionShortcutInput = "STDOUT isa my $m | 1;"

// TestForestEqualityUnionShortcut: on unionShortcutInput, V1's judgement keeps one node's alternatives under two
// contexts with two different non-empty sets, which it logs; V1Forest keeps on every node the union of its
// contexts' sets, so the measurement reads Constrain's own choice; and the candidate's forest equals V1's.
func TestForestEqualityUnionShortcut(t *testing.T) {
	tab := committedTables(t)
	prec, err := prectab.ParsePrecedence(tab)
	if err != nil {
		t.Fatal(err)
	}
	src := []byte(unionShortcutInput)
	s, _ := lex.Lex(src, tab.Tokens)
	l := lex.Linear(s)
	c, err := recognize.Recognize(V1Recognizer(tab), l)
	if err != nil || !c.Accepted() {
		t.Fatalf("%q: the V1 chart refuses it (%v)", src, err)
	}
	built := Build(tab, c, l)
	if LibraryOperators(tab, built, s, src, Scope{}) >= 0 {
		t.Fatalf("%q: LibraryOperators refuses it", src)
	}
	n, sets, distinct := shortcutNode(built, prec)
	if n < 0 {
		t.Fatalf("%q: no node keeps different non-empty alternative sets under two contexts", src)
	}
	nd := built.Nodes[n]
	name := "a rule position"
	if nd.Sym >= 0 {
		name = tab.Symbols[nd.Sym].Name
	}
	t.Logf("%q: node %d (%s, %d-%d), alternatives %v: contexts: %d, distinct non-empty alternative sets: %d, sets %v",
		src, n, name, nd.From, nd.To, keptAlts(built, int(n)), len(sets), distinct, sets)
	if len(sets) != 2 || distinct != 2 {
		t.Errorf("contexts %d, distinct non-empty alternative sets %d; want 2 and 2", len(sets), distinct)
	}

	v1, ref := V1Forest(tab, src, Scope{})
	if v1 == nil {
		t.Fatalf("%q: V1 refuses it: %+v", src, ref)
	}
	if g := v1.Nodes[n]; g.Sym != nd.Sym || g.Rule != nd.Rule || g.Dot != nd.Dot || g.From != nd.From || g.To != nd.To {
		t.Fatalf("V1Forest's node %d is %+v, the built forest's %+v", n, g, nd)
	}
	if d := unionDiff(built, v1, prec); d != "" {
		t.Errorf("%q: %s", src, d)
	}

	// The measurement is held to Constrain beyond this input: every toy sentence and the 83 handcrafted operator
	// sentences V1 accepts, `_ - $h{1} - $fh;`, where its reduce check decides, and TestPrecedenceMarkFirstFilter's
	// toy, where mark's first-terminal filter does.
	checked := 0
	ftab, fp := markFirstFilterToy(t)
	fl := toyLattice(ftab, []string{"C", "A", "Q1"})
	ftab.TerminalSets = append(ftab.TerminalSets, []int{symbol(ftab, "A"), symbol(ftab, "B")})
	fl.Edges[1].Token.TerminalSet = len(ftab.TerminalSets) - 1
	fv1, err := V1ToyForest(ftab, fl, fp)
	fc, cerr := recognize.Recognize(V1Recognizer(ftab), fl)
	if err != nil || cerr != nil || fv1 == nil {
		t.Fatalf("the mark-first-filter toy: V1 refuses C {A B} Q1 (%v, %v)", err, cerr)
	}
	if d := unionDiff(Build(ftab, fc, fl), fv1, fp); d != "" {
		t.Errorf("the mark-first-filter toy: %s", d)
	}
	checked++
	for _, name := range toyNames {
		ty := loadToy(t, name)
		for _, s := range ty.sentences {
			l := toyLattice(ty.tab, s.words)
			v1, err := V1ToyForest(ty.tab, l, ty.prec)
			if err != nil || v1 == nil {
				continue
			}
			b, _, _ := toyForest(t, ty.tab, s.words, recognize.Options{})
			if d := unionDiff(b, v1, ty.prec); d != "" {
				t.Errorf("%s %s: %s", name, strings.Join(s.words, " "), d)
			}
			checked++
		}
	}
	for _, src := range append(slices.Clone(operatorCrafted), "_ - $h{1} - $fh;") {
		v1, _ := V1Forest(tab, []byte(src), Scope{})
		if v1 == nil {
			continue
		}
		s, _ := lex.Lex([]byte(src), tab.Tokens)
		l := lex.Linear(s)
		c, _ := recognize.Recognize(V1Recognizer(tab), l)
		b := Build(tab, c, l)
		LibraryOperators(tab, b, s, []byte(src), Scope{})
		if d := unionDiff(b, v1, prec); d != "" {
			t.Errorf("%q: %s", src, d)
		}
		checked++
	}
	t.Logf("the per-context measurement matches Constrain's kept set on every node of %d accepted inputs", checked)

	cand, _ := CandidateForest(tab, src, Scope{})
	if d := ForestDiff(cand, v1); d != "" {
		t.Errorf("%q: %s", src, d)
	}
}

// TestForestDiffDuplicateKey: two distinct reachable nodes sharing a NodeKey are reported as a difference naming the
// key, whichever side holds them, rather than the second silently overwriting the first in the comparison.
func TestForestDiffDuplicateKey(t *testing.T) {
	// The root's one alternative has two children, nodes 2 and 3, both symbol 7 over 0..1.
	dup := &Forest{
		Root:  1,
		Nodes: []Node{{}, {Sym: 5, From: 0, To: 2, Alt: 1}, {Sym: 7, From: 0, To: 1}, {Sym: 7, From: 0, To: 1}},
		Alts:  []Alt{{}, {Rule: 1, Left: 2, Right: 3}},
	}
	clean := dup.Copy()
	clean.Alts[1].Right = 2
	want := fmt.Sprintf("%+v", NodeKey{Sym: 7, Rule: 0, Dot: 0, From: 0, To: 1})
	for name, pair := range map[string][2]*Forest{"candidate": {dup, clean}, "v1": {clean, dup}} {
		if d := ForestDiff(pair[0], pair[1]); !strings.Contains(d, "twice") || !strings.Contains(d, want) {
			t.Errorf("%s holds the duplicate: ForestDiff = %q, want a report naming %s", name, d, want)
		}
	}
	if d := ForestDiff(clean, clean.Copy()); d != "" {
		t.Errorf("no duplicate: ForestDiff = %q, want none", d)
	}
}

// TestForestEqualityCandidateNeverConstrains: counted by Constrain's own hook, the production differentials'
// candidates enter Constrain no time: the toy candidate over every sentence of every toy prectab.Feasible passes,
// judged through the explicit form over the toy's own precedence, and the source candidate over seeds 4 and 44 and
// the union shortcut's input. Some of each accept, so the count is over forests built. Waypoint2's rows and the
// corpus are counted the same way in packages chart and cmd/ratchet.
func TestForestEqualityCandidateNeverConstrains(t *testing.T) {
	toys, _ := feasibleToys(t)
	toyAccepted, n0 := 0, constrainEntries.Load()
	for _, name := range slices.Sorted(maps.Keys(toys)) {
		ty := toys[name]
		for _, s := range ty.sentences {
			f, err := CandidateToyForest(ty.tab, toyLattice(ty.tab, s.words), ty.prec)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if f != nil {
				toyAccepted++
			}
		}
	}
	toyEntries := constrainEntries.Load() - n0
	tab := committedTables(t)
	srcAccepted, n1 := 0, constrainEntries.Load()
	for _, srcs := range [][]string{operatorSentences(), chainSentences(), {unionShortcutInput}} {
		for _, src := range srcs {
			if f, _ := CandidateForest(tab, []byte(src), Scope{}); f != nil {
				srcAccepted++
			}
		}
	}
	srcEntries := constrainEntries.Load() - n1
	t.Logf("feasible toys: %d accepted, Constrain entered %d times; seeds 4, 44 and the union shortcut: %d accepted, Constrain entered %d times",
		toyAccepted, toyEntries, srcAccepted, srcEntries)
	if toyAccepted == 0 || srcAccepted == 0 || toyEntries != 0 || srcEntries != 0 {
		t.Errorf("the candidates accepted %d toy sentences and %d sources and entered Constrain %d and %d times; want some accepted, and no entry",
			toyAccepted, srcAccepted, toyEntries, srcEntries)
	}
}

// TestInfeasibleToysJudgedByConstrain: every toy prectab.Feasible refuses, the fixtures and the pinned toys, has no
// judged recognizer, so the toy candidate judges it by Constrain over the no-precedence recognizer's forest: it
// enters Constrain once per input that chart accepts, and its forest equals V1's on every input. A fixture is judged
// on its sentences, a pinned toy on every string of up to five of its terminals.
func TestInfeasibleToysJudgedByConstrain(t *testing.T) {
	toys := slices.Clone(infeasibleToys)
	for _, name := range []string{"ladder", "nonassoc", "prefix"} {
		toys = append(toys, struct {
			name string
			load func(*testing.T) (*grammar.Tables, *prectab.Precedence)
		}{name, toyOf(name)})
	}
	for _, ty := range toys {
		t.Run(ty.name, func(t *testing.T) {
			tab, p := ty.load(t)
			if _, err := prectab.Feasible(p); err == nil {
				t.Fatalf("%s: Feasible accepts it", ty.name)
			}
			var inputs []*lex.Lattice[lex.None]
			if slices.Contains(toyNames, ty.name) {
				for _, s := range loadToy(t, ty.name).sentences {
					inputs = append(inputs, toyLattice(tab, s.words))
				}
			} else {
				inputs = toyInputs(tab)
			}
			charts, entries, accepted, bad := 0, int64(0), 0, 0
			for _, l := range inputs {
				if c, err := recognize.Recognize(V1Recognizer(tab), l); err == nil && c.Accepted() {
					charts++
				}
				n0 := constrainEntries.Load()
				cand, err := CandidateToyForest(tab, l, p)
				entries += constrainEntries.Load() - n0
				if err != nil {
					t.Fatal(err)
				}
				v1, err := V1ToyForest(tab, l, p)
				if err != nil {
					t.Fatal(err)
				}
				if v1 != nil {
					accepted++
				}
				if d := ForestDiff(cand, v1); d != "" {
					if bad++; bad <= 10 {
						t.Errorf("%s: an input of %d terminals: %s", ty.name, len(l.Edges), d)
					}
				}
			}
			t.Logf("%s: %d inputs, the no-precedence chart accepts %d, Constrain entered %d times, V1 accepts %d", ty.name, len(inputs), charts, entries, accepted)
			// V1 accepting none is not required: on nullableShift, the known limit, Constrain refuses what bison accepts.
			if charts == 0 || entries != int64(charts) || bad != 0 {
				t.Errorf("%s: Constrain entered %d times over %d accepted charts, %d differ; want some charts, one entry each, none differing",
					ty.name, entries, charts, bad)
			}
		})
	}
}
