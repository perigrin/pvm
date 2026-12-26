// ABOUTME: Attribute arguments read as text, numbers and versions before a concatenation, shifts in quoted code.
// ABOUTME: Each program's verdict, and each argument, is perl 5.42.0's, recorded by running it.

package forest_test

import (
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/lexer"
)

// perlRow is a program and whether perl -c accepts it.
type perlRow struct {
	src  string
	perl bool
}

// agree parses each program and compares the verdict with perl's; differs says why one may differ.
func agree(t *testing.T, before string, rows []perlRow, differs map[string]string) {
	t.Helper()
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range rows {
		src := []byte(before + c.src + "\n")
		f, ref := forest.Parse(tab, src, load.Load(src).Scope())
		if accepts := f != nil; (accepts != c.perl) != (differs[c.src] != "") {
			t.Errorf("%q: accepted %v (%+v), perl %v, listed as differing %q", c.src, accepts, ref, c.perl, differs[c.src])
		}
	}
}

// handlers let perl accept any attribute, so its verdict is on the syntax.
const handlers = "sub MODIFY_CODE_ATTRIBUTES {()} sub MODIFY_SCALAR_ATTRIBUTES {()} " +
	"sub MODIFY_ARRAY_ATTRIBUTES {()} sub MODIFY_HASH_ATTRIBUTES {()} "

// TestAttributeText: an attribute's argument is one text to its closing bracket.
func TestAttributeText(t *testing.T) {
	agree(t, handlers, []perlRow{
		{`my $x :Foo(1,2); 1;`, true},
		{`my $x :Foo(1, 2) = 3; 1;`, true},
		{`my ($x, $y) :Foo(a => 1, "b") ; 1;`, true},
		{`sub t :Foo(startup => 1) { } 1;`, true},
		{`sub t :Foo(CODE,BEGIN) { } 1;`, true},
		{`sub t :Foo(CODE) { } 1;`, true},
		{`sub t :Foo(^foo$) { } 1;`, true},
		{`sub t :Foo(it's) { } 1;`, true},
		{`sub t :Foo(a "b) { } 1;`, true},
		{`sub t :Foo(a (b) c) { } 1;`, true},
		{`sub t :Foo(a \) c) { } 1;`, true},
		{`sub t :Foo(a \( c) { } 1;`, true},
		{`sub t :Foo() { } 1;`, true},
		{`sub t :Foo( ) { } 1;`, true},
		{`sub t :Foo(#x) { } 1;`, true},
		{"sub t :Foo(a\nb) { } 1;", true},
		{"sub t :Foo(\nit's\n) { } 1;", true},
		{`sub t :Foo(<<E) { } 1;`, true},
		{`sub t :Foo(s/a/) { } 1;`, true},
		{`sub t :Foo($x{1}, @y) { } 1;`, true},
		{`sub t :Foo({) { } 1;`, true},
		{`sub t :Foo(a) :Bar(b, c) { } 1;`, true},
		{`sub t :Foo(a, b) Bar(b, c) { } 1;`, true},
		{`sub t :Foo(1,2) :lvalue { my $x } 1;`, true},
		{`sub t :lvalue :Foo(1,2) { my $x } 1;`, true},
		{`sub t :Foo(1,2) :prototype($$) { } t 1, 2; 1;`, true},
		{`sub t :prototype($$) :Foo(1,2) { } t 1, 2; 1;`, true},
		{`sub t : Foo (1,2) { } 1;`, false},
		{`sub t :Foo (1,2) { } 1;`, false},
		{`my $s = sub :Foo(1,2) { 1 }; 1;`, true},
		{`my $s = sub :Foo(a) { 1 }; 1;`, true},
		{`our $x :Foo(1,2); 1;`, true},
		{`my @x :Foo(=> ,); 1;`, true},
		{`my %x :Foo(//); 1;`, true},
		{`sub t :Foo(=pod) { } 1;`, true},
		{"sub t :Foo(\n=pod\n\nx)\n\n=cut\n) { } 1;", false},
		{`sub t :Foo(__END__) { } 1;`, true},
		{`sub t :Foo(1,2 { } 1;`, false},
		{`sub t :Foo(1,2)x { } 1;`, false},
		{`sub t :Foo(1,2); 1;`, true},
		{`use v5.36; sub t :Foo(1,2) ($x, $y) { } 1;`, true},
		{`use feature 'class'; no warnings; class A 1.2 { } class B :isa(A 1.2) { } 1;`, true},
		{`use feature 'class'; no warnings; class A 1.2 { } class B :isa( A  1.2 ) { } 1;`, true},
		{`use feature 'class'; no warnings; class B :isa(1) { } 1;`, false},
		{`use feature 'class'; no warnings; class B :isa("A") { } 1;`, false},
		{`use feature 'class'; no warnings; class A { field $x :param(y); field $z :param; } 1;`, true},
		{`use feature 'class'; no warnings; class A { field $x :param(a,b); } 1;`, true},
		{`use feature 'class'; no warnings; class A { field $x :reader(zz) = 1; } 1;`, true},
		{`use feature 'class'; no warnings; class A { method m :Foo(1,2) { } } 1;`, false},
		{"my $x = v1.2.3.\n4; 1;", true},
		{`my $x = v1.2.3."a"; 1;`, true},
		{`my $x = v1.2."a"; 1;`, true},
		{`my $x = v1."a"; 1;`, true},
		{`my $c; $c ? my $x : foo(1,2);`, false},
		{`my $c; $c ? (my $x) : foo(1); sub foo {} 1;`, true},
		{`my $c; $c ? my $x : 1; 1;`, true},
		{`my $c; $c ? (my ($x)) : foo(1,2); sub foo {} 1;`, true},
		{`my $x :s(1,2); 1;`, true},
		{`my $x :y(1,2)=3; 1;`, true},
		{`my $x :q(a); 1;`, true},
		{`sub t :y(1,2) {} 1;`, true},
		{`my $s = sub :y(1,2) {}; 1;`, true},
		{`our $x :Foo(1,2) = 3; 1;`, true},
		{`use feature 'state'; state $x :Foo(1,2); 1;`, true},
		{`use feature 'state'; state $x :Foo(1,2) = 4; 1;`, true},
		{`{ use feature 'state'; state $x :Foo(1,2); } sub state {} my $c; $c ? state($c) : foo(1,2); sub foo {} 1;`, true},
		{`sub state {} my $c; $c ? state($c) : foo(1,2); sub foo {} 1;`, true},
		{`sub state {} my $c; my @a = $c ? state($c, 1) : foo("a,b", 2); sub foo {} 1;`, true},
		{`sub field {} my $c; $c ? field($c) : foo(1,2); sub foo {} 1;`, true},
		{`my $o; my $c; $c ? $o->my($c) : foo(1,2); sub foo {} 1;`, true},
		{`my $o; my $c; $c ? $o->our : foo(1,2); sub foo {} 1;`, true},
		{`my %h; my $c; $c ? $h{my} : foo(1,2); sub foo {} 1;`, true},
		{`my $c; $c ? &my($c) : foo(1,2); sub foo {} sub my {} 1;`, true},
		{`sub my { 1 } my $x; 1;`, true},
		{`sub t :isa(a,b) {} 1;`, true},
		{`sub t :isa(a 1.2) {} 1;`, true},
		{`my $x :isa(a,b); 1;`, true},
		{`my $x :prototype(a,b); 1;`, true},
		{`my $x :if(1); 1;`, true},
		{`my $x :Foo if(1); 1;`, true},
		{`my $x: Foo(1,2) Bar : Baz(3,4); 1;`, true},
		{"my $x\n:\nFoo(1,2)\n=\n3; 1;", true},
		{`my ($x, undef, @y) :Foo(1,2) = 1; 1;`, true},
		{`my $x :Foo(1,2)Bar(3,4); 1;`, false},
		{`(my $x :Foo(1,2)) = 3; 1;`, true},
		{`my $x :Foo(1,2) // 3; 1;`, true},
		{`my $x :Foo(1,2) || 3; 1;`, true},
		{`my $x :Foo // 3; 1;`, true},
		{`my $x :Foo = 1 / 2; my $y = 3 / 4; 1;`, true},
		{`my $x :Foo(1,2) if 1; 1;`, true},
		{`my sub t :Foo(1,2) {} 1;`, true},
		{`my ($x) :Foo(a\)b,c); 1;`, true},
		{`use feature 'declared_refs', 'refaliasing'; no warnings; my \$x :Foo(1,2); 1;`, true},
		{`use feature 'declared_refs', 'refaliasing'; no warnings; my (\$x) :Foo(1,2); 1;`, true},
		{`sub t :prototype($$) :Foo(;$) {} t 1, 2; 1;`, true},
		{`sub t :Foo($) :Bar() {} t 1, 2; 1;`, true},
		{`sub t :Foo() {} t 1, 2; 1;`, true},
		{`sub t :Foo() {} my @a = (t + 1, 2); 1;`, true},
		{`sub t :prototype() {} my @a = (t + 1, 2); t 1; 1;`, false},
		{`sub t($$) :Foo($) {} t 1, 2; 1;`, true},
		{`sub t :prototype($) lvalue { my $x } 1;`, true},
		{"my $x :Foo\n# c\n(1,2); 1;", false},
		{"my $x :Foo(1,2)\n# c\n= 3; 1;", true},
		{"my $x :Foo(1,2)\n\n=pod\n\nx\n\n=cut\n\n= 3; 1;", false},
		{`use feature 'class'; no warnings; class A { field $x :reader(get_z); } A->new->get_z; 1;`, true},
		{`use feature 'class'; no warnings; class A { field @x :reader( zz ); } 1;`, true},
		{`use feature 'class'; no warnings; class A 1.2 { } class B :isa(A 1.2) { field $x :param(y) = 3; method m { $x } } 1;`, true},
		{`use feature 'class'; no warnings; class A 1.2 { } class B 3 :isa(A) { field $x :param(s) :reader; } 1;`, true},
		{`use feature 'class'; no warnings; class A { field $x :param(m) //= 3; } 1;`, true},
		{`use feature 'class'; no warnings; class A { field $x :param(m) ||= 3; } 1;`, true},
		{`use feature 'class'; no warnings; class A { field $x :param(m); field $y = $x ? 1 : f(1,2); } sub f {} 1;`, true},
		{`my $x :Foo(; 1;`, false},
		{`my $x :Foo(\`, false},
		{`sub t :Foo(`, false},
		{`use feature 'class'; no warnings; class A { field $x :param //= 1; } 1;`, true},
		{`my $x :Foo (1); 1;`, false},
		{`sub t :prototype(&@) :Foo($) {} t { 1 } 2; 1;`, true},
		{`sub t :Foo($) :prototype(&@) {} t { 1 } 2; 1;`, true},
		{`my sub t :prototype(&@) :Foo($) {} t { 1 } 2; 1;`, true},
		{`sub t :Foo(&@) {} t { 1 } 2; 1;`, false},
		{`my $x :Foo(a (b, c) \( d); 1;`, true},
		{`our $x :Foo(a (b, c) \( d); 1;`, true},
		{`use feature 'state'; state $x :Foo(a (b, c) \( d); 1;`, true},
		{`my $s = sub :Foo(a (b, c) \( d) { 1 }; 1;`, true},
		{`use feature 'class'; no warnings; class A { field $x :param(a (b, c) \( d); } 1;`, true},
		{`my $x :Foo(a (b, c); 1;`, false},
		{`our $x :Foo(a (b, c); 1;`, false},
		{`use feature 'state'; state $x :Foo(a (b, c); 1;`, false},
		{`my $s = sub :Foo(a (b, c) { 1 }; 1;`, false},
		{`use feature 'class'; no warnings; class A { field $x :param(a (b, c); } 1;`, false},
	}, map[string]string{
		`use feature 'class'; no warnings; class A { method m :Foo(1,2) { } } 1;`: "attribute names are not checked",
		"my $x :\n\n=pod\n\nx\n\n=cut\n\nFoo(1,2) = 3; 1;":                        "pod where perl reads an operator",
	})

	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	// What perl passed the MODIFY_*_ATTRIBUTES handler, one string for each attribute.
	for _, c := range []struct {
		src  string
		args []string
	}{
		{"sub t :Foo(1,2) {}", []string{"Foo(1,2)"}},
		{"sub t :Foo(startup => 1) {}", []string{"Foo(startup => 1)"}},
		{"sub t :ATTRX(CODE,BEGIN) {}", []string{"ATTRX(CODE,BEGIN)"}},
		{"sub t :Regex(^foo$) {}", []string{"Regex(^foo$)"}},
		{"sub t :Foo(a \\) c) {}", []string{"Foo(a \\) c)"}},
		{"sub t :Foo(a (b) c) {}", []string{"Foo(a (b) c)"}},
		{"sub t :Foo() {}", []string{"Foo()"}},
		{"sub t :Foo {}", []string{"Foo"}},
		{"sub t :y(1,2) {}", []string{"y(1,2)"}},
		{"sub t :Foo(1,2) :Bar(#x) {}", []string{"Foo(1,2)", "Bar(#x)"}},
		{"sub t :Foo(a, b) Bar(b, c) {}", []string{"Foo(a, b)", "Bar(b, c)"}},
		{"sub t :Foo(\nit's\n) {}", []string{"Foo(\nit's\n)"}},
		{"my $x :Foo(1,2) = 3;", []string{"Foo(1,2)"}},
		{"my ($x) :Foo(<<E) Bar;", []string{"Foo(<<E)", "Bar"}},
		{"my $x :s(1,2) = 3;", []string{"s(1,2)"}},
		{"our @x :Foo($x{1}, @y);", []string{"Foo($x{1}, @y)"}},
		{"use feature \"state\"; state $x :Foo(1,2);", []string{"Foo(1,2)"}},
	} {
		var got []string
		src := []byte(c.src)
		stream, _ := lex.Lex(src, tab.Tokens)
		for i, tok := range stream.Raw {
			switch text := string(src[tok.Start:tok.End]); {
			case tok.AttrName:
				got = append(got, text)
			case tok.Kind == lexer.Prototype && stream.Raw[i-1].AttrName:
				got[len(got)-1] += text
			}
		}
		if !slices.Equal(got, c.args) {
			t.Errorf("%q: attributes %q, perl %q", c.src, strings.Join(got, "|"), strings.Join(c.args, "|"))
		}
	}
}

// TestNumberBeforeConcat: a number or a version ends before a . it cannot take.
func TestNumberBeforeConcat(t *testing.T) {
	const constant = "assigning to a constant is not checked"
	agree(t, "", []perlRow{
		{`my $x = 0x30.""; 1;`, true},
		{`my $x = 0x30 . ""; 1;`, true},
		{`my $x = 0x30.5; 1;`, true},
		{`my $x = 0b11.""; 1;`, true},
		{`my $x = 0b11."x"; 1;`, true},
		{`my $x = 017.""; 1;`, true},
		{`my $x = 0o17.""; 1;`, true},
		{`my $x = 0x30.$0; 1;`, true},
		{`my $x = 0x30.q(a); 1;`, true},
		{`my $x = 0x1.8p3; 1;`, true},
		{`my $x = 0x1.8; 1;`, true},
		{`my $x = 0x1.f; 1;`, true},
		{`my $x = 0x1.f(); 1;`, true},
		{`my $x = 0x1.f."a"; 1;`, true},
		{`my $x = 0x1..0x3; 1;`, true},
		{`my @x = (0x1..0x3); 1;`, true},
		{`my $x = 0b1.1; 1;`, true},
		{"my $x = 0x30.\n4; 1;", true},
		{"my $x = 1.2.3.\n4; 1;", true},
		{"my $x = 1.2.3 .\n4; 1;", true},
		{`my $x = 1.2.3."a"; 1;`, true},
		{`my $x = 1.2.3.$0; 1;`, true},
		{"my $x = 1.2.3.4.\n5; 1;", true},
		{`my $x = 1.2."a"; 1;`, true},
		{"my $x = 1.2.\n4; 1;", true},
		{`my $x = 1."a"; 1;`, false},
		{"my $x = 1.\n4; 1;", false},
		{`my @x = 1.2.3..5; 1;`, true},
		{`my $x = 1.2.3. 4; 1;`, true},
		{"my $x = 1.2.3.#c\n4; 1;", true},
		{"my $x = 1.2_3.4.\n5; 1;", true},
		{`my $x = 1.2.3.x; 1;`, true},
		{`my $x = 1e3.""; 1;`, true},
		{`my $x = 1e3."a"; 1;`, true},
		{`my $x = 1.5e3."a"; 1;`, true},
		{`my $x = 1e3.4; 1;`, true},
		{"my $x = 1e3.\n4; 1;", true},
		{`my $x = 0x1p3."a"; 1;`, true},
		{`my $x = 0x1.8p3."a"; 1;`, true},
		{`my $x = 0x1.8p-3."a"; 1;`, true},
		{`my $x = 0x1.8p3.5; 1;`, true},
		{`my $x = 0x1.p3; 1;`, true},
		{`my $x = 0x1.p; 1;`, true},
		{`my $x = 0x1._8p3; 1;`, true},
		{`my $x = 0x1.gp3; 1;`, true},
		{`my $x = 0b1.1p3; 1;`, true},
		{`my $x = 01.1p0; 1;`, true},
		{`my $x = 0_.4p1; 1;`, true},
		{`my $x = 00.5; 1;`, true},
		{`my $x = 0.5."a"; 1;`, true},
		{`my $x = 0."a"; 1;`, false},
		{"my $x = 0.\n4; 1;", false},
		{`my $x = .5."a"; 1;`, true},
		{`my $x = 1_000.5; 1;`, true},
		{`my $x = 1.2.3."a"."b"; 1;`, true},
		{`my $x = 1.2.3.""x2; 1;`, true},
		{`my $x = 0x30.""x2; 1;`, true},
		{`my $x = 1.2.3.v4; 1;`, true},
		{`my $x = 1.2.3.-4; 1;`, true},
		{`my $x = 0x3.-4; 1;`, true},
		{`my $x = 0x3.0x4; 1;`, true},
		{`my $x = 0x3.0b1; 1;`, true},
		{`my @x = (0x3..0x4); 1;`, true},
		{`my @x = (1e3..2e3); 1;`, true},
		{`my @x = (1.2..2); 1;`, true},
		{`my @x = (0x3...0x4); 1;`, true},
		{`my @x = (1.2.3..4); 1;`, true},
		{`my @x = (1.2.3...4); 1;`, true},
		{`my $x = 0x1.8.8; 1;`, true},
		{`my $x = 07.8; 1;`, true},
		{`my $x = 07.1.2; 1;`, true},
		{`my $x = 0b1.f(); 1;`, true},
		{`my $x = 0x30 .""; 1;`, true},
		{`my %h = (0x30.""=>1); 1;`, true},
		{`my $x .= 0x30.""; 1;`, true},
		{`my $x = $h{0x30.""}; 1;`, true},
		{`print 0x30."\n"; 1;`, true},
		{`my $x = 1.2.3.=4; 1;`, false},
		{`my $x = 1.2.3 .=4; 1;`, false},
		{`my $x = 0x3.=4; 1;`, false},
	}, map[string]string{
		`my $x = 1.2.3.=4; 1;`:  constant,
		`my $x = 1.2.3 .=4; 1;`: constant,
		`my $x = 0x3.=4; 1;`:    constant,
	})

	// The values tell where perl ends each: 0x30.5 is 48 . 5, 0x1.8p3 is 12, 0x1.f is 1 . "f".
	for _, c := range []struct{ src, number, value string }{
		{`0x30.5`, "0x30", "485"},
		{`0x1.8p3`, "0x1.8p3", "12"},
		{`0x1.8`, "0x1", "18"},
		{`1e3.4`, "1e3", "10004"},
		{`017.1`, "017", "151"},
		{`0b1.1p1`, "0b1.1p1", "3"},
		{`0x1.f`, "0x1", "1f"},
		{`0x1x5.6`, "0x1", "11111"},
	} {
		raw := lexer.Tokenize([]byte(c.src))
		if got := c.src[raw[0].Start:raw[0].End]; got != c.number {
			t.Errorf("%s: the number is %s, want %s (perl's value %s)", c.src, got, c.number, c.value)
		}
	}
}

// TestShiftInQuotedCode: << after a term shifts in the code a string or a pattern holds too.
func TestShiftInQuotedCode(t *testing.T) {
	agree(t, "", []perlRow{
		{`$_=1; s/a/1<<6/e; 1;`, true},
		{`$_=1; s/a/$x<<6/e; 1;`, true},
		{`$_=1; s{a}{ord($1)<<6}e; 1;`, true},
		{`my $x = "@{[ 1<<6 ]}"; 1;`, true},
		{`my $x = "@{[ 1 << 6 ]}"; 1;`, true},
		{`my $x = "@{[ $0<<6 ]}"; 1;`, true},
		{`my $x = "@{[ $0<<E ]}"; 1;`, true},
		{`my $x = "@{[ f()<<6 ]}"; 1;`, true},
		{`my $x = "${\ (1<<6)}"; 1;`, true},
		{`my $x = "$y[1<<6]"; 1;`, true},
		{`my $x = "$y{1<<6}"; 1;`, true},
		{"my $x = \"a @{[ 1<<E ]}\nb\nE\n\"; 1;", true},
		{"my $x = \"@{[ <<E ]}\nb\nE\n\"; 1;", true},
		{`my $x = qq{@{[ 1<<6 ]}}; 1;`, true},
		{"my $x = `@{[ 1<<6 ]}`; 1;", true},
		{`/@{[ 1<<6 ]}/; 1;`, true},
		{`/(?{ 1<<6 })/; 1;`, true},
		{`/(??{ 1<<6 })/; 1;`, true},
		{`/a(?{ $x<<6 })b/; 1;`, true},
		{`qr/(?{ 1<<6 })/; 1;`, true},
		{`m{(?{ 1<<6 })}x; 1;`, true},
		{`s/(?{ 1<<6 })/b/; 1;`, true},
		{"my $x = <<E; 1;\n@{[ 1<<6 ]}\nE\n", true},
	}, nil)
}

// TestAttributeArgumentIsNoEmptyPrototype: `:Foo()` makes no constant of its sub, so an operand follows a call of it,
// and `:prototype()` does wherever it stands in the list.
func TestAttributeArgumentIsNoEmptyPrototype(t *testing.T) {
	agree(t, handlers, []perlRow{
		{`sub t :Foo() { 1 } my @l = (t /a/, 1);`, true},
		{`sub t :Foo() { 1 } my @l = (t /a b'/, 1);`, true},
		{`sub t :Foo() { 1 } my @l = (t <STDIN>, 1);`, true},
		{`sub t :Bar() :Foo(1) { 1 } my @l = (t /a/, 1);`, true},
		{`sub t :Foo( ) { 1 } my @l = (t /a/, 1);`, true},
		{`use v5.36; sub t :Foo() ($x) { $x } my @l = (t /a/, 1);`, true},
		{`sub t :Foo() { 1 } my $x = t / 2; 1;`, false},
		{`sub t :Foo(1) :prototype() { 1 } my $x = t / 2; my $y = 1 / 2;`, true},
		{`sub t :Foo() :prototype() { 1 } my $x = t / 2; my $y = 1 / 2;`, true},
		{`sub t :Foo() :prototype($) { 1 } my @l = (t /a/, 1);`, true},
		{`sub t :prototype() :Foo() { 1 } my $x = t / 2; my $y = 1 / 2;`, true},
		{`sub t :prototype() :Foo(1) { 1 } my $x = t / 2; my $y = 1 / 2;`, true},
		{`sub t :prototype($) :Foo() { 1 } my @l = (t /a/, 1);`, true},
		{`sub t() :Foo(1) { 1 } my $x = t / 2; my $y = 1 / 2;`, true},
		{`sub t($) :Foo() { 1 } my @l = (t /a/, 1);`, true},
		{"sub t :Foo(1) :prototype(\n) { 1 } my $x = t / 2; my $y = 1 / 2;", true},
		{`sub t :lvalue :Foo() { my $x } my @l = (t /a/, 1);`, true},
		{`my sub t :Foo() { 1 } my @l = (t /a/, 1);`, true},
		{`my sub t :Foo(1) :prototype() { 1 } my $x = t / 2; my $y = 1 / 2;`, true},
		{`sub t :Foo() { 1 } my @l = (t { a => 1 }, 1);`, true},
		{`sub t :Foo(); my @l = (t /a/, 1);`, true},
		{`sub t :prototype() { 1 } sub u :Foo() { 1 } my $x = t / 2; my @l = (u /a/, 1);`, true},
		{`sub t :Foo() Bar(1) { 1 } my @l = (t /a/, 1);`, true},
		{`sub t :Foo() prototype() { 1 } my $x = t / 2; my $y = 1 / 2;`, true},
		{`sub t($) :prototype() { 1 } my $x = t / 2; my $y = 1 / 2;`, true},
	}, map[string]string{
		`sub t($) :prototype() { 1 } my $x = t / 2; my $y = 1 / 2;`: "noteConstSub reads the first prototype",
	})
	// perl passes t the hash or the call: (t %h, 1) is t(%h, 1), no modulus.
	for _, operand := range []string{"%h", "&t"} {
		src := []byte("sub t :Foo() { 1 } my %h; my @l = (t " + operand + ", 1);")
		at := strings.LastIndex(string(src), operand)
		for _, tok := range lex.Tokenize(src) {
			if tok.Start == at && tok.Kind == lexer.Operator {
				t.Errorf("%s: %s is an operator after t", src, operand[:1])
			}
		}
	}
}
