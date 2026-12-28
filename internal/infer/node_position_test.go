// ABOUTME: Tests the lookups by position: the type, the declaration and the outline an editor asks for.
// ABOUTME: Each case marks the byte asked of with ^ before it, and what it must be declared by with < before it.

package infer_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
)

func positioned(t *testing.T, src string) *infer.NodeFileAnalysis {
	t.Helper()
	a, err := infer.NewNodeProjectIndex(load.INC{}).AnalyzeSource("x.pl", []byte(src))
	if err != nil {
		t.Fatalf("%s: %v", src, err)
	}
	return a
}

func TestTypeAt(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"my $x = 5; print ^$x;", "Int"},
		{"my $x = 5; print $^x;", "Int"},
		{"my $x = 5; my $y = ($x^);", "Int"},
		{"my @a = (1, 2); print ^$a[0];", "Array"},
		{"my %h = (k => 1); print ^$h{k};", "Hash"},
		{"my %h = (k => 1); print ^@h{'k'};", "Hash"},
		{"my $h = {k => 1}; print ^$h->{k};", "HashRef"},
		{"my %h = (k => 1); my $i = 'k'; print $h{^$i};", "Str"},
		{"use v5.36; sub f(^$p, $q = 1) { $p }", "Scalar"},
		{"sub f { return 5 } print ^f();", "Int"},
		{"my $x = 5; # ^$x", ""},
		{"my $s = sub { ^return };", "Any"},
		{"my $s = sub { ^; 1 };", ""},
	} {
		at := strings.Index(c.src, "^")
		a := positioned(t, strings.Replace(c.src, "^", "", 1))
		got := ""
		if typ, ok := a.TypeAt(at); ok {
			got = typ.String()
		}
		if got != c.want {
			t.Errorf("%s: %q, want %q", c.src, got, c.want)
		}
	}
}

func TestDefinitionAt(t *testing.T) {
	for _, src := range []string{ // `<` before `$fh>` is readline's own
		"my <$x = 1; print ^$x;",
		"sub f { my $k = 1; $k } sub g { my <$k = 2; ^$k }",
		"sub f { my <$k = 1; ^$k } sub g { my $k = 2; $k }",
		"my <$x = 1; { my $x = 2; } print ^$x;",
		"my <$x = 1; { my $x = ^$x; }",
		"my $x = 1; { my <$x = $x; print ^$x }",
		"my <$x; if (defined $x) { print ^$x }",
		"my <$x; foreach $x (1, 2) { print ^$x }",
		"foreach my <$x (1, 2) { print ^$x }",
		"my <@a = (1); my $a; print ^$a[0];",
		"my <%h; print ^$h{k};",
		"my <%h; print ^@h{'k'};",
		"my @h; my <$h; print ^$h->[0];",
		"use v5.36; sub f(<$p) { my $q = $p; ^$p }",
		"<sub f { 1 } ^f();",
		"^f(); <sub f { 1 }",
		"package P; sub f { 1 } package Q; <sub f { 2 } ^f();",
		"package P; <sub f { 1 } package Q; sub f { 2 } ^P::f();",
		"use v5.36; <my sub f { 1 } ^f();",
		"my <@a; print ^$#a;",
		"my <@a; print $^#{a};",
		"my <$r; print $#^$r;",
		"my <$r; print $#{^$r};",
		"my <$fh; my $l = <^$fh>;",
		"<sub f { 1 } my @s = sort ^f 1, 2;",
		"<sub f { 1 } my @s = sort(^f 1, 2);",
		"<sub f { 1 } my @s = sort(^f(1, 2));",
		"my <$x; for my $x (^$x) { 1 }",
		"my <$x; my @y = (my $x, ^$x);",
		"my $x; my @y = (my <^$x, $x);",
		"my <$x; my $x = ^$x;",
		"my $x; my <$x = $x; print ^$x;",
		"use v5.40; my <$e; try { 1 } catch ($e) { 1 } print ^$e;",
		"use v5.40; my $e; try { 1 } catch (<$e) { print ^$e }",
		"use v5.36; my <$x; for my ($x, $y) (^$x, 1) { 1 }",
		"print ^$_;",
		"package P; sub f { 1 } package Q; ^f();",
		"^length('x');",
	} {
		clean, at, decl := "", 0, -1
		for _, r := range src {
			switch r {
			case '^':
				at = len(clean)
			case '<':
				if decl >= 0 {
					clean += "<"
					continue
				}
				decl = len(clean)
			default:
				clean += string(r)
			}
		}
		sym, ok := positioned(t, clean).DefinitionAt(at)
		if ok != (decl >= 0) || ok && int(sym.StartByte) != decl {
			t.Errorf("%s: %v at %d (%s), want %d", src, ok, sym.StartByte, sym.Name, decl)
		}
	}
}

func TestOutline(t *testing.T) {
	a := positioned(t, "use v5.36;\npackage P;\nmy $x = 1;\nsub f($p) { if (defined $x) { my $y = $x } }\nsub Q::g { $x = 2 }\nmy sub h { 1 }\n")
	var got []string
	for _, s := range a.Outline() {
		got = append(got, fmt.Sprint(s.Name, "@", s.StartByte))
	}
	want := []string{"P@11", "$x@25", "f@33", "$p@39", "$y@66", "Q::g@78", "h@98"}
	if !slices.Equal(got, want) {
		t.Errorf("%v, want %v", got, want)
	}
}

func TestOutlineRedeclared(t *testing.T) {
	var got []string
	for _, s := range positioned(t, "use v5.40; my $x; my $x = $x; { our $x = 1 } try { 1 } catch ($x) { 1 }\n").Outline() {
		got = append(got, fmt.Sprint(s.Name, "@", s.StartByte))
	}
	if want := []string{"$x@14", "$x@21", "$x@36", "$x@62"}; !slices.Equal(got, want) {
		t.Errorf("%v, want %v", got, want)
	}
	for _, s := range positioned(t, "my @l =\nmy @l = (1);\n").Outline() { // as while the first is typed
		if s.Name != "@l" {
			t.Errorf("%q, want @l", s.Name)
		}
	}
}

// TestUntrustedNames: nothing is known of what has an untrusted name, though the text left gives it a type, and an
// import handed in counts as one psc cannot read.
func TestUntrustedNames(t *testing.T) {
	src := []byte("my $u = undef;\nsub f { undef }\nmy $x = $u + 1;\nmy $y = f() + 1;\nmy $z = undef() + 1;\n")
	count := func(untrusted map[string]bool) int {
		a, err := infer.NewNodeProjectIndex(load.INC{}).AnalyzeBlanked("x.pl", src, untrusted, nil)
		if err != nil {
			t.Fatal(err)
		}
		return len(a.Diagnostics)
	}
	if all, less := count(nil), count(map[string]bool{"u": true, "f": true}); all != 3 || less != 1 {
		t.Errorf("%d diagnostics and %d without the names, want 3 and 1", all, less)
	}
	// what its elements hold and its class are forgotten too
	for _, src := range []string{
		"my @u = (1, 2); my $x = $u[0];",
		"my %u = (k => 1); my $x = $u{k};",
		"package Foo; sub new { bless {}, shift } sub m { 1 } package main; my $u = Foo->new; my $x = $u->m;",
	} {
		for want, untrusted := range map[string]map[string]bool{"Int": nil, "Scalar": {"u": true}} {
			a, err := infer.NewNodeProjectIndex(load.INC{}).AnalyzeBlanked("x.pl", []byte(src+" print $x;"), untrusted, nil)
			if err != nil {
				t.Fatal(err)
			}
			if typ, _ := a.TypeAt(len(src) + 7); typ.String() != want {
				t.Errorf("%s: %s with %v untrusted, want %s", src, typ, untrusted, want)
			}
		}
	}
	a, err := infer.NewNodeProjectIndex(load.INC{}).AnalyzeBlanked("x.pl", []byte("foo 'a', 1;\n"), nil, []load.Unread{{Module: "Gone", Package: "main", Anywhere: true, Reason: "blanked"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Undeclared) != 1 || a.Undeclared[0].Name != "foo" {
		t.Errorf("undeclared %+v, want foo", a.Undeclared)
	}
}
