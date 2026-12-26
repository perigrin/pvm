// ABOUTME: Tests that an undef is certain only while nothing since can have replaced it.
// ABOUTME: Each program's reports are held to what perl 5.42.0 -w said of it, run with no argument and with one.

package infer_test

import (
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/cst"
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
			`my ($x,$y) = (undef, undef); map { $_ = 1 } $x, $y; print $x + 1;`,
			`my $x = undef; map { $_ = 1 } $x; print $x + 1;`,
			`my $x = undef; my @l = grep { $_ = 1 } $x; print $x + 1;`,
			`my @r = \(my ($p,$q) = (1, undef)); ${$r[1]} = 1; print $q + 1;`,
			`my @r = \(my $q = undef); ${$r[0]} = 1; print $q + 1;`,
			`my ($z,$x) = (1,undef); my $c = sub { my $r = \$x; $$r = 1 }; $c->(); print $x + 1;`,
			`my $x; my $c = sub { my $r = \$x; $$r = 1 }; $x = undef; $c->(); print $x + 1;`,
			`my $q = undef; eval '$q = 2'; print $q + 1;`,
			// By another name.
			`our $q = undef; $main::q = 2; print $q + 1;`,
			`our $q = undef; sub w { $main::q = 2 } w(); print $q + 1;`,
			`our $q = undef; { our $q; $q = 2 } print $q + 1;`,
			`our $q = undef; { no strict; *q = \2; } print $q + 1;`,
			`sub f { return undef } { no warnings; *f = sub { 2 }; } print f() + 1;`,
			`sub f { return (1, undef) } my ($p,$q) = f(); print $q + 1; no warnings; sub f { return (1, 2) }`,
			`sub f { return undef } my $q = f(); print $q + 1; no warnings; sub f { return 2 }`,
			// Where a defer runs.
			deferred + `my $x = 5; { defer { $x = 5 } $x = undef } print $x + 1;`,
			deferred + `my $x = 5; { defer { $x = undef } print $x + 1 }`,
			deferred + `my $x = 5; { defer { $x = 5 } try { die } catch ($e) { $x = undef } } print $x + 1;`,
			// To a builtin that keeps it, or by code in a pattern or a string.
			`my $buf = undef; open(my $o, ">", \$buf); print $o "12"; close $o; print $buf + 1;`,
			`my $buf; open(my $o, ">", \$buf); $buf = undef; print $o "12"; close $o; print $buf + 1;`,
			`my $q; sub w { $q = 1 } $q = undef; (my $t = "a") =~ s/a/w()/e; print $q + 1;`,
			`my $q = undef; (my $t = "a") =~ s/a/$q = 1/e; print $q + 1;`,
			`my $q; sub w { $q = 1 } $q = undef; print "x @{[w()]}\\n"; print $q + 1;`,
			`my $q = undef; "a" =~ /a(?{ $q = 1 })/; print $q + 1;`,
			`my $q; my $by = sub { $q = 1; 0 }; $q = undef; my @l = sort $by 3, 2; print $q + 1;`,
			`use File::Find; my $q; my $w = sub { $q = 1 }; $q = undef; find($w, "."); print $q + 1;`,
			`use File::Find; my $q; my %w = (wanted => sub { $q = 1 }); $q = undef; find({ %w }, "."); print $q + 1;`,
			`our $q = undef; open(my $f, "<", $0); read($f, $main::q, 0); print length($q) + 1;`,
			`my $q = undef; my $z = \$q; open(my $f, "<", "/dev/zero"); read($f, $$z, 0); print length($q) + 1;`,
			`sub v { $_[0] = 1 } sub w { v(shift) } my $q = undef; w($q); print $q + 1;`,
			`sub w { my $r = \shift; $$r = 1 } my $q = undef; w($q); print $q + 1;`,
			`sub w { $_ = 1 for shift } my $q = undef; w($q); print $q + 1;`,
			`sub w { eval '$_[0] = 1' } my $q = undef; w($q); print $q + 1;`,
			`my $q; sub w { $q = 1 } $q = undef; eval 'w'; print $q + 1;`,
			`my $q; sub w { $q = 1 } $q = undef; eval 'main->w'; print $q + 1;`,
			// Left by the turn before.
			`my $q; sub w { $q = 2 } $q = undef; my $i = 0; while ($i < 2) { print $q + 1 if $i; w(); $i++ }`,
			`my $q = undef; my $r = \$q; for (1, 2) { print $q + 1 if $_ == 2; $$r = 1 }`,
			`sub w { $_[0] = 1 } my $q = undef; for (1, 2) { print $q + 1 if $_ == 2; w($q) }`,
			`my $q; my $s = sub { $q = 1 }; $q = undef; for (1, 2) { print $q + 1 if $_ == 2; $s->() }`,
			`my $q; sub w { $q = 1 } $q = undef; for (1, 2) { print $q + 1 if $_ == 2; main->w }`,
			`my $q; sub w { $q = 1 } $q = undef; do { print $q + 1 if $_; w() } for 0, 1;`,
			`my $q = undef; for (1, 2) { print $q + 1 if $_ == 2; $q++ }`,
			deferred + `my $x; { defer { $x++ } $x = undef } print $x + 1;`,
			`my ($p, $q); my $r = \$q; ($p, $q) = (1, undef); $$r = 1; print $q + 1;`,
			`my ($p, $q); sub w { $q = 1 } ($p, $q) = (1, undef); w(); print $q + 1;`,
		},
		"note": {
			`my $x = 5; eval { die if !@ARGV; $x = undef }; print $x + 1;`,
			try + `my $x = 5; try { die } catch ($e) { eval { die if !@ARGV; $x = undef } } print $x + 1;`,
			try + `my $x = 5; eval { die if !@ARGV; try { die } catch ($e) { $x = undef } }; print $x + 1;`,
			try + `my $x = 5; try { die if !@ARGV; $x = undef } catch ($e) { } print $x + 1;`,
			// In a list.
			`my $p = 5; eval { return 1 if !@ARGV; $p = undef; }; my ($x) = ($p, 1); print $x + 1;`,
			`sub f { my $p = 5; eval { die if !@ARGV; $p = undef; }; return ($p, 1) } my ($x) = f(); print $x + 1;`,
		},
		// One path gives the undef, and perl never warns: what the sub called does, or what `//` proves, is not followed.
		"path": {
			`sub f { my $p = 5; eval { g(); $p = undef; }; return ($p, 1) } sub g { die } my ($x) = f(); print $x + 1;`,
			`my ($h, $n); if (@ARGV) { ($h, $n) = ("a", 1) } else { ($h, $n) = (undef, 1) } if (($h // "") eq "" || $h eq "a") { print 1 }`,
		},
		// What is lost: perl warns of each, and what the call runs is not known, or not followed.
		"lost": {
			`sub ok { my ($v) = @_; return defined $v } no warnings; *ok = sub { 1 }; use warnings; my $x = undef; if (ok($x)) { print $x + 1 }`,
			`sub see { print "a" if $_[0]; $_[0] ||= 0 if 0; 1 } my $x = undef; see($x); print $x + 1;`,
			`my $q = undef; sub w { $q = 2 if 0 } w(); print $q + 1;`,
		},
		"error": {
			`sub see { my ($v) = @_; $v = 1; 1 } my $x = undef; see($x); print $x + 1;`,
			`my $x = undef; eval 'die unless defined $x'; print $x + 1;`,
			`my $q; sub w { $q = 2 } w(); $q = undef; print $q + 1;`,
			`sub w { 1 } my $q = undef; w(); print $q + 1;`,
			`my $q = undef; sub w { my $q = 2 } w(); print $q + 1;`,
			`my $q; sub w { my $q = 1; { $q = 2 } } $q = undef; w(); print $q + 1;`,
			`my $q = undef; my $r = \$q; print $q + 1;`,
			`my $x = undef; my @l = map { $_ } $x; print $x + 1;`,
			`package P; sub f { return undef } package main; sub f { 2 } my $q = P::f(); print $q + 1;`,
			`my $q = undef; for my $v ($q) { print "a" } print $q + 1;`,
			`my $q = undef; my $z = length("a"); print $q + 1;`,
			`my $s = undef; undef $s; print $s + 1;`,
			`my $x = 5; eval { $x = undef }; print $x + 1;`,
			`my $x = 5; eval { $x = undef; die }; print $x + 1;`,
			`my $q; sub w { $q = 1 } $q = undef; for (1, 2) { print $q + 1; w() }`,
			`my $q = undef; (my $t = "a") =~ s/a/b/; print $q + 1;`,
			`my $q; sub w { $q = 1 } $q = undef; my %h = (a => 1); print "x $h{a} @{[1]}\n"; print $q + 1;`,
			`my ($p, $q) = (1, undef); print $q + 1;`,
		},
	}
	want := map[string]infer.Severity{"note": infer.Info, "path": infer.Info, "error": infer.Error}
	for kind, srcs := range rows {
		for _, src := range srcs {
			ds := diagsOf(t, src+"\n")
			silent := kind == "" || kind == "lost"
			if silent && len(ds) > 0 || !silent && (len(ds) != 1 || ds[0].Severity != want[kind]) {
				t.Errorf("%s\n%v, want %q", src, ds, kind)
			}
		}
	}
}

// visited is an SPPF read that counts in n each child asked for.
type visited struct {
	cst.SPPFNode
	n *int
}

func (v visited) Child(r, i int) visited {
	*v.n++
	return visited{v.SPPFNode.Child(r, i), v.n}
}

// TestSubReadOnceForItsCalls: what a sub may write of its arguments is found once, however often it is called.
func TestSubReadOnceForItsCalls(t *testing.T) {
	visits := func(lines, calls int) (n int) {
		src := "sub f { my ($v) = @_;\n" + strings.Repeat("print length($v);\n", lines) + "1 }\nmy $q = 1;\n" + strings.Repeat("f($q);\n", calls)
		nodeInfer(t, visited{nodeSPPF(t, src).Root(), &n}, src, infer.Options{})
		return n
	}
	short, long := visits(1, 60)-visits(1, 10), visits(100, 60)-visits(100, 10)
	if long > 2*short {
		t.Errorf("50 calls more take %d visits for a sub of 100 lines and %d for one of 1", long, short)
	}
}
