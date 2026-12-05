// ABOUTME: The forest-equality differential over the ratchet's in-tree corpora: the candidate's forest against V1's, file by file.
// ABOUTME: Each file is compared under its own scope; the perl.git differential behind the precedencereference tag shares compareForests.

package main

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/parse"
)

// supersetMode is the mode of the differentials the 2026-11-28 ruling converted: the candidate may hold more than the
// reference, and the extras are counted. The reduce side passes false, strict.
const supersetMode = true

// minCorpusFiles is the floor under the in-tree corpus's size, so a truncated T1 cannot pass as the whole.
const minCorpusFiles = 1800

// forestDiffer is where the candidate's forest of src under scope differs from V1's; "" for nowhere. Both sides
// judge the same scope, which is the file's own. Where superset is set the candidate may hold more than V1
// (forest.ForestSuperset) and extra counts what it holds beyond; otherwise any difference counts (forest.ForestDiff).
func forestDiffer(tab *grammar.Tables, src []byte, scope forest.Scope, superset bool) (diff string, extra int) {
	cand, _ := forest.CandidateForest(tab, src, scope)
	v1, _ := forest.V1Forest(tab, src, scope)
	if superset {
		return forest.ForestSuperset(cand, v1)
	}
	return forest.ForestDiff(cand, v1), 0
}

// compareForests compares each file's candidate forest with V1's under scope(file), in superset mode where superset
// is set, counting a file only once it has been compared. It returns that count, each difference named by file, and
// the extras of each file that has any.
func compareForests(tab *grammar.Tables, files []File, srcs map[string][]byte, scope func(string) forest.Scope, superset bool) (int, []string, map[string]int) {
	var diffs []string
	extras := map[string]int{}
	compared := 0
	for _, f := range files {
		d, x := forestDiffer(tab, srcs[f.Path], scope(f.Path), superset)
		compared++
		if d != "" {
			diffs = append(diffs, f.Path+": "+d)
		}
		if x > 0 {
			extras[f.Path] = x
		}
	}
	return compared, diffs, extras
}

// maxListedExtras is how many files with extras reportForests names; more are counted only.
const maxListedExtras = 10

// reportForests logs the comparison's size and its extras, and fails on every difference, and on any file left
// uncompared. Extras are a cost, never a failure.
func reportForests(t *testing.T, label string, total, compared int, diffs []string, extras map[string]int) {
	t.Helper()
	t.Logf("%s: compared %d of %d files", label, compared, total)
	sum := 0
	for _, x := range extras {
		sum += x
	}
	t.Logf("%s: %d files carry extra alternatives, %d extras in all", label, len(extras), sum)
	if len(extras) <= maxListedExtras {
		for _, f := range slices.Sorted(maps.Keys(extras)) {
			t.Logf("%s: extras in %s: %d", label, f, extras[f])
		}
	}
	if compared == 0 || compared != total {
		t.Errorf("%s: compared %d of %d files; want every one, and some", label, compared, total)
	}
	for _, d := range diffs {
		t.Errorf("%s: %s", label, d)
	}
}

// fileScope is the scope each file of srcs is judged under in the pipeline (chartInputs's, C39).
func fileScope(t *testing.T, tab *grammar.Tables, srcs map[string][]byte) func(string) forest.Scope {
	t.Helper()
	perl, err := labelVerdicts(filepath.Join(testdata, "labels"))
	if err != nil {
		t.Fatal(err)
	}
	return chartInputs(tab, srcs, nil, perl, realDirs).Scope
}

// TestForestEqualityCorpus: on every file of the ratchet's in-tree corpora, perl-refused and unrecognized ones
// included, the candidate's forest holds V1's under the file's own scope (a superset check, the 2026-11-28 ruling:
// extras are logged, a missing alternative or a differing verdict fails). A missing or empty corpus fails in
// corpus(), and one that compares fewer than minCorpusFiles files fails here.
func TestForestEqualityCorpus(t *testing.T) {
	t.Chdir("../../../..")
	files, srcs, err := corpus()
	if err != nil {
		t.Fatal(err)
	}
	tab := committedTables(t)
	compared, diffs, extras := compareForests(tab, files, srcs, fileScope(t, tab, srcs), supersetMode)
	reportForests(t, "in-tree corpus", len(files), compared, diffs, extras)
	if compared < minCorpusFiles {
		t.Errorf("compared %d files, want more than %d", compared, minCorpusFiles)
	}
}

// TestForestEqualityCandidateNeverConstrains: counted by Constrain's own hook, the corpus differential's candidate
// (forest.CandidateForest, under each file's own scope) enters Constrain no time over every file of the ratchet's
// in-tree corpora, and accepts some.
func TestForestEqualityCandidateNeverConstrains(t *testing.T) {
	t.Chdir("../../../..")
	files, srcs, err := corpus()
	if err != nil {
		t.Fatal(err)
	}
	tab := committedTables(t)
	scope := fileScope(t, tab, srcs)
	accepted, n0 := 0, forest.ConstrainEntries()
	for _, f := range files {
		if cand, _ := forest.CandidateForest(tab, srcs[f.Path], scope(f.Path)); cand != nil {
			accepted++
		}
	}
	entries := forest.ConstrainEntries() - n0
	t.Logf("in-tree corpus: %d files, %d accepted, Constrain entered %d times", len(files), accepted, entries)
	if accepted == 0 || entries != 0 {
		t.Errorf("the candidate accepted %d files and entered Constrain %d times; want some accepted, and no entry", accepted, entries)
	}
}

// TestForestEqualityCorpusReduceSide: the reduce side's forest, the judged recognizer then Build then Constrain
// (forest.ReduceSideForest), equals V1's, strict, on every file of the ratchet's in-tree corpora under the file's own scope,
// through compareForests, the loop TestForestEqualityCorpus runs.
func TestForestEqualityCorpusReduceSide(t *testing.T) {
	t.Chdir("../../../..")
	files, srcs, err := corpus()
	if err != nil {
		t.Fatal(err)
	}
	tab := committedTables(t)
	cand0 := forest.CandidateForest
	t.Cleanup(func() { forest.CandidateForest = cand0 })
	forest.CandidateForest = forest.ReduceSideForest
	compared, diffs, extras := compareForests(tab, files, srcs, fileScope(t, tab, srcs), false)
	reportForests(t, "in-tree corpus, reduce side", len(files), compared, diffs, extras)
	if compared < minCorpusFiles {
		t.Errorf("compared %d files, want more than %d", compared, minCorpusFiles)
	}
}

// TestForestEqualityCorpusJudgedRecognizer: the judged recognizer's forest with no Constrain, the lattice narrowed
// under the file's own scope as production narrows it, then Build (forest.JudgedForest), holds V1's on every file of
// the ratchet's in-tree corpora, through compareForests, the loop TestForestEqualityCorpus runs, in superset mode.
func TestForestEqualityCorpusJudgedRecognizer(t *testing.T) {
	t.Chdir("../../../..")
	files, srcs, err := corpus()
	if err != nil {
		t.Fatal(err)
	}
	tab := committedTables(t)
	cand0 := forest.CandidateForest
	t.Cleanup(func() { forest.CandidateForest = cand0 })
	forest.CandidateForest = forest.JudgedForest
	compared, diffs, extras := compareForests(tab, files, srcs, fileScope(t, tab, srcs), supersetMode)
	reportForests(t, "in-tree corpus, judged recognizer", len(files), compared, diffs, extras)
	if compared < minCorpusFiles {
		t.Errorf("compared %d files, want more than %d", compared, minCorpusFiles)
	}
}

// TestForestEqualityCorpusUsesFileScope: a file whose plugin operator only its own scope declares has a V1 forest
// under that scope and a refusal under an empty one. The file goes through compareForests, the loop the corpus
// differentials share, with a scope func keyed by its path, and is compared equal; with the candidate swapped for
// one that judges an empty scope it is reported, so compareForests hands the file's scope to both sides and may not
// substitute another. (fileScope's own derivation is TestForestEqualityFileScopeIsThePipelines's.)
func TestForestEqualityCorpusUsesFileScope(t *testing.T) {
	tab := committedTables(t)
	t.Cleanup(parse.OverlayDeclarations(os.DirFS(filepath.Join("..", "..", "testdata", "libops"))))
	const path = "scope/plus.pl"
	src := []byte("use My::Ops; 1 plus 2 + 3;\n")
	root := parse.ParseWithLoader(src, func(string) ([]byte, bool) { return nil, false })
	own := forest.Scope{Imports: parse.Imports(root), LibraryOperators: parse.LibraryOperators(root)}
	scope := func(p string) forest.Scope {
		if p != path {
			t.Errorf("scope asked for %q, want %q", p, path)
		}
		return own
	}
	srcs, files := map[string][]byte{path: src}, []File{{path, "x"}}
	if v1, _ := forest.V1Forest(tab, src, own); v1 == nil {
		t.Fatal("V1 refuses the file under its own scope")
	}
	if v1, _ := forest.V1Forest(tab, src, forest.Scope{}); v1 != nil {
		t.Fatal("V1 accepts the file under an empty scope, so the scope proves nothing")
	}
	if n, diffs, _ := compareForests(tab, files, srcs, scope, false); n != 1 || len(diffs) != 0 {
		t.Errorf("under the file's own scope: compared %d, diffs %v; want 1, none", n, diffs)
	}
	cand0 := forest.CandidateForest
	t.Cleanup(func() { forest.CandidateForest = cand0 })
	forest.CandidateForest = func(tab *grammar.Tables, src []byte, _ forest.Scope) (*forest.Forest, forest.Refusal) {
		return cand0(tab, src, forest.Scope{})
	}
	if _, diffs, _ := compareForests(tab, files, srcs, scope, false); len(diffs) != 1 {
		t.Errorf("a candidate judging an empty scope: diffs %v; want the file reported", diffs)
	}
}

// TestForestEqualityFileScopeIsThePipelines: fileScope is the scope the pipeline judges each file under
// (chartInputs's), shared with TestPrecedencePerlGitMatchesReference: a file's imports, as parse.Imports reads them
// with the ratchet's own search directories. An empty scope for a file that imports is not that scope.
// shortcut: chartInputs's scope carries Imports only, which resolve reads after the stage the differential compares,
// so no file's forest differs with it removed; upgrade when the differential's forests are taken after resolve, or
// chartInputs's scope carries LibraryOperators.
func TestForestEqualityFileScopeIsThePipelines(t *testing.T) {
	t.Chdir("../../../..")
	tab := committedTables(t)
	const path = "scope/carp.pl"
	src := []byte("use Carp; croak 1, 2;\n")
	got := fileScope(t, tab, map[string][]byte{path: src})(path)
	want := parse.Imports(parse.ParseWithLoader(src, parse.DirLoader(realDirs(path)...)))
	if _, ok := want["croak"]; !ok {
		t.Fatalf("parse.Imports reads no croak for %q: %v", src, want)
	}
	if !reflect.DeepEqual(got.Imports, want) {
		t.Errorf("fileScope's imports %v, want parse.Imports' %v", got.Imports, want)
	}
}

// TestForestEqualityCorpusReportsDifference: compareForests reports each file on which the candidate differs, and
// counts every file it compared, so a candidate that refuses what V1 accepts fails the corpus differential.
func TestForestEqualityCorpusReportsDifference(t *testing.T) {
	tab := committedTables(t)
	srcs := map[string][]byte{"a.pl": []byte("1;\n"), "b.pl": []byte("$x = 1 + 2 * 3;\n")}
	files := []File{{"a.pl", "x"}, {"b.pl", "x"}}
	none := func(string) forest.Scope { return forest.Scope{} }
	if n, diffs, _ := compareForests(tab, files, srcs, none, false); n != 2 || len(diffs) != 0 {
		t.Fatalf("equal candidate: compared %d, diffs %v; want 2, none", n, diffs)
	}
	cand0 := forest.CandidateForest
	t.Cleanup(func() { forest.CandidateForest = cand0 })
	forest.CandidateForest = func(*grammar.Tables, []byte, forest.Scope) (*forest.Forest, forest.Refusal) {
		return nil, forest.Refusal{Reason: "refuses everything"}
	}
	if n, diffs, _ := compareForests(tab, files, srcs, none, false); n != 2 || len(diffs) != 2 {
		t.Errorf("refusing candidate: compared %d, diffs %v; want 2 compared and 2 reported", n, diffs)
	}
}

// swapCandidate makes forest.CandidateForest build each file's forest by build(src), restored when t ends.
func swapCandidate(t *testing.T, build func(src []byte) *forest.Forest) {
	t.Helper()
	cand0 := forest.CandidateForest
	t.Cleanup(func() { forest.CandidateForest = cand0 })
	forest.CandidateForest = func(_ *grammar.Tables, src []byte, _ forest.Scope) (*forest.Forest, forest.Refusal) {
		if f := build(src); f != nil {
			return f, forest.Refusal{}
		}
		return nil, forest.Refusal{Reason: "refused by the test's candidate"}
	}
}

// withoutAlt is V1's forest of src with one alternative unlinked from a node that keeps another, chosen so every V1
// node stays reachable: a candidate that drops a reading V1 keeps and nothing else, which only the alternatives check
// of forest.ForestSuperset can see. It is chosen with the strict comparator, not the code under test.
func withoutAlt(t *testing.T, tab *grammar.Tables, src []byte) *forest.Forest {
	t.Helper()
	v1, _ := forest.V1Forest(tab, src, forest.Scope{})
	if v1 == nil {
		t.Fatalf("V1 refuses %q", src)
	}
	for n := range v1.Nodes {
		if v1.Nodes[n].Alt == 0 || v1.Alts[v1.Nodes[n].Alt].Next == 0 {
			continue
		}
		for a, prev := v1.Nodes[n].Alt, int32(0); a != 0; prev, a = a, v1.Alts[a].Next {
			g := v1.Copy()
			if prev == 0 {
				g.Nodes[n].Alt = g.Alts[a].Next
			} else {
				g.Alts[prev].Next = g.Alts[a].Next
			}
			if d := forest.ForestDiff(g, v1); d != "" && !strings.Contains(d, "only") {
				return g
			}
		}
	}
	t.Fatalf("no alternative of V1's forest of %q can be dropped alone", src)
	return nil
}

// unconstrainedForest is src's no-precedence forest with no Constrain: it holds V1's readings and the ones Constrain
// drops, so it is a candidate with extras.
func unconstrainedForest(t *testing.T, tab *grammar.Tables, src []byte) *forest.Forest {
	t.Helper()
	s, _ := lex.Lex(src, tab.Tokens)
	l := lex.Linear(s)
	c, err := recognize.Recognize(recognize.NewNoPrecedence(tab, recognize.Options{}), l)
	if err != nil {
		t.Fatal(err)
	}
	return forest.Build(tab, c, l)
}

const (
	plainSrc     = "1;\n"
	droppedSrc   = "foo bar baz;\n"    // V1 keeps an ambiguity here
	ambiguousSrc = "$x = 1 + 2 * 3;\n" // the unconstrained forest holds readings V1 drops
)

func supersetFixture() (map[string][]byte, []File, func(string) forest.Scope) {
	return map[string][]byte{"a.pl": []byte(plainSrc), "b.pl": []byte(droppedSrc), "c.pl": []byte(ambiguousSrc)},
		[]File{{"a.pl", "x"}, {"b.pl", "x"}, {"c.pl", "x"}},
		func(string) forest.Scope { return forest.Scope{} }
}

// v1Candidate is V1's own forest: a candidate with nothing missing and nothing extra.
func v1Candidate(tab *grammar.Tables, src []byte) *forest.Forest {
	v1, _ := forest.V1Forest(tab, src, forest.Scope{})
	return v1
}

// TestForestSupersetCorpusReportsMissing: compareForests in superset mode reports the one file whose candidate drops
// an alternative V1 keeps, and, for a candidate that adds alternatives instead, reports nothing and counts the extras,
// which strict mode reports.
func TestForestSupersetCorpusReportsMissing(t *testing.T) {
	tab := committedTables(t)
	srcs, files, none := supersetFixture()
	swapCandidate(t, func(src []byte) *forest.Forest {
		if string(src) == droppedSrc {
			return withoutAlt(t, tab, src)
		}
		return v1Candidate(tab, src)
	})
	n, diffs, extras := compareForests(tab, files, srcs, none, supersetMode)
	if n != 3 || len(diffs) != 1 || !strings.HasPrefix(diffs[0], "b.pl: ") || len(extras) != 0 {
		t.Errorf("a dropped alternative: compared %d, diffs %v, extras %v; want 3, b.pl reported, no extras", n, diffs, extras)
	}
	swapCandidate(t, func(src []byte) *forest.Forest { return unconstrainedForest(t, tab, src) })
	n, diffs, extras = compareForests(tab, files, srcs, none, supersetMode)
	if n != 3 || len(diffs) != 0 || extras["c.pl"] == 0 {
		t.Errorf("an added alternative: compared %d, diffs %v, extras %v; want 3, none, c.pl's counted", n, diffs, extras)
	}
	if _, strict, _ := compareForests(tab, files, srcs, none, false); len(strict) == 0 {
		t.Error("strict mode reports no difference for a candidate holding extra alternatives")
	}
}

// TestForestSupersetCorpusExtraDoesNotMaskMissing: one file's candidate adds an alternative and another's drops one;
// superset mode reports the second file only, and counts the first's extra.
func TestForestSupersetCorpusExtraDoesNotMaskMissing(t *testing.T) {
	tab := committedTables(t)
	srcs, files, none := supersetFixture()
	swapCandidate(t, func(src []byte) *forest.Forest {
		switch string(src) {
		case ambiguousSrc:
			return unconstrainedForest(t, tab, src)
		case droppedSrc:
			return withoutAlt(t, tab, src)
		}
		return v1Candidate(tab, src)
	})
	_, diffs, extras := compareForests(tab, files, srcs, none, supersetMode)
	if len(diffs) != 1 || !strings.HasPrefix(diffs[0], "b.pl: ") || extras["c.pl"] == 0 || len(extras) != 1 {
		t.Errorf("diffs %v, extras %v; want b.pl reported alone, c.pl's extras counted", diffs, extras)
	}
}

// TestForestSupersetCorpusReportsVerdictDifference: a candidate that refuses files V1 accepts is reported in superset mode.
func TestForestSupersetCorpusReportsVerdictDifference(t *testing.T) {
	tab := committedTables(t)
	srcs, files, none := supersetFixture()
	swapCandidate(t, func([]byte) *forest.Forest { return nil })
	if n, diffs, _ := compareForests(tab, files, srcs, none, supersetMode); n != 3 || len(diffs) != 3 {
		t.Errorf("refusing candidate: compared %d, diffs %v; want 3 compared and 3 reported", n, diffs)
	}
}

// TestForestEqualityCorpusReduceSideStaysStrict: compareForests in the mode TestForestEqualityCorpusReduceSide passes
// (strict) reports a file whose candidate only adds an alternative.
func TestForestEqualityCorpusReduceSideStaysStrict(t *testing.T) {
	tab := committedTables(t)
	srcs, files, none := supersetFixture()
	swapCandidate(t, func(src []byte) *forest.Forest {
		if string(src) == ambiguousSrc {
			return unconstrainedForest(t, tab, src)
		}
		return v1Candidate(tab, src)
	})
	if _, diffs, _ := compareForests(tab, files, srcs, none, false); len(diffs) != 1 || !strings.HasPrefix(diffs[0], "c.pl: ") {
		t.Errorf("strict mode: diffs %v; want c.pl reported for its extra alternative alone", diffs)
	}
}
