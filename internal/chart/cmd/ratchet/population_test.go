// ABOUTME: Tests the population: membership, lexer-list exclusion, missing labels and corpora.
// ABOUTME: Also lex-overhead-aggregate's file set, over stubbed verdicts and a fake clock.

package main

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/lexer"
)

func paths(fs []File) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Path)
	}
	return out
}

func TestPerlPopulation(t *testing.T) {
	m := map[string]vfile{
		"yes.pl":      {perl: accept()},
		"no.pl":       {chart: true, perl: refuse("grammar")},
		"listed.pl":   {perl: accept()},
		"alsolist.pl": {perl: accept()},
	}
	pop, err := perlPopulation(vfiles(m), vinputs(m, "listed.pl", "alsolist.pl"))
	if err != nil || !slices.Equal(paths(pop), []string{"yes.pl"}) {
		t.Errorf("population %v, %v; want only yes.pl", paths(pop), err)
	}

	m["nolabel.pl"] = vfile{}
	if _, err := perlPopulation(vfiles(m), vinputs(m)); err == nil || !strings.Contains(err.Error(), "nolabel.pl") {
		t.Errorf("an unlabelled file: err = %v, want one naming nolabel.pl", err)
	}

	// An absent corpus directory is an error naming it, never a smaller corpus.
	t.Chdir("../../../..")
	t.Setenv("T1_CORPUS", "/nonexistent/t1")
	if _, _, err := corpus(); err == nil || !strings.Contains(err.Error(), filepath.FromSlash("/nonexistent/t1")) {
		t.Errorf("an absent T1 corpus: err = %v, want one naming %s", err, filepath.FromSlash("/nonexistent/t1"))
	}
}

// TestLexOverheadFileSet: lex-overhead-aggregate times exactly the aggregate of the
// population. The fake chart and reference sides record every path they run.
func TestLexOverheadFileSet(t *testing.T) {
	var now time.Duration
	std5k, listed := filepath.Join("d", "std5k.pl"), "listed.pl"
	// outside.pl is huge, so a threshold taken over all files (not the
	// population) would keep heavy.pl and mid.pl, which exceed 10% of the population.
	cost := map[string]time.Duration{"a.pl": 10, "b.pl": 10, "heavy.pl": 1000, "mid.pl": 150, std5k: 10, "edit5k.pl": 10, "outside.pl": 10000, listed: 10}
	seen := map[string]bool{}
	side := func(factor time.Duration) Side {
		return func() Runner { return func(p string) { seen[p] = true; now += cost[p] * factor / 10 } }
	}
	p := Protocol{Chart: side(11), Ref: side(10), Now: func() time.Duration { return now }, GC: func() {}, Stderr: &strings.Builder{}}
	m := map[string]vfile{
		"a.pl": {perl: accept()}, "b.pl": {perl: accept()}, "heavy.pl": {perl: accept()}, "mid.pl": {perl: accept()},
		std5k: {perl: accept()}, "edit5k.pl": {perl: accept()},
		"outside.pl": {perl: refuse("grammar")}, // not in the population
		listed:       {perl: accept()},          // lexer-listed: not in the population
	}
	kept, err := aggregateFiles(p, vfiles(m), vinputs(m, listed))
	if err != nil {
		t.Fatal(err)
	}
	clear(seen) // the 10% rule timed the whole population
	got := p.Ratio("lex-overhead-aggregate", kept, false)
	if math.Abs(got-1.1) > 1e-9 {
		t.Errorf("lex-overhead-aggregate %v, want 1.1", got)
	}
	var timed []string
	for f := range seen {
		timed = append(timed, f)
	}
	slices.Sort(timed)
	if want := []string{"a.pl", "b.pl"}; !slices.Equal(timed, want) {
		t.Errorf("lex-overhead-aggregate times %v, want %v (outside, listed, std5k, edit5k, the >10%% files left out)", timed, want)
	}
}

// TestRealInputsExcludeTheLexerLists: the real verdict inputs carry both
// lexer lists and perl's labels.
func TestRealInputsExcludeTheLexerLists(t *testing.T) {
	dir := t.TempDir()
	known, defects := filepath.Join(dir, "known"), filepath.Join(dir, "defects")
	for f, text := range map[string]string{known: "a.pl 1 01a18fa6-aaaa\n", defects: "b.pl 2 01a18fa6-bbbb\n"} {
		if err := os.WriteFile(f, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	oldK, oldD := knownFile, defectsFile
	knownFile, defectsFile = known, defects
	defer func() { knownFile, defectsFile = oldK, oldD }()
	t.Chdir("../../../..")
	in, err := realInputs(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !in.Excluded["a.pl"] || !in.Excluded["b.pl"] {
		t.Errorf("the real inputs exclude %v, want a.pl and b.pl from the two lists", in.Excluded)
	}
	if in.Perl("internal/chart/testdata/guacamole/parses/Statements-Block-001.pl") == nil {
		t.Error("the real inputs hold no perl label for a Guacamole file")
	}
}

// measureLex takes the aggregate, and every lex-overhead key, over the lexer alone: the first thing it times is the
// population under its protocol's Ref, so a panic there stands in for the rest of the run.
func TestMeasureLexTimesTheLexer(t *testing.T) {
	old := measureProtocol
	defer func() { measureProtocol = old }()
	var ref Side
	measureProtocol = func(chart, r Side) Protocol {
		ref = r
		p := old(chart, func() Runner { return func(string) { panic("stop") } })
		return p
	}
	in := verdictInputs{Perl: func(string) *perlVerdict { return accept() }}
	srcs := map[string][]byte{"a.pl": []byte("1;")}
	func() {
		defer func() {
			if recover() != "stop" {
				t.Error("measureLex did not time the population under its protocol's Ref")
			}
		}()
		measureLex(committedTables(t), []File{{"a.pl", "x"}}, in, srcs, map[string]string{})
	}()
	oldMap := lexMap
	defer func() { lexMap = oldMap }()
	lexMap = func([]byte, []lexer.Token, *grammar.TokenTable, ...lex.Hint) (*lex.Stream, int) {
		t.Error("measureLex's Ref maps tokens; want the lexer alone")
		return nil, 0
	}
	ref()("a.pl")
}
