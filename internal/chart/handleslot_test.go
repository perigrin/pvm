// ABOUTME: Tests that a + or - after a scalar reads as perl's lexer reads it, by PL_expect after the scalar.
// ABOUTME: toke.c's yyl_dollar leaves XTERM after a list operator's scalar only where a space and then a term's first bytes follow.

package chart

import (
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
)

// After a list operator, toke.c's yyl_dollar (the `print $fh -1` branch) sets PL_expect to XTERM after a scalar only
// when a space and then a term's first bytes follow it, which internal/lexer or lopScalar marks TermFollows; otherwise XOPERATOR,
// and a + or - after it is the binary operator. So the filehandle reading, a term right after the scalar, exists only
// after a marked scalar. perl 5.42.0 -MO=Deparse agrees with every row.
func TestHandleSlotFollowsToke(t *testing.T) {
	for _, tc := range []struct {
		src    string
		at     int
		handle bool
	}{
		{"print $x + 1;", 9, false},   // print $x + 1
		{"print $x+1;", 8, false},     // print $x + 1
		{"print $x+ 1;", 8, false},    // print $x + 1
		{"print $x - 1;", 9, false},   // print $x - 1
		{"print $x +1;", 9, true},     // print $x 1
		{"print $x -1;", 9, true},     // print $x -1
		{"my $y = $x +1;", 11, false}, // my $y = $x + 1
	} {
		checkPlusMinus(t, tc.src, tc.at, tc.handle)
	}
	// The mark is perl's only where the scalar directly follows the list operator (PL_last_lop == PL_oldoldbufptr).
	// After a bareword handle the list operator is two tokens back, and perl 5.42.0 -MO=Deparse reads the + or - as
	// the binary operator; internal/lexer marks the scalar there all the same, so the chart keeps both terminals and
	// the grammar leaves the binary reading alone. Each row is the parse's readings of its last + or -: perl's, and
	// whether it is the only one.
	for _, tc := range []struct {
		src   string
		unary bool // perl's reading: the unary operator, a term after the scalar
		only  bool
	}{
		{"print STDERR $x -1;", false, true},                  // print STDERR $x - 1;
		{"print STDERR $x +1;", false, true},                  // print STDERR $x + 1;
		{"print STDOUT $x -1, 2;", false, true},               // print STDOUT $x - 1, 2;
		{"printf STDERR $x -1;", false, true},                 // printf STDERR $x - 1;
		{`print OUT $n +1, "\n";`, false, true},               // print OUT $n + 1, "\n";
		{`use feature "say"; say STDERR $x -1;`, false, true}, // say STDERR $x - 1;
		{"print {$fh} $x -1;", false, true},                   // print {$fh;} $x - 1;
		{"print $x -1;", true, true},                          // print $x -1;
		{"print $x - 1;", false, true},                        // print $x - 1;
		{"say $x +1;", true, false},                           // $x->say(1);
		{"say $x + 1;", false, true},                          // $x->say + 1;
		{"foo $x -1;", true, false},                           // $x->foo(-1);
		{"foo $x + 1;", false, true},                          // $x->foo + 1;
		{"print(STDERR $x -1);", false, true},                 // print STDERR $x - 1;
		{"new Foo $x -1;", false, true},                       // 'Foo'->new($x - 1);
		{"grep $x -1, @a;", false, true},                      // grep(($x - 1), @a);
		{"die $x -1;", true, false},                           // Missing comma after first argument to die function
		{"join $x -1;", true, false},                          // Missing comma after first argument to join or string function
		// After a ( the call may not be the list operator's: perl subtracts in a method, an & and a user sub's call.
		{"$o->print($x -1);", false, true},                // $o->print($x - 1);
		{`$fh->print($x +1, "\n");`, false, true},         // $fh->print($x + 1, "\n");
		{"&print($x -1);", false, true},                   // &print($x - 1);
		{"say($x -1);", false, true},                      // say($x - 1);
		{"sub say { print @_ } say($x -1);", false, true}, // say($x - 1);
		{"my sub print { } print($x -1);", false, true},   // print($x - 1);
		{"print($x -1);", true, false},                    // print $x -1;
		// The list operators and method calls whose scalar internal/lexer leaves unmarked.
		{"CORE::print $x -1;", true, true},    // print $x -1;
		{"CORE::print($x -1);", true, false},  // print $x -1;
		{"CORE::say $x -1;", true, true},      // say $x -1;
		{"CORE::sort $x -1;", true, true},     // sort $x -1;
		{"CORE::grep $x -1, 2;", false, true}, // grep(($x - 1), 2);
		{"isa $x -1;", true, false},           // $x->isa(-1);
		{"any $x -1;", true, false},           // $x->any(-1);
		{"all $x -1;", true, false},           // $x->all(-1);
		{"print $x #c\n -1;", true, true},     // print $x -1;
		{"print $x#c\n -1;", false, true},     // print $x - 1;
		// a say with its feature off, or the feature-off isa, inside a print: the scalar's list operator is the word's
		{"use Carp; print say $x -1;", false, true}, // print say $x - 1;
		{"use Carp; print isa $x -1;", false, true}, // print isa $x - 1;
	} {
		at := strings.LastIndexAny(tc.src, "+-")
		binary, unary := plusMinusReadings(t, tc.src, at)
		perl, other := binary, unary
		if tc.unary {
			perl, other = unary, binary
		}
		if !perl || tc.only && other {
			t.Errorf("%q at %d: binary %v, unary %v; perl reads it unary %v, the only reading %v", tc.src, at, binary, unary,
				tc.unary, tc.only)
		}
	}
}

// plusMinusReadings is whether some reading of src, parsed under its loader's scope, takes the + or - at byte at as
// the binary operator (ADDOP), and whether some takes it as the unary one. It fails the test where the chart refuses
// src.
func plusMinusReadings(t *testing.T, src string, at int) (binary, unary bool) {
	t.Helper()
	s, ref, err := cst.Parse([]byte(src+"\n"), load.Load([]byte(src+"\n")).Scope())
	if err != nil {
		t.Fatal(err)
	}
	if s == nil {
		t.Fatalf("%q is refused: %s at byte %d", src, ref.Reason, ref.Byte)
	}
	seen := map[cst.ID]bool{}
	var walk func(n cst.SPPFNode)
	walk = func(n cst.SPPFNode) {
		if seen[n.ID()] {
			return
		}
		seen[n.ID()] = true
		if n.Span().Start == at {
			switch n.Symbol() {
			case "ADDOP":
				binary = true
			case "PERLY_MINUS", "PERLY_PLUS":
				unary = true
			}
		}
		for r := range n.Readings() {
			for i := range n.Children(r) {
				walk(n.Child(r, i))
			}
		}
	}
	walk(s.Root())
	return binary, unary
}

// return is toke.c's OLDLOP, no handle-taking list operator, so yyl_dollar leaves XOPERATOR after its scalar and a + or
// - there is the binary operator: `return $o + 1` has no filehandle reading (01a29b13-cc41). perl 5.42.0 -MO=Deparse:
// `return $x +1;` is `return $x + 1;`.
func TestReturnNoIndirob(t *testing.T) {
	for _, tc := range []struct {
		src string
		at  int
	}{
		{"sub f { return $o + 1 }", 18},
		{"return $x +1;", 10},
		{"return $x - 1;", 10},
	} {
		checkPlusMinus(t, tc.src, tc.at, false)
	}
}

// checkPlusMinus checks that the + or - at byte at of src admits the unary terminal alone where handle is set, and
// ADDOP alone otherwise: with ADDOP alone the scalar before it is the operand, never a filehandle.
func checkPlusMinus(t *testing.T, src string, at int, handle bool) {
	t.Helper()
	got := terminalsAt(t, src, at)
	op, unary := "ADDOP", "PERLY_PLUS"
	if src[at] == '-' {
		unary = "PERLY_MINUS"
	}
	if handle {
		op, unary = unary, op
	}
	if !slices.Contains(got, op) || slices.Contains(got, unary) {
		t.Errorf("%q at %d admits %v, want %s and not %s", src, at, got, op, unary)
	}
}
