// ABOUTME: The in-tree corpus differential (decision §3.4): production's forest against ConstrainReference on every file.
// ABOUTME: Each file's forest after LibraryOperators under the pipeline's own scope, verdict and every node's kept alternatives.

package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/prectab"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/parse"
)

// precedenceOutcome is one file's comparison: whether the chart recognized it, whether LibraryOperators refused it,
// the reference's verdict, whether the reference dropped an alternative, and where production disagreed ("" for nowhere).
// verdictOnly marks a file compareProduction compared by verdict alone, the judged chart refusing it.
type precedenceOutcome struct {
	recognized, prelibRefused, accepted, pruned, verdictOnly bool
	diff                                                     string
	extra                                                    int // production's alternatives the reference lacks; counted in superset mode only
}

// comparePrecedence judges src's forest after LibraryOperators under scope twice, with production
// Constrain on a copy and with ConstrainReference on the original, and compares their verdicts and every node's kept alternatives. Only this
// file's forests are held, and they are dropped on return.
func comparePrecedence(tab *grammar.Tables, r *recognize.Recognizer, prec *prectab.Precedence, src []byte, scope forest.Scope) (precedenceOutcome, error) {
	var o precedenceOutcome
	s, _ := lex.Lex(src, tab.Tokens)
	l := lex.Linear(s)
	c, err := recognize.Recognize(r, l)
	if err != nil {
		return o, err
	}
	f := forest.Build(tab, c, l)
	if o.recognized = f != nil; !o.recognized {
		return o, nil
	}
	if o.prelibRefused = forest.LibraryOperators(tab, f, s, src, scope) >= 0; o.prelibRefused {
		return o, nil
	}
	before, live := keptAlts(f), reachable(f)
	prod, ref := f.Copy(), f
	gotV, wantV := productionConstrain(prod, prec), ref.ConstrainReference(prec)
	o.accepted = wantV
	if gotV != wantV {
		o.diff = fmt.Sprintf("Constrain says %t, ConstrainReference %t", gotV, wantV)
		return o, nil
	}
	got, want := keptAlts(prod), keptAlts(ref)
	for n := range want {
		if !slices.Equal(got[n], want[n]) {
			o.diff = fmt.Sprintf("node %d %+v: Constrain keeps alternatives %v, ConstrainReference %v", n, ref.Nodes[n], got[n], want[n])
			return o, nil
		}
		o.pruned = o.pruned || live[n] && len(want[n]) < len(before[n])
	}
	return o, nil
}

// compareProduction compares production's forest of src under scope before resolve (forest.CandidateForest: the
// judged chart of the lattice narrowed under scope, then Build, with no Constrain) with ConstrainReference's judgement
// of the no-precedence forest r recognizes, after LibraryOperators under scope: the same alternatives kept on every
// node reachable from the root; where superset is set production may keep more (forest.ForestSuperset) and the
// outcome's extra counts them. Where the judged chart refuses src it compares verdicts alone (d247's rule): the
// reference must refuse too, by its own verdict or because r's chart or LibraryOperators does.
func compareProduction(tab *grammar.Tables, r *recognize.Recognizer, prec *prectab.Precedence, src []byte, scope forest.Scope, superset bool) (precedenceOutcome, error) {
	var o precedenceOutcome
	s, _ := lex.Lex(src, tab.Tokens)
	l := lex.Linear(s)
	c, err := recognize.Recognize(r, l)
	if err != nil {
		return o, err
	}
	ref := forest.Build(tab, c, l)
	if o.recognized = ref != nil; o.recognized {
		if o.prelibRefused = forest.LibraryOperators(tab, ref, s, src, scope) >= 0; !o.prelibRefused {
			before, live := keptAlts(ref), reachable(ref)
			if o.accepted = ref.ConstrainReference(prec); o.accepted {
				for n, want := range keptAlts(ref) {
					o.pruned = o.pruned || live[n] && len(want) < len(before[n])
				}
			}
		}
	}
	cand, _ := forest.CandidateForest(tab, src, scope)
	switch {
	case cand == nil:
		o.verdictOnly = true
		if o.accepted {
			o.diff = "the judged chart refuses it, ConstrainReference accepts it"
		}
	case !o.accepted:
		o.diff = "production accepts it, the reference refuses it"
	case superset:
		o.diff, o.extra = forest.ForestSuperset(cand, ref)
	default:
		o.diff = forest.ForestDiff(cand, ref)
	}
	return o, nil
}

// productionConstrain is the judgement comparePrecedence compares with the reference;
// TestPrecedenceHarnessesDoNotAlias swaps it for one that over-prunes.
var productionConstrain = (*forest.Forest).Constrain

// reachable is which of f's nodes its root reaches: both judgements drop every alternative of an unreachable node,
// so pruning counts only reachable ones.
func reachable(f *forest.Forest) []bool {
	seen := make([]bool, len(f.Nodes))
	work := []int32{f.Root}
	for len(work) > 0 {
		n := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[n] {
			continue
		}
		seen[n] = true
		for a := f.Nodes[n].Alt; a != 0; a = f.Alts[a].Next {
			for _, c := range []int32{f.Alts[a].Left, f.Alts[a].Right} {
				if c != 0 {
					work = append(work, c)
				}
			}
		}
	}
	return seen
}

// keptAlts is every node's alternatives, in order.
func keptAlts(f *forest.Forest) [][]int32 {
	out := make([][]int32, len(f.Nodes))
	for n, node := range f.Nodes {
		for a := node.Alt; a != 0; a = f.Alts[a].Next {
			out[n] = append(out[n], a)
		}
	}
	return out
}

// TestPrecedenceCorpusMatchesReference: on every file of the ratchet's in-tree corpora, perl-refused ones included,
// production's forest (compareProduction: the judged chart then Build, with no Constrain) and ConstrainReference's
// judgement of the no-precedence forest after LibraryOperators under the pipeline's own scope (chartInputs's, C39)
// reach the same verdict, and production keeps every alternative the reference keeps on every reachable node, in a
// superset check (the 2026-11-28 ruling): extras are counted and logged, never failed on. A file the judged chart refuses is
// compared by verdict alone and counted in a logged verdict-only line; one LibraryOperators refuses is counted.
// Every corpus must contribute a compared file, so a missing or empty one fails rather than passing on nothing.
func TestPrecedenceCorpusMatchesReference(t *testing.T) {
	t.Chdir("../../../..")
	files, srcs, err := corpus()
	if err != nil {
		t.Fatal(err)
	}
	tab := committedTables(t)
	prec, err := prectab.ParsePrecedence(tab)
	if err != nil {
		t.Fatal(err)
	}
	perl, err := labelVerdicts(filepath.Join(testdata, "labels"))
	if err != nil {
		t.Fatal(err)
	}
	scope := chartInputs(tab, srcs, nil, perl, realDirs).Scope
	r := recognize.NewNoPrecedence(tab, recognize.Options{})
	type counts struct{ compared, prelib, precedence, pruned, perlRefused, extraFiles, extras int }
	stats := map[string]*counts{}
	verdictOnly := 0
	for _, file := range files {
		st := stats[file.Corpus]
		if st == nil {
			st = &counts{}
			stats[file.Corpus] = st
		}
		o, err := compareProduction(tab, r, prec, srcs[file.Path], scope(file.Path), supersetMode)
		if err != nil {
			t.Fatalf("%s: %v", file.Path, err)
		}
		if o.diff != "" {
			t.Errorf("%s: %s", file.Path, o.diff)
		}
		if o.extra > 0 {
			st.extraFiles++
			st.extras += o.extra
		}
		if o.verdictOnly {
			verdictOnly++
		}
		switch {
		case !o.recognized:
			continue
		case o.prelibRefused:
			st.prelib++
			continue
		}
		st.compared++
		if !o.accepted {
			st.precedence++
		}
		if o.pruned {
			st.pruned++
		}
		if v := perl(file.Path); v != nil && v.Refused {
			st.perlRefused++
		}
	}
	for _, name := range slices.Sorted(maps.Keys(stats)) {
		st := stats[name]
		t.Logf("corpus=%s compared=%d prelib-refused=%d precedence-refused=%d pruned=%d perl-refused-compared=%d extra-files=%d extras=%d",
			name, st.compared, st.prelib, st.precedence, st.pruned, st.perlRefused, st.extraFiles, st.extras)
		if st.compared == 0 {
			t.Errorf("corpus %s contributed no compared file", name)
		}
	}
	t.Logf("%s verdict only: %d", t.Name(), verdictOnly)
}

// TestComparePrecedenceUsesScope: comparePrecedence judges the forest LibraryOperators leaves under the scope it is
// given, so a file whose plugin operator only its own scope declares is compared under that scope and refused before
// the constraint under an empty one.
func TestComparePrecedenceUsesScope(t *testing.T) {
	tab := committedTables(t)
	prec, err := prectab.ParsePrecedence(tab)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(parse.OverlayDeclarations(os.DirFS(filepath.Join("..", "..", "testdata", "libops"))))
	src := []byte("use My::Ops; 1 plus 2 + 3;\n")
	root := parse.ParseWithLoader(src, func(string) ([]byte, bool) { return nil, false })
	r := recognize.NewNoPrecedence(tab, recognize.Options{})
	for _, c := range []struct {
		scope  forest.Scope
		prelib bool
	}{{forest.Scope{Imports: parse.Imports(root), LibraryOperators: parse.LibraryOperators(root)}, false}, {forest.Scope{}, true}} {
		o, err := comparePrecedence(tab, r, prec, src, c.scope)
		if err != nil || !o.recognized || o.prelibRefused != c.prelib || o.diff != "" {
			t.Errorf("scope %+v: %+v, %v; want recognized, refused before the constraint %t, no diff", c.scope, o, err, c.prelib)
		}
	}
}

// TestPrecedenceHarnessesDoNotAlias: comparePrecedence reports a production judgement that drops one alternative
// more than Constrain, which it could not if production judged the forest the reference judges.
func TestPrecedenceHarnessesDoNotAlias(t *testing.T) {
	tab := committedTables(t)
	prec, err := prectab.ParsePrecedence(tab)
	if err != nil {
		t.Fatal(err)
	}
	old := productionConstrain
	t.Cleanup(func() { productionConstrain = old })
	productionConstrain = func(f *forest.Forest, p *prectab.Precedence) bool {
		ok := f.Constrain(p)
		f.Nodes[f.Root].Alt = f.Alts[f.Nodes[f.Root].Alt].Next
		return ok
	}
	o, err := comparePrecedence(tab, recognize.NewNoPrecedence(tab, recognize.Options{}), prec, []byte("my $x = 1 + 2 * 3;\n"), forest.Scope{})
	if err != nil || !o.recognized || o.prelibRefused {
		t.Fatalf("%+v, %v; want a compared file", o, err)
	}
	if o.diff == "" {
		t.Error("comparePrecedence reports no difference for a judgement that over-prunes the root")
	}
}

// TestPrecedenceSupersetReportsMissing: compareProduction in superset mode reports a file whose candidate drops an
// alternative the reference keeps; where the candidate adds one instead it reports nothing and counts the extra, and
// strict mode reports it.
func TestPrecedenceSupersetReportsMissing(t *testing.T) {
	tab := committedTables(t)
	prec, err := prectab.ParsePrecedence(tab)
	if err != nil {
		t.Fatal(err)
	}
	r := recognize.NewNoPrecedence(tab, recognize.Options{})
	src := []byte(ambiguousSrc)
	swapCandidate(t, func(s []byte) *forest.Forest { return withoutAlt(t, tab, s) })
	if o, err := compareProduction(tab, r, prec, []byte(droppedSrc), forest.Scope{}, supersetMode); err != nil || o.diff == "" || o.extra != 0 {
		t.Errorf("a dropped alternative: %+v, %v; want a difference and no extra", o, err)
	}
	swapCandidate(t, func(src []byte) *forest.Forest { return unconstrainedForest(t, tab, src) })
	if o, err := compareProduction(tab, r, prec, src, forest.Scope{}, supersetMode); err != nil || o.diff != "" || o.extra == 0 {
		t.Errorf("an added alternative: %+v, %v; want no difference and extras counted", o, err)
	}
	if o, err := compareProduction(tab, r, prec, src, forest.Scope{}, false); err != nil || o.diff == "" {
		t.Errorf("strict mode: %+v, %v; want the extra alternative reported", o, err)
	}
}
