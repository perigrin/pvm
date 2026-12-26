// ABOUTME: Tests what a variable holds after code that dies: a dereference in an eval, an arm of a ternary, a sub past a die.
// ABOUTME: Each program is recorded from perl 5.42.0, which it dies in by the value the walk says a variable holds there.

package infer_test

import "testing"

// TestNodeUndefDereferencedInEval: a dereference makes an undef a reference, so it does not die and leave the undef.
func TestNodeUndefDereferencedInEval(t *testing.T) {
	checkBlessed(t, []blessed{
		{`my $y = undef; eval { $y->{k} = 1; 1 }; bless $y, 'Foo';`, ""},
		{`my $y = undef; eval { $y->[0] = 1; 1 }; bless $y, 'Foo';`, ""},
		{`my $y = undef; eval { $y->{k} = 1; die 'x' }; bless $y, 'Foo';`, ""},
		{`my $c = 0; my $y = undef; eval { if ($c) { die 'x' } my $q = $y->{k} }; bless $y, 'Foo';`, ""},
		{`use v5.40; my $y = undef; try { $y->{k} = 1 } catch ($e) { } bless $y, 'Foo';`, ""},
		{`my $y = undef; eval { die 'x' unless defined $y; $y->{k} = 1 }; bless $y, 'Foo';`, notRef},
		{`my $y = undef; eval { 1 }; bless $y, 'Foo';`, notRef},
	})
}

// TestNodeSubPastExitIsDefined: perl defines a named sub at compile time, past a die too.
func TestNodeSubPastExitIsDefined(t *testing.T) {
	checkBlessed(t, []blessed{
		{`my $p = undef; eval { die "x"; sub w { $p = {} } }; w(); bless $p, "Foo";`, ""},
		{`my $p = undef; { sub f { return 1; sub w { $p = {} } } } w(); bless $p, "Foo";`, ""},
		{`my $p = undef; eval { die "x"; $p = {} }; bless $p, "Foo";`, notRef},
	})
}

// TestNodeTernaryArmExits: an arm that dies leaves nothing to what follows.
func TestNodeTernaryArmExits(t *testing.T) {
	checkBlessed(t, []blessed{
		{`my $c = 1; my $y = {}; my $r = !$c ? do { $y = undef; die 'no' } : 0; bless $y, 'Foo';`, ""},
		{`my $c = 1; my $y = {}; my $r = $c ? 0 : do { $y = undef; die 'no' }; bless $y, 'Foo';`, ""},
		{`my $c = 1; my $y = {}; my $r = $c ? do { $y = undef; 1 } : 0; bless $y, 'Foo';`, notRef},
		{`my $c = 1; my $y = undef; my $r = $c ? 0 : do { $y = {}; die 'no' }; bless $y, 'Foo';`, notRef},
	})
}
