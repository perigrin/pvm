// ABOUTME: Tests for the symbols AnalyzeNode's table shows: a narrowed variable in its branch, subs and packages.
// ABOUTME: The names and types are those the walk over lower's kinds records, as testdata/lowered's goldens hold them.

package infer_test

import (
	"fmt"
	"slices"
	"testing"

	"tamarou.com/pvm/internal/infer"
)

// TestNodeInferSymbols: the table keeps what a condition narrows a variable to where it holds, one symbol for each such
// place beside the variable's own, and what a branch gives a variable it declares.
func TestNodeInferSymbols(t *testing.T) {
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
		{"sub is_def { my $v = shift; return defined $v }", "is_def($x)", []string{defined}},
		{"sub missing { my $v = shift; !defined $v }", "missing($x)", []string{"Undef"}},
		// Each of these calls says nothing of $x: the sub returns another variable's test, writes its parameter, has two
		// returns, or is the file's own of a guard function's name.
		{"sub f { my $v = shift; my $w; defined $w }", "f($x)", nil},
		{"sub f { my $v = shift; $v = 1; defined $v }", "f($x)", nil},
		{"sub f { my $v = shift; return 1 if $v; return defined $v }", "f($x)", nil},
		{"sub blessed { 1 }", "blessed($x)", nil},
		{"package Other; sub f { my $v = shift; defined $v } package main;", "f($x)", nil},
	} {
		src := tc.subs + "\nmy $x;\nif (" + tc.cond + ") { 1; }\n"
		res, _ := analyzeNode(t, src)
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
