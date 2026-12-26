// ABOUTME: Tests that what a loop's jumps leave its variables reaches the code after the loop, and that code only.
// ABOUTME: Each program runs on perl 5.42.0 -w too, whose warnings the rows are held to.

package infer_test

import (
	"os/exec"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/perltest"
)

// TestLoopExitsCarryTheirState: a last and a next give the code after their loop what each variable holds there, a next
// gives it to the continue block too, and a loop whose condition always holds is left by its lasts alone. What follows
// a loop that nothing ends never runs, so nothing is reported there.
func TestLoopExitsCarryTheirState(t *testing.T) {
	const (
		silent = iota // perl says nothing, and nor does psc
		wrong         // perl warns, and psc reports it
		lost          // perl warns, and psc cannot tell
	)
	for _, c := range []struct {
		src  string
		want int
	}{
		{`my $m = undef; while (1) { if (!@ARGV) { $m = 5; last } $m = undef; } print $m + 1;`, silent},
		{`my $m = undef; for my $i (1,2) { $m = $i; last if $i == 2; $m = undef } print $m + 1;`, silent},
		{`my $m = undef; L: { if (!@ARGV) { $m = 5; last L } $m = undef } print $m + 1;`, silent},
		{`my $m = {}; while (1) { if (!@ARGV) { $m = \*STDOUT; last } $m = {}; } close $m;`, silent},
		{`my $m = undef; while (1) { if (!@ARGV) { $m = 5; last } } print $m + 1;`, silent},
		// By next, redo, a label, and through a loop, a do, an eval or a sub.
		{`my $m = undef; for my $i (1, 2) { $m = $i; next if $i == 2; $m = undef } print $m + 1;`, silent},
		{`my $m = undef; for my $i (1) { if ($i) { $m = 5; next } $m = undef } continue { print $m + 1 }`, silent},
		{`my $m = undef; my $n = 0; { $n++; if ($n == 2) { $m = 5; last } $m = undef; redo } print $m + 1;`, silent},
		{`my $m = undef; OUT: for my $i (1, 2) { while (1) { if ($i == 2) { $m = 5; last OUT } last } $m = undef } print $m + 1;`, silent},
		{`my $m = undef; for (1, 2) { do { $m = 5; last } while (0); $m = undef } print $m + 1;`, silent},
		{`my $m = undef; while (1) { do { $m = 5; last } while (1); $m = undef } print $m + 1;`, silent},
		{`my $m = undef; for (1, 2) { $m = 5; eval { no warnings; last }; $m = undef } print $m + 1;`, silent},
		{`my $m = undef; while (1) { $m = 5; eval { no warnings; last }; $m = undef } print $m + 1;`, silent},
		{`my $m = undef; sub out { no warnings; last } for (1, 2) { $m = 5; out(); $m = undef } print $m + 1;`, silent},
		{`my $m = undef; sub out { no warnings; last } while (1) { $m = 5; out() } print $m + 1;`, silent},
		// What an earlier turn left, where the last's own turn has not surely written it.
		{`my $m = undef; my $i = 0; while (1) { last if $i++; $m = 5 } print $m + 1;`, silent},
		{`my $m = {}; my $i = 0; while (1) { last if $i++; $m = \*STDOUT } close $m;`, silent},
		{`my $m = {}; my $i = 0; while (1) { if (@ARGV) { $m = [] } last if $i++; $m = \*STDOUT } close $m;`, silent},
		{`my $m = {}; my $i = 0; while (1) { $m ||= {}; last if $i++; $m = \*STDOUT } close $m;`, silent},
		{`my $m = undef; for my $i (1, 2) { print $m + 1 if $i == 2; $m = 5; next if $i; $m = undef }`, silent},
		{`my $m = undef; for my $i (1, 2) { print $m + 1; $m = 5; next if $i; $m = undef }`, wrong},
		{`my %h = (a => {}); while (1) { if (!@ARGV) { $h{a} = \*STDOUT; last } $h{a} = {} } close $h{a};`, silent},
		// An undef that every way out leaves is certain.
		{`my $m = 5; while (1) { $m = undef; last } print $m + 1;`, wrong},
		{`my $m = undef; while (1) { last if !@ARGV } print $m + 1;`, wrong},
		{`my $m = undef; for (1, 2) { last if $_ == 2 } print $m + 1;`, wrong},
		{`my $m = 5; while (1) { $m = shift @ARGV; last unless defined $m } print $m + 1;`, wrong},
		{`my $m = undef; while (@ARGV) { if (@ARGV > 1) { $m = 5; last } } print $m + 1;`, wrong},
		{`my $m = 5; for (1, 2) { $m = undef; last if $_ == 2; $m = 5 } print $m + 1;`, lost},
		// Nothing ends these but a return, a die or an exit.
		{`sub f { while (1) { return } print 5 + "abc" } f();`, silent},
		{`sub f { while () { return } print 5 + "abc" } f();`, silent},
		{`sub f { for (;;) { return } print 5 + "abc" } f();`, silent},
		{`sub f { until (0) { return } print 5 + "abc" } f();`, silent},
		{`sub f { until ("") { return } print 5 + "abc" } f();`, silent},
		{`sub f { while (!0) { return } print 5 + "abc" } f();`, silent},
		{`sub f { return while 1; print 5 + "abc" } f();`, silent},
		{`sub f { do { return } while 1; print 5 + "abc" } f();`, silent},
		{`use constant ON => 1; sub f { while (ON) { return } print 5 + "abc" } f();`, silent},
		{`sub f { while (1) { for (1) { last } return } print 5 + "abc" } f();`, silent},
		{`sub f { my $m = undef; while (1) { return 5 if !@ARGV } print $m + 1 } f();`, silent},
		{`while (1) { exit } print 5 + "abc";`, silent},
		{`sub g { print 5 + "abc" } while (1) { g(); exit }`, wrong},
		{`BEGIN { *h = \&g } while (1) { h(); exit } sub g { print 5 + "abc" }`, wrong},
		{`{ while (1) { last } print 5 + "abc" }`, wrong},
		{`sub f { L: while (1) { for (1) { last L } } print 5 + "abc" } f();`, wrong},
		{`sub f { while (0) { return } print 5 + "abc" } f();`, wrong},
		{`sub f { while (0x0) { return } print 5 + "abc" } f();`, wrong},
		{`use constant ON => 0; sub f { while (ON) { return } print 5 + "abc" } f();`, wrong},
		{`sub out { no warnings; last } while (1) { out() } print 5 + "abc";`, wrong},
		{`my $m = undef; eval { while (1) { die } }; print $m + 1;`, wrong},
		{`my $m = {}; eval { if (!@ARGV) { while (1) { $m = \*STDOUT; die } } }; close $m;`, silent},
	} {
		if ds := diagsOf(t, c.src+"\n"); len(ds) > 0 != (c.want == wrong) {
			t.Errorf("%s\n%v, want reports %v", c.src, ds, c.want == wrong)
		}
		cmd := exec.Command(perltest.Perl542(t).Path, "-we", c.src)
		out, err := cmd.CombinedOutput()
		if warned := strings.Contains(string(out), " at -e line"); err != nil || warned != (c.want != silent) {
			t.Errorf("%s\nperl: %v %s, want a warning %v", c.src, err, out, c.want != silent)
		}
	}
}
