// ABOUTME: Tests what psc makes of code past a statement that always leaves: a branch, a block, a try, a next or a last.
// ABOUTME: Each program is recorded from perl 5.42.0, which it dies in by the value the walk says a variable holds there.

package infer_test

import (
	"os/exec"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/perltest"
)

// TestNodeStatementAlwaysLeaves: what always returns, dies or leaves a loop leaves nothing to what follows it, which has
// no error of its own where it never runs; what a next or last leaves a variable reaches what follows the loop.
func TestNodeStatementAlwaysLeaves(t *testing.T) {
	checkBlessed(t, []blessed{
		{`use v5.40; my $x = undef; try { if (@ARGV) { die 5 } else { die 6 } } catch ($e) { $x = {} } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; try { { die 5 } } catch ($e) { $x = {} } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; try { try { die 5 } catch ($e) { die 6 } } catch ($e) { $x = {} } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; for (1) { try { next } catch ($e) { $x = {} } bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; for (1) { try { last } catch ($e) { $x = {} } bless($x, 'F') }`, ""},
		{`use v5.40; sub f { my $x = undef; try { die 5 } catch ($e) { return 1 } bless($x, 'F') } f();`, ""},
		{`use v5.40; sub f { my $x = undef; if (@ARGV) { return 1 } else { return 2 } bless($x, 'F') } f();`, ""},
		{`use v5.40; sub f { my $x = undef; return 1; bless($x, 'F') } f();`, ""},
		{`use v5.40; sub f { my $x = undef; { return 1 } bless($x, 'F') } f();`, ""},
		{`use v5.40; my $x = undef; for (1) { next; bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; if (!@ARGV) { if (@ARGV) { die 5 } else { $x = {} } } else { if (@ARGV) { die 5 } else { die 6 } } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; for (1) { if (@ARGV) { next } else { $x = {} } bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; { { last } } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = undef; try { { last if !@ARGV; die 5 } } catch ($e) { $x = {} } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = undef; try { { last } die 5 } catch ($e) { $x = {} } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; for (1, 2) { if ($_ == 1) { $x = {}; next } bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; for (2, 1) { $x = undef; if ($_ == 1) { $x = {}; next } bless($x, 'F') }`, notRef},
		{`use v5.40; my $x = 5; for (1, 2) { if ($_ == 1) { $x = {}; next } bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; for (1, 2) { $x = {}, next if $_ == 1; bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; for (1, 2) { unless (defined $x) { $x = {}; next } bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; while (1) { if ($x) { bless($x, 'F'); last } $x = {}; }`, ""},
		{`use v5.40; my $x = undef; while (1) { if (!$x) { $x = {}; next } bless($x, 'F'); last }`, ""},
		{`use v5.40; my $x = undef; while (1) { if (!$x) { $x = {}; redo } bless($x, 'F'); last }`, ""},
		{`use v5.40; my $x = undef; for (1, 2) { if ($_ == 1) { $x = {}; next } else { 1 } if ($_ == 5) { $x = []; next } bless($x, 'F') }`, ""},
		{`use v5.40; my $x; OUTER: for my $i (1, 2) { for my $j (1) { if ($i == 1) { $x = {}; next OUTER } } bless($x, 'F') }`, ""},
		{`use v5.40; my @a; for (1, 2) { if ($_ == 1) { $a[0] = {}; next } bless($a[0], 'F') }`, ""},
		{`use v5.40; my $x = undef; { try { $x = {}; last } catch ($e) { 1 } } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; sub g { exit; my $y = undef; bless($y, 'F') } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = undef; OUTER: for (1) { for (1) { if (@ARGV) { next OUTER } else { $x = {} } bless($x, 'F') } }`, ""},
		{`use v5.40; my $x = undef; OUTER: for (1) { for (1) { next } bless($x, 'F') }`, notRef},
		{`use v5.40; my $x = undef; OUTER: { { last OUTER } bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; OUTER: { INNER: { last INNER } bless($x, 'F') }`, notRef},
		{`use v5.40; my $x = undef; { last; } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = {}; { $x = undef; last; } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = undef; { $x = {}; last; } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; { $x = {}; last if !@ARGV; $x = undef } bless($x, 'F');`, ""},
		{`use v5.40; my $x = {}; { last if !@ARGV; $x = undef } bless($x, 'F');`, ""},
		{`use v5.40; my $x = {}; for (1) { $x = undef; last } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = undef; for (1) { $x = {}; last } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; for (1) { $x = {}; next } continue { bless($x, 'F') }`, ""},
		{`use v5.40; my $x = {}; for (1) { $x = undef; next } continue { bless($x, 'F') }`, notRef},
		{`use v5.40; my $x = {}; for (1) { $x = undef; last } continue { bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; for (1) { $x = {}; last } continue { $x = undef } bless($x, 'F');`, ""},
		{`use v5.40; my $x = {}; for (1) { next } continue { $x = undef } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = undef; { next } continue { $x = {} } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; { $x = {}; next if !@ARGV; $x = 1 } continue { bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; my $n = 0; { if (!$n++) { redo } else { $x = {} } bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; my $n = 0; { if (!$n++) { $x = {}; redo } bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; my $i = 0; while ($i++ < 1) { if (@ARGV) { next } else { $x = {} } bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; my $i = 0; until ($i++) { if (@ARGV) { last } else { $x = {} } bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; for (my $i = 0; $i < 1; $i++) { if (@ARGV) { next } else { $x = {} } bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; for (my $i = 0; $i < 1; $i++) { unless (!@ARGV) { next } else { $x = {} } bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; for (1) { unless (@ARGV) { $x = {} } else { next } bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; for (1) { if (@ARGV) { next } elsif (!@ARGV) { $x = {} } else { last } bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; for (1) { if (@ARGV) { next } elsif (!@ARGV) { 1 } else { last } bless($x, 'F') }`, notRef},
		{`use v5.40; my $x = undef; for (1) { if (@ARGV) { next } elsif (@ARGV > 1) { last } $x = {}; bless($x, 'F') }`, ""},
		{`use v5.40; sub f { my $x = undef; if (@ARGV) { return } elsif (@ARGV > 1) { die } else { $x = {} } bless($x, 'F') } f();`, ""},
		{`use v5.40; sub f { my $x = undef; unless (@ARGV) { $x = {} } else { return } bless($x, 'F') } f();`, ""},
		{`use v5.40; sub f { my $x = undef; if (!@ARGV) { return } elsif (@ARGV > 1) { die } else { return 2 } bless($x, 'F') } f();`, ""},
		{`use v5.40; sub f { my $x = undef; if (!@ARGV) { 1 } elsif (@ARGV > 1) { die } else { return 2 } bless($x, 'F') } f();`, notRef},
		{`use v5.40; my $x = undef; for (1) { do { next } if @ARGV; $x = {}; bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; for (1) { ($x = {}, next) if !@ARGV; 1 } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; $x = {}, last for 1, 2; bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; { { last while 1 } bless($x, 'F') }`, notRef},
		{`use v5.40; my $x = undef; { { last for 1 } bless($x, 'F') }`, notRef},
		{`use v5.40; my $x = undef; OUTER: { { last } last OUTER } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = undef; OUTER: for (1) { $x = {}; for (1) { last OUTER } $x = undef } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; goto L; M: bless($x, 'F'); exit; L: goto M;`, notRef},
		{`use v5.40; my $x = undef; exit; bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; f(); exit; sub f { bless($x, 'F') }`, notRef},
		{`use v5.40; my $x = undef; exit; END { bless($x, 'F') }`, notRef},
		{`use v5.40; sub f { my $x = undef; return 1; my $g = sub { bless($x, 'F') }; } f();`, ""},
		{`use v5.40; my $x = undef; sub { return 1; bless($x, 'F') }->(); 1;`, ""},
		{`use v5.40; my $x = undef; sub { return 1 }->(); bless($x, 'F');`, notRef},
		{`use v5.40; my $x = undef; eval { die 5; bless($x, 'F') }; 1;`, ""},
		{`use v5.40; my $x = undef; eval { die 5 }; bless($x, 'F');`, notRef},
		{`use v5.40; my $x = undef; do { 1; bless($x, 'F') } if !@ARGV;`, notRef},
		{`use v5.40; sub f { my $x = undef; goto &g; bless($x, 'F') } sub g { 1 } f();`, ""},
		{`use v5.40; my $x = undef; { sub h { die 5 } bless($x, 'F') }`, notRef},
		{`use v5.40; my $x = undef; { package Q { sub h { die 5 } } bless($x, 'F') }`, notRef},
		{`use v5.40; my $x = undef; if (!@ARGV) { exit } else { exit } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; try { exit } catch ($e) { exit } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; { exit } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; for (@ARGV) { exit } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = undef; while (@ARGV) { die } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = undef; if (@ARGV) { exit } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = undef; eval { if (@ARGV) { die 1 } else { die 2 } bless($x, 'F') }; 1;`, ""},
		{`use v5.40; my $x = undef; eval { if (@ARGV) { die 1 } else { die 2 } $x = {} }; bless($x, 'F');`, notRef},
		{`use v5.40; my $x = undef; eval { $x = {}; if (@ARGV) { die 1 } else { die 2 } }; bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; my @a = map { if (@ARGV) { next } else { $x = {} } bless($x, 'F') } 1;`, ""},
		{`use v5.40; my $x = undef; { local $_ = 1; if ($_) { last } else { last } bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; for (1) { next unless defined $x; bless($x, 'F') }`, ""},
		{`use v5.40; my $x = {}; for (1) { next unless defined $x; bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; for (1) { if (defined $x) { 1 } else { next } bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; for (1, 2) { if ($_ == 1) { $x = {}; next } else { 1 } bless($x, 'F') }`, ""},
		{`use v5.40; my $x = undef; for (1) { return 1 if @ARGV; next if @ARGV; $x = {} } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; if (1) { try { die 1 } catch ($e) { die 2 if @ARGV } } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = {}; if (!@ARGV) { { $x = undef; last } } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = undef; for (1) { unless (defined $x) { $x = {}; last } } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; while (1) { unless (defined $x) { $x = {}; last } } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; for (1) { if (!$x) { $x = {}; last } } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; for (1) { unless ($x) { $x = {}; last } } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; for (1) { do { $x = {}; last } if !defined $x; } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; for (1) { $x = undef; unless (defined $x) { $x = {}; next } } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; for (1) { unless (defined $x) { $x = {}; last } $x = undef } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; my $y = undef; for (1) { unless (defined $y) { $x = {}; last } $x = undef } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; { unless (defined $x) { $x = {}; last } $x = undef } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; { last unless defined $x; $x = {} } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = undef; OUTER: for (1) { { unless (defined $x) { $x = {}; next OUTER } } $x = undef } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; OUTER: for (1) { { unless (defined $x) { $x = {}; last } } $x = undef } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = undef; OUTER: for (1) { if (@ARGV) { { next OUTER unless defined $x; } } $x = {} } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; OUTER: for (1) { for (@ARGV) { next OUTER unless defined $x; } $x = {} } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; for (1) { unless (defined $x) { last } $x = {}; last } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = undef; for (1) { unless (defined $x) { next } $x = {} } continue { $x = {} } bless($x, 'F');`, ""},
		{`use v5.40; my $x = 5; my $y = undef; for (1) { try { f(); next if !defined $y; } catch ($e) { 1 } $x = {}; } bless($x, 'F'); sub f { die 5 }`, ""},
		{`use v5.40; my $x = 5; my $y = undef; for (1) { eval { die 5; next if !defined $y; }; $x = {}; } bless($x, 'F');`, ""},
		{`use v5.40; my $x = 5; my $y = undef; for (1, 2) { next if !defined $y; $x = {}; } continue { $y = 1; } bless($x, 'F');`, ""},
		{`use v5.40; my $x = 5; my $y = undef; for (my $i = 0; $i < 2; $i++, $y = 1) { next if !defined $y; $x = {}; } bless($x, 'F');`, ""},
		{`use v5.40; my $x = 5; my $y = undef; for (1, 2) { for (1) { next if !defined $y; $x = {}; } $y = 1; } bless($x, 'F');`, ""},
		{`use v5.40; my $x = 5; my $y = undef; for (1, 2) { if (!defined $y) { $y = 1; next } $x = {}; } bless($x, 'F');`, ""},
		{`use v5.40; my $x = 5; my $y = undef; for (1, 2) { { last if !defined $y; $x = {}; } $y = 1; } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; try { for my $i (1) { $x = {}; die 6; } if ($x) { $x = 5; } } catch ($e) { } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; try { for my $i (1) { $x = {}; die 6; } if (@ARGV) { 1 } elsif ($x) { $x = 5; } } catch ($e) { } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; eval { for my $i (1) { $x = {}; die 6; } if ($x) { $x = 5; } }; bless($x, 'F');`, ""},
		{`use v5.40; my $x = 5; try { $x = {}; f(); $x = 5; } catch ($e) { } bless($x, 'F'); sub f { die 5 }`, ""},
		{`use v5.40; my $x = 5; my $y = undef; for (1, 2) { next unless $y; $x = {}; } continue { s1(\$y); } bless($x, 'F'); sub s1 { ${$_[0]} = 1 }`, ""},
		{`use v5.40; our $y = undef; my $x = 5; for (1, 2) { s1(); next unless $y; $x = {}; } sub s1 { $y = 1 } bless($x, 'F');`, ""},
		{`use v5.40; our $y = undef; my $x = 5; for (1, 2) { main->s1; next unless $y; $x = {}; } sub s1 { $y = 1 } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; exit; $y;`, notDeclared},
	})
}

// TestNodeErrorUnderACondition: perl 5.42.0 runs this, since its last always comes first, and it is an error all the
// same: on every path that reaches the bless $x is 5, as in any code that dies wherever its condition lets it run.
func TestNodeErrorUnderACondition(t *testing.T) {
	src := `use v5.40; my $x = 5; for (1, 2) { if ($_ == 1) { $x = {}; last } bless($x, 'F') }`
	if res, _ := analyzeNode(t, src); len(res.Diagnostics) != 1 || !strings.Contains(res.Diagnostics[0].Message, "got Int") {
		t.Errorf("%s: %v, want one error of the Int", src, res.Diagnostics)
	}
	perl := perltest.Perl542(t)
	if out, err := exec.Command(perl.Path, "-e", src).CombinedOutput(); err != nil {
		t.Errorf("%s: recorded as run, perl says %v %s", src, err, out)
	}
}

// TestNodeReplacedDieReturns: a die that is a sub's the file imports the name of comes back, as perl 5.42.0 dies of the
// undef after it.
func TestNodeReplacedDieReturns(t *testing.T) {
	src := `use v5.40; use subs 'die'; sub die { 1 } my $x = undef; die(5); bless($x, 'F');`
	opts := infer.Options{Loaded: load.Load([]byte(src))}
	if res := nodeInfer(t, nodeSPPF(t, src).Root(), src, opts); len(res.Diagnostics) != 1 {
		t.Errorf("%s: %v, want one error", src, res.Diagnostics)
	}
	out, err := exec.Command(perltest.Perl542(t).Path, "-e", src).CombinedOutput()
	if err == nil || !strings.Contains(string(out), notRef) {
		t.Errorf("%s: perl says %v %s", src, err, out)
	}
}
