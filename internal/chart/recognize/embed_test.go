// ABOUTME: Tests what New derives, embedded at build: it equals a fresh build's derivation, byte for byte, in make test.
// ABOUTME: And the recognizer loaded from it recognizes as the fresh one does.

package recognize

import (
	"bytes"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/prectab"
)

// embeddedFile is the embedded file name, or the test fails.
func embeddedFile(t testing.TB, name string) []byte {
	t.Helper()
	data, err := grammar.Embedded(name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// TestEmbeddedDerivationMatchBuild: the embedded derivation loads as what New derives over a fresh Generate of the
// committed grammar: the grammar-only tables, perly.y's precedence and the judgement read from it. A recognizer over
// the embedded tables with it loaded writes the fresh one's bytes, as this process writes both (gob numbers a type in
// the order a process first writes it), and recognizes as the fresh one does. It is not skipped under -short, so make
// test holds it to the build (M1a §4.3, A7).
func TestEmbeddedDerivationMatchBuild(t *testing.T) {
	fresh := committedTables(t)
	r := New(fresh, Options{})
	want, err := EncodeJudged(r)
	if err != nil {
		t.Fatal(err)
	}
	got := embeddedFile(t, grammar.EmbeddedJudgedFile)
	tab, err := loadPerly(embeddedFile(t, grammar.EmbeddedTablesFile), got)
	if err != nil {
		t.Fatal(err)
	}
	p, err := DecodeJudged(tab, grammar.EmbeddedJudgedFile, got)
	if err == nil {
		t.Fatalf("a second load beside the same tables is not refused, precedence %p", p)
	}
	loaded, err := NewJudged(tab, grammar.Derived(tab, noExplicit).j.p, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if again, err := EncodeJudged(loaded); err != nil || !bytes.Equal(again, want) {
		t.Fatalf("the embedded %s differs from a fresh build's (%v): run make chart-tables and commit what it writes", grammar.EmbeddedJudgedFile, err)
	}
	for _, src := range []string{"my $x = 1 + 2 * 3 ** -4;", "$a <=> $b <=> $c;", "print 1 .. 2 .. 3;", "-(1 + 2);",
		"foo $x, sub { $_[0] } or die;", "if (1) { $x = $y ? 1 : 2 } else { @a = map { $_ } @b }"} {
		sf, _ := lex.Lex([]byte(src), fresh.Tokens)
		sl, _ := lex.Lex([]byte(src), tab.Tokens)
		if a, b := outcome(t, r, lex.Linear(sf)), outcome(t, loaded, lex.Linear(sl)); a != b {
			t.Errorf("%q: the loaded recognizer's chart differs from the fresh one's:\n%s\n%s", src, b, a)
		}
	}
}

// TestStartupComputesNothingFromGrammar: the chart's entry point, what Embedded runs once per process, gives tables a
// judged recognizer recognizes over, judging as New does, and runs neither grammar.Generate, BuildTables nor
// buildGrammar, nor the derivation New would make of the precedence and judgement (prectab.NewPrecedence,
// newJudgement), counted through their test hooks (M1a §4.3, "Start-up loads data and computes nothing from the grammar").
func TestStartupComputesNothingFromGrammar(t *testing.T) {
	counts := func() [5]int64 {
		return [5]int64{grammar.GenerateCalls(), grammar.BuildTablesCalls(), BuildGrammarCalls(), prectab.NewPrecedenceCalls(), JudgementCalls()}
	}
	before := counts()
	tab, err := loadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	r := New(tab, Options{})
	if r.Err() != nil || !r.Judges() || !r.JudgesAsNew(tab) {
		t.Fatalf("the recognizer over the embedded tables does not judge as New: %v", r.Err())
	}
	if p, err := prectab.ParsePrecedence(tab); err != nil || p != r.prec {
		t.Errorf("forest's precedence over the embedded tables is not the recognizer's: %v", err)
	}
	if c := perlyChart(t, r, "print 1 + 2 * 3;"); !c.Accepted() {
		t.Error("the recognizer over the embedded tables refuses `print 1 + 2 * 3;`")
	}
	if after := counts(); after != before {
		t.Errorf("start-up computed from the grammar: Generate, BuildTables, buildGrammar, NewPrecedence and newJudgement called %v times",
			[5]int64{after[0] - before[0], after[1] - before[1], after[2] - before[2], after[3] - before[3], after[4] - before[4]})
	}
}

// TestEmbeddedLoadRejectsCorruptData: perly's embedded tables or derivation empty, truncated or with one byte changed
// fails the load with an error naming the file as truncated or corrupt, and nothing is computed in its place: no
// Generate, buildGrammar, NewPrecedence or newJudgement call (M1a §4.3; amendment §2.2, "Recovery").
func TestEmbeddedLoadRejectsCorruptData(t *testing.T) {
	tables, judged := embeddedFile(t, grammar.EmbeddedTablesFile), embeddedFile(t, grammar.EmbeddedJudgedFile)
	flip := func(b []byte) []byte { c := bytes.Clone(b); c[len(c)/2] ^= 1; return c }
	counts := func() [4]int64 {
		return [4]int64{grammar.GenerateCalls(), buildGrammarCalls.Load(), prectab.NewPrecedenceCalls(), judgementCalls.Load()}
	}
	before := counts()
	for _, c := range []struct {
		name           string
		tables, judged []byte
	}{
		{grammar.EmbeddedTablesFile, nil, judged},
		{grammar.EmbeddedTablesFile, tables[:len(tables)/2], judged},
		{grammar.EmbeddedTablesFile, flip(tables), judged},
		{grammar.EmbeddedJudgedFile, tables, nil},
		{grammar.EmbeddedJudgedFile, tables, judged[:len(judged)-1]},
		{grammar.EmbeddedJudgedFile, tables, flip(judged)},
	} {
		tab, err := loadPerly(c.tables, c.judged)
		if err == nil || tab != nil {
			t.Errorf("a bad %s loaded", c.name)
			continue
		}
		if !strings.Contains(err.Error(), c.name) || !strings.Contains(err.Error(), "truncated or corrupt") {
			t.Errorf("a bad %s fails without naming it as truncated or corrupt: %v", c.name, err)
		}
	}
	if after := counts(); after != before {
		t.Errorf("a failed load computed from the grammar: %v calls before, %v after", before, after)
	}
	if tab, err := loadPerly(tables, judged); err != nil || tab == nil {
		t.Errorf("the embedded files themselves do not load: %v", err)
	}
}

// loadBudget bounds perly's embedded load (M1a §4.3's cost criterion; perigrin, 2026-12-09, "40 ms for perly, .tpm
// reported (Recommended)"): G7's 100 ms less the median chalk module's 26 ms closure parse, halved.
const loadBudget = 40 * time.Millisecond

// TestEmbeddedLoadWithinBudget: loading perly's embedded tables and derivation, what Embedded runs once per process,
// takes at most loadBudget. The fastest of five loads is held to it, so a busy runner does not fail the test (perigrin,
// 2026-12-26); each comes after a collection, so earlier garbage is not charged to it. The first load's time, the one a
// process pays, is logged. The .tpm set's load is measured and reported, not bounded here.
func TestEmbeddedLoadWithinBudget(t *testing.T) {
	var loads [5]time.Duration
	for i := range loads {
		runtime.GC()
		start := time.Now()
		if _, err := loadEmbedded(); err != nil {
			t.Fatal(err)
		}
		loads[i] = time.Since(start)
	}
	took := slices.Min(loads[:])
	t.Logf("perly's embedded load took %v at first, %v at its fastest of %d", loads[0], took, len(loads))
	if took <= loadBudget {
		return
	}
	if budgetEnforced(runtime.GOOS, os.Getenv("CI")) {
		t.Errorf("perly's embedded load took %v, over its %v budget", took, loadBudget)
		return
	}
	t.Logf("the bound is not enforced on CI Windows (perigrin, 2026-12-15, \"Skip the bound on CI Windows\"): %v is over %v", took, loadBudget)
}

// budgetEnforced: whether loadBudget fails the test. Only CI's Windows runner, where load times are noisy (perigrin,
// 2026-12-15, "Skip the bound on CI Windows"), logs the time without enforcing it; a developer's Windows machine and
// CI's Linux and macOS runners enforce it. ci is the CI environment variable GitHub Actions sets to "true".
func budgetEnforced(goos, ci string) bool {
	return !(goos == "windows" && ci == "true")
}

// TestBudgetEnforcedOffOnlyOnCIWindows: the bound is off on CI's Windows runner and nowhere else.
func TestBudgetEnforcedOffOnlyOnCIWindows(t *testing.T) {
	for _, c := range []struct {
		goos, ci string
		want     bool
	}{
		{"windows", "true", false},
		{"windows", "", true},
		{"linux", "true", true},
		{"darwin", "true", true},
		{"linux", "", true},
	} {
		if got := budgetEnforced(c.goos, c.ci); got != c.want {
			t.Errorf("budgetEnforced(%q, %q) = %v, want %v", c.goos, c.ci, got, c.want)
		}
	}
}
