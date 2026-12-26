// ABOUTME: Tests for the round-2 review's flow findings against pu (I3 residual, I4 residual, I5 residual, I10, S5):
// ABOUTME: a guard shadow dropping the possible-undef mark, a loop's deref narrowing escaping a zero-iteration path, an element shadow surviving several write forms, a ternary's arms sharing state, and a cubic nested ternary.
package infer_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/types"
)

// TestGuardShadowKeepsPossibleUndef (I3 residual): `my $b = $c ? blessed($x)
// : []; if (!ref $b) { $b eq "C" }` narrows $b to a shadow that still
// carries Undef (blessed's own Str|Undef, forgiven by the ternary's
// possible-undef mark); the guard's shadow Define must carry that mark
// forward too, not just the narrowed type, or the read inside the guard
// reports by default where pu and perl 5.42 are silent.
func TestGuardShadowKeepsPossibleUndef(t *testing.T) {
	const src = `use Scalar::Util qw(blessed reftype);
my ($x, $c) = @ARGV;
my $b = $c ? blessed($x) : [];
if (!ref $b) { my $t = ($b eq "C"); }
`
	if diags := diagsOf(t, src); len(diags) != 0 {
		t.Errorf("%q: diagnostics %v, want none: the guard shadow should keep $b's possible-undef mark", src, diags)
	}
}

// TestLoopBodyJoinsZeroIterations (I4 residual, the deref-narrowing
// regression): `for my $i (1..$c) { my $q = $y->{k} }` only narrows $y to a
// HashRef on the path where the loop body actually runs; with $c = 0 that
// path never runs, so $y past the loop must still include its pre-loop
// Undef -- perl's bless($y, 'Foo') then dies. It is a possible undef, so it
// is reported under --warn-possible-undef alone; e2b974a7 asks whether it
// should be an error by default.
func TestLoopBodyJoinsZeroIterations(t *testing.T) {
	for _, src := range []string{
		"my $c = 0; my $y = undef; for my $i (1..$c) { my $q = $y->{k} } bless $y, 'Foo';\n",
		"my $c = 0; my $y = undef; while ($c) { my $q = $y->{k}; last } bless $y, 'Foo';\n",
		"my @a = (); my $y = undef; for my $i (@a) { my $q = $y->{k} } bless $y, 'Foo';\n",
		"my @a = (); my $y = undef; my @m = map { $y->{k} } @a; bless $y, 'Foo';",
		"my @a = (); my $y = undef; my @m = grep { $y->{$_} } @a; bless $y, 'Foo';",
		"my $c = 0; my $y = $c ? {} : undef; my @l = (); my @m = map { defined $y ? 1 : $y->{k} } @l; bless $y, 'Foo';",
	} {
		wantPossibleUndef(t, src)
	}
}

// wantPossibleUndef checks that the undef src may hold is reported under
// --warn-possible-undef, and only there.
func wantPossibleUndef(t *testing.T, src string) {
	t.Helper()
	wantSilent(t, src)
	if diags := diagsWithOptions(t, src, infer.Options{WarnPossibleUndef: true}); len(diags) != 1 || !strings.Contains(diags[0].Message, "Undef") {
		t.Errorf("%q: diagnostics %v under WarnPossibleUndef, want one of an Undef", src, diags)
	}
}

// TestElementGuardEndsAtWrite (I5, V6): inside `if (ref $r[0])`, each of
// these may replace what sits at index 0 of @r, through an alias, a list, a
// reference or a sub's @_, or names another @r, so the guard's Ref for $r[0]
// must not survive it. perl 5.42 dies "Can't bless non-reference value" on
// each; infer reports none of them, as TestOpenDifferences says, which also
// holds the writes after which the element is still taken for a reference.
func TestElementGuardEndsAtWrite(t *testing.T) {
	element := func(body string) types.Type {
		src := `sub z { $_[0] = undef } my $o = shift; my @r = ({}, undef); if (ref $r[0]) { ` + body + ` bless $r[0], "Foo" }`
		ty, _ := analyzeSource(t, []byte(src))
		got, ok := ty.at(uint32(strings.LastIndex(src, "[0]"))) // past the name, whose type is the array's
		require.True(t, ok, src)
		return got
	}
	if got := element(""); got&^types.Ref != 0 {
		t.Fatalf("with no write $r[0] is %v, want a reference", got)
	}
	for _, body := range []string{
		`undef $r[0];`,
		`for my $e ($r[0]) { $e = undef }`,
		`map { $_ = undef } @r;`,
		`grep { $_ = undef } @r;`,
		`my $rr = \@r; $rr->[0] = undef;`,
		`z($r[0]);`,
		`for (@r) { $_ = undef }`,
		`$_ = undef for @r;`,
		`(my $q, @r) = (1, undef);`,
		`map { z($_) } @r;`,
		`z($_) for @r;`,
		`read(STDIN, $r[0], 0);`,
		`sysread(STDIN, $r[0], 0);`,
		`for my $e (@r) { read(STDIN, $e, 0) }`,
		`my @r = (undef);`,
	} {
		if got := element(body); got&^types.Ref == 0 {
			t.Errorf("after %s $r[0] is %v, want the guard's Ref gone", body, got)
		}
	}
	// The second element is undef: "Use of uninitialized value $e in substitution".
	wantReportedWith(t, `my @r = ({}, undef); if (ref $r[0]) { for my $e (@r) { $e =~ s/x/y/ } bless $r[0], "Foo" }`,
		infer.CodeCoercionMismatch, `operand of "=~"`)
}

// TestInPlaceChangeMayLeaveTheReference: `++`, `--`, s/// and tr/// make a string or a number of a plain reference, and
// perl 5.42.0 dies "Can't bless non-reference value" on each program. None is reported: an object may overload `++` and
// `--`, and s/// and tr/// may find nothing to change.
func TestInPlaceChangeMayLeaveTheReference(t *testing.T) {
	for _, change := range []string{"$r[0]++;", "--$r[0];", "for my $e (@r) { $e++ }", "for (@r) { tr/x/y/; }", "s/x/y/ for @r;"} {
		wantSilent(t, "my @r = ({}, undef); if (ref $r[0]) { "+change+` bless $r[0], "Foo" }`)
	}
}

// TestShadowClearStaysInItsBranch (I5, R6/S4's overreach, negative): a
// write to $a[0] inside one arm of an if/else must not delete the guard
// shadow from the scope the sibling arm shares -- `if ($c) { $a[0] = undef
// } else { $a[0] eq "x" } ` must stay silent in the arm that never wrote,
// as cf and perl are.
func TestShadowClearStaysInItsBranch(t *testing.T) {
	const src = `my @a = (undef, "s");
my ($x, $c) = @ARGV;
$a[0] = $x if $x;
if (defined $a[0]) {
    if ($c) { $a[0] = undef } else { my $t = ($a[0] eq "x") }
}
`
	if diags := diagsOf(t, src); len(diags) != 0 {
		t.Errorf("%q: diagnostics %v, want none: the else arm never wrote $a[0]", src, diags)
	}
}

// TestTernaryArmsStartFromTheCondition (S5): a ternary's else arm must
// start from the state before the ternary, not from whatever the then arm's
// own processing left -- `my $v = "s"; my $r = $c ? ($v = undef) : ($v eq
// "x");` must stay silent, as pu, cf and perl 5.42 should (perl never
// raises a warning here): the else arm's `$v eq "x"` reads $v as it was
// before the ternary ran, since the then arm never ran on that path.
func TestTernaryArmsStartFromTheCondition(t *testing.T) {
	const src = `my ($x, $c) = @ARGV;
my $v = "s";
my $r = $c ? ($v = undef) : ($v eq "x");
`
	if diags := diagsOf(t, src); len(diags) != 0 {
		t.Errorf("%q: diagnostics %v, want none: the else arm should read $v as it was before the ternary", src, diags)
	}
}

// walks are what the tests of running time hold: psc check's walk, and the one over lower's kinds while it stands.
var walks = map[string]func(*testing.T, string) []infer.Diagnostic{
	"AnalyzeNode": diagsOf,
	"lower":       func(_ *testing.T, src string) []infer.Diagnostic { return loweredDiags(src) },
}

// TestNestedTernaryIsNotCubic (I10): a 1000-deep right-nested ternary over
// distinct variables must analyse in time roughly linear in its depth, not
// cubic -- cubic turns a ~40KB file into a CPU-pinning, roughly
// minute-long analysis (55s measured at n=1000 before the fix); linear
// finishes in a small number of seconds even generously bounded for a
// shared, possibly loaded CI machine.
func TestNestedTernaryIsNotCubic(t *testing.T) {
	var b strings.Builder
	b.WriteString("my $v0 = shift;\n")
	const n = 1000
	for i := 1; i < n; i++ {
		fmt.Fprintf(&b, "my $v%d = shift;\n", i)
	}
	b.WriteString("my $y = ")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "ref $v%d ? $v%d : ", i, i)
	}
	b.WriteString("0;\n")
	src := b.String()

	for walk, analyse := range walks {
		start := time.Now()
		analyse(t, src)
		if elapsed := time.Since(start); elapsed > 10*time.Second {
			t.Errorf("%s: analysing a %d-deep nested ternary took %s, want it roughly linear in depth", walk, n, elapsed)
		}
	}
}
