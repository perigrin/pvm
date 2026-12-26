// ABOUTME: Programs on which infer and perl 5.42.0 disagree, or infer's types and perl's values, found by the older tests.
// ABOUTME: Each row names the issue or the cause it waits on, and fails once infer agrees with perl.

package infer_test

import (
	"testing"

	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/types"
)

// TestOpenDifferences: what infer reports by default of each program is not what perl 5.42.0 -w says of it: a false error
// where falseError is set, and otherwise a true report infer does not give. None is accepted by being here; those of a
// kind TestAcceptedLostReports holds say so. The programs whose undef is only possible, and which perl still dies or warns
// on, are not here but where wantPossibleUndef is called. A row that fails is right now: move its programs to a test that
// wants them so.
func TestOpenDifferences(t *testing.T) {
	const guarded = "sub z { $_[0] = undef } my $o = shift; my @r = ({}, undef); if (ref $r[0]) { "
	const count = "use POSIX qw(fmod); use List::Util qw(first sum max); my @n = (1, 2, 3); my $f = "
	for _, c := range []struct {
		why, perl  string
		falseError bool
		programs   []string
	}{
		{"c903312d: an element written through an alias or a slice keeps the type it had", "runs each and says nothing", true, []string{
			`my @r = ({}, 1); for my $e (@r[0,1]) { $e = \*STDOUT } close $r[0];`,
			`my @r = ({}); for my $e (reverse @r) { $e = \*STDOUT } close $r[0];`,
			`my @r = ({}); $_ = \*STDOUT for grep { 1 } @r; close $r[0];`,
			`my @r = ({}); for my $e (@r) { my $f = \$e; $$f = \*STDOUT } close $r[0];`,
			`my @r = ({}); sub { $_[0] = \*STDOUT }->($r[0]); close $r[0];`,
			`sub z { $_[0] = \*STDOUT } my @r = ({}); for my $e (@r) { z($e) } close $r[0];`,
			`my @r = ({}); @r[0,1] = (\*STDOUT, 1); close $r[0];`,
			`my %h = (n => {}); for my $e (values %h) { $e = \*STDOUT } close $h{n};`,
			`my %h = (n => {}); my $k = "n"; $h{$k} = \*STDOUT; close $h{n};`,
			`my %h = (n => {}); $h{q(n)} = \*STDOUT; close $h{n};`,
			`my $r = [{}]; @$r = (\*STDOUT); close $r->[0];`,
		}},
		{"5d273275: infer reads no value of a string but from '...' and a \"...\" without an escape", "Argument ... isn't numeric in addition (+)", false, []string{
			`print q(abc) + 1;`,
			`print qq(abc) + 1;`,
			`print "\x61" + 1;`,
			`print "\N{U+61}" + 1;`,
			`print "\141" + 1;`,
			"print <<'E' + 1;\nabc\nE\n",
			`print v1.2.3 + 1;`,
			`print 1.2.3 + 1;`,
		}},
		{`b5c9976a: \&Carp::confess is taken for a call of it, which exits`, "Useless use of single ref constructor in void context", true, []string{
			`use Carp; my $f = {}; if (!@ARGV) { $f = \*STDOUT; \&Carp::confess; } close $f;`,
			`my $f = {}; if (!@ARGV) { $f = \*STDOUT; \&CORE::die; } close $f;`,
		}},
		{"a sub that jumps out of its caller's loop is not followed there", "Exiting subroutine via last", true, []string{
			`my $m = undef; sub out { last } for (1, 2) { $m = 5; out(); $m = undef } print $m + 1;`,
		}},
		{"a loop never ends only where its condition is a literal or left out", "runs each and says nothing", true, []string{
			`sub f { while (!0) { return } print 5 + "abc" } f();`,
			`use constant ON => 1; sub f { while (ON) { return } print 5 + "abc" } f();`,
			`sub f { do { return } while 1; print 5 + "abc" } f();`,
		}},
		{"a sub that jumps out of its caller's loop is not followed there", `Exiting subroutine via last, Argument "abc" isn't numeric`, false, []string{
			`sub out { last } while (1) { out() } print 5 + "abc";`,
		}},
		{"TestAcceptedLostReports: an element's undef is not relied on", "Can't bless non-reference value", false, []string{
			guarded + `undef $r[0]; bless $r[0], "Foo" }`,
			guarded + `for (@r) { $_ = undef } bless $r[0], "Foo" }`,
			guarded + `z($r[0]); bless $r[0], "Foo" }`,
			guarded + `my @r = (undef); bless $r[0], "Foo" }`,
			// c903312d: here infer still takes the element for a reference.
			guarded + `for my $e (@r) { $e = undef } bless $r[0], "Foo" }`,
			guarded + `for my $e (@r) { undef $e } bless $r[0], "Foo" }`,
			guarded + `for my $e (@r[0,1]) { $e = undef } bless $r[0], "Foo" }`,
			guarded + `for my $e (reverse @r) { $e = undef } bless $r[0], "Foo" }`,
			guarded + `$_ = undef for grep { 1 } @r; bless $r[0], "Foo" }`,
			guarded + `for my $e (@r) { my $f = \$e; $$f = undef } bless $r[0], "Foo" }`,
			guarded + `sub { $_[0] = undef }->($r[0]); bless $r[0], "Foo" }`,
			guarded + `for my $e (@r) { z($e) } bless $r[0], "Foo" }`,
			`package O; sub m { $_[1] = undef } package main; my $o = bless [], "O"; my @r = ({}, undef); ` +
				`if (ref $r[0]) { for my $e (@r) { $o->m($e) } bless $r[0], "Foo" }`,
			guarded + `@r[0,1] = (undef, undef); bless $r[0], "Foo" }`,
			guarded + `my $i = 0; $r[$i] = undef; bless $r[0], "Foo" }`,
		}},
		{"TestAcceptedLostReports: an element's undef is not relied on", "Use of uninitialized value in addition (+)", false, []string{
			"my $x = undef; my @u = ($x); print $u[0] + 1;",
			"my @u = (undef, undef); my @w = @u; print $w[0] + 1;",
			"my @u = (undef, undef); my ($v) = @u; print $v + 1;",
		}},
		{"73a77d23: mayOverride holds an arity report back where the file declares a sub of the name, though it overrides only lock",
			"Not enough arguments for getgrgid, for rename", false, []string{
				`sub getgrgid { "u" } print getgrgid(), "\n";`,
				`sub rename { "fake" } print rename(), "\n";`,
			}},
		{"26f057c4: use subs is taken to give defined another sub, though perl lets none take its place", "Can't use 'defined(@array)'", false, []string{
			`use subs "defined"; sub defined { 1 } my @a; print defined(@a);`,
		}},
		{"554dc98e: a call among the arguments is taken to give any number of them, though its .tpm declares one",
			`Usage: POSIX::fmod(x, y), Use of uninitialized value, and twice Argument "abc" isn't numeric`, false, []string{
				count + "fmod(first { 1 } @n);",
				count + "fmod(max(@n), undef);",
				count + `fmod(sum(@n), "abc");`,
				`use Socket qw(sockaddr_in inet_aton); my $x = sockaddr_in("abc", inet_aton("127.0.0.1"));`,
			}},
		{`b5c9976a: \&Carp::confess is taken for a call of it, which exits`, "Use of uninitialized value $x in addition (+)", false, []string{
			`use Carp; my $x = @ARGV ? undef : 3; unless (defined $x) { \&Carp::confess } print $x + 1;`,
		}},
		{"c074de79: the undef is taken for fileno's alone, which is only possible, and $1 for a Str where no group was matched",
			"Use of uninitialized value in numeric eq (==)", false, []string{
				`sub xf { return $1 if @_; return fileno $_[0] } print "x" if xf(\*STDOUT) == 1;`,
				`sub xf { return $1 if $_[0] !~ /(\d+)/; return fileno $_[0] } print "x" if xf("ab") == 1;`,
				`sub xf { return $2 if $_[0] =~ /(\d+)/; return fileno $_[0] } print "x" if xf("a7") == 1;`,
			}},
		{"1d5334d5: a Str a sub returns is not reported as an operand of ==, as a literal one is",
			`Argument "a" isn't numeric in numeric eq (==)`, false, []string{
				`sub xf { return $1 if $_[0] =~ /([a-z])/; return fileno $_[0] } print "x" if xf("a") == 1;`,
				`"x5" =~ /(\d)/; sub xf { return $1 if $_[0] =~ /([a-z])/; return fileno $_[0] } print "x" if xf("a") == 1;`,
			}},
	} {
		for _, src := range c.programs {
			if diags := diagsOf(t, src); (len(diags) != 0) != c.falseError {
				t.Errorf("%s\n%v is what perl 5.42.0 says now: %s\nit waited on %s", src, diags, c.perl, c.why)
			}
		}
	}
	// max of an empty list is undef: perl 5.42.0 -w warns "Use of uninitialized value in subroutine entry". The call's count
	// is not known here either (554dc98e).
	const floor = "use POSIX qw(floor); use List::Util qw(max); my @e; my $x = floor(max(@e));"
	if diags := diagsWithOptions(t, floor, infer.Options{WarnPossibleUndef: true}); len(diags) != 0 {
		t.Errorf("%s\n%v is reported under WarnPossibleUndef now", floor, diags)
	}
}

// TestOpenTypeDifferences: infer's type of text in each program is not the one perl 5.42.0's value has. No report rests
// on it.
func TestOpenTypeDifferences(t *testing.T) {
	const match = "my $s = 'abc'; "
	for _, c := range []struct {
		why, src, text string
		is, should     types.Type
	}{
		{"afdcb0fc: `my \\@a = f()` calls f with wantarray false", "use feature qw(refaliasing declared_refs); my \\@a = localtime();", "localtime()",
			types.List, types.Undef | types.Str},
		// A condition is evaluated in scalar context, where a match is true or false, not the list of its captures: a sub
		// reporting wantarray says "scalar" in each of these places.
		{"be332cc9: a condition", match + "if ($s =~ /b/) { print 1 }", "$s =~ /b/", types.List, types.Boolean},
		{"be332cc9: a condition", match + "if (0) { print 0 } elsif ($s =~ /b/) { print 1 }", "$s =~ /b/", types.List, types.Boolean},
		{"be332cc9: a condition", match + "unless ($s =~ /b/) { print 1 }", "$s =~ /b/", types.List, types.Boolean},
		{"be332cc9: a condition", match + "print 1 if $s =~ /b/;", "$s =~ /b/", types.List, types.Boolean},
		{"be332cc9: a condition", match + "while ($s =~ /b/) { last }", "$s =~ /b/", types.List, types.Boolean},
		{"be332cc9: a condition", match + "for (; $s =~ /b/; ) { last }", "$s =~ /b/", types.List, types.Boolean},
		{"be332cc9: a condition", match + "my $r = $s =~ /b/ ? 1 : 0;", "$s =~ /b/", types.List, types.Boolean},
		{"be332cc9: an operand of !", match + "my $r = !($s =~ /b/);", "$s =~ /b/", types.List, types.Boolean},
		{"be332cc9: an operand of not", match + "my $r = not $s =~ /b/;", "$s =~ /b/", types.List, types.Boolean},
	} {
		ty, _ := analyzeSource(t, []byte(c.src))
		if got, _ := findNodeType(ty, []byte(c.src), c.text); got != c.is {
			t.Errorf("%s\n%s is %v, was %v and should be %v: %s", c.src, c.text, got, c.is, c.should, c.why)
		}
	}
}
