// ABOUTME: Tests that perly.go keeps no builtin or operator class or precedence beside CORE.tpm (M1a §5.3, anti-goal 2).
// ABOUTME: And that the grammar keywords win over their CORE.tpm stubs and any and all are derived as BLKLSTOP.

package grammar_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/chart/tpm"
)

// grammarKeywords are the words perigrin ruled the grammar's, whose CORE.tpm stubs stay: "Do, goto,dump,catch,method
// shouldn't be in CORE.tpm they should be in the grammar I think along with the other keywords", then "Have CORE.tpm
// keep the stubs".
var grammarKeywords = []string{"do", "goto", "dump", "catch", "method"}

// coreNames are the subs and operators CORE.tpm declares.
func coreNames(t *testing.T) map[string]bool {
	t.Helper()
	facts, err := tpm.ReadFacts([]byte(coreSource(t)))
	if err != nil {
		t.Fatal(err)
	}
	core := facts.Packages["CORE"]
	names := map[string]bool{}
	for n := range core.Signatures {
		names[n] = true
	}
	for n := range core.Protos {
		names[n] = true
	}
	for _, op := range slices.Concat(core.Operators, core.Relations) {
		names[op.Name] = true
	}
	return names
}

// derivedTerminals are the terminals the generator derives a class for: a builtin's, and each CORE.tpm operator's.
func derivedTerminals(t *testing.T) map[string]bool {
	t.Helper()
	ops, err := grammar.DeriveOperators(levelsOf(t, coreSource(t)))
	if err != nil {
		t.Fatal(err)
	}
	ts := map[string]bool{}
	for _, b := range builtinClassTerminals {
		ts[b] = true
	}
	for _, d := range ops {
		ts[d.Terminal] = true
	}
	return ts
}

// TestNoHandKeptClassBesideCORE: every class perly.go declares on a word's or an operator's text is a grammar
// keyword's or names a name CORE.tpm does not declare, never a builtin or operator class of one CORE.tpm declares.
func TestNoHandKeptClassBesideCORE(t *testing.T) {
	names, derived := coreNames(t), derivedTerminals(t)
	if !names["lc"] || !names["+"] || !derived["UNIOP"] || !derived["ADDOP"] {
		t.Fatal("CORE.tpm's names or the derived terminals read nothing; the test shows nothing")
	}
	for _, d := range grammar.PerlyClasses() {
		k := d.Key
		if k.Text == nil || !names[*k.Text] || slices.Contains(grammarKeywords, *k.Text) || !derived[d.Terminal] {
			continue
		}
		t.Errorf("perly.go hand-keeps a %s class for %s, which CORE.tpm declares", d.Terminal, *k.Text)
	}
}

// TestGrammarKeywordsWinOverCOREStubs: do, goto, dump, catch and method have their CORE.tpm stubs, and the generated
// grammar classes each as the grammar's keyword alone, never as a builtin or an operator.
func TestGrammarKeywordsWinOverCOREStubs(t *testing.T) {
	g, _, err := grammar.Committed()
	if err != nil {
		t.Fatal(err)
	}
	names, derived := coreNames(t), derivedTerminals(t)
	for _, w := range grammarKeywords {
		if !names[w] {
			t.Errorf("CORE.tpm keeps no stub for %s", w)
		}
		var own []string
		for _, d := range g.Classes {
			if k := d.Key; k.Text != nil && *k.Text == w && k.Prefix == nil {
				if derived[d.Terminal] {
					t.Errorf("%s is classed %s, a builtin or operator terminal", w, d.Terminal)
				} else if !slices.Contains(own, d.Terminal) {
					own = append(own, d.Terminal)
				}
			}
		}
		if len(own) == 0 {
			t.Errorf("%s has no class of the grammar's", w)
		}
	}
	if got := wordTerminals(g, "lc"); !slices.Equal(got, []string{"FUNC1", "UNIOP"}) {
		t.Errorf("lc, a builtin beside them, is classed %v", got)
	}
}

// TestAnyAllDerivedBLKLSTOP: any and all, each taking a `Code \&block` first in CORE.tpm, are classed BLKLSTOP, with
// FUNC before (, in the committed grammar, not LSTOP as a plain list operator is.
func TestAnyAllDerivedBLKLSTOP(t *testing.T) {
	g, _, err := grammar.Committed()
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"any", "all"} {
		if got := wordTerminals(g, w); !slices.Equal(got, []string{"BLKLSTOP", "FUNC"}) {
			t.Errorf("%s is classed %v, want BLKLSTOP and FUNC", w, got)
		}
	}
	if got := wordTerminals(g, "join"); !slices.Equal(got, []string{"FUNC", "LSTOP"}) {
		t.Errorf("join, a plain list operator, is classed %v", got)
	}
}

// TestFeatureReadingsFromCommittedDerivation: the terminals a feature keyword's own class gives it are those the
// hand-kept lists gave before the swap (observed at babaa1d2), now read from the committed derivation, and no other.
// The list is a pin, not derived: the only derivation of it is FeatureReading's own, which the test would restate. When a
// CORE.tpm edit changes a feature keyword's builtin class, this test reports the new set; review it and edit the list in
// the commit that regenerates the derivation.
func TestFeatureReadingsFromCommittedDerivation(t *testing.T) {
	want := []string{"BLKLSTOP", "FUNC", "FUNC0", "FUNC0OP", "FUNC1", "KW_CATCH", "KW_CLASS", "KW_DEFAULT", "KW_DEFER",
		"KW_FIELD", "KW_FINALLY", "KW_GIVEN", "KW_METHOD_anon", "KW_METHOD_named", "KW_MY", "KW_TRY", "KW_WHEN", "PHASER", "UNIOP"}
	g, _, err := grammar.Committed()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, d := range g.Classes {
		if grammar.FeatureReading(d.Terminal) && !slices.Contains(got, d.Terminal) {
			got = append(got, d.Terminal)
		}
	}
	if slices.Sort(got); !slices.Equal(got, want) {
		t.Errorf("FeatureReading holds %q, want %q", got, want)
	}
}

// TestStrongWordsArePerls: the grammar marks Strong the named operators and keywords perl 5.42.0 parses as themselves beside a sub
// of their name, as testdata/strong.txt records it for each, and no other word; the mark is CORE.tpm's where it declares
// the word and perly.go's where it does not; and the embedded token table holds the same words.
func TestStrongWordsArePerls(t *testing.T) {
	g, _, err := grammar.Committed()
	if err != nil {
		t.Fatal(err)
	}
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join("testdata", "strong.txt"))
	if err != nil {
		t.Fatal(err)
	}
	perl := map[string]bool{}
	for line := range strings.Lines(string(b)) {
		if f := strings.Split(line, "\t"); !strings.HasPrefix(line, "#") {
			perl[f[0]] = f[1] == "strong"
		}
	}
	marked := map[string]bool{}
	for _, d := range g.Classes {
		if d.Key.Text == nil {
			continue
		}
		w := *d.Key.Text
		if d.Key.Strong {
			marked[w] = true
		}
		named := (slices.Contains([]string{"UNIOP", "LSTOP", "LOOPEX", "PHASER"}, d.Terminal) || strings.HasPrefix(d.Terminal, "KW_")) && !strings.HasPrefix(w, "-")
		if _, ok := perl[w]; named && !ok {
			t.Errorf("%s is a named operator or a keyword testdata/strong.txt does not ask perl about", w)
		}
	}
	for w, strong := range perl {
		if marked[w] != strong || tab.Tokens.Strong(w) != strong {
			t.Errorf("%s: strong in the grammar %v and in the tables %v, in perl %v", w, marked[w], tab.Tokens.Strong(w), strong)
		}
	}
	names := coreNames(t)
	for w := range marked {
		if _, ok := perl[w]; !ok {
			t.Errorf("%s is marked strong and is no named operator or keyword", w)
		}
	}
	for _, d := range grammar.PerlyClasses() {
		if d.Key.Strong && names[*d.Key.Text] {
			t.Errorf("perly.go marks %s strong, which CORE.tpm declares and marks itself", *d.Key.Text)
		}
	}
}
