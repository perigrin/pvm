// ABOUTME: Tests that an undef is certain only while nothing since can have replaced it.
// ABOUTME: Each program's reports are held to what perl 5.42.0 -w said of it, run with no argument and with one.

package infer_test

import (
	"testing"

	"tamarou.com/pvm/internal/infer"
)

// TestUndefStaysCertainOnlyUntouched: a call opens what a sub of the file writes or holds a reference to, and what it is
// given; a package variable is open past a write by its other name, and any past a string's code. perl warns of none of
// the first rows, of each of the noted ones in one run of two, and of each of the last in both.
func TestUndefStaysCertainOnlyUntouched(t *testing.T) {
	const try, deferred = `use feature "try"; `, `use feature qw(try defer); `
	rows := map[string][]string{
		"": {
			`my $q; sub w { $q = 2 } $q = undef; w(); print $q + 1;`,
			`my $q = undef; w(); print $q + 1; sub w { $q = 2 }`,
			`my $q; sub v { $q = 2 } sub w { v() } $q = undef; w(); print $q + 1;`,
			`my $q; sub w { $q = 2 } $q = undef; main->w; print $q + 1;`,
			`my $q; sub w { $q = 2 } $q = undef; if (!defined $q) { w(); print $q + 1 }`,
			`my $q; sub w { $q = 2 } $q = undef; if (!defined $q) { w() } print $q + 1;`,
			`my $q; sub w { $q = 2 } $q = undef; my @l = map { w(); 1 } 1; print $q + 1;`,
			`my $q; sub w { $q = 2; my $q = 3 } $q = undef; w(); print $q + 1;`,
			`my ($p, $q); sub w { $q = 2 } ($p, $q) = (1, undef); w(); print $q + 1;`,
			`my $q; my $w = sub { $q = 2 }; $q = undef; $w->(); print $q + 1;`,
			`my $q; my $w = sub { $q = 2 }; $q = undef; &$w; print $q + 1;`,
			`my $q; my %h = (f => sub { $q = 2 }); $q = undef; $h{f}->(); print $q + 1;`,
			`my $q; sub w { set($q) } sub set { $_[0] = 2 } $q = undef; w(); print $q + 1;`,
			// Given to the call, or by a reference or a loop's variable.
			`sub w { $_[0] = 1 } my $q = undef; w($q); print $q + 1;`,
			`my $q; my $r = \$q; sub s1 { ${$_[0]} = 2 } $q = undef; s1($r); print $q + 1;`,
			`my $q; my $r = \$q; $q = undef; $$r = 2; print $q + 1;`,
			`my $q = undef; $_ = 2 for $q; print $q + 1;`,
			`my $q = undef; for ($q) { $_ = 2 } print $q + 1;`,
			`my $q = undef; eval '$q = 2'; print $q + 1;`,
			// By another name.
			`our $q = undef; $main::q = 2; print $q + 1;`,
			`our $q = undef; sub w { $main::q = 2 } w(); print $q + 1;`,
			`our $q = undef; { our $q; $q = 2 } print $q + 1;`,
			`our $q = undef; { no strict; *q = \2; } print $q + 1;`,
			`sub f { return undef } { no warnings; *f = sub { 2 }; } print f() + 1;`,
			// Where a defer runs.
			deferred + `my $x = 5; { defer { $x = 5 } $x = undef } print $x + 1;`,
			deferred + `my $x = 5; { defer { $x = undef } print $x + 1 }`,
			deferred + `my $x = 5; { defer { $x = 5 } try { die } catch ($e) { $x = undef } } print $x + 1;`,
		},
		"note": {
			`my $x = 5; eval { die if !@ARGV; $x = undef }; print $x + 1;`,
			try + `my $x = 5; try { die } catch ($e) { eval { die if !@ARGV; $x = undef } } print $x + 1;`,
			try + `my $x = 5; eval { die if !@ARGV; try { die } catch ($e) { $x = undef } }; print $x + 1;`,
			try + `my $x = 5; try { die if !@ARGV; $x = undef } catch ($e) { } print $x + 1;`,
		},
		"error": {
			`my $q; sub w { $q = 2 } w(); $q = undef; print $q + 1;`,
			`sub w { 1 } my $q = undef; w(); print $q + 1;`,
			`my $q = undef; sub w { my $q = 2 } w(); print $q + 1;`,
			`my $q; sub w { my $q = 1; { $q = 2 } } $q = undef; w(); print $q + 1;`,
			`my $q = undef; my $r = \$q; print $q + 1;`,
			`my $q = undef; for my $v ($q) { print "a" } print $q + 1;`,
			`my $q = undef; my $z = length("a"); print $q + 1;`,
			`my $s = undef; undef $s; print $s + 1;`,
			`my $x = 5; eval { $x = undef }; print $x + 1;`,
			`my $x = 5; eval { $x = undef; die }; print $x + 1;`,
		},
	}
	want := map[string]infer.Severity{"note": infer.Info, "error": infer.Error}
	for kind, srcs := range rows {
		for _, src := range srcs {
			ds := diagsOf(t, src+"\n")
			if kind == "" && len(ds) > 0 || kind != "" && (len(ds) != 1 || ds[0].Severity != want[kind]) {
				t.Errorf("%s\n%v, want %q", src, ds, kind)
			}
		}
	}
}
