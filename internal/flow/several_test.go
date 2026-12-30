// ABOUTME: Tests of what is done where several readings of a node are left: the note, and the parse as one tree.
// ABOUTME: Each program is from the inventory or the corpora, and perl 5.42.0 takes one of the readings.

package flow

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/source"
)

func TestSeveralReadings(t *testing.T) {
	const differ = "this has 2 readings left, and they differ in "
	for src, want := range map[string]string{
		"map { sub :lvalue { $_ } } 1;":                                                             "11 " + differ + "type",
		"use feature 'state'; my $f = 1; goto state $flower = $f;":                                  "37 " + differ + "what they declare",
		"use Dyn; print bar (1);":                                                                   "",
		"use Test::More; BEGIN { eval compute() } is f(1), 2;":                                      "",
		"sub new { bless {} } package Foo { sub f { 1 } } my $x = new Foo(1);":                      "",
		"BEGIN { foo() } " + strings.Repeat("print bar (!", 8) + "1" + strings.Repeat(")", 8) + ";": "88 this is nested in more than 64 combinations of readings, so its 2 readings are not told apart",
	} {
		a, err := Analyze("program.pl", []byte(src), cache, load.INC{})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, d := range a.Diagnostics {
			if d.Code == source.CodeAmbiguous {
				got = append(got, string(rune('0'+d.StartByte/10))+string(rune('0'+d.StartByte%10))+" "+d.Message)
			}
		}
		if got := strings.Join(slices.Compact(got), "\n"); got != want {
			t.Errorf("%q: %q, want %q", src, got, want)
		}
	}
}

// TestOneTree: the tree has the reading that perl takes, or one that says the same, and else says that none is settled on.
func TestOneTree(t *testing.T) {
	const unread = "use Dyn; "
	for _, c := range []struct{ src, node, want string }{
		{"sub ar { 1 } my $x = \\&ar;", "ar", "indirob ::= PRIVATEREF"},                                  // the same name, whichever token
		{"my $x = new Foo(1);", "new Foo(1)", "listop ::= METHCALL indirob PERLY_PAREN_OPEN"},            // an object both ways
		{"my $x = make Foo(1);", "make Foo(1)", "listop ::= METHCALL indirob PERLY_PAREN_OPEN"},          // the parentheses are the call's
		{"my ($x, $y) = (1, 2); print $x * $y;", "print $x * $y", "listop ::= LSTOP optlistexpr"},        // a print gives the same
		{"sub f { my ($x, $y) = @_; return $x * $y }", "return $x * $y", "listop ::= LSTOP optlistexpr"}, // return takes no handle
		{"my sub use {} use strict;", "use strict", "term ::= NOAMP optlistexpr"},                        // there is no package strict
		{unread + "sub ok { 1 } ok f(1) eq 2;", "ok f(1) eq 2", "term ::= NOAMP optlistexpr"},            // nothing shows a package f
		{unread + "sub ok { 1 } 'f'; ok f(1) eq 2;", "ok f(1) eq 2", ""},                                 // it may be named
		{unread + "sub is { 1 } is f(1), 2;", "is f(1), 2", ""},                                          // one list or two
		{"use IO::File; sub new { 1 } my $x = new IO::File;", "new IO::File", "term ::= listop"},         // the package has subs
		{"sub is { 1 } sub Foo'bar { 43 } is Foo::bar, 43;", "is Foo::bar, 43", "listexpr ::= term"},     // a sub's name
		{"sub ok { 1 } ok g(1), 2;", "ok g(1), 2", "listexpr ::= term"},
		{"map { sub :lvalue { $_ } } 1;", "lvalue { $_ }", ""},
	} {
		a, err := Analyze("program.pl", []byte(c.src), cache, load.INC{})
		if err != nil {
			t.Fatal(err)
		}
		tree, err := a.CST()
		if err != nil {
			t.Fatalf("%q: %v", c.src, err)
		}
		found := false
		var visit func(n cst.CSTNode)
		visit = func(n cst.CSTNode) {
			s := n.Span()
			got := ""
			if n.Readings() > 0 {
				got = fmt.Sprint(n.Rule(0))
			}
			several := slices.ContainsFunc(severalAt(a, s), func(m node) bool { return m.Symbol() == n.Symbol() })
			if !found && several && c.src[s.Start:s.End] == c.node {
				found = true
				if !strings.HasPrefix(got, c.want) || c.want == "" && got != "" {
					t.Errorf("%q: %s is %q, want %q", c.src, c.node, got, c.want)
				}
			}
			if n.Readings() > 0 {
				for i := range n.Children(0) {
					visit(n.Child(0, i))
				}
			}
		}
		visit(tree.Root())
		if !found {
			t.Errorf("%q: %s has not several readings in the tree", c.src, c.node)
		}
	}
}

// severalAt is the nodes of several readings of what is analysed that have the bytes s.
func severalAt(a *Analysis, s cst.Span) (out []node) {
	a.names.each(a.SPPF.Root(), func(n node) {
		if n.Readings() > 1 && n.Span() == s {
			out = append(out, n)
		}
	})
	return out
}
