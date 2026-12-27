// ABOUTME: Tests the walk's report of perl's OPf_PARENS bit, which internal/chart/cst's paren-ops.txt is recorded from.
// ABOUTME: perl keeps one bit for a source paren on the op it wraps, and marks blocks and loops with no source paren.

package parseoracle_test

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/parseoracle"
	"tamarou.com/pvm/internal/perltest"
)

// TestParenWalkReadsPARENSOnNulledOps: the bit can sit on an op the
// optimiser nulled. Measured on perl 5.44.0, `f((1,2))` with `sub f {}`
// declared is `ex-list lKPM`, the only P in the statement, and `f(1,2)` has
// none. A walk that skipped ex- ops would see nothing on both. A call's own
// parens are none on its argument: `print (1)+2` has no P, `print ((1))+2` has.
func TestParenWalkReadsPARENSOnNulledOps(t *testing.T) {
	p := perltest.PinnedPerl(t)
	for _, tc := range []struct {
		src  string
		want []parenOp
	}{
		{"sub f {}\nf((1,2));\n", []parenOp{{2, "ex-list", ""}}},
		{"sub f {}\nf(1,2);\n", nil},
		{"print ((1))+2;\n", []parenOp{{1, "const", ""}}},
		{"print (1)+2;\n", nil},
	} {
		facts, err := parseoracle.Ask(context.Background(), []byte(tc.src), parseoracle.Options{Perl: p.Path})
		if err != nil {
			t.Fatalf("Ask(%q): %v", tc.src, err)
		}
		if got := perlParens(facts); !sameParenOps(got, tc.want) {
			t.Errorf("perl's P ops for %q are %v, want %v", tc.src, got, tc.want)
		}
	}
}

// parenOp is one OPf_PARENS fact: an op name on a statement's first line,
// which is the line perl's nextstate records for every op of the statement,
// and the variable the op reads where it reads one (padsv, ex-rv2sv,
// rv2av ...), so `($x) + $y` and `$x + ($y)` differ.
type parenOp struct {
	Line int
	Op   string
	Var  string
}

// structuralParens are ops perl marks P with no source paren behind them.
// Measured on perl 5.44.0, for a block of two or more statements: `leave
// vKP` on an `if`'s, `else`'s and `do`'s block; `leaveloop vKP` and
// `lineseq vKP` on a `for` or `while`. A one-statement block is a `scope`,
// listed too.
//
// A `null` with P is NOT structural in general: it is where perl keeps a
// paren around `&&`, `||`, `//`, `and`, `or`, `?:` and `do {}`, `null
// sKP/1`, and in void context `($x && 1);` is `null vKP/1`. Only the null
// over an `if`/`unless` condition is structural, and the walk marks it:
// its logop carries OPpSTATEMENT (`and vK/STMT`).
var structuralParens = map[string]bool{
	"leave": true, "leaveloop": true, "lineseq": true, "scope": true,
}

// perlParens is perl's side: every op of the file carrying OPf_PARENS,
// less the structural ones.
func perlParens(f parseoracle.Facts) []parenOp {
	var out []parenOp
	for _, o := range f.OpFlags {
		if o.Parens && !structuralParens[o.Op] && !o.Statement {
			out = append(out, parenOp{o.Line, o.Op, o.Var})
		}
	}
	return out
}

// sameParenOps reports whether a and b hold the same facts, in any order.
func sameParenOps(a, b []parenOp) bool {
	if len(a) != len(b) {
		return false
	}
	count := map[parenOp]int{}
	for _, o := range a {
		count[o]++
	}
	for _, o := range b {
		if count[o]--; count[o] < 0 {
			return false
		}
	}
	return true
}

// askParens runs perl on src and returns its facts, failing with perl's
// stderr when it compiled nothing.
func askParens(perl, src string) (parseoracle.Facts, error) {
	facts, err := parseoracle.Ask(context.Background(), []byte(src), parseoracle.Options{Perl: perl})
	if err != nil {
		return facts, err
	}
	if !facts.OK || len(facts.OpFlags) == 0 {
		return facts, fmt.Errorf("perl compiled no ops for the snippet: %s", facts.Stderr)
	}
	return facts, nil
}

// TestParenStructuralOpsAreExcluded: perl marks P on the leave of every
// block and the leaveloop and lineseq of every loop with no source paren
// behind them. The walk reports them, and perlParens excludes them.
func TestParenStructuralOpsAreExcluded(t *testing.T) {
	p := perltest.PinnedPerl(t)
	src := "our $x;\nif ($x) {\n  my $y = 1;\n  $y++;\n}\nfor my $i (1, 2) {\n  my $y = 2;\n  $y++;\n}\n"
	facts, err := askParens(p.Path, src)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, o := range facts.OpFlags {
		if o.Parens {
			seen[o.Op] = true
		}
	}
	for _, op := range []string{"leave", "leaveloop", "lineseq", "null"} {
		if !seen[op] {
			t.Errorf("the walk reports no %s with P; the exclusion is untested", op)
		}
	}
	if got := perlParens(facts); len(got) != 0 {
		t.Errorf("perl's side keeps %v, want the structural ops excluded", got)
	}
}

// TestParenFlagFailsWhenPerlProducesNoOps: a snippet perl cannot compile
// fails with perl's stderr, rather than reading as one with no P.
func TestParenFlagFailsWhenPerlProducesNoOps(t *testing.T) {
	p := perltest.PinnedPerl(t)
	_, err := askParens(p.Path, "my $x = ;\n")
	if err == nil || !strings.Contains(err.Error(), "syntax error") {
		t.Errorf("a snippet perl rejects gives %v, want a failure carrying perl's syntax error", err)
	}
}

// TestParenWalkSurvivesLargeOutput: perl -c writes "syntax OK" to the
// stream the walk prints to. A file with enough ops to overflow a buffered
// stdout had that line land inside an op row -- `500 ent/tmp/oracle-
// sJWmnMnw.pl syntax OK` -- and the oracle errored on comp/proto.t,
// comp/require.t and comp/use.t.
func TestParenWalkSurvivesLargeOutput(t *testing.T) {
	p := perltest.PinnedPerl(t)
	// The BEGIN is comp/use.t's. Without one, measured, perl 5.44.0
	// flushed the walk's lines before "syntax OK" even when buffered.
	var src strings.Builder
	src.WriteString("BEGIN { $INC{\"feature.pm\"} = 1 }\n")
	for i := 0; i < 2000; i++ {
		fmt.Fprintf(&src, "my $x%d = (%d);\n", i, i)
	}
	facts, err := askParens(p.Path, src.String())
	if err != nil {
		t.Fatal(err)
	}
	if got := len(perlParens(facts)); got != 2000 {
		t.Errorf("perl's side has %d P ops, want 2000, one const per statement", got)
	}
	for _, o := range facts.OpFlags {
		if !opName.MatchString(o.Op) {
			t.Fatalf("line %d: op row %q is not an op name", o.Line, o.Op)
		}
	}
}

// opName matches an op name as the walk prints it: `const`, `ex-rv2sv`.
var opName = regexp.MustCompile(`^[a-z_][a-z0-9_-]*$`)

// TestParenLogicalNullIsNotStructural: perl keeps a paren around `&&`,
// `||`, `//`, `and`, `or`, `?:` and `do {}` on the null op over the
// logop, `null sKP/1` on perl 5.44.0 -- and in void context `($x && 1);`
// is `null vKP/1`, the flags of the null over an `if`. Only the `if`'s,
// whose logop carries OPpSTATEMENT (`and vK/STMT`), is structural.
func TestParenLogicalNullIsNotStructural(t *testing.T) {
	p := perltest.PinnedPerl(t)
	src := "our $x;\nmy $v = ($x && 1) + ($x);\n($x && 1);\nif ($x) {\n  my $y = 1;\n  $y++;\n}\n"
	facts, err := askParens(p.Path, src)
	if err != nil {
		t.Fatal(err)
	}
	want := []parenOp{{2, "null", ""}, {2, "ex-rv2sv", "$x"}, {3, "null", ""}}
	if got := perlParens(facts); !sameParenOps(got, want) {
		t.Fatalf("perl's side is %v, want %v: only the if's null is structural", got, want)
	}
}

// TestParenWalkNamesVariables: a variable's op carries its name, so two
// variables of one op name on one line are told apart. `my $z = ($x) + $y` is `padsv[$x] sP` on perl 5.44.0.
func TestParenWalkNamesVariables(t *testing.T) {
	p := perltest.PinnedPerl(t)
	src := "my ($x, $y);\nmy $z = ($x) + $y;\n"
	facts, err := askParens(p.Path, src)
	if err != nil {
		t.Fatal(err)
	}
	if perl, want := perlParens(facts), []parenOp{{1, "list", ""}, {2, "padsv", "$x"}}; !sameParenOps(perl, want) {
		t.Fatalf("perl's side is %v, want %v", perl, want)
	}
}
