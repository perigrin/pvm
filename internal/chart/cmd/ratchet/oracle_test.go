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
	"tamarou.com/pvm/internal/declarations"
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
// the chart's loader searching roots as -I.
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
		path: func(k string) string { return filepath.Join(oracleSamples, k) }, inc: load.INC{Include: roots}}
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
	return oracleSubject{name: name, facts: func(path string, _ []byte, _ load.INC) parseoracle.SubjectFacts {
		return by[filepath.Base(path)]
	}}
}

func totals(e, w, x, n int) parseoracle.Totals {
	var t parseoracle.Totals
	t[parseoracle.BucketExact], t[parseoracle.BucketWider], t[parseoracle.BucketWrong], t[parseoracle.BucketNoAnswer] = e, w, x, n
	return t
}

// TestOracleGrading: per site, the chart grades an EXACT site, one a call's \ prototype slot takes EXACT, and a
// collapsed statement's site every reading holds EXACT, as is the one after it; a deliberately wrong fake subject grades WRONG, its site listed on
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
	got, err := gradeOracle([]oracleCorpus{c}, []oracleSubject{chartSubject(committedTables(t)), agree, wrong}, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []struct {
		subject string
		want    parseoracle.Totals
	}{
		{"chart", totals(4, 0, 0, 0)}, // a collapsed statement hedges only the sites its readings disagree on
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
	got, err := gradeOracle([]oracleCorpus{sampleCorpus(t, nil, "smartmatch.pl")}, []oracleSubject{chartSubject(committedTables(t))}, &bytes.Buffer{})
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
	got, err := gradeOracle([]oracleCorpus{sampleCorpus(t, nil, "protoslots.pl")}, []oracleSubject{chartSubject(committedTables(t))}, &bytes.Buffer{})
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
	subjects := []oracleSubject{chartSubject(committedTables(t))}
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

// TestOracleGradingResolvesImports: import.pl's r(@a) takes @a by reference only under R's \@ prototype, from
// lib/R.pm; the chart grades it EXACT with lib searched, and not without, so its scope is the loader's.
func TestOracleGradingResolvesImports(t *testing.T) {
	subjects := []oracleSubject{chartSubject(committedTables(t))}
	for _, c := range []struct {
		roots []string
		exact int
	}{{[]string{filepath.Join(oracleSamples, "lib")}, 1}, {nil, 0}} {
		got, err := gradeOracle([]oracleCorpus{sampleCorpus(t, c.roots, "import.pl")}, subjects, &bytes.Buffer{})
		if err != nil {
			t.Fatal(err)
		}
		if g := got.Sites["chart"]["sample"]; g[parseoracle.BucketExact] != c.exact {
			t.Errorf("roots %v: chart %v, want %d exact", c.roots, g, c.exact)
		}
	}
}

// oracleFloor is the exact sites per corpus below which the chart is worse than the recursive-descent parser it
// replaced, which graded these when it was deleted (2026-12-27).
var oracleFloor = map[string]int{"in-tree": 809, "T1": 2139, "perl.git": 5397}

// TestOracleWrongZero is spec §9.4's oracle result over every oracle-graded corpus with committed facts: the chart
// grades no site WRONG, and its exact sites are at or above oracleFloor's, each WRONG site listed on failure.
func TestOracleWrongZero(t *testing.T) {
	got, stderr := corpusGrading(t)
	for _, c := range mustCorpora(t) {
		t.Run(c.name, func(t *testing.T) {
			if fi, err := os.Stat(perl5Root()); c.name == "perl.git" && (err != nil || !fi.IsDir()) {
				t.Skipf("no perl5 tree at %s; set PERL5_CORPUS", perl5Root())
			}
			sites := got.Sites["chart"][c.name]
			t.Logf("chart %v (exact, wider, wrong, no-answer)", sites)
			if n := sites[parseoracle.BucketWrong]; n != 0 {
				t.Errorf("the chart grades %d sites WRONG", n)
			}
			if n := sites[parseoracle.BucketExact]; n < oracleFloor[c.name] {
				t.Errorf("chart exact %d below %d", n, oracleFloor[c.name])
			}
		})
	}
	if t.Failed() {
		for _, l := range strings.Split(stderr, "\n") {
			if strings.HasPrefix(l, "oracle-grade: chart WRONG ") {
				t.Log(l)
			}
		}
	}
}

var corpusGraded struct {
	once   sync.Once
	g      oracleGrading
	stderr string
	err    error
}

// corpusGrading is gradeOracle over oracleCorpora with the chart, from the repository root, taken once for
// every test that reads it, and its stderr.
func corpusGrading(t *testing.T) (oracleGrading, string) {
	t.Helper()
	tab := committedTables(t)
	t.Chdir("../../../..")
	corpusGraded.once.Do(func() {
		var stderr bytes.Buffer
		corpusGraded.g, corpusGraded.err = gradeOracle(mustCorpora(t), []oracleSubject{chartSubject(tab)}, &stderr)
		corpusGraded.stderr = stderr.String()
	})
	if corpusGraded.err != nil {
		t.Fatal(corpusGraded.err)
	}
	g := corpusGraded.g
	n := 0
	for _, c := range mustCorpora(t) {
		n += g.Sites["chart"][c.name][parseoracle.BucketExact]
	}
	if n == 0 {
		t.Fatal("the chart grades no site EXACT over the corpora; the grading did not run")
	}
	return g, corpusGraded.stderr
}

// TestRefusedModulesListed: refused-modules.txt is exactly the modules the loader refuses over the three oracle
// corpora, each with its reason.
func TestRefusedModulesListed(t *testing.T) {
	g, _ := corpusGrading(t)
	listed, err := readRefusedModules(filepath.Join(testdata, "m1a", "refused-modules.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for r := range g.Refused {
		if !listed[r] {
			t.Errorf("refused and not listed: %q", r)
		}
	}
	for r := range listed {
		if !g.Refused[r] {
			t.Errorf("listed and not refused in this run: %q", r)
		}
	}
}

// TestRefusedUnlistedCounts: the loader refuses Lib::Class, a library naming CORE.tpm's class BITAND; the
// chart subject records it, and refused-unlisted is 1 with it unlisted and 0 with it listed.
func TestRefusedUnlistedCounts(t *testing.T) {
	t.Cleanup(declarations.OverlayDeclarations(fstest.MapFS{
		"declarations/Lib/Class.tpm": {Data: []byte("package Lib::Class;\nsub ⊕ :infix(BITAND) (Num $x, Num $y) Num;\n")}}))
	own := chartSubject(committedTables(t))
	own.facts("class.pl", []byte("use Lib::Class;\n"), load.INC{})
	g := oracleGrading{Refused: own.refused}
	if len(g.Refused) != 1 {
		t.Fatalf("refused %v, want Lib::Class alone", g.Refused)
	}
	var stderr bytes.Buffer
	if n := refusedUnlisted(g, nil, &stderr); n != 1 || !strings.Contains(stderr.String(), "oracle-grade: refused-unlisted Lib::Class ") {
		t.Errorf("refused-unlisted %d, want 1, named:\n%s", n, stderr.String())
	}
	if n := refusedUnlisted(g, g.Refused, &bytes.Buffer{}); n != 0 {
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
	subject := chartSubject(tab)
	facts := subject.facts(path, src, load.INC{Include: dirs})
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
	got := chartInputs(tab, map[string][]byte{path: src}, nil, nil, func(string) load.INC { return load.INC{Include: dirs} }).Scope(path)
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
// chartScope's from the loader (K10), positional: mine applies from the end of its use.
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
	t.Cleanup(declarations.OverlayDeclarations(fstest.MapFS{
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
	t.Cleanup(declarations.OverlayDeclarations(os.DirFS(filepath.Join("..", "..", "testdata", "libops"))))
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
	subject := oracleSubject{name: "dirs", facts: func(path string, _ []byte, inc load.INC) parseoracle.SubjectFacts {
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
			if want := realDirs(rec.Key); !reflect.DeepEqual(got, want) {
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
	if inc := realDirs(filepath.Join(testdata, "guacamole", "x.pl")); !slices.Contains(inc.PERL5LIB, stubs) {
		t.Errorf("an in-tree file's verdicts do not search %s", stubs)
	}
}
