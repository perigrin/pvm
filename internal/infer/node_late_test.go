// ABOUTME: Tests which variable a name reads in the rest of the statement declaring it, in a loop's list and in a catch.
// ABOUTME: Each program has two variables of one name, one that bless takes and one it dies of, recorded from perl 5.42.0.

package infer_test

import (
	"os/exec"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/perltest"
)

// blessed is a program and what perl 5.42.0 dies of in it, or "" where it runs.
type blessed struct{ src, dies string }

const notRef, notDeclared = "Can't bless non-reference value", "Global symbol"

// TestNodeDeclarationInForce: a `my`, `our` or `state` is in force from the statement after its own, or from the block
// its condition heads, a loop's variable in the loop's body, and a catch's in the catch's block.
func TestNodeDeclarationInForce(t *testing.T) {
	rows := []blessed{
		{`my $x = {}; for my $x (bless($x, 'F')) { 1 }`, ""},
		{`my $x = undef; for my $x (bless($x, 'F')) { 1 }`, notRef},
		{`my $x = {}; for my $x (undef) { bless $x, 'F' }`, notRef},
		{`use v5.36; my $x = undef; for my ($x, $y) (bless($x, 'F'), 1) { 1 }`, notRef},
		{`my $x = {}; my @y = (my $x = undef, bless($x, 'F'));`, ""},
		{`my $x = undef; my @y = (my $x = {}, bless($x, 'F'));`, notRef},
		{`my $x = {}; (my $x = undef) || bless($x, 'F');`, ""},
		{`my $x = {}; my $y = (my $x = undef) // bless($x, 'F');`, ""},
		{`my $x = {}; f((my $x = undef), bless($x, 'F')); sub f { }`, ""},
		{`my $x = {}; for (my $x = undef, my $q = bless($x, 'F'); 0;) { 1 }`, ""},
		{`my $x = {}; for (my $x = undef; bless($x, 'F'); ) { 1 }`, notRef},
		{`my $x = {}; my $x = bless($x, 'F');`, ""},
		{`my $x = undef; my $x = bless($x, 'F');`, notRef},
		{`my $x = {}; my $x = do { 1; bless($x, 'F') };`, ""},
		{`my $x = undef; my $x = do { 1; bless($x, 'F') };`, notRef},
		{`my $x = {}; my @y = (my $x = undef, do { 1; bless($x, 'F') });`, ""},
		{`my $x = {}; my @y = (my $x = undef, sub { bless($x, 'F') }->());`, ""},
		{`my $x = {}; my $y = (my $x = undef, 1) && eval { bless($x, 'F'); 1 } or die $@;`, ""},
		{`my $x = {}; if ((my $x = undef) || bless($x, 'F')) { 1 }`, ""},
		{`my $x = {}; if (my $x = undef) { 1 } else { bless($x, 'F') }`, notRef},
		{`my $x = {}; if (my $x = undef) { 1 } elsif (bless($x, 'F')) { 1 }`, notRef},
		{`my $x = {}; if (my $x = undef) { 1 } bless($x, 'F');`, ""},
		{`my $x = {}; unless (my $x = undef) { bless($x, 'F') }`, notRef},
		{`my $x = {}; my $n; while (!$n++ && !(my $x = undef)) { 1 } bless($x, 'F');`, ""},
		{`my $x = {}; my $n; while (!$n++ && (!(my $x = undef) && bless($x, 'F'))) { 1 }`, ""},
		{`my $x = {}; bless($x, 'F') if !(my $x = undef);`, ""},
		{`my $x = {}; 1 if !(my $x = undef); bless($x, 'F');`, notRef},
		{`my $x = {}; my @y = (our $x = undef, bless($x, 'F'));`, ""},
		{`my @y = (our $x = undef, bless($x, 'F'));`, notRef},
		{`my $x = {}; our $x = undef; bless($x, 'F');`, notRef},
		{`use feature 'state'; my $x = {}; my @y = (state $x = undef, bless($x, 'F'));`, ""},
		{`use feature 'state'; my $x = {}; state $x = undef; bless($x, 'F');`, notRef},
		{`use v5.36; my $p = {}; sub f($p = bless($p, 'F')) { 1 } BEGIN { $p = {} } f();`, ""},
		{`use v5.40; my $e = undef; try { die {} } catch ($e) { bless($e, 'F') }`, ""},
		{`use v5.40; my $e = {}; try { die 5 } catch ($e) { $e = undef } bless($e, 'F');`, ""},
		{`use v5.40; my $e = {}; try { die 5 } catch ($e) { $e = undef; bless($e, 'F') }`, notRef},
		{`my @x = ({}); my @y = (my @x = (undef), bless($x[0], 'F'));`, ""},
		{`my %x = (k => {}); my @y = (my %x = (k => undef), bless($x{k}, 'F'));`, ""},
		{`my $x = {}; my ($y, $x) = (1, bless($x, 'F'));`, ""},
		{`my $x = {}; my @y = ((my $x = undef) // ($x = undef), 1); bless($x, 'F');`, notRef},
		{`my $x = {}; my @y = (my $x = {}, $x = undef); bless($x, 'F');`, ""},
		{`my $x = undef; my @y = (my $x = undef, $x = {}); bless($x, 'F');`, notRef},
		{`my $x = {}; chomp(my $x = undef); bless($x, 'F');`, notRef},
		{`my $x = {}; my @y = map { my $x = undef; 1 } bless($x, 'F');`, ""},
		{`use v5.40; use experimental 'class'; my $x = {}; class P { field $x = bless($x, 'F'); } P->new;`, ""},
		{`use strict; for my $x ($x) { 1 }`, notDeclared},
		{`use strict; my @y = (my $x = 1, $x);`, notDeclared},
		{`use strict; my $x = sub { $x };`, notDeclared},
		{`use strict; my $x = $x;`, notDeclared},
		{`use strict; if (my $x = 1) { $x } else { $x }`, ""},
		{`use strict; for (my $x = 0; $x; $x++) { $x }`, ""},
		{`use strict; print our $x = 1, $x;`, ""},
		{`use v5.40; try { die 5 } catch ($e) { $e }`, ""},
		{`use v5.40; try { die 5 } catch ($e) { 1 } $e;`, notDeclared},
		{`use v5.36; sub f($p, $q = $p) { $q } f(1);`, ""},
		{`use v5.36; sub f($p = $p) { 1 }`, notDeclared},
		{`use v5.40; use experimental 'class'; class P { field $x = $x; }`, notDeclared},
	}
	checkBlessed(t, rows)
}

// TestNodeTryThatNeverEnds: past a try whose block always dies or returns, only the catch's block has run to its end.
func TestNodeTryThatNeverEnds(t *testing.T) {
	checkBlessed(t, []blessed{
		{`use v5.40; my $x = undef; try { die 5 } catch ($e) { $x = {} } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; try { die 5 if @ARGV } catch ($e) { $x = {} } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = undef; try { die 5 if !@ARGV; $x = 1 } catch ($e) { $x = {} } bless($x, 'F');`, ""},
		{`use v5.40; my $x = {}; try { $x = undef; die 5 } catch ($e) { } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = undef; try { try { die 5 } catch ($e) { 1 } } catch ($e) { $x = {} } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = undef; try { try { die 5 } catch ($e) { $x = {} } } catch ($e) { die } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; try { eval { die 5 } } catch ($e) { $x = {} } bless($x, 'F');`, notRef},
		{`use v5.40; sub f { my $x = undef; try { return 1 } catch ($e) { $x = {} } bless($x, 'F') } f();`, ""},
		{`use v5.40; sub f { my $x = undef; try { return 1 if @ARGV; die 5 } catch ($e) { $x = {} } bless($x, 'F') } f();`, ""},
		{`use v5.40; sub f { my $x = undef; try { return g() } catch ($e) { $x = {} } bless($x, 'F') } sub g { die 5 } f();`, ""},
		{`use v5.40; sub f { my $x = undef; try { 1 } catch ($e) { return 1 } bless($x, 'F') } f();`, notRef},
		{`use v5.40; my $x = undef; for (1) { try { die 5 } catch ($e) { $x = {} } } bless($x, 'F');`, ""},
		{`use v5.40; use experimental 'try'; my $x = undef; try { die 5 } catch ($e) { $x = {} } finally { 1 } bless($x, 'F');`, ""},
		{`use v5.40; my $x = undef; for (1) { try { $x = {}; last if !@ARGV; die 5 } catch ($e) { $x = undef } } bless($x, 'F');`, ""},
		{`use v5.40; use experimental 'try'; sub f { my $x = undef; try { $x = {}; return 1 } catch ($e) { $x = undef } finally { bless($x, 'F') } } f();`, ""},
		{`use v5.40; my $x = undef; my $y = do { try { $x = {}; die 5 } catch ($e) { 1 } }; bless($x, 'F');`, ""},
		// The catch's undef is certain where nothing else leads on.
		{`use v5.40; my $x = {}; try { die 5 } catch ($e) { $x = undef } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = fileno(STDIN); try { die 5 } catch ($e) { $x = undef } bless($x, 'F');`, notRef},
		{`use v5.40; my $x = {}; for (1) { try { last if !@ARGV; die 5 } catch ($e) { $x = undef } } bless($x, 'F');`, ""},
		{`use v5.40; my $x = {}; eval { try { return 1 } catch ($e) { $x = undef } }; bless($x, 'F');`, ""},
		{`use v5.40; my $x = {}; try { 1 } catch ($e) { $x = undef } bless($x, 'F');`, ""},
	})
}

// checkBlessed holds the diagnostics of each program, and perl itself, against what was recorded.
func checkBlessed(t *testing.T, rows []blessed) {
	t.Helper()
	for _, c := range rows {
		res, _ := analyzeNode(t, c.src)
		got := ""
		if len(res.Strict) > 0 {
			got = notDeclared
		}
		if len(res.Diagnostics) > 0 {
			got = notRef
		}
		if got != c.dies {
			t.Errorf("%s: %q, want %q; %v %v", c.src, got, c.dies, res.Diagnostics, res.Strict)
		}
	}
	perl := perltest.Perl542(t)
	for _, c := range rows {
		out, err := exec.Command(perl.Path, "-e", c.src).CombinedOutput()
		if (err != nil) != (c.dies != "") || !strings.Contains(string(out), c.dies) {
			t.Errorf("%s: recorded %q, perl says %v %s", c.src, c.dies, err, out)
		}
	}
}
