// ABOUTME: Tests that a + or - after a scalar reads as perl's lexer reads it, by PL_expect after the scalar.
// ABOUTME: toke.c's yyl_dollar leaves XTERM after a list operator's scalar only where internal/lexer marks it TermFollows.

package chart

import (
	"slices"
	"testing"
)

// After a list operator, toke.c's yyl_dollar (the `print $fh -1` branch) sets PL_expect to XTERM after a scalar only
// when a space and then a term's first bytes follow it, which internal/lexer marks TermFollows; otherwise XOPERATOR,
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
