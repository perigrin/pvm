// ABOUTME: The parse shape shapeOf derives from a prototype string.
// ABOUTME: Every claim here was measured against perl 5.42.0 before it was encoded.

package tpm

import "testing"

// TestShapeDerivedFromPrototype: shape is DERIVED, never stored.
//
// A stored shape enum would be a second copy of one fact, and it does not fit
// either: `(;$)` is zero-or-one, and a leading `&` changes what is legal at
// the call site without changing arity. The string carries both; an enum has
// a slot for neither.
//
// Measured on perl 5.42.0:
//
//	sub np  { }        np(1,2,3)     -> np(1, 2, 3)        swallows the list
//	sub one ($) { }    one 1, 2      -> (one(1), '???')    takes one term
//	sub nil () { }     nil + 1       -> nil() + 1          takes none
func TestShapeDerivedFromPrototype(t *testing.T) {
	for _, c := range []struct {
		proto string
		want  string
	}{
		{"", "list"},      // no prototype: a list operator
		{"()", "niladic"}, // takes nothing
		{"($)", "unary"},  // one term
		{"(;$)", "unary"}, // zero or one, still unary at the call
		{"($$)", "list"},  // more than one: a list
		{"(@)", "list"},   // a slurpy list
		{"(&@)", "block"}, // leading &: licenses a block
		{"(&)", "block"},  // leading & alone
		{"($&)", "list"},  // NON-initial &: an ordinary code slot
		// A backslash makes a REFERENCE slot: not a block, and exactly one
		// argument. Measured -- the comma stays outside the call:
		//
		//	$ perl -MO=Deparse,-p -e 'sub rf (\&) { } rf \&foo, 2;'
		//	(&rf((\&foo)), 2);
		{`(\&)`, "unary"},
		{`(\@)`, "unary"},
		{`(\@\@)`, "list"},   // two reference slots
		{`(\[$@])`, "unary"}, // one slot, alternatives grouped
		// Optional slots count: `($;$)` takes the whole list.
		{"(_)", "unary"},
		{"(*)", "unary"},
		{`(;\@)`, "unary"},
		{"($;$)", "list"},
		{"(;$$)", "list"},
		{`(\@;$)`, "list"},
		{`(\[$%@];$)`, "list"},
	} {
		if got := shapeOf(c.proto); got != c.want {
			t.Errorf("shapeOf(%q) = %v, want %v", c.proto, got, c.want)
		}
	}
}

// TestShapeOfTrailingSemicolonIsListOp: a prototype is a named unary only
// when its one slot is its last character, a leading `;` aside -- toke.c
// strips the leading `;`s and asks for one slot and then the end. Anything
// after the slot, a trailing `;` included, makes a list operator, and a
// prototype of only `;` takes a list too, where `()` takes nothing.
// Measured on perl 5.42.0:
//
//	$ perl -MO=Deparse,-p -e 'sub f ($;) {} our ($a,$b); my $z = f $a, $b;'
//	Too many arguments for main::f       the comma is inside
//	$ perl -MO=Deparse,-p -e 'sub f ($;) {} our $a; my $z = f $a < 5;'
//	(my($z) = f(($a < 5)));              the comparison is inside
//	$ perl -MO=Deparse,-p -e 'sub f (;$) {} our ($a,$b); my $z = f $a, $b;'
//	((my($z) = f($a)), $b);
//
// with `(_;)`, `(\@;)`, `($;;)` and `(;)` refused as `($;)` is.
func TestShapeOfTrailingSemicolonIsListOp(t *testing.T) {
	for _, c := range []struct {
		proto string
		want  string
	}{
		{"($;)", "list"},
		{"(_;)", "list"},
		{`(\@;)`, "list"},
		{"($;;)", "list"},
		{"(;)", "list"},
		{"(;$)", "unary"},
		{"(;;$)", "unary"},
	} {
		if got := shapeOf(c.proto); got != c.want {
			t.Errorf("shapeOf(%q) = %v, want %v", c.proto, got, c.want)
		}
	}
}
