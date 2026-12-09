// ABOUTME: The sync test: what CORE.tpm derives against perly.y's terminals and levels and perl 5.42.0's groupings.
// ABOUTME: It reports against a reviewed list, sync-differences.txt, and fails on an unlisted or a stale entry.

package grammar_test

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/lexer"
)

const syncList = "testdata/sync-differences.txt"

// label is how the reports name an operator: an infix or named one by its spelling, any other by fixity and spelling.
func label(op grammar.COREOp) string {
	if op.Fixity == "infix" || op.Fixity == "named" {
		return op.Name
	}
	return op.Fixity + " " + op.Name
}

// levelText is a level's associativity and its tokens, sorted.
func levelText(l grammar.Level) string {
	return l.Assoc + " " + strings.Join(slices.Sorted(slices.Values(l.Tokens)), " ")
}

// perlyDifferences are the operators whose terminal or level perly.y gives otherwise than CORE.tpm derives, and the
// levels the two orders do not share, one line each: `terminal|level <operator><TAB>CORE.tpm: …<TAB>perly.y: …` and
// `level N<TAB>CORE.tpm: …<TAB>perly.y: …`.
func perlyDifferences(t *testing.T, levels []grammar.CORELevel) []string {
	t.Helper()
	committed, _, err := grammar.Committed()
	if err != nil {
		t.Fatal(err)
	}
	ops, err := grammar.DeriveOperators(levels)
	if err != nil {
		t.Fatal(err)
	}
	_, prec, err := grammar.DeriveCORE(levels)
	if err != nil {
		t.Fatal(err)
	}
	// perly is perly.go's terminals for a word's or an operator's text, keyed on nothing else.
	perly := func(text string) []string {
		var ts []string
		for _, d := range committed.Classes {
			k := d.Key
			if k.Text != nil && *k.Text == text && k.Kind != nil && (*k.Kind == lexer.Operator || *k.Kind == lexer.Word) && !slices.Contains(ts, d.Terminal) {
				ts = append(ts, d.Terminal)
			}
		}
		slices.Sort(ts)
		return ts
	}
	levelOf := func(ls []grammar.Level, terminals ...string) (grammar.Level, bool) {
		for _, l := range ls {
			if slices.ContainsFunc(terminals, func(t string) bool { return slices.Contains(l.Tokens, t) }) {
				return l, true
			}
		}
		return grammar.Level{}, false
	}
	at := func(l grammar.Level, ok bool) string {
		if !ok {
			return "none"
		}
		return fmt.Sprintf("level %d (%s)", l.N, levelText(l))
	}
	var diffs []string
	derivedAt := map[int]string{} // a CORE.tpm level's first derived terminal, which names its generated level
	for _, d := range ops {
		if _, ok := derivedAt[d.Level]; !ok {
			derivedAt[d.Level] = d.Terminal
		}
		name := label(d.Op)
		theirs := perly(d.Op.Name)
		if !slices.Contains(theirs, d.Terminal) {
			diffs = append(diffs, fmt.Sprintf("terminal %s\tCORE.tpm: %s\tperly.y: %s", name, d.Terminal, strings.Join(theirs, "/")))
			continue
		}
		mine, ok := levelOf(prec, d.Terminal)
		them, tok := levelOf(committed.Levels, d.Terminal)
		if !ok || !tok || mine.N != them.N {
			diffs = append(diffs, fmt.Sprintf("level %s\tCORE.tpm: %s\tperly.y: %s", name, at(mine, ok), at(them, tok)))
		}
	}
	// A named operator derives no terminal; its level is its CORE.tpm level-mates'.
	for i, l := range levels {
		for _, op := range l.Ops {
			if op.Fixity != "named" {
				continue
			}
			mine, ok := levelOf(prec, derivedAt[i])
			them, tok := levelOf(committed.Levels, perly(op.Name)...)
			if !ok || !tok || mine.N != them.N {
				diffs = append(diffs, fmt.Sprintf("level %s\tCORE.tpm: %s\tperly.y: %s", label(op), at(mine, ok), at(them, tok)))
			}
		}
	}
	for n := 1; n <= max(len(prec), len(committed.Levels)); n++ {
		mine, them := "none", "none"
		if n <= len(prec) {
			mine = levelText(prec[n-1])
		}
		if n <= len(committed.Levels) {
			them = levelText(committed.Levels[n-1])
		}
		if mine != them {
			diffs = append(diffs, fmt.Sprintf("level %d\tCORE.tpm: %s\tperly.y: %s", n, mine, them))
		}
	}
	return diffs
}

// perlLevels are perl-levels.txt's captures: the first and second operator of each expression, the expression, and
// perl's grouping of it (left, right, refused or other).
func perlLevels(t *testing.T) [][4]string {
	t.Helper()
	data, err := os.ReadFile("testdata/perl-levels.txt")
	if err != nil {
		t.Fatal(err)
	}
	var out [][4]string
	for _, l := range strings.Split(string(data), "\n") {
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		f := strings.Split(l, "\t")
		if len(f) != 4 {
			t.Fatalf("perl-levels.txt: %q is not `first<TAB>second<TAB>expression<TAB>grouping`", l)
		}
		out = append(out, [4]string(f))
	}
	return out
}

// perlDifferences are the captured expressions whose grouping CORE.tpm's order predicts otherwise than perl gave it,
// one line each: `perl <expression><TAB>CORE.tpm: …<TAB>perl 5.42.0: …`.
func perlDifferences(t *testing.T, levels []grammar.CORELevel) []string {
	t.Helper()
	find := func(name string) (int, grammar.COREOp, bool) {
		for i, l := range levels {
			for _, op := range l.Ops {
				if label(op) == name {
					return i, op, true
				}
			}
		}
		return 0, grammar.COREOp{}, false
	}
	var diffs []string
	for _, c := range perlLevels(t) {
		ia, a, okA := find(c[0])
		ib, b, okB := find(c[1])
		var want string
		switch {
		case !okA || !okB:
			want = "undeclared"
		case ia < ib: // the first is tighter
			want = "left"
		case ia > ib:
			want = "right"
		case a.Fixity != "infix":
			want = "unordered"
		case a.Assoc == "nonassoc" || b.Assoc == "nonassoc" || levels[ia].Assoc == "nonassoc":
			want = "refused"
		case levels[ia].Assoc == "left":
			want = "left"
		case levels[ia].Assoc == "right":
			want = "right"
		default:
			want = "chained"
		}
		if want != c[3] {
			diffs = append(diffs, fmt.Sprintf("perl %s\tCORE.tpm: %s\tperl 5.42.0: %s", c[2], want, c[3]))
		}
	}
	return diffs
}

// syncListed is sync-differences.txt's entries whose kind is perl (perl true) or perly.y (perl false).
func syncListed(t *testing.T, perl bool) []string {
	t.Helper()
	var out []string
	for _, e := range listed(t, syncList) {
		if strings.HasPrefix(e, "perl ") == perl {
			out = append(out, e)
		}
	}
	return out
}

// TestCORESyncWithPerly: every operator whose terminal or level perly.y gives otherwise than CORE.tpm derives, and every
// level the two orders do not share, is listed in sync-differences.txt with its reason; an unlisted one fails.
func TestCORESyncWithPerly(t *testing.T) {
	levels, _, _ := generatedCORE(t)
	got := perlyDifferences(t, levels)
	for _, d := range got {
		if !slices.Contains(syncListed(t, false), d) {
			t.Errorf("CORE.tpm and perly.y differ, unlisted in %s: %s", syncList, d)
		}
	}
}

// TestCORESyncWithPerl: perl 5.42.0's grouping of an expression at each pair of adjacent levels, captured offline in
// perl-levels.txt, is what CORE.tpm's order predicts, or listed in sync-differences.txt with its reason.
func TestCORESyncWithPerl(t *testing.T) {
	data, err := os.ReadFile("testdata/perl-levels.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(data), "# perl 5.42.0") {
		t.Fatalf("perl-levels.txt is not headed `# perl 5.42.0`: it names no perl version")
	}
	if n := len(perlLevels(t)); n < 20 {
		t.Fatalf("perl-levels.txt holds %d expressions; a capture of every adjacent level pair holds more", n)
	}
	levels, _, _ := generatedCORE(t)
	for _, d := range perlDifferences(t, levels) {
		if !slices.Contains(syncListed(t, true), d) {
			t.Errorf("CORE.tpm and perl 5.42.0 differ, unlisted in %s: %s", syncList, d)
		}
	}
}

// TestCORESyncDifferencesNoStaleEntries: an entry in sync-differences.txt that the sync no longer reports fails, so the
// list cannot outlive what it lists.
func TestCORESyncDifferencesNoStaleEntries(t *testing.T) {
	levels, _, _ := generatedCORE(t)
	got := slices.Concat(perlyDifferences(t, levels), perlDifferences(t, levels))
	for _, e := range listed(t, syncList) {
		if !slices.Contains(got, e) {
			t.Errorf("%s lists %q, which the sync no longer reports", syncList, e)
		}
	}
}
