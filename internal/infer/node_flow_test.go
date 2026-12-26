// ABOUTME: Programs on which what AnalyzeNode knows of a variable changes where paths part and meet, held to perl.
// ABOUTME: Writes under a test, loops, evals and tries, warnings pragmas, and the undef a loop that may not run leaves.

package infer_test

import (
	"testing"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
)

// TestNodeInferFlowIsPerls holds programs perl 5.42.0 -w runs without a word, on which the walk is silent too, and
// programs it warns about, on which the walk reports.
func TestNodeInferFlowIsPerls(t *testing.T) {
	for _, src := range []string{
		// warnings.pm's spellings, and where a pragma's scope ends
		`no warnings; my $x = undef; print $x + 1;`,
		`no warnings; print "abc" + 1;`,
		`no warnings ('all','once'); my $x = undef; print $x + 1;`,
		`no warnings qw(once), 'uninitialized'; my $x = undef; print $x + 1;`,
		`no warnings FATAL => 'all'; my $x = undef; print $x + 1;`,
		`no warnings FATAL => 'uninitialized'; my $x = undef; print $x + 1;`,
		`no warnings 'FATAL'; my $x = undef; print $x + 1;`,
		`no warnings +("all"); my $x = undef; print $x + 1;`,
		`no warnings ("un"."initialized"); my $x = undef; print $x + 1;`,
		`no warnings map $_, "all"; my $x = undef; print $x + 1;`,
		`no warnings; use warnings 'once'; my $x = undef; print $x + 1;`,
		`no warnings; use warnings NONFATAL => 'uninitialized'; print "abc" + 1;`,
		`no warnings; use warnings (); my $x = undef; print $x + 1;`,
		`no warnings; use v5.34; my $x = undef; print $x + 1;`,
		`use warnings '-uninitialized'; my $x = undef; print $x + 1;`,
		`use warnings qw(all -uninitialized); my $x = undef; print $x + 1;`,
		`use warnings qw(all -numeric); print "abc" + 1;`,
		`{ no warnings; my $x = undef; print $x + 1; }`,
		`package Foo; no warnings; package main; my $x = undef; print $x + 1;`,
		`my $x = undef; { no warnings; { use warnings; } print $x + 1; }`,
		`my $x = undef; for (1) { no warnings 'uninitialized'; print $x + 1; }`,
		`my $x = undef; eval { no warnings; print $x + 1 };`,
		`my $x = undef; my $f = sub { no warnings; print $x + 1 }; $f->();`,
		// a write under a test of the variable itself
		`my $x = undef; $x = 5 unless defined $x; print $x + 1;`,
		`my $x = undef; $x = 5 if !defined $x; print $x + 1;`,
		`my $x = undef; $x = 5 if not defined $x; print $x + 1;`,
		`my $x = undef; defined $x or $x = 1; print $x + 1;`,
		`my $x = undef; defined $x || ($x = 1); print $x + 1;`,
		`my $x = undef; !defined $x and $x = 1; print $x + 1;`,
		`my $x = undef; !defined $x && ($x = 1); print $x + 1;`,
		`my $x = undef; $x = 5 unless $x; print $x + 1;`,
		`my $x = undef; $x or $x = 5; print $x + 1;`,
		`my $x = undef; $x || ($x = 5); print $x + 1;`,
		`my $x = undef; $x //= 5; print $x + 1;`,
		`my $x = undef; $x ||= 5; print $x + 1;`,
		`my $x = undef; if (!defined $x) { $x = 5 } print $x + 1;`,
		`my $x = undef; unless (defined $x) { $x = 5 } print $x + 1;`,
		`my $x = undef; if (!$x) { $x = 5 } print $x + 1;`,
		`my $x = undef; if (!defined $x) { print "a"; $x = 5; } print $x + 1;`,
		`my $x = undef; if (!defined $x) { $x = 5 } elsif (@ARGV) { print "b" } print $x + 1;`,
		`my $x = undef; if (!defined $x) { $x = 5 } else { print "b" } print $x + 1;`,
		`my $x = undef; if (!defined $x || @ARGV) { $x = 5 } print $x + 1;`,
		`my $x = undef; $x = 5 if !defined $x or @ARGV; print $x + 1;`,
		`my $x = undef; $x = 5 unless ref $x; print $x + 1;`,
		`my $x = undef; if (!ref $x) { $x = 5 } print $x + 1;`,
		`my $x = undef; $x = defined $x ? $x : 5; print $x + 1;`,
		`my $x = undef; ($x = 5) unless defined $x; print $x + 1;`,
		`my $x = undef; do { $x = 5 } unless defined $x; print $x + 1;`,
		`my $x = undef; $x = 5, print "a" unless defined $x; print $x + 1;`,
		`my $x; $x = undef; $x = 5 unless defined $x; $x++; print $x + 1;`,
		`sub f { return undef if @_; return } my $x = f(); $x = 3 if !defined $x; print $x + 1;`,
		// a die, or a return, that an eval or a try catches
		`my $x = undef; eval { die unless defined $x; print $x + 1; };`,
		`my $x = undef; eval { die unless defined $x } or $x = 5; print $x + 1;`,
		`my $x = undef; eval { die unless defined $x; 1 } or do { $x = 5 }; print $x + 1;`,
		`my $x = 5; eval { die unless defined $x; }; print $x + 1;`,
		`my $x = undef; eval { $x = 5; die unless defined $x; }; print $x + 1;`,
		`my $x = undef; eval { $x = 5; die "a"; }; print $x + 1;`,
		`use feature 'try'; no warnings 'experimental'; my $x = undef; try { die unless defined $x } catch ($e) { $x = 5 } print $x + 1;`,
		`use feature 'try'; no warnings 'experimental'; my $x = undef; try { die unless defined $x } catch ($e) { exit } print $x + 1;`,
		`use feature 'try'; no warnings 'experimental'; sub f { my $x = undef; try { return unless defined $x } catch ($e) { } print $x + 1 } f();`,
		`use feature 'try'; no warnings 'experimental'; my $x = undef; try { $x = 5 } catch ($e) { } print $x + 1;`,
		`use feature 'try'; no warnings 'experimental'; my $x = undef; try { $x = 5; die "a" } catch ($e) { print $x + 1 }`,
		`my $x = 5; eval { my $y = $x->{k} }; print $x + 1;`,
		`my $x = undef; eval { die unless defined $x; 1 } or exit; print $x + 1;`,
		`my $x = undef; if (!eval { die unless defined $x; 1 }) { $x = 5 } print $x + 1;`,
		`my $x = undef; if (eval { die unless defined $x; 1 }) { print $x + 1 } else { print "no" }`,
		// a condition or a guard sub that writes what it tests
		`my $x = undef; if (defined $x && !defined($x = undef)) { print $x + 1 }`,
		`use Scalar::Util 'blessed'; sub ok { my ($v) = @_; return blessed($v) } my $x = undef; if (ok($x)) { print $x + 1 }`,
		`use Scalar::Util 'blessed'; sub ok { my ($v) = @_; return defined($v) && !blessed($v) } my $x = undef; if (ok($x)) { print $x + 1 }`,
		`use Scalar::Util 'blessed'; sub ok { my ($v) = @_; return blessed($v) && $v->isa('Foo') } my $x = undef; if (ok($x)) { print $x + 1 }`,
		`sub lg { 1 } sub ok { my ($v) = @_; lg($v); return defined $v } my $x = undef; if (ok($x)) { print $x + 1 }`,
		`use feature 'try'; no warnings 'experimental'; my $x = 5; try { 1 } catch ($e) { $x = undef } print $x + 1;`,
		`my $x = undef; for my $i (1, 2) { if ($i == 1) { next unless defined $x } $x = 5 } print $x + 1;`,
		`my $x = undef; my $y = undef; for (1) { $x = 5; next unless defined $y; $y = 1 } print $x + 1;`,
		`use warnings -uninitialized; my $x = undef; print $x + 1;`,
		`my $x = undef; if (defined $x || defined($x = 5)) { print $x + 1 }`,
		`my $x = undef; if (!defined $x and $x = 5) { print $x + 1 }`,
		`my $x = undef; if (!defined $x && ($x = 5)) { print $x + 1 }`,
		`my $x = undef; print $x + 1 if !defined $x and $x = 5;`,
		`my $x = undef; while (!defined $x and $x = 5) { print $x + 1; last }`,
		`my $x = undef; (!defined $x and $x = 5) and print $x + 1;`,
		`my $x = undef; print((!defined $x and $x = 5) ? $x + 1 : 0);`,
		`my $x = undef; return if !defined $x and !($x = 5); print $x + 1;`,
		`my $x = undef; exit if !defined $x and !($x = 5); print $x + 1;`,
		`my $x = undef; exit if !(defined $x or $x = 5); print $x + 1;`,
		`my $x = "a\n"; if (defined $x and chomp $x) { print "$x" . "b" }`,
		`my @a = (undef, 1); if (!defined $a[0] and shift @a) { print 1 } print $a[0] + 1;`,
		`my @a = (undef); if (!defined $a[0] and $a[0] = 5) { print $a[0] + 1 }`,
		`sub ok { my ($v) = @_; undef $v; return !defined $v } my $x = 5; if (ok($x)) { print $x + 1 }`,
		`sub ok { my ($v) = @_; s/a/b/ for $v; return defined $v } my $x = 5; if (ok($x)) { print $x + 1 }`,
		`sub ok { my ($v) = @_; return defined $v } my $x = 5; if (ok($x)) { print $x + 1 }`,
		`sub ok { my ($v) = @_; return defined $v } my $x = @ARGV ? 5 : undef; if (ok($x)) { print $x + 1 }`,
		`my ($x) = @ARGV ? 5 : undef; if (!defined $x && open($x, '<', '/dev/null')) { print fileno($x) + 1 }`,
		`my $b = undef; if (!defined $b && read(STDIN, $b, 0) == 0) { print length($b) + 1 }`,
		// a builtin's call that a condition proves defined, made again
		`my $n = "CORE::push"; if (defined prototype($n) && $n ne "x" && prototype($n) =~ /^;?\*/) { print 1 }`,
		`my $n = "CORE::push"; if (!defined prototype($n)) { print 1 } else { print prototype($n) . "x" }`,
		`my $n = "CORE::push"; print defined(prototype($n)) ? prototype($n) . "x" : 0`,
		// a loop, which may run no times
		`my $x = undef; while (!defined $x) { $x = 5 } print $x + 1;`,
		`my $x = undef; while (not defined $x) { $x = 5 } print $x + 1;`,
		`my $x = undef; until (defined $x) { $x = 5 } print $x + 1;`,
		`my $x = undef; $x = 5 until defined $x; print $x + 1;`,
		`my $x = undef; $x = 5 while !defined $x; print $x + 1;`,
		`my $x = undef; do { $x = 5 } until defined $x; print $x + 1;`,
		`my $x = undef; do { $x = 5 } while !defined $x; print $x + 1;`,
		`my $x = undef; do { $x = 5 } while 0; print $x + 1;`,
		`my $x = undef; while (1) { $x = 5; last } print $x + 1;`,
		`my $x = undef; while (1) { $x = 5; last if $x } print $x + 1;`,
		`my $x = undef; while (1) { $x = 5; last if defined $x } print $x + 1;`,
		`my $x = undef; while (1) { $x = 5; last if rand() < 2 } print $x + 1;`,
		`my $x = undef; for (;;) { $x = 5; last } print $x + 1;`,
		`my $x = undef; for my $i (1..3) { $x = $i unless defined $x } print $x + 1;`,
		`my $x = undef; for my $i (1..3) { $x = $i } print $x + 1;`,
		`my $x = undef; for my $i (1,2) { $x ||= $i } print $x + 1;`,
		`my $x = undef; for (1) { $x = 5 } print $x + 1;`,
		`my $x = undef; for (qw(1 2)) { $x = 5 } print $x + 1;`,
		`my $x = undef; my @l = (1,2); for (@l) { $x = 5 } print $x + 1;`,
		`my $x = undef; my @l = (1,2); for (@l) { $x = $_ unless defined $x } print $x + 1;`,
		`my $x = undef; my @l = (1,2); for (@l) { $x //= $_ } print $x + 1;`,
		`my $x = undef; my @l = (1,2); for (@l) { $x = 5; last } print $x + 1;`,
		`my $x = undef; my $n = 3; for my $i (1..$n) { $x = 5 } print $x + 1;`,
		`my $x = undef; for (my $i = 0; $i < 3; $i++) { $x = $i } print $x + 1;`,
		`my $x = undef; my $i = 0; while ($i < 3) { $x = $i; $i++ } print $x + 1;`,
		`my $x = undef; my $i = 0; $x = $i++ while $i < 3; print $x + 1;`,
		`my $x = undef; $x = $_ for 1..3; print $x + 1;`,
		`my $x = undef; my @l = (1,2); $x = $_ for @l; print $x + 1;`,
		`my $x = undef; { $x = 5 } print $x + 1;`,
		`my $x = undef; { $x = 5; last } print $x + 1;`,
		`my $x = undef; for (1,2) { next if $_ == 1; $x = 5 } print $x + 1;`,
		`my $x = undef; L: while (1) { while (1) { $x = 5; last L } } print $x + 1;`,
		`my $x = undef; while (1) { for (1) { $x = 5; last } last } print $x + 1;`,
		`my $x = undef; while (1) { for (1) { last } $x = 5; last } print $x + 1;`,
		`my $x = undef; while (1) { $x = 5; last unless @ARGV } print $x + 1;`,
		`my $x = undef; while (!$x) { $x = 5 } print $x + 1;`,
		`my $x = undef; map { $x = $_ } 1,2; print $x + 1;`,
		`my $x = undef; my @l = grep { $x = $_ } 1,2; print $x + 1;`,
		`my $x; for (1..2) { $x = 5 } print $x + 1;`,
	} {
		if _, res, _ := indexed(t, load.INC{}, src); len(res.Diagnostics) > 0 {
			t.Errorf("%s\n%v, want nothing", src, res.Diagnostics)
		}
	}
	for _, src := range []string{
		// warnings.pm's spellings, and where a pragma's scope ends
		`no warnings (); my $x = undef; print $x + 1;`,
		`no warnings FATAL => 'uninitialized'; print "abc" + 1;`,
		`no warnings 'FATAL', 'numeric'; my $x = undef; print $x + 1;`,
		`no warnings 'once'; my $x = undef; print $x + 1;`,
		`no warnings; use warnings; my $x = undef; print $x + 1;`,
		`no warnings; use warnings NONFATAL => 'uninitialized'; my $x = undef; print $x + 1;`,
		`no warnings; use warnings qw(FATAL all); my $x = undef; print $x + 1;`,
		`no warnings; use warnings 'FATAL'; my $x = undef; print $x + 1;`,
		`no warnings; use v5.36; my $x = undef; print $x + 1;`,
		`{ no warnings; } my $x = undef; print $x + 1;`,
		`sub f { no warnings; 1 } my $x = undef; print $x + 1;`,
		`if (1) { no warnings; } my $x = undef; print $x + 1;`,
		`package Foo { no warnings; } my $x = undef; print $x + 1;`,
		`my $x = undef; { no warnings; { use warnings; print $x + 1; } }`,
		`my $x = undef; for (1) { no warnings 'uninitialized'; } print $x + 1;`,
		`my $x = undef; do { no warnings; }; print $x + 1;`,
		`my $x = undef; eval { no warnings; }; print $x + 1;`,
		`my $x = undef; BEGIN { no warnings; } print $x + 1;`,
		// a write under a test of the variable itself
		`my $x = undef; $x &&= 5; print $x + 1;`,
		`my $x = undef; if (!defined $x) { if (@ARGV) { $x = 5 } } print $x + 1;`,
		`my $x = undef; if (!defined $x && @ARGV) { $x = 5 } print $x + 1;`,
		`my $x = undef; if (!defined $x) { $x = undef } print $x + 1;`,
		`my $x = undef; if (defined $x) { $x = 5 } print $x + 1;`,
		`my $x = undef; $x = 5 if defined $x; print $x + 1;`,
		`my $x = undef; if (!defined $x) { print "a" } print $x + 1;`,
		`my $x = undef; do { $x = 5 } if @ARGV; print $x + 1;`,
		`my $x = undef; $x // die "no"; print $x + 1;`,
		// a die, or a return, that an eval or a try catches
		`my $x = undef; eval { die unless defined $x; }; print $x + 1;`,
		`my $x = undef; eval { die if !defined $x; }; print $x + 1;`,
		`my $x = undef; eval { defined $x or die "a"; 1 }; print $x + 1;`,
		`my $x = undef; eval { $x or die "a"; 1 }; print $x + 1;`,
		`my $x = undef; eval { if (!defined $x) { die } }; print $x + 1;`,
		`my $x = undef; eval { return unless defined $x; 1 }; print $x + 1;`,
		`my $x = undef; my $ok = eval { defined $x or die "a"; 1 }; print $x + 1;`,
		`use Carp; my $x = undef; eval { croak("a") unless defined $x; 1 }; print $x + 1;`,
		`my $x = undef; eval { for (1) { die unless defined $x } }; print $x + 1;`,
		`my $x = undef; eval { eval { die unless defined $x }; print $x + 1 };`,
		`my $x = undef; eval { eval { die unless defined $x }; 1 }; print $x + 1;`,
		`my $x = undef; for (1) { eval { die unless defined $x }; } print $x + 1;`,
		`my $x = undef; for (1) { eval { die unless defined $x }; print $x + 1; }`,
		`no warnings 'exiting'; my $x = undef; for (1) { eval { next unless defined $x; }; } print $x + 1;`,
		`my $x = undef; eval { die unless defined $x; $x = 5 }; print $x + 1;`,
		`my $x = undef; eval 'die unless defined $x'; print $x + 1;`,
		`my $x = undef; eval "die unless defined \$x"; print $x + 1;`,
		`use feature 'try'; no warnings 'experimental'; my $x = undef; try { die unless defined $x } catch ($e) { } print $x + 1;`,
		`use feature 'try'; no warnings 'experimental'; my $x = undef; try { die unless defined $x } catch ($e) { print $x + 1 }`,
		`use feature 'try'; no warnings 'experimental'; my $x = undef; try { print "a" } catch ($e) { $x = 5 } print $x + 1;`,
		`my $x = undef; { local $@; eval { die unless defined $x; }; } print $x + 1;`,
		`my $x = undef; sub g { die unless defined $x } eval { g() }; print $x + 1;`,
		`my $x = undef; if (eval { return 1 unless defined $x; 1 }) { print $x + 1 }`,
		`my $x = undef; if (eval { die unless defined $x; 1 }) { print 1 } else { print $x + 1 }`,
		`my $x = undef; unless (eval { die unless defined $x; 1 }) { print $x + 1 }`,
		// a condition or a guard sub that writes what it tests
		`my $x = 5; if (defined $x && !defined($x = undef)) { print $x + 1 }`,
		`sub set { $_[0] = 1 } sub ok { my ($v) = @_; &set; return defined $_[0] } my $y = undef; my $x = undef; if (ok($y)) { print $x + 1 }`,
		`my $x = undef; while (defined $x) { $x = 5 } print $x + 1;`,
		`my $x = undef; while ($x) { $x = 5 } print $x + 1;`,
		`my $x = undef; for (1) { last if !defined $x; $x = 5 } print $x + 1;`,
		`my $x = undef; for (1) { next unless defined $x; $x = 5 } print $x + 1;`,
		`my $x = 5; if (defined $x && !defined($x = undef)) { print $x + 1 }`,
		`my $x = 5; if (defined $x and ($x = undef, 1)) { print $x + 1 }`,
		`sub ok { my $v = shift; $v = 1; return defined $v } my $x = undef; if (ok($x)) { print $x + 1 }`,
		`sub ok { my $v = shift; $v++; return defined $v } my $x = undef; if (ok($x)) { print $x + 1 }`,
		`sub ok { my $v = shift; $v .= "a"; return defined $v } my $x = undef; if (ok($x)) { print $x + 1 }`,
		`sub ok { my $v = shift; $v //= 1; return defined $v } my $x = undef; if (ok($x)) { print $x + 1 }`,
		`sub ok { my ($v) = @_; my $r = \$v; $$r = 1; return defined $v } my $x = undef; if (ok($x)) { print $x + 1 }`,
		`sub set { $_[0] = 1 } sub ok { my ($v) = @_; set($v); return defined $v } my $x = undef; if (ok($x)) { print $x + 1 }`,
		`sub ok { my ($v) = @_; return defined $v } no warnings; *ok = sub { 1 }; use warnings; my $x = undef; if (ok($x)) { print $x + 1 }`,
		`sub ok { my ($v) = @_; defined($v = 1) } my $x = undef; if (ok($x)) { print $x + 1 }`,
		// a loop, which may run no times
		`my $x = undef; for (1) { if (0) { $x = 5 } } print $x + 1;`,
		`my $x = undef; while (!$x) { last } print $x + 1;`,
		`my $x = 5; while (defined $x) { $x = undef } print $x + 1;`,
		`my $x = 5; while ($x) { $x = undef } print $x + 1;`,
		`my $x = undef; if (@ARGV) { $x = 5 } print $x + 1;`,
		`my $x = undef; $x = 5 if @ARGV; print $x + 1;`,
	} {
		if _, res, _ := indexed(t, load.INC{}, src); len(res.Diagnostics) == 0 {
			t.Errorf("%s\nnothing, want a diagnostic", src)
		}
	}
	// a builtin's call that may give undef where it is made again, as CORE.tpm declares: WarnPossibleUndef alone reports it
	for _, src := range []string{
		`my $n = "CORE::push"; if (defined prototype($n)) { $n = sub {}; print prototype($n) . "x" }`,
		`my $n = "CORE::push"; if (defined prototype($n) && ($n = "CORE::print")) { print prototype($n) . "x" }`,
		`my $n = sub {}; print prototype($n) . "x" if !defined prototype($n)`,
		`open(my $f, "<", \"a") or die; if (defined getc($f)) { print getc($f) . "x" }`,
	} {
		checkDiags(t, infer.Options{}, []diagCase{{src, nil}})
		checkDiags(t, infer.Options{WarnPossibleUndef: true}, []diagCase{{src, []string{`coercion-mismatch left operand of ".": expected Str, got Undef|Str`}}})
	}
}

// TestNodeInferLoopLeavesPossibleUndef: past a loop that replaces a variable's undef, that undef is only possible,
// since whether the loop ran is not known: silent by default, and WarnPossibleUndef reports it. perl 5.42.0 -w warns
// on the first program, with no arguments, and is silent on the second.
func TestNodeInferLoopLeavesPossibleUndef(t *testing.T) {
	for _, src := range []string{
		`my $x = undef; for my $i (@ARGV) { $x = 5 } print $x + 1`,
		`my $x = undef; for my $i (1 .. 3) { $x = 5 } print $x + 1`,
	} {
		for on, want := range map[bool]int{false: 0, true: 1} {
			res := nodeInfer(t, nodeSPPF(t, src).Root(), src, infer.Options{WarnPossibleUndef: on})
			if len(res.Diagnostics) != want {
				t.Errorf("%s, WarnPossibleUndef %v: %v, want %d", src, on, res.Diagnostics, want)
			}
		}
	}
}
