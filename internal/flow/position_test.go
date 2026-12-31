// ABOUTME: Tests the lookups by position: the type, the declaration and the outline an editor asks for.
// ABOUTME: Each case marks the byte asked of with ^ before it, and what it must be declared by with < before it.

package flow

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
)

func positioned(t *testing.T, src string) *Analysis {
	t.Helper()
	a, err := Analyze("x.pl", []byte(src), cache, load.INC{})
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
		{"my ^$x = 5; $x = 'a';", "Scalar"},
		{"my $x = 5; ^$x = 'a';", "Int"},
		{"my $x = 5; $x ^+ 1.5;", "Num | Inf"},
		{"our $V ^= 'a'; *{\"main::$V\"} = \\$V;", "Str"},
		{"our $V ^= 'a'; *{\"main::$V\"} = \\$V; tie $V, 'T';", "Scalar"},
		{"$SIG{INT} ^= 'IGNORE'; f($V);", "Str"},
		{"package P; our $VERSION ^= 'a'; local $Q::x = 1; 1;", "Str"},
		{"local $Q::x ^= 1; f();", "Int"},
		{"my $x = shift; $x->{a} ^= 'a'; f($x);", "Scalar"},
		{"my @a = (1, 2); print ^$a[0];", "Array"},
		{"my @a = (1, 2); print $a[^0];", "Int"},
		{"my @a = (1, 2); print $a^[0];", "Int"},
		{"my %h = (k => 1); print ^$h{k};", "Hash"},
		{"my %h = (k => 1); print ^@h{'k'};", "Hash"},
		{"my $h = {k => 1}; print ^$h->{k};", "HashRef"},
		{"my %h = (k => 1); my $i = 'k'; print $h{^$i};", "Str"},
		{"use v5.36; sub f(^$p, $q = 1) { $p }", "Scalar"},
		{"sub f { return 5 } print ^f();", "Int"},
		{"my $x = 5; # ^$x", ""},
		{"my $s = sub { ^; 1 };", ""},
		{"use NoSuchModule 'f'; my $x = ^f();", "Scalar"},
		{"use NoSuchModule; my $c = [1]; f ^$c, 5; print $c->[0];", "ArrayRef | Blessed[Ref[Array]]"},
		{"use NoSuchModule; my $c = [1]; f $c, ^5; print $c->[0];", "Int"},
		{"use NoSuchModule; my $c = [1]; f $c, $c = 5; print ^$c;", "Scalar"},
		{"use NoSuchModule; my $c = 1; f ^$c = 's', $c;", ""},
		{"use NoSuchModule; my $c = 1; f $c = 's', ^$c;", ""},
		{"use NoSuchModule; my $c = 1; f $c = [], ^$c->[0];", ""},
		{"use NoSuchModule; my $c = 1; my $d = 2; f $c = 's', ^$d;", "Int"},
		{"sub g { return 5 } sub f { goto ^&g } f();", "Int"},
		{"use feature 'switch'; my $x = 5; given ($x) { when (^$_) { print 1 } }", "Int"},
		{"use feature 'switch'; my $x; given (shift) { when (1) { $x = 5; print ^$x } }", "Int"},
		{"my $x = shift; if ($x->^isa('A')) { f() }", "Scalar"},
		{"my $x = shift; die unless $x->can('^a');", "Str"},
		{"my $x = shift; if (ref($x) ^eq 'A') { f() }", "True | False"},
		{"my $x = 5; if (0) { print ^$x }", ""},
		{"my $h = shift; print $h^->{k};", "Scalar"},
		{"print 1; ^die 2;", "None"},
		{"my $x ^= 5;", "Int"},
		{"^my $x = 5;", "Scalar"},
		{"my %h = (k => 1); print $h{^k};", "Undef | Int"},
		{"sub f { my $s = shift; ^$s }", "Scalar"}, // nobody calls it yet
		{"my $f = sub { my ($s) = @_; ^$s };", "Scalar"},
		{"sub f { my $s = shift; g($s) } sub g { ^$_[0] }", "Array"},
		{"sub f { my $s = shift; ^$s } f(1);", "Int"},
		{"sub f { ^return 5 } f();", "Int"},
		{"my $r = ^qr/a/;", "Regex"},
		{"my $x = shift; if (^defined $x) { 1 }", "True | False"},
		{"my @w = @ARGV; pop @w if (@w ^and !defined $w[-1]);", "Int | False"},
		{"my $x = shift; 1 if ^($x);", "Undef | Str"},
		{"my $x = shift; 1 if (($x == 1 ^|| $x == 2));", "True | False"},
		{"my $x = shift; 1 if ^(($x == 1 || $x == 2));", "True | False"},
		{"my $x = shift; while ((defined $x^)) { 1 }", "True | False"},
		{"my $x = shift; 1 if ^( $x =~ /a/ );", "True | False"},
		{"use Scalar::Util 'blessed'; sub f { 1 if ^blessed($_[0]) }", "Undef | Str"},
		{"use Scalar::Util; sub f { 1 if ^Scalar::Util::looks_like_number($_[0]) }", "True | False"},
		{"use constant ^{ A => 1 };", "HashRef"},
		{"my $x = shift; $x ^or die;", "Undef | Str"},
		{"my @l = (1, 2); my $x; foreach ^$x (@l) {}", "Int"},
		{"our $x; for ^$x (1, 2) {}", "Int"},
		{"my $x = shift; if (^!$x) { 1 }", "True | False"},
		{"my $x = shift; if ($x ^=~ /a/) { 1 }", "True | False"},
		{"my $x = shift; if ($x =~ ^/a/) { 1 }", "True | False"},
		{"my $x = 5; if ($x ^&& 'a') { 1 }", "Str"},
		{"my %h; if (my ($k, $v) ^= each %h) { 1 }", "Int"},
		{"sub f { 5 } eval 'f(1)'; print ^f();", "Int"},
		{"sub f { 5 } eval '*f = sub { [] }'; print ^f();", "List[Scalar...]"},
	} {
		at := strings.Index(c.src, "^")
		a := positioned(t, strings.Replace(c.src, "^", "", 1))
		got := ""
		if typ, ok := a.TypeAt(at); ok {
			got = typ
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

func TestUntrustedNames(t *testing.T) {
	for _, c := range []struct{ src, name, want string }{
		{"my $u = 1; my $x = ^$u;", "u", "Scalar"},
		{"my $u = 1; my $x = ^$u;", "x", "Int"},
		{"our $u = 1; my $x = ^$u;", "u", "Scalar"},
		{"sub f { 1 } my $x = ^f();", "f", "Scalar"},
		{"sub f { 1 } my $x = f(); print ^$x;", "f", "Scalar"},
		{"sub P::f { 1 } my $x = P::f(); print ^$x;", "f", "Scalar"},
		{"my @u = (1, 2); my $x = $u[0]; print ^$x;", "u", "Scalar"},
		{"my %u = (k => 1); my $x = $u{k}; print ^$x;", "u", "Scalar"},
		{"package Foo; sub new { bless {}, shift } sub m { 1 } package main; my $u = Foo->new; my $x = $u->m; print ^$x;", "u", "Scalar"},
	} {
		at := strings.Index(c.src, "^")
		a, err := Options{Untrusted: map[string]bool{c.name: true}}.Analyze("x.pl", []byte(strings.Replace(c.src, "^", "", 1)), cache, load.INC{})
		if err != nil {
			t.Fatal(err)
		}
		got, ok := a.TypeAt(at)
		if !ok {
			got = ""
		}
		if got != c.want {
			t.Errorf("%s: %q without %s, want %q", c.src, got, c.name, c.want)
		}
	}
	a, err := Options{Unread: []load.Unread{{Module: "Gone", Package: "main", Anywhere: true, Reason: "blanked"}}}.Analyze("x.pl", []byte("foo 'a', 1;\n"), cache, load.INC{})
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Undeclared) != 1 || a.Undeclared[0].Name != "foo" || len(a.Undeclared[0].From) != 1 {
		t.Errorf("undeclared %+v, want foo, which Gone may bring", a.Undeclared)
	}
}

// TestLoopQuestions: what the warning on a loop that changes its array asks of the first foreach and of the last call.
func TestLoopQuestions(t *testing.T) {
	for src, want := range map[string]string{
		"my @a; for my $x (@a) { $x = 1; die }":             "writes, leaves",
		"my @a; for my $x (@a) { print $x; exit }":          "leaves",
		"my @a; for my $x (@a) { chomp $x; print 1 }":       "writes",
		"my @a; for (@a) { s/a/b/; print 1 }":               "writes",
		"my @a; for (@a) { /a/; print 1 }":                  "",
		"my @a; for my $x (@a) { s/a/b/ for $x; print 1 }":  "writes",
		"my @a; for my $x (@a) { my $x = 2; print 1 }":      "",
		"my @a; $_++ for @a; print 1":                       "writes",
		"my @a; for my ($x, $y) (@a) { $y++; print 1 }":     "writes",
		"my @a; for my $x (@a) { sub { $x = 1 }; print 1 }": "writes",
		"sub f { return 1 }":                                "leaves",
		"use Carp; croak('x');":                             "leaves",
	} {
		a := positioned(t, src)
		var got []string
		leaves := false
		a.names.each(a.SPPF.Root(), func(n node) {
			if r, ok := a.Settled(n); ok && n.Readings() > 0 && (strings.HasPrefix(rule(n, r), "bare_statement_for ") || rule(n, r) == "sideff ::= expr KW_FOR condition") {
				if a.WritesLoopVar(n) && len(got) == 0 {
					got = append(got, "writes")
				}
			}
			leaves = leaves || a.NeverReturns(n)
		})
		if leaves {
			got = append(got, "leaves")
		}
		if got := strings.Join(got, ", "); got != want {
			t.Errorf("%s: %q, want %q", src, got, want)
		}
	}
	src := "my @a; push @a, 1;"
	a := positioned(t, src)
	named := 0
	a.names.each(a.SPPF.Root(), func(n node) {
		if name, at := a.NameOf(n); name == "@a" && at == (cst.Span{Start: 3, End: 5}) && n.Span().Start == 12 {
			named++
		}
	})
	if named == 0 {
		t.Errorf("%s: no node names the @a declared at 3", src)
	}
}
