// ABOUTME: Forms the last seven refused core library modules use, parsed: a v-string after a package or class name, a
// ABOUTME: hash after a word operator, a shift in s///e code. Each program's verdict is perl 5.42.0's, recorded with perl -c.

package forest_test

import (
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/chart/recognize"
)

// TestCoreLexerPrograms: the chart accepts each program perl accepts and refuses each it refuses, but where differs
// says why not.
func TestCoreLexerPrograms(t *testing.T) {
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	why := map[string]string{
		"attribute": "attribute names are not checked",
		"code":      "the code of an s///e is not parsed",
	}
	for _, c := range []struct {
		src     string
		perl    bool
		differs string // a key of why
	}{
		{`package Foo v6.0.2; 1;`, true, ""},
		{`package Foo v6.0.2 { 1; }`, true, ""},
		{`package Foo v6; 1;`, false, ""},
		{`package Foo 6.0.2; 1;`, false, ""},
		{`package Foo::Bar v1.2.3_4; 1;`, false, ""},
		{`use strict v1.0.0; 1;`, true, ""},
		{`package Foo v6x; 1;`, false, ""},
		{`package v6; 1;`, true, ""},
		{`package Foo v6.; 1;`, false, ""},
		{`use feature 'class'; class Foo v6.0.2; field $x; 1;`, true, ""},
		{`use feature 'class'; class Foo v6.0.2 { field $x; }`, true, ""},
		{`use feature 'class'; class Foo 1.2 { } class Bar :isa(Foo 1.2) { }`, true, ""},
		{`use feature 'class'; class Foo v1.2.3 { } class Bar :isa(Foo v1.2.3) { }`, true, ""},
		{`use feature 'class'; class Foo 1.2 { } class Bar :isa(Foo) { }`, true, ""},
		{`sub f : lvalue method { 1 }`, true, ""},
		{`my $x = $y or {}; 1;`, true, ""},
		{`my $x; $x or {}; 1;`, true, ""},
		{`my $x; $x or { a => 1 }; 1;`, true, ""},
		{`my $x; $x and {}; 1;`, true, ""},
		{`my $x; $x xor {}; 1;`, true, ""},
		{`my $x; not {}; 1;`, true, ""},
		{`my $x; $x or { print 1 }; 1;`, true, ""},
		{`my $x; $x or { print 1; print 2 }; 1;`, false, ""},
		{`my $x; $x or { $x, 1 }; 1;`, true, ""},
		{`my $x; $x or { %$x }; 1;`, true, ""},
		{`my $x; $x or { %$x, a => 1 }; 1;`, true, ""},
		{`my $x; $x or +{ a => 1 }; 1;`, true, ""},
		{`my $x; $x || { a => 1 }; 1;`, true, ""},
		{`my $x; $x || {}; 1;`, true, ""},
		{`my $x; $x = $x // {}; 1;`, true, ""},
		{`sub t { my %o = %{ shift or {} }; 1 }`, true, ""},
		{`sub t { return shift or {}; }`, true, ""},
		{`sub t { my $x = (shift or {}); 1 }`, true, ""},
		{`my $x; not { a => 1 }; 1;`, true, ""},
		{`my $x; $x or { a, 1 }; 1;`, true, ""},
		{`my $x; $x or { "a", 1 }; 1;`, true, ""},
		{`my $x; $x or { lc("a") => 1 }; 1;`, true, ""},
		{`my $x; $x or { map { $_ => 1 } 1 }; 1;`, true, ""},
		{`my $x; $x or {;}; 1;`, false, ""},
		{`my $x; $x or { foo => 1 } { 2 }; 1;`, false, ""},
		{`$_ = "a"; s/a/1<<6/e; 1;`, true, ""},
		{`$_ = "a"; s/a/1<<6/ge; print 1;`, true, ""},
		{`$_ = "a"; s{a}{1<<6}e; print 1;`, true, ""},
		{`$_ = "a"; s{(.)}{ord($1)<<6 | 1}gex; print 1;`, true, ""},
		{`$_ = "a"; s/(.)/$x<<6/e; 1;`, true, ""},
		{`$_ = "a"; s/(.)/$x << 6/e; 1;`, true, ""},
		{`$_ = "a"; s/(.)/$x<<"a"/e; 1;`, true, ""},
		{`$_ = "a"; s/a/1<<6/; 1;`, true, ""},
		{`$_ = "a"; s/a/<<6/e; 1;`, false, "code"},
		{"$_ = \"a\"; s/a/<<E . \"b\"/e;\nE\n1;", true, ""},
		{"$_ = \"a\"; s{a}{<<E . \"b\"}e;\nE\n1;", true, ""},
		{"$_ = \"a\"; s{a}{<<E\nE\n}e; 1;", true, ""},
		{`$_ = "a"; s/a/(1)<<E/e; 1;`, true, ""},
		{`$_ = "a"; s/a/$h{a}<<2/e; 1;`, true, ""},
		{`$_ = "a"; s/a/$h[1]<<2/e; 1;`, true, ""},
		{`$_ = "a"; s/a/foo()<<2/e; 1;`, true, ""},
		{`$_ = "a"; s/a/$a <<2/e; 1;`, true, ""},
		{`$_ = "a"; s/a/ 0x1f<<2/e; 1;`, true, ""},
		{`$_ = "a"; s/a/ time<<2/e; 1;`, true, ""},
		{"$_ = \"a\"; s/a/ time<<E/e;\nE\n1;", false, ""},
		{"$_ = \"a\"; s/a/ print<<E/e;\nE\n1;", true, ""},
		{"$_ = \"a\"; s/a/ 1<<E/e;\nE\n1;", false, ""},
		{`$_ = "a"; s/a/ "$x<<E"/e; 1;`, true, ""},
		{`$_ = "a"; s/a/ $#x<<2/e; 1;`, true, ""},
		{`$_ = "a"; s/a/ $x++<<2/e; 1;`, true, ""},
		{"$_ = \"a\"; s/a/ $x=~<<E/e;\nE\n1;", true, ""},
		{`my $h = { a => 1 }; print 1 if {}; 1;`, true, ""},
		{`my $x; $x x {}; 1;`, true, ""},
		{`my $x; $x eq { a => 1 }; 1;`, true, ""},
		{`my $x; $x cmp {}; 1;`, true, ""},
		{`my $x; print 1 for { a => 1 }; 1;`, true, ""},
		{`my $x; print 1 unless { $x, 1 }; 1;`, true, ""},
		{`my $x; $x and { %$x } or {}; 1;`, true, ""},
		{`sub or {1} 1;`, true, ""},
		{`my %h = (or => {}, and => {}); $h{or} {1}; 1;`, true, ""},
		{`my $x; $x->or {}; 1;`, false, ""},
		{`my $x; $x->{or}{a}; 1;`, true, ""},
		{`if (1) {} { 1 } 1;`, true, ""},
		{`package Foo v01.2.3; 1;`, false, ""},
		{`package Foo v1.2345.6; 1;`, false, ""},
		{`package Foo v1.2; 1;`, false, ""},
		{`package Foo v1.2.3: 1;`, false, ""},
		{`package Foo v1.2.3{ 1 }`, true, ""},
		{`package Foo v1.2.3 1; 1;`, false, ""},
		{`{ package Foo v1.2.3 } 1;`, true, ""},
		{`use feature 'class'; class A 1.2 { } class Foo v1.2.3 :isa(A 1.0) { field $x; }`, true, ""},
		{`sub foo {1} foo(bar 1); 1;`, false, ""},
		{`sub f :lvalue(Foo 1) {1} 1;`, false, "attribute"},
		{`$_ = 1; s{(\d)(\d)}{chr(ord($1)<<6&0xC0|ord($2)&0x3F)}eg; #};`, true, ""},
		{`$_ = 1; s/a/"@{[ 1<<E ]}"/e; my $E = 1;`, true, ""},
		{`my $s = "@{[ 1<<2 ]}"; 1;`, true, ""},
		{"my $s = \"@{[ $x<<E ]}\";\n1;\n2;", true, ""},
		{"$_ = 1; s{a}{# <<E\n1}ex; 1;", true, ""},
		{"$_ = 1; s{a}{\"<<E\"}ex;\n1;", true, ""},
		{"$_ = 1; s{a}{q(<<E)}ex;\n1;", true, ""},
		{`use feature "isa"; my $x; $x isa Foo; 1;`, true, ""},
	} {
		f, ref := forest.Parse(tab, []byte(c.src+"\n"), load.Load([]byte(c.src+"\n")).Scope())
		if accepts := f != nil; (accepts != c.perl) != (why[c.differs] != "") {
			t.Errorf("%q: accepted %v (%+v), perl %v, listed as differing %q", c.src, accepts, ref, c.perl, c.differs)
		}
	}
}
