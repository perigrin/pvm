// ABOUTME: Tests for the symbols AnalyzeNode's table shows: a narrowed variable in its branch, subs and packages.
// ABOUTME: The names and types are those the walk over lower's kinds records, as testdata/lowered's goldens hold them.

package infer_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
)

// TestSymbolsLikeGoldens: the table keeps what a condition narrows a variable to where it holds, one symbol for each such
// place beside the variable's own, and what a branch gives a variable it declares.
func TestSymbolsLikeGoldens(t *testing.T) {
	for src, want := range map[string][]string{
		"my $x;\nif (defined($x)) { 1; } else { 2; }\n": {"$x Boolean|Str|DualVar|Ref", "$x Scalar", "$x Undef"},
		"my $x;\n1 unless defined $x;\n":                {"$x Scalar", "$x Undef"},
		"my $x;\nwhile (ref $x) { 1; }\n":               {"$x Ref", "$x Scalar"},
		"my $x;\nif (1) { my $y = 1; }\n":               {"$x Scalar", "$y Int"},
		"sub f { 1 }\npackage Foo;\nsub f { 2 }\n":      {"Foo Unknown", "Foo::f Code", "f Code"},
		"sub Foo::f { 1 }\npackage Foo::f;\n1;\n":       {"Foo::f Code", "Foo::f Unknown"},
		"package Foo 1.2;\npackage Bar 1.3 { 1; }\n":    {"Bar Unknown", "Foo Unknown"},
	} {
		res, _ := analyzeNode(t, src)
		var got []string
		for _, s := range res.Symbols.AllSymbols() {
			got = append(got, fmt.Sprintf("%s %s", s.Name, s.Type))
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("%q: symbols %q, want %q", src, got, want)
		}
	}
}

// TestNodeInferSymbolByName: a sub of main and a package are found by the name they show, as a reader of the table
// looks a call up.
func TestNodeInferSymbolByName(t *testing.T) {
	res, _ := analyzeNode(t, "sub f { 1 }\npackage Foo;\n1;\n")
	for name, kind := range map[string]infer.SymbolKind{"f": infer.SymSubroutine, "main::f": infer.SymSubroutine, "Foo": infer.SymPackage} {
		if sym, ok := res.Symbols.LookupAll(name); !ok || sym.Kind != kind {
			t.Errorf("%s: %+v (found %v), want kind %v", name, sym, ok, kind)
		}
	}
}

// TestNodeInferDoBlockModifier: the block of `do BLOCK until C` runs before C is tested. perl 5.42.0 -w prints 6 for
// the first program, and warns "Use of uninitialized value $x in addition (+)" on the last.
func TestNodeInferDoBlockModifier(t *testing.T) {
	for src, want := range map[string]int{
		"my $x = 5;\ndo { print $x + 1; $x = 3 } until defined $x;\n":     0,
		"my $x = shift;\ndo { print $x + 1; $x = 3 } until defined $x;\n": 0,
		"my $x = undef;\ndo { print $x + 1; $x = 1 } while 0;\n":          1,
		"my $x = undef;\ndo { print $x + 1; $x = 1 } until defined $x;\n": 1,
	} {
		if res, _ := analyzeNode(t, src); len(res.Diagnostics) != want {
			t.Errorf("%q: diagnostics %+v, want %d", src, res.Diagnostics, want)
		}
	}
}

// TestNodeInferGuards: what a condition proves of $x where it holds and where it fails, as the types its branches give
// it. A condition that proves nothing leaves the variable's own symbol alone.
func TestNodeInferGuards(t *testing.T) {
	const defined, ref = "Boolean|Str|DualVar|Ref", "Ref"
	for _, tc := range []struct {
		subs, cond string
		want       []string
	}{
		{"", "defined $x && ref $x", []string{ref, defined}},
		{"", "defined $x and 1", []string{defined, defined}},
		{"", "defined $x || ref $x", []string{"Undef"}},
		{"", "defined $x xor ref $x", nil},
		{"", "builtin::blessed($x)", []string{"BlessedRef"}},
		{"use Scalar::Util 'blessed';", "blessed $x", []string{"BlessedRef"}},
		{"use Scalar::Util;", "Scalar::Util::reftype($x)", []string{"Ref"}},
		{"use v5.40;", "blessed $x", []string{"BlessedRef"}},
		{"no warnings; use builtin 'is_bool';", "is_bool($x)", []string{"Boolean"}},
		{"sub is_def { my $v = shift; return defined $v }", "is_def($x)", []string{defined}},
		{"sub missing { my $v = shift; !defined $v }", "missing($x)", []string{"Undef"}},
		// Each of these calls says nothing of $x: the sub returns another variable's test, writes its parameter, has two
		// returns, or is the file's own of a guard function's name.
		{"sub f { my $v = shift; my $w; defined $w }", "f($x)", nil},
		{"sub f { my $v = shift; $v = 1; defined $v }", "f($x)", nil},
		{"sub f { my $v = shift; return 1 if $v; return defined $v }", "f($x)", nil},
		{"sub blessed { 1 }", "blessed($x)", nil},
		{"", "blessed($x)", nil},
		{"use Scalar::Util 'blessed';", "Q::blessed($x)", nil},
		{"sub f { my $v = shift; $v++; defined $v }", "f($x)", nil},
		{"sub f { my $v = shift; my $r = \\$v; $$r = 1; defined $v }", "f($x)", nil},
		{"sub f { my ($v) = @_; $_[0] = 1; defined $v }", "f($x)", nil},
		{"sub f { my ($v) = @_; $_ = 1 for $v; defined $v }", "f($x)", nil},
		{"sub g { 1 } sub f { my ($v) = @_; goto &g; defined $v }", "f($x)", nil},
		{"sub f { my ($v) = @_; defined $v } *f = sub { 1 };", "f($x)", nil},
		{"package Other; sub f { my $v = shift; defined $v } package main;", "f($x)", nil},
	} {
		src := tc.subs + "\nmy $x;\nif (" + tc.cond + ") { 1; }\n"
		_, res, _ := indexed(t, load.INC{}, src)
		var got []string
		for _, s := range res.Symbols.AllSymbols() {
			if s.Name == "$x" {
				got = append(got, s.Type.String())
			}
		}
		want := append([]string{"Scalar"}, tc.want...)
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%q: $x %q, want %q", src, got, want)
		}
	}
}

// TestNarrowingLikeOldInfer holds programs perl 5.42.0 -w runs without a word, on which what a condition proves is what
// keeps the walk silent, and programs it dies on or warns about, where the proof is over: what it said was written
// since, or never held there.
func TestNarrowingLikeOldInfer(t *testing.T) {
	for _, src := range []string{
		`my $x = $ENV{NO} ? 1 : undef; my $y = !defined $x ? 0 : $x + 1; print $y`,
		`my $x = $ENV{NO} ? [] : 5; my $y = ref $x ? 0 : $x + 1; print $y`,
		`my $x; sub g { return } if (defined($x = $ENV{NO} ? 1 : undef)) { print $x + 1 }`,
		`if (my $x = $ENV{NO} ? 1 : undef) { print $x + 1 }`,
		`my @a = (1, undef); while (defined(my $x = shift @a)) { print $x + 1 }`,
		`my $x = $ENV{NO} ? [1] : undef; if (ref($x) eq 'ARRAY') { print scalar @$x; bless $x, 'Foo' }`,
		`my $x = \*STDOUT; my $v = *STDOUT; if (ref \$v eq 'GLOB') { close $v }`,
		`use feature 'isa'; package Foo { sub new { bless {}, shift } sub n { 1 } } my $x = $ENV{NO} ? Foo->new : undef; if ($x isa Foo) { print $x->n + 1 }`,
		`my @a = ($ENV{NO} ? 1 : undef); if (defined $a[0]) { print $a[0] + 1 }`,
		`my @a = (undef, 1); if (defined $a[1]) { shift @a; shift @a; print defined $a[1] ? 1 : 0 }`,
		`my @a = grep { defined($_) && $_ + 1 } (1, undef); print "@a"`,
		`for my $i (1, 2) { my $x = $i == 1 ? undef : 3; next unless defined $x; print $x + 1 }`,
		`for my $i (1, 2) { my $x = $i == 1 ? undef : 3; if (!defined $x) { next } print $x + 1 }`,
		`for my $i (1, 2) { my $x = $i == 1 ? undef : 3; defined $x or next; print $x + 1 }`,
		`my $x = $ENV{HOME} ? 1 : undef; defined $x or die "no"; print $x + 1`,
		`my $x = $ENV{HOME} ? 1 : undef; !defined $x and exit; print $x + 1`,
		`my $y = {}; eval { die "x"; $y = undef; }; bless $y, 'Foo'; print ref $y`,
		`my $y = 1; sub t { return 1; $y = undef } print $y + 1`,
		`my $x = undef; $x->{k} = 1; bless $x, 'Foo'; print ref $x`,
		`my $x = undef; push @{ $x->[0] }, 1; bless $x, 'Foo'; print ref $x`,
		`my $x = undef; { no warnings 'uninitialized'; print $x + 1 }`,
		`no warnings 'numeric'; print "abc" + 1`,
		`my $x = $ENV{NO} ? 1 : undef; defined $x or $x = 2; print $x + 1`,
		`my $x = undef; $x ||= 2; print $x + 1`,
		`my $x = undef; $x //= 2; print $x + 1`,
		`my @r = ({}, \*STDOUT); if (ref($r[0]) eq 'HASH') { shift @r; close $r[0] }`,
		`my @r = ({}, \*STDOUT); if (ref($r[0]) eq 'HASH') { $r[0] = \*STDOUT; close $r[0] }`,
		`my @r = ({}, \*STDOUT); if (ref($r[0]) eq 'HASH') { my $i = 0; $r[$i] = \*STDOUT; close $r[0] }`,
		`my @r = ({}, \*STDOUT); if (ref($r[0]) eq 'HASH') { @r = (\*STDOUT); close $r[0] }`,
		`my @r = ({}, \*STDOUT); if (ref($r[0]) eq 'HASH') { $_ = \*STDOUT for @r; close $r[0] }`,
		`my @r = ({}, \*STDOUT); if (ref($r[0]) eq 'HASH') { for my $e (@r) { $e = \*STDOUT } close $r[0] }`,
		`my @r = ({}, \*STDOUT); if (ref($r[0]) eq 'HASH') { my @s = map { $_ = \*STDOUT } @r; close $r[0] }`,
		`sub s1 { $_[0] = \*STDOUT } my @r = ({}, \*STDOUT); if (ref($r[0]) eq 'HASH') { s1($r[0]); close $r[0] }`,
		`my @r = ({}, \*STDOUT); if (ref($r[0]) eq 'HASH') { my $p = \$r[0]; $$p = \*STDOUT; close $r[0] }`,
		`my @r = ({}, \*STDOUT); if (ref($r[0]) eq 'HASH') { } close $r[1]`,
		`my @r = ({}, \*STDOUT); if (ref($r[0]) eq 'HASH') { splice @r, 0, 1; close $r[0] }`,
		`sub l { my @l = @_; return @l if wantarray; return $l[0] } my $t = l("ab"); print length($t), $t =~ /b/ ? 1 : 0`,
		`my $v = *STDOUT; if (ref \$v eq 'GLOB') { print defined fileno(\$v) ? 1 : 0 }`,
		`my @a = map(/b/ ? (1, 2) : $_, "a", "b"); print "@a"`,
		`package Foo { sub new { bless {}, shift } sub m { return undef if $_[1]; return "a" } } my $o = Foo->new; my $c = $o->m(0); print 1 if $c =~ /a/`,
		`my $u = "a"; print chr $u =~ /[a-z]/`,
		`my $x = $ENV{NO} ? 1 : undef; unless (defined $x) { print 1 } else { print $x + 1 }`,
		`sub f { my $v = shift; defined $v } my $x = $ENV{NO} ? 1 : undef; print f($x) ? $x + 1 : 0`,
	} {
		if res, _ := analyzeNode(t, src); len(res.Diagnostics) > 0 {
			t.Errorf("%s\n%v, want nothing", src, res.Diagnostics)
		}
	}
	for _, src := range []string{
		`my @r = ({}, \*STDOUT); if (ref($r[0]) eq 'HASH') { close $r[0] }`,
		`my $x = 1; for my $i (1, 2) { $x = undef; next unless defined $x; } print $x + 1`,
		`my $x = undef; { no warnings 'uninitialized'; } print $x + 1`,
		`my $x = undef; { no warnings 'numeric'; print $x + 1 }`,
		`my $x = $ENV{NO} ? 1 : undef; defined $x or print 'no'; print $x + 1`,
		`my $x = $ENV{NO} ? 1 : undef; my $y = defined $x ? 0 : $x + 1`,
	} {
		if res, _ := analyzeNode(t, src); len(res.Diagnostics) == 0 {
			t.Errorf("%s\nnothing, want a diagnostic", src)
		}
	}
}

// goldensPerlDisagreesWith are the goldens that say what perl 5.42.0 does not, and that perigrin ruled may change
// (docs/assessments/chart-precedence-v2/rulings.md, "Three goldens perl disagrees with" and "A fourth golden").
var goldensPerlDisagreesWith = []string{
	"flow/blessed_bare.pl", "flow/elsif_exit_no_else.pl", "flow/user_signature.pl", "special/ref_paren.pl",
}

// TestNewInferOnLoweredGoldens: AnalyzeNode over the chart reports what the golden of each fixture holds, but for the
// four that perl disagrees with. One of those that matches is no longer an exception and leaves the list.
func TestNewInferOnLoweredGoldens(t *testing.T) {
	fixtures := loweredFixtures(t)
	if len(fixtures) == 0 {
		t.Fatalf("no fixtures under %s", loweredDir)
	}
	for _, fx := range fixtures {
		src, err := os.ReadFile(filepath.Join(loweredDir, filepath.FromSlash(fx)))
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(goldenPath(fx))
		if err != nil {
			t.Fatal(err)
		}
		loaded := load.Load(src, loweredInc)
		sppf, refused, err := cst.Parse(src, loaded.Scope())
		if err != nil || sppf == nil {
			t.Errorf("%s: the chart refuses it: %+v, %v", fx, refused, err)
			continue
		}
		res := nodeInfer(t, sppf.Root(), string(src), infer.Options{Loaded: loaded, Index: infer.NewNodeProjectIndex(load.INC{})})
		got := goldenReport(res.Diagnostics, res.Symbols)
		if excepted := slices.Contains(goldensPerlDisagreesWith, fx); (got == string(want)) == excepted {
			t.Errorf("%s: matches its golden: %v\n--- golden\n%s--- node\n%s", fx, excepted, want, got)
		}
	}
}
