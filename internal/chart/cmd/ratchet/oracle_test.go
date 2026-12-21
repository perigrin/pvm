// ABOUTME: Tests the oracle grading measure (oracle.go) on committed samples whose perl facts each row states.
// ABOUTME: Every sample's facts are the pinned perl's (testdata/oracle; PERL5LIB=testdata/oracle/lib for import.pl).

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"tamarou.com/pvm/internal/chart"
	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/parse"
	"tamarou.com/pvm/internal/parseoracle"
)

var oracleSamples = filepath.Join("testdata", "oracle")

// samplePerl is the pinned perl's facts for each sample, as oracle-facts.sh records them.
var samplePerl = map[string]parseoracle.Facts{
	"exact.pl":      {OK: true, Walked: true, OpCount: 8, Sites: map[parseoracle.Marker][]int{"srefgen": {2}}},
	"wider.pl":      {OK: true, Walked: true, OpCount: 10, Sites: map[parseoracle.Marker][]int{"srefgen": {3}}, Prototypes: map[string]string{"f": `\@`}},
	"collapsed.pl":  {OK: true, Walked: true, OpCount: 51, Sites: map[parseoracle.Marker][]int{"srefgen": {5, 7}}},
	"import.pl":     {OK: true, Walked: true, OpCount: 10, Sites: map[parseoracle.Marker][]int{"srefgen": {3}}, Prototypes: map[string]string{"r": `\@`}},
	"smartmatch.pl": {OK: true, Walked: true, OpCount: 65, Sites: map[parseoracle.Marker][]int{"srefgen": {3, 4, 5, 5, 6, 8, 9}}},
	"protoslots.pl": {OK: true, Walked: true, OpCount: 72, Sites: map[parseoracle.Marker][]int{"srefgen": {3, 4, 5, 5, 6, 7, 8, 8, 9, 10}},
		Prototypes: map[string]string{"ar": `\@`, "hr": `\%`, "br": `\[@%]`, "pl": "+", "st": "*", "two": `\@\@`, "cb": `&\@`}},
}

// sampleCorpus writes a facts file holding the named samples' records and returns it as a corpus over testdata/oracle,
// searching roots: recursive descent after each file's directory, and the chart's loader as -I.
func sampleCorpus(t *testing.T, roots []string, names ...string) oracleCorpus {
	t.Helper()
	var lines []string
	for _, n := range names {
		l, err := chart.FormatOracleRecord(chart.OracleRecord{Key: n, Facts: samplePerl[n]})
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, l)
	}
	return oracleCorpus{name: "sample", facts: writeFacts(t, strings.Join(lines, "\n")+"\n"),
		path: func(k string) string { return filepath.Join(oracleSamples, k) }, roots: roots, inc: load.INC{Include: roots}}
}

// mustCorpora are oracleCorpora, failing t on an error.
func mustCorpora(t *testing.T) []oracleCorpus {
	t.Helper()
	corpora, err := oracleCorpora()
	if err != nil {
		t.Fatal(err)
	}
	return corpora
}

func writeFacts(t *testing.T, text string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "facts.txt")
	if err := os.WriteFile(p, []byte("# perl: the pinned perl\n"+text), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// fakeSubject answers every file with the facts its row gives, by sample name.
func fakeSubject(name string, by map[string]parseoracle.SubjectFacts) oracleSubject {
	return oracleSubject{name: name, facts: func(path string, _ []byte, _ *parse.Node, _ load.INC) parseoracle.SubjectFacts {
		return by[filepath.Base(path)]
	}}
}

func totals(e, w, x, n int) parseoracle.Totals {
	var t parseoracle.Totals
	t[parseoracle.BucketExact], t[parseoracle.BucketWider], t[parseoracle.BucketWrong], t[parseoracle.BucketNoAnswer] = e, w, x, n
	return t
}

// TestOracleGrading: per site, the chart grades an EXACT site, one a call's \ prototype slot takes EXACT, and a
// collapsed statement's site every reading holds EXACT, as is the one after it; recursive descent is graded the same
// way; a deliberately wrong fake subject grades WRONG, its site listed on
// stderr, and a fake agreeing with perl everywhere grades no WRONG.
func TestOracleGrading(t *testing.T) {
	c := sampleCorpus(t, nil, "exact.pl", "wider.pl", "collapsed.pl")
	ref := func(line int) parseoracle.SubjectCallSite {
		return parseoracle.SubjectCallSite{Kind: parseoracle.SiteKindReference, Line: line, EndLine: line, TookReference: true}
	}
	agree := fakeSubject("agree", map[string]parseoracle.SubjectFacts{
		"exact.pl":     {OK: true, CallSites: []parseoracle.SubjectCallSite{ref(2)}},
		"wider.pl":     {OK: true, CallSites: []parseoracle.SubjectCallSite{ref(3)}},
		"collapsed.pl": {OK: true, CallSites: []parseoracle.SubjectCallSite{ref(5), ref(7)}},
	})
	// a call on line 2 that took no reference: a committed answer to the reference question, and perl took one
	wrong := fakeSubject("wrong", map[string]parseoracle.SubjectFacts{
		"exact.pl":     {OK: true, CallSites: []parseoracle.SubjectCallSite{{Name: "f", Line: 2, EndLine: 2}}},
		"wider.pl":     {OK: true, CallSites: []parseoracle.SubjectCallSite{ref(3)}},
		"collapsed.pl": {OK: true, CallSites: []parseoracle.SubjectCallSite{ref(5), ref(7)}},
	})
	var stderr bytes.Buffer
	got, err := gradeOracle([]oracleCorpus{c}, append(defaultSubjects(committedTables(t)), agree, wrong), &stderr)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []struct {
		subject string
		want    parseoracle.Totals
	}{
		{"chart", totals(4, 0, 0, 0)}, // a collapsed statement hedges only the sites its readings disagree on
		{"rd", totals(4, 0, 0, 0)},    // it fits f's \@ slot, and nothing collapses for it
		{"agree", totals(4, 0, 0, 0)},
		{"wrong", totals(3, 0, 1, 0)},
	} {
		if g := got.Sites[w.subject]["sample"]; g != w.want {
			t.Errorf("%s: %v (exact, wider, wrong, no-answer by Bucket), want %v", w.subject, g, w.want)
		}
	}
	if line := "oracle-grade: wrong WRONG " + filepath.Join(oracleSamples, "exact.pl") + ":2 srefgen\n"; !strings.Contains(stderr.String(), line) {
		t.Errorf("stderr does not list the WRONG site %q:\n%s", line, stderr.String())
	}
	if strings.Contains(stderr.String(), "oracle-grade: chart WRONG") {
		t.Errorf("stderr lists a chart WRONG site:\n%s", stderr.String())
	}
}

// TestOracleGradingSmartmatch: perl takes a reference to an array or hash operand of ~~ and to one that is given's
// or when's condition (op.c's ref_array_or_hash), not to a slice or an anonymous array; the chart grades every
// such site EXACT (perl.git op/smartmatch.t:168-171 and op/switch.t:1101 were WRONG).
func TestOracleGradingSmartmatch(t *testing.T) {
	got, err := gradeOracle([]oracleCorpus{sampleCorpus(t, nil, "smartmatch.pl")}, defaultSubjects(committedTables(t)), &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if g := got.Sites["chart"]["sample"]; g != totals(7, 0, 0, 0) {
		t.Errorf("chart: %v (exact, wider, wrong, no-answer by Bucket), want all 7 exact", g)
	}
}

// TestOracleGradingPrototypeSlots: perl takes a reference to the argument at each \ slot of a declared sub's
// prototype, \[...] included, to an array or hash at a + slot and to a glob at a * slot (op.c's
// ck_entersub_args_proto), and to none where & bypasses it; the chart grades all ten such sites EXACT.
func TestOracleGradingPrototypeSlots(t *testing.T) {
	got, err := gradeOracle([]oracleCorpus{sampleCorpus(t, nil, "protoslots.pl")}, defaultSubjects(committedTables(t)), &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if g := got.Sites["chart"]["sample"]; g != totals(10, 0, 0, 0) {
		t.Errorf("chart: %v (exact, wider, wrong, no-answer by Bucket), want all 10 exact", g)
	}
}

// TestOracleGradingWithoutFactsFails: no committed facts is an error, never WRONG 0; a malformed record is an
// error; a record whose file cannot be read is named on stderr and counted, its sites no-answer.
func TestOracleGradingWithoutFactsFails(t *testing.T) {
	subjects := defaultSubjects(committedTables(t))
	if _, err := gradeOracle(nil, subjects, &bytes.Buffer{}); err == nil {
		t.Error("grading no corpus: no error")
	}
	empty := oracleCorpus{name: "empty", facts: writeFacts(t, ""), path: func(k string) string { return k }}
	if _, err := gradeOracle([]oracleCorpus{empty}, subjects, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "no committed facts") {
		t.Errorf("grading a facts file with no record: %v, want an error naming no committed facts", err)
	}
	bad := oracleCorpus{name: "bad", facts: writeFacts(t, "exact.pl\tfacts\t{\"ok\":tru\n"), path: empty.path}
	if _, err := gradeOracle([]oracleCorpus{bad}, subjects, &bytes.Buffer{}); err == nil {
		t.Error("grading a malformed record: no error")
	}

	c := sampleCorpus(t, nil, "exact.pl")
	gone, err := chart.FormatOracleRecord(chart.OracleRecord{Key: "gone.pl", Facts: samplePerl["collapsed.pl"]})
	if err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(c.facts)
	if err != nil {
		t.Fatal(err)
	}
	c.facts = writeFacts(t, string(text)+gone+"\n")
	var stderr bytes.Buffer
	got, err := gradeOracle([]oracleCorpus{c}, subjects, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	if got.Unreadable != 1 || !strings.Contains(stderr.String(), "gone.pl") {
		t.Errorf("unreadable %d, want 1, named on stderr:\n%s", got.Unreadable, stderr.String())
	}
	if g := got.Sites["chart"]["sample"]; g != totals(1, 0, 0, 2) {
		t.Errorf("chart: %v, want exact.pl's site exact and gone.pl's two no-answer", g)
	}
}

// TestOracleGradingNoAnswerIsNotExact: a subject that reports no call sites, or none of the marker's kind, has not
// answered: perl's sites grade no-answer, never EXACT.
func TestOracleGradingNoAnswerIsNotExact(t *testing.T) {
	c := sampleCorpus(t, nil, "exact.pl", "collapsed.pl")
	silent := fakeSubject("silent", map[string]parseoracle.SubjectFacts{"exact.pl": {OK: true}, "collapsed.pl": {OK: true}})
	hashOnly := []parseoracle.SubjectCallSite{{Kind: parseoracle.SiteKindHash, Line: 2, EndLine: 2}}
	other := fakeSubject("other", map[string]parseoracle.SubjectFacts{
		"exact.pl": {OK: true, CallSites: hashOnly}, "collapsed.pl": {OK: true, CallSites: hashOnly}})
	got, err := gradeOracle([]oracleCorpus{c}, []oracleSubject{silent, other}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"silent", "other"} {
		if g := got.Sites[s]["sample"]; g != totals(0, 0, 0, 3) {
			t.Errorf("%s: %v, want every site no-answer", s, g)
		}
	}
}

// TestOracleGradingRDResolvesImports: import.pl's r(@a) takes @a by reference only under R's \@ prototype, from
// lib/R.pm; recursive descent grades it EXACT with lib searched, and not without.
func TestOracleGradingRDResolvesImports(t *testing.T) {
	subjects := defaultSubjects(committedTables(t))
	for _, c := range []struct {
		roots []string
		exact int
	}{{[]string{filepath.Join(oracleSamples, "lib")}, 1}, {nil, 0}} {
		got, err := gradeOracle([]oracleCorpus{sampleCorpus(t, c.roots, "import.pl")}, subjects, &bytes.Buffer{})
		if err != nil {
			t.Fatal(err)
		}
		if g := got.Sites["rd"]["sample"]; g[parseoracle.BucketExact] != c.exact {
			t.Errorf("roots %v: recursive descent %v, want %d exact", c.roots, g, c.exact)
		}
	}
}

// TestOracleWrongZero is spec §9.4's oracle result over every oracle-graded corpus with committed facts: the chart
// grades no site WRONG, and its exact sites are at or above recursive descent's, each WRONG site listed on failure.
func TestOracleWrongZero(t *testing.T) {
	got, stderr := corpusGrading(t)
	for _, c := range mustCorpora(t) {
		chartSites, rd := got.Sites["chart"][c.name], got.Sites["rd"][c.name]
		t.Logf("%s: chart %v, chart-rdscope %v, rd %v (exact, wider, wrong, no-answer)", c.name, chartSites, got.Sites["chart-rdscope"][c.name], rd)
		for _, s := range []string{"chart", "chart-rdscope"} {
			if n := got.Sites[s][c.name][parseoracle.BucketWrong]; n != 0 {
				t.Errorf("%s: %s grades %d sites WRONG", c.name, s, n)
			}
		}
		if chartSites[parseoracle.BucketExact] < rd[parseoracle.BucketExact] {
			t.Errorf("%s: chart exact %d below recursive descent's %d", c.name, chartSites[parseoracle.BucketExact], rd[parseoracle.BucketExact])
		}
	}
	if t.Failed() {
		for _, l := range strings.Split(stderr, "\n") {
			if strings.HasPrefix(l, "oracle-grade: chart WRONG ") || strings.HasPrefix(l, "oracle-grade: chart-rdscope WRONG ") {
				t.Log(l)
			}
		}
	}
}

// TestRDScopeLibraryOperatorStart: rdScope, the conversion the chart-rdscope subject parses under, starts a library operator
// where BEGIN imports it, after the use's ;, so the operator is not in scope inside its own use or before it. Each
// verdict is TestLibraryOperatorsAsPerl's for testdata/libops' My::Ops. RD's tree ends `use My::Ops (1 plus 2);`'s
// statement early on error recovery, so a Pos read from it starts the operator inside the use.
func TestRDScopeLibraryOperatorStart(t *testing.T) {
	tab := committedTables(t)
	t.Cleanup(parse.OverlayDeclarations(os.DirFS(filepath.Join("..", "..", "testdata", "libops"))))
	for src, accepted := range map[string]bool{
		"use My::Ops (1 plus 2);": false,
		"1 plus 2; use My::Ops;":  false,
		"use My::Ops; 1 plus 2;":  true,
	} {
		b := []byte(src)
		root := parse.ParseWithLoader(b, func(string) ([]byte, bool) { return nil, false })
		if f, ref := forest.Parse(tab, b, rdScope(tab, b, root)); (f != nil) != accepted {
			t.Errorf("%q: accepted %v (%+v), want %v", src, f != nil, ref, accepted)
		}
	}
}

// TestOracleGradesBothScopesPerSite: in one run the chart is graded under RD's scope and under the loader's. A site
// EXACT under RD's scope and not under its own is one bar-lost site, printed with its cause, the loader's reading of
// the file (import.pl's R not found); re-based, it is not counted. The real chart subject grades import.pl's
// r(@a) EXACT only with lib/R.pm found, so its scope is the loader's.
func TestOracleGradesBothScopesPerSite(t *testing.T) {
	for _, c := range []struct {
		roots []string
		exact int
	}{{[]string{filepath.Join(oracleSamples, "lib")}, 1}, {nil, 0}} {
		got, err := gradeOracle([]oracleCorpus{sampleCorpus(t, c.roots, "import.pl")}, defaultSubjects(committedTables(t)), &bytes.Buffer{})
		if err != nil {
			t.Fatal(err)
		}
		if g := got.Sites["chart"]["sample"]; g[parseoracle.BucketExact] != c.exact {
			t.Errorf("roots %v: chart %v, want %d exact", c.roots, g, c.exact)
		}
	}

	ref := func(line int) parseoracle.SubjectCallSite {
		return parseoracle.SubjectCallSite{Kind: parseoracle.SiteKindReference, Line: line, EndLine: line, TookReference: true}
	}
	corpora := []oracleCorpus{sampleCorpus(t, nil, "import.pl")}
	subjects := []oracleSubject{
		fakeSubject("chart-rdscope", map[string]parseoracle.SubjectFacts{"import.pl": {OK: true, CallSites: []parseoracle.SubjectCallSite{ref(3)}}}),
		fakeSubject("chart", map[string]parseoracle.SubjectFacts{"import.pl": {OK: true, CallSites: []parseoracle.SubjectCallSite{{Name: "r", Line: 3, EndLine: 3}}}}),
	}
	got, err := gradeOracle(corpora, subjects, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	if lost, _ := reportBar(got, corpora, barLists{}, &stderr); lost != 1 {
		t.Errorf("bar-lost %d, want 1:\n%s", lost, stderr.String())
	}
	if want := "oracle-grade: bar-lost import.pl:3:srefgen chart-rdscope exact chart wrong cause unread R"; !strings.Contains(stderr.String(), want) {
		t.Errorf("stderr does not name the lost site and its cause %q:\n%s", want, stderr.String())
	}
	if lost, _ := reportBar(got, corpora, barLists{Rebased: []rebasedEntry{{Site: "import.pl:3:srefgen", Bucket: "exact", Cause: "run-time require at line 1"}}}, &bytes.Buffer{}); lost != 0 {
		t.Errorf("bar-lost %d with the site re-based, want 0", lost)
	}
}

// TestOracleBarLostNotNetted: bar-lost is per site, never a difference of totals: where RD's scope grades collapsed.pl's
// line 5 EXACT and its own scope line 7, both total one EXACT site, and one site is lost.
func TestOracleBarLostNotNetted(t *testing.T) {
	ref := func(line int) parseoracle.SubjectCallSite {
		return parseoracle.SubjectCallSite{Kind: parseoracle.SiteKindReference, Line: line, EndLine: line, TookReference: true}
	}
	corpora := []oracleCorpus{sampleCorpus(t, nil, "collapsed.pl")}
	subjects := []oracleSubject{
		fakeSubject("chart-rdscope", map[string]parseoracle.SubjectFacts{"collapsed.pl": {OK: true, CallSites: []parseoracle.SubjectCallSite{ref(5)}}}),
		fakeSubject("chart", map[string]parseoracle.SubjectFacts{"collapsed.pl": {OK: true, CallSites: []parseoracle.SubjectCallSite{ref(7)}}}),
	}
	got, err := gradeOracle(corpora, subjects, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if a, b := got.Sites["chart-rdscope"]["sample"][parseoracle.BucketExact], got.Sites["chart"]["sample"][parseoracle.BucketExact]; a != b {
		t.Fatalf("the fixture grades %d and %d EXACT; want equal totals, or netting is not tested", a, b)
	}
	var stderr bytes.Buffer
	if lost, _ := reportBar(got, corpora, barLists{}, &stderr); lost != 1 || !strings.Contains(stderr.String(), "bar-lost collapsed.pl:5:srefgen ") {
		t.Errorf("bar-lost %d, want 1, line 5 named:\n%s", lost, stderr.String())
	}
}

var corpusGraded struct {
	once   sync.Once
	g      oracleGrading
	stderr string
	err    error
}

// corpusGrading is gradeOracle over oracleCorpora with defaultSubjects, from the repository root, taken once for
// every test that reads it, and its stderr.
func corpusGrading(t *testing.T) (oracleGrading, string) {
	t.Helper()
	tab := committedTables(t)
	t.Chdir("../../../..")
	corpusGraded.once.Do(func() {
		var stderr bytes.Buffer
		corpusGraded.g, corpusGraded.err = gradeOracle(mustCorpora(t), defaultSubjects(tab), &stderr)
		corpusGraded.stderr = stderr.String()
	})
	if corpusGraded.err != nil {
		t.Fatal(corpusGraded.err)
	}
	g := corpusGraded.g
	for _, s := range []string{"chart", "chart-rdscope"} {
		n := 0
		for _, c := range mustCorpora(t) {
			n += g.Sites[s][c.name][parseoracle.BucketExact]
		}
		if n == 0 {
			t.Fatalf("%s grades no site EXACT over the corpora; the grading did not run", s)
		}
	}
	return g, corpusGraded.stderr
}

// TestRefusedModulesListed: refused-modules.txt is exactly the modules the loader refuses over the three oracle
// corpora, each with its reason.
func TestRefusedModulesListed(t *testing.T) {
	g, _ := corpusGrading(t)
	lists, err := readBarLists(filepath.Join(testdata, "m1a"))
	if err != nil {
		t.Fatal(err)
	}
	for r := range g.Refused {
		if !lists.Refused[r] {
			t.Errorf("refused and not listed: %q", r)
		}
	}
	for r := range lists.Refused {
		if !g.Refused[r] {
			t.Errorf("listed and not refused in this run: %q", r)
		}
	}
}

// TestRebasedSitesListed: every site the bar loses over the three oracle corpora is on exactly one of
// rebased-sites.txt and accepted-lost-sites.txt (lostListed), each with its RD-scope bucket, exact; a re-based one with
// a cause the tree holds, a run-time require at or before it (checkRebased). An accepted site no longer lost fails,
// where its file was graded from the pinned tree. Only an absent perl5 tree (CI's matrix fetches none) leaves perl.git's
// entries unheld; a tree present but not clean or not at the pin fails (perlGit's check), and with the pin held every
// entry and lost site must have been graded, and at least one judged while either list has entries.
func TestRebasedSitesListed(t *testing.T) {
	g, _ := corpusGrading(t)
	lists, err := readBarLists(filepath.Join(testdata, "m1a"))
	if err != nil {
		t.Fatal(err)
	}
	accepted, err := readAcceptedLost(filepath.Join(testdata, "m1a", "accepted-lost-sites.txt"))
	if err != nil {
		t.Fatal(err)
	}
	perlGitHeld := true
	if fi, err := os.Stat(perl5Root()); err != nil || !fi.IsDir() {
		perlGitHeld = false
		t.Logf("no perl5 tree at %s, so perl.git's entries are not held; set PERL5_CORPUS to hold them", perl5Root())
	} else if _, err := perlGit(perl5Root(), map[string][]byte{}); err != nil {
		t.Fatalf("%v: perl.git's entries are held only against the pinned tree", err)
	}
	corpora := mustCorpora(t)
	graded := func(key string) bool {
		name := "in-tree"
		if strings.HasPrefix(key, "T1/") {
			name = "T1"
		} else if strings.HasPrefix(key, "perlgit/") {
			if !perlGitHeld {
				return false
			}
			name = "perl.git"
		}
		i := slices.IndexFunc(corpora, func(c oracleCorpus) bool { return c.name == name })
		_, err := os.Stat(corpora[i].path(key))
		return err == nil
	}
	lost := barLost(g, nil)
	for _, e := range lists.Rebased {
		i := slices.IndexFunc(lost, func(s oracleSite) bool { return s.String() == e.Site })
		if i < 0 {
			continue // lostListed names it
		}
		src, err := os.ReadFile(lost[i].Path)
		if err != nil {
			t.Fatal(err)
		}
		if err := checkRebased(e, src); err != nil {
			t.Error(err)
		}
	}
	for _, e := range lostListed(lost, lists.Rebased, accepted, graded) {
		t.Error(e)
	}
	// Only an absent perl.git may go unjudged: anything else not graded would pass by skipping.
	keys := []string{}
	for _, e := range lists.Rebased {
		keys = append(keys, siteKey(e.Site))
	}
	for _, e := range accepted {
		keys = append(keys, siteKey(e.Site))
	}
	listed := len(keys)
	for _, s := range lost {
		keys = append(keys, s.Key)
	}
	judged := 0
	for _, k := range keys {
		switch {
		case graded(k):
			judged++
		case !strings.HasPrefix(k, "perlgit/") || perlGitHeld:
			t.Errorf("%s was not graded in this run, so its entries and sites were not judged", k)
		}
	}
	if perlGitHeld && listed > 0 && judged == 0 {
		t.Errorf("the lists hold %d entries and none was judged", listed)
	}
}

// TestRebasedSitesRejectsNonRequireCause: a re-based site's cause must be a run-time require the file's forest holds
// at that line, outside every BEGIN block and at or before the site; a require in a BEGIN block, a line holding none,
// a require after the site, or any other cause is refused, and a list line with no bucket is malformed.
func TestRebasedSitesRejectsNonRequireCause(t *testing.T) {
	src := []byte("my @a;\nrequire './t.pl';\nBEGIN { require './u.pl' }\nf(\\@a);\nrequire './v.pl';\nsub g { require './w.pl' }\n")
	for _, c := range []struct {
		e  rebasedEntry
		ok bool
	}{
		{rebasedEntry{"x.pl:4:srefgen", "exact", "run-time require at line 2"}, true},
		{rebasedEntry{"x.pl:6:srefgen", "exact", "run-time require at line 6"}, true},
		{rebasedEntry{"x.pl:4:srefgen", "exact", "run-time require at line 3"}, false},
		{rebasedEntry{"x.pl:4:srefgen", "exact", "run-time require at line 1"}, false},
		{rebasedEntry{"x.pl:4:srefgen", "exact", "run-time require at line 5"}, false},
		{rebasedEntry{"x.pl:4:srefgen", "exact", "unread R at line 1: not found"}, false},
	} {
		if err := checkRebased(c.e, src); (err == nil) != c.ok {
			t.Errorf("%+v: %v, want accepted %v", c.e, err, c.ok)
		}
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "refused-modules.txt"), []byte("# none\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for text, ok := range map[string]bool{"# none\nx.pl:4:srefgen exact run-time require at line 2\n": true, "x.pl:4:srefgen run-time\n": false} {
		if err := os.WriteFile(filepath.Join(dir, "rebased-sites.txt"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := readBarLists(dir); (err == nil) != ok {
			t.Errorf("%q: %v, want read %v", text, err, ok)
		}
	}
}

// TestRefusedUnlistedCounts: the loader refuses Lib::Class, a library naming CORE.tpm's class BITAND; the
// chart subject records it, and refused-unlisted is 1 with it unlisted and 0 with it listed.
func TestRefusedUnlistedCounts(t *testing.T) {
	t.Cleanup(parse.OverlayDeclarations(fstest.MapFS{
		"declarations/Lib/Class.tpm": {Data: []byte("package Lib::Class;\nsub ⊕ :infix(BITAND) (Num $x, Num $y) Num;\n")}}))
	var own oracleSubject
	for _, s := range defaultSubjects(committedTables(t)) {
		if s.name == "chart" {
			own = s
		}
	}
	own.facts("class.pl", []byte("use Lib::Class;\n"), nil, load.INC{})
	g := oracleGrading{Refused: own.refused}
	if len(g.Refused) != 1 {
		t.Fatalf("refused %v, want Lib::Class alone", g.Refused)
	}
	var stderr bytes.Buffer
	if _, n := reportBar(g, nil, barLists{}, &stderr); n != 1 || !strings.Contains(stderr.String(), "oracle-grade: refused-unlisted Lib::Class ") {
		t.Errorf("refused-unlisted %d, want 1, named:\n%s", n, stderr.String())
	}
	if _, n := reportBar(g, nil, barLists{Refused: g.Refused}, &bytes.Buffer{}); n != 0 {
		t.Errorf("refused-unlisted %d with Lib::Class listed, want 0", n)
	}
}

// scopeRead is what one chartScope call gave its caller: the scope and each refused module as "module\treason".
type scopeRead struct {
	scope   forest.Scope
	refused []string
}

// scopeReads are the chartScope calls the oracle's chart subject and chartInputs each make for path, searching dirs,
// with chartScope wrapped to record them; it fails unless each consumer used the scope its call returned: the
// subject's facts are forest.SubjectFacts' under it, and chartInputs' Scope is it.
func scopeReads(t *testing.T, path string, src []byte, dirs []string) (oracle, verdicts scopeRead) {
	t.Helper()
	tab := committedTables(t)
	orig := chartScope
	t.Cleanup(func() { chartScope = orig })
	var calls []scopeRead
	chartScope = func(src []byte, inc load.INC) (forest.Scope, []string) {
		sc, ref := orig(src, inc)
		calls = append(calls, scopeRead{sc, ref})
		return sc, ref
	}
	var subject oracleSubject
	for _, s := range defaultSubjects(tab) {
		if s.name == "chart" {
			subject = s
		}
	}
	facts := subject.facts(path, src, nil, load.INC{Include: dirs})
	if len(calls) != 1 {
		t.Fatalf("the oracle's chart subject called chartScope %d times, want once", len(calls))
	}
	oracle = calls[0]
	if want := forest.SubjectFacts(tab, src, path, oracle.scope); !reflect.DeepEqual(facts, want) {
		t.Errorf("the oracle's chart subject answers %+v, not its scope's %+v", facts, want)
	}
	for _, r := range oracle.refused {
		if !subject.refused[r] {
			t.Errorf("the oracle's chart subject did not record its refusal %q", r)
		}
	}
	calls = nil
	got := chartInputs(tab, map[string][]byte{path: src}, nil, nil, func(string) ([]string, load.INC) { return dirs, load.INC{Include: dirs} }).Scope(path)
	if len(calls) != 1 {
		t.Fatalf("chartInputs called chartScope %d times, want once", len(calls))
	}
	verdicts = calls[0]
	if !reflect.DeepEqual(got, verdicts.scope) {
		t.Errorf("chartInputs' scope %+v, not its chartScope call's %+v", got, verdicts.scope)
	}
	return oracle, verdicts
}

// TestRatchetOneScopeBuilder: for a fixture file, the oracle's chart subject and chartInputs receive the same Scope,
// chartScope's from the loader (K10), positional: mine applies from the end of its use, where RD's file-wide
// conversion puts every import at 0.
func TestRatchetOneScopeBuilder(t *testing.T) {
	dir := t.TempDir()
	src := []byte("use Mine;\nmine 1, 2;\n")
	if err := os.WriteFile(filepath.Join(dir, "Mine.pm"), []byte("package Mine;\nuse Exporter 'import';\nour @EXPORT = qw(mine);\nsub mine :prototype($$) { 1 }\n1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "imports.pl")
	oracle, verdicts := scopeReads(t, path, src, []string{dir})
	if !reflect.DeepEqual(oracle, verdicts) {
		t.Errorf("the oracle's scope %+v, chartInputs' %+v; want one", oracle, verdicts)
	}
	want := forest.Import{Name: "mine", Prototype: "($$)", PrototypeKnown: true, Pos: len("use Mine;"), Package: "main"}
	if !slices.Contains(oracle.scope.Imports, want) || len(oracle.refused) != 0 {
		t.Errorf("the scope %+v, refused %v; want the loader's %+v and no refusal", oracle.scope, oracle.refused, want)
	}
}

// TestRatchetOneScopeBuilderRefusedModule: a module the loader refuses (Lib::Class names CORE.tpm's class BITAND)
// gives the oracle and chartInputs the same scope with the same refusal, not one empty and one full: the file also
// uses Carp, so the scope beside the refusal holds Carp's imports.
func TestRatchetOneScopeBuilderRefusedModule(t *testing.T) {
	t.Cleanup(parse.OverlayDeclarations(fstest.MapFS{
		"declarations/Lib/Class.tpm": {Data: []byte("package Lib::Class;\nsub ⊕ :infix(BITAND) (Num $x, Num $y) Num;\n")}}))
	oracle, verdicts := scopeReads(t, "class.pl", []byte("use Carp;\nuse Lib::Class;\n"), nil)
	if !reflect.DeepEqual(oracle, verdicts) {
		t.Errorf("the oracle's scope %+v, chartInputs' %+v; want one", oracle, verdicts)
	}
	if len(oracle.refused) != 1 || !strings.HasPrefix(oracle.refused[0], "Lib::Class\t") {
		t.Errorf("refused %v, want Lib::Class alone", oracle.refused)
	}
	if !slices.ContainsFunc(oracle.scope.Imports, func(im forest.Import) bool { return im.Name == "croak" }) {
		t.Errorf("the scope %+v holds no croak, so an empty scope on one side would not be seen", oracle.scope)
	}
}

// TestRatchetOneScopeBuilderLibraryOperator: the scope the oracle's chart subject and chartInputs both receive carries
// the loader's library operators (K10: chartInputs' scope once held imports only), each from the end of the use
// statement bringing it in. My::Ops (testdata/libops) brings in plus.
func TestRatchetOneScopeBuilderLibraryOperator(t *testing.T) {
	t.Cleanup(parse.OverlayDeclarations(os.DirFS(filepath.Join("..", "..", "testdata", "libops"))))
	const use = "use My::Ops;"
	oracle, verdicts := scopeReads(t, "ops.pl", []byte(use+" 1 plus 2;\n"), nil)
	if !reflect.DeepEqual(oracle, verdicts) {
		t.Errorf("the oracle's scope %+v, chartInputs' %+v; want one", oracle, verdicts)
	}
	i := slices.IndexFunc(oracle.scope.LibraryOperators, func(op forest.LibraryOperator) bool { return op.Name == "plus" })
	if i < 0 {
		t.Fatalf("the shared scope %+v holds no library operator plus", oracle.scope)
	}
	if pos := oracle.scope.LibraryOperators[i].Pos; pos != len(use) {
		t.Errorf("plus applies from byte %d, want %d, the end of %q", pos, len(use), use)
	}
	// the whole entry, level included, is the loader's own: dropping Level in chartScope leaves name and position right
	// and the operator at the zero level, which parses plus at no binding power (the scope swap's gate 2, G1).
	res := load.Load([]byte(use + " 1 plus 2;\n"))
	j := slices.IndexFunc(res.Operators, func(op load.Operator) bool { return op.Name == "plus" })
	if j < 0 {
		t.Fatalf("the loader brings in no operator plus: %+v", res.Operators)
	}
	want := forest.LibraryOperator{Name: res.Operators[j].Name, Level: res.Operators[j].Level, Pos: res.Operators[j].Pos}
	if reflect.DeepEqual(want.Level, grammar.LibraryLevel{}) {
		t.Fatalf("the loader's plus has the zero level, so a dropped Level would not be seen: %+v", want)
	}
	if got := oracle.scope.LibraryOperators[i]; !reflect.DeepEqual(got, want) {
		t.Errorf("the scope's plus is %+v, the loader's %+v", got, want)
	}
}

// TestVerdictsSearchOraclesDirs: for every record of every oracle corpus, the directories chartInputs searches for a
// key (realDirs) are the ones the oracle's subjects are handed. In-tree files search Guacamole's stubs after their
// own directory in both; the two once derived them apart, so eight Guacamole files got a different scope in the
// verdicts than in the oracle (the scope swap's gate 1, F2).
func TestVerdictsSearchOraclesDirs(t *testing.T) {
	t.Chdir("../../../..")
	seen := map[string]load.INC{}
	subject := oracleSubject{name: "dirs", facts: func(path string, _ []byte, _ *parse.Node, inc load.INC) parseoracle.SubjectFacts {
		seen[path] = inc
		return parseoracle.SubjectFacts{OK: true}
	}}
	corpora := mustCorpora(t)
	if _, err := gradeOracle(corpora, []oracleSubject{subject}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	checked := map[string]int{}
	for _, c := range corpora {
		of, err := chart.ReadOracleFacts(c.facts)
		if err != nil {
			t.Fatal(err)
		}
		for _, rec := range of.Records {
			got, ok := seen[c.path(rec.Key)]
			if !ok {
				continue // an unreadable file is never handed to a subject
			}
			checked[c.name]++
			if _, want := realDirs(rec.Key); !reflect.DeepEqual(got, want) {
				t.Errorf("%s: the oracle searches %v, chartInputs %v", rec.Key, got, want)
			}
		}
	}
	for _, c := range corpora {
		t.Logf("%s: %d records checked", c.name, checked[c.name])
		if fi, err := os.Stat(perl5Root()); c.name == "perl.git" && (err != nil || !fi.IsDir()) {
			t.Logf("perl.git: no perl5 tree at %s, so none of its files was handed to a subject; set PERL5_CORPUS to check it", perl5Root())
			continue
		}
		if checked[c.name] == 0 {
			t.Errorf("%s: no record checked, so a disagreement there would not be seen", c.name)
		}
	}
	stubs := filepath.Join(testdata, "guacamole", "stubs")
	if _, inc := realDirs(filepath.Join(testdata, "guacamole", "x.pl")); !slices.Contains(inc.PERL5LIB, stubs) {
		t.Errorf("an in-tree file's verdicts do not search %s", stubs)
	}
}

// TestLostCauseNamesReadSideGap: a lost site's cause names the read-side loader gap before it, which reaches the
// loader's Unread through load.Result.Parse even where the chart refuses the file, as it refuses this one (perl 5.42.0
// -c accepts it: Scalar::Util loads List::Util).
func TestLostCauseNamesReadSideGap(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "gap.pl")
	if err := os.WriteFile(path, []byte("use Scalar::Util ();\nList::Util::max 1, 2;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := lostCause(oracleSite{Key: "gap.pl", Line: 2, Path: path}, load.INC{Include: []string{dir}, Cwd: dir})
	if !strings.Contains(got, "unread List::Util::max at line 1:") {
		t.Errorf("cause %q does not name the gap List::Util::max at line 1", got)
	}
}

// TestRuntimeRequireLinesReadDecidedPath: the run-time requires are read off the path the loader decided, not the
// plain lex's. On perl 5.42.0 `foo / 2; require Bar; #/;` deparses `'foo' / 2; require Bar;` (foo undeclared, a
// require at line 1) and, after `sub foo;`, `foo(/ 2; require Bar; #/)` (no require); the plain lex reads both foo's /
// as a pattern's.
func TestRuntimeRequireLinesReadDecidedPath(t *testing.T) {
	for src, want := range map[string][]int{
		"foo / 2; require Bar; #/;\n1;\n":          {1},
		"sub foo; foo / 2; require Bar; #/;\n1;\n": nil,
	} {
		if got := runtimeRequireLines(load.Load([]byte(src)), []byte(src)); !slices.Equal(got, want) {
			t.Errorf("%q: run-time requires at lines %v, perl 5.42.0 %v", src, got, want)
		}
	}
	src := []byte("foo / 2; require Bar; #/;\n1;\n")
	if got := runtimeRequireLines(&load.Result{File: load.Build(src)}, src); got != nil {
		t.Errorf("the plain lex's path holds requires at %v: the test cannot tell the decided path from it", got)
	}
}
