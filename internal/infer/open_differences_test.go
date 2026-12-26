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
// kind TestAcceptedLostReports holds say so. A row that fails is right now: move its programs to a test that wants them
// so.
func TestOpenDifferences(t *testing.T) {
	const guarded = "sub z { $_[0] = undef } my $o = shift; my @r = ({}, undef); if (ref $r[0]) { "
	const count = "use POSIX qw(fmod); use List::Util qw(first sum max); my @n = (1, 2, 3); my $f = "
	for _, c := range []struct {
		why, perl  string
		falseError bool
		programs   []string
	}{
		{"b4a6463e", "runs each and says nothing", true, []string{
			"my $y = undef; eval { $y->{k} = 1; 1 }; bless $y, 'Foo';",
			"my $y = undef; eval { $y->{k} = 1; die 'x' }; bless $y, 'Foo';",
			"my $c = 0; my $y = undef; eval { if ($c) { die 'x' } my $q = $y->{k} }; bless $y, 'Foo';",
			"my $c = 1; my $y = {}; my $r = !$c ? do { $y = undef; die 'no' } : 0; bless $y, 'Foo';",
			`my $p = undef; eval { die "x"; sub w { $p = {} } }; w(); bless $p, "Foo";`,
		}},
		{"a scalar or an element changed in place, by ++, --, s or tr, keeps the type it had", "runs each and says nothing", true, []string{
			"my @a = (5); my $x = {}; $x++; my $v = $a[$x];",
			"my @a = (5); my $x = {}; $x =~ s/.*/0/; my $v = $a[$x];",
			"my @a = (5); my @r = ({}); $r[0]++; my $v = $a[$r[0]];",
			"my @a = (5); my @r = ({}); --$r[0]; my $v = $a[$r[0]];",
			"my @a = (5); my @r = ({}); $r[0] =~ tr/0-9a-zA-Z()/0/d; my $v = $a[$r[0]];",
			"my @a = (5); my @r = ({}); for my $e (@r) { $e++ } my $v = $a[$r[0]];",
			"my @a = (5); my @r = ({}); s/.*/0/ for @r; my $v = $a[$r[0]];",
			"my @a = (5); my %h = (n => {}); $h{n}++; my $v = $a[$h{n}];",
		}},
		{"an element written through an alias or a slice keeps the type it had", "runs each and says nothing", true, []string{
			`my @r = ({}, 1); for my $e (@r[0,1]) { $e = \*STDOUT } close $r[0];`,
			`my @r = ({}); for my $e (reverse @r) { $e = \*STDOUT } close $r[0];`,
			`my @r = ({}); $_ = \*STDOUT for grep { 1 } @r; close $r[0];`,
			`my @r = ({}); for my $e (@r) { my $f = \$e; $$f = \*STDOUT } close $r[0];`,
			`my @r = ({}); sub { $_[0] = \*STDOUT }->($r[0]); close $r[0];`,
			`sub z { $_[0] = \*STDOUT } my @r = ({}); for my $e (@r) { z($e) } close $r[0];`,
			`my @r = ({}); @r[0,1] = (\*STDOUT, 1); close $r[0];`,
			`my %h = (n => {}); for my $e (values %h) { $e = \*STDOUT } close $h{n};`,
		}},
		{"the block of a map, a grep or a sort is taken to run, though its list may be empty", "runs each and says nothing", true, []string{
			"my $y = undef; my @a = (); my @m = map { $y->{k} } @a; open($y, '<', '/dev/null') or die; close $y;",
			"my $y = undef; my @a = (); my @m = grep { $y->{$_} } @a; open($y, '<', '/dev/null') or die; close $y;",
			"my $y = undef; my @a = (); my @m = sort { $y->{$a} cmp $y->{$b} } @a; open($y, '<', '/dev/null') or die; close $y;",
			`my $f = \*STDOUT; my @a = (); my @m = map { $f = {}; 1 } @a; close $f;`,
		}},
		{`\&Carp::confess is taken for a call of it, which exits`, "Useless use of single ref constructor in void context", true, []string{
			`use Carp; my $f = {}; if (!@ARGV) { $f = \*STDOUT; \&Carp::confess; } close $f;`,
			`my $f = {}; if (!@ARGV) { $f = \*STDOUT; \&CORE::die; } close $f;`,
		}},
		{"e2b974a7, though a map's or a grep's block that never runs is not reported under --warn-possible-undef either",
			"Can't bless non-reference value", false, []string{
				"my @a = (); my $y = undef; my @m = map { $y->{k} } @a; bless $y, 'Foo';",
				"my @a = (); my $y = undef; my @m = grep { $y->{$_} } @a; bless $y, 'Foo';",
				"my $c = 0; my $y = $c ? {} : undef; my @l = (); my @m = map { defined $y ? 1 : $y->{k} } @l; bless $y, 'Foo';",
			}},
		{"TestAcceptedLostReports: an element's undef is not relied on", "Can't bless non-reference value", false, []string{
			guarded + `undef $r[0]; bless $r[0], "Foo" }`,
			guarded + `for (@r) { $_ = undef } bless $r[0], "Foo" }`,
			guarded + `z($r[0]); bless $r[0], "Foo" }`,
			guarded + `my @r = (undef); bless $r[0], "Foo" }`,
			// Here infer still takes the element for a reference.
			guarded + `for my $e (@r) { $e = undef } bless $r[0], "Foo" }`,
			guarded + `for my $e (@r) { undef $e } bless $r[0], "Foo" }`,
			guarded + `for my $e (@r[0,1]) { $e = undef } bless $r[0], "Foo" }`,
			guarded + `for my $e (reverse @r) { $e = undef } bless $r[0], "Foo" }`,
			guarded + `$_ = undef for grep { 1 } @r; bless $r[0], "Foo" }`,
			guarded + `for my $e (@r) { my $f = \$e; $$f = undef } bless $r[0], "Foo" }`,
			guarded + `sub { $_[0] = undef }->($r[0]); bless $r[0], "Foo" }`,
			guarded + `for my $e (@r) { z($e) } bless $r[0], "Foo" }`,
			guarded + `@r[0,1] = (undef, undef); bless $r[0], "Foo" }`,
			guarded + `my $i = 0; $r[$i] = undef; bless $r[0], "Foo" }`,
		}},
		{"TestAcceptedLostReports: an element's undef is not relied on", "Use of uninitialized value in addition (+)", false, []string{
			"my $x = undef; my @u = ($x); print $u[0] + 1;",
			"my @u = (undef, undef); my @w = @u; print $w[0] + 1;",
			"my @u = (undef, undef); my ($v) = @u; print $v + 1;",
		}},
		{"an element changed in place, by ++, --, tr or s, keeps the type it had", "Can't bless non-reference value", false, []string{
			guarded + `$r[0]++; bless $r[0], "Foo" }`,
			guarded + `--$r[0]; bless $r[0], "Foo" }`,
			guarded + `for my $e (@r) { $e++ } bless $r[0], "Foo" }`,
			guarded + `for (@r) { tr/x/y/; } bless $r[0], "Foo" }`,
			guarded + `s/x/y/ for @r; bless $r[0], "Foo" }`,
		}},
		{"mayOverride holds an arity report back where the file declares a sub of the name, though it overrides only lock",
			"Not enough arguments for getgrgid, for rename", false, []string{
				`sub getgrgid { "u" } print getgrgid(), "\n";`,
				`sub rename { "fake" } print rename(), "\n";`,
			}},
		{"wip/chart/own-prototypes reports it", "Can't use 'defined(@array)'", false, []string{
			`use subs "defined"; sub defined { 1 } my @a; print defined(@a);`,
		}},
		{"wip/chart/own-prototypes reports it", "Use of uninitialized value in concatenation (.) or string", false, []string{
			`use subs "fileno"; sub fileno { $_[0] ? "a" : undef } print fileno(0) . ">";`,
		}},
		{"a call among the arguments is taken to give any number of them, though its .tpm declares one",
			`Usage: POSIX::fmod(x, y), Use of uninitialized value, and twice Argument "abc" isn't numeric`, false, []string{
				count + "fmod(first { 1 } @n);",
				count + "fmod(max(@n), undef);",
				count + `fmod(sum(@n), "abc");`,
				`use Socket qw(sockaddr_in inet_aton); my $x = sockaddr_in("abc", inet_aton("127.0.0.1"));`,
			}},
		{`\&Carp::confess is taken for a call of it, which exits`, "Use of uninitialized value $x in addition (+)", false, []string{
			`use Carp; my $x = @ARGV ? undef : 3; unless (defined $x) { \&Carp::confess } print $x + 1;`,
		}},
		{"the undef is taken for fileno's alone, which is only possible, and $1 for a Str where no group was matched",
			"Use of uninitialized value in numeric eq (==)", false, []string{
				`sub xf { return $1 if @_; return fileno $_[0] } print "x" if xf(\*STDOUT) == 1;`,
				`sub xf { return $1 if $_[0] !~ /(\d+)/; return fileno $_[0] } print "x" if xf("ab") == 1;`,
				`sub xf { return $2 if $_[0] =~ /(\d+)/; return fileno $_[0] } print "x" if xf("a7") == 1;`,
			}},
		{"a Str a sub returns is not reported as an operand of ==, as a literal one is",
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
	// is not known here either.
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
		{"`my \\@a = f()` calls f with wantarray false", "use feature qw(refaliasing declared_refs); my \\@a = localtime();", "localtime()",
			types.List, types.Undef | types.Str},
		// A condition is evaluated in scalar context, where a match is true or false, not the list of its captures: a sub
		// reporting wantarray says "scalar" in each of these places.
		{"a condition", match + "if ($s =~ /b/) { print 1 }", "$s =~ /b/", types.List, types.Boolean},
		{"a condition", match + "if (0) { print 0 } elsif ($s =~ /b/) { print 1 }", "$s =~ /b/", types.List, types.Boolean},
		{"a condition", match + "unless ($s =~ /b/) { print 1 }", "$s =~ /b/", types.List, types.Boolean},
		{"a condition", match + "print 1 if $s =~ /b/;", "$s =~ /b/", types.List, types.Boolean},
		{"a condition", match + "while ($s =~ /b/) { last }", "$s =~ /b/", types.List, types.Boolean},
		{"a condition", match + "for (; $s =~ /b/; ) { last }", "$s =~ /b/", types.List, types.Boolean},
		{"a condition", match + "my $r = $s =~ /b/ ? 1 : 0;", "$s =~ /b/", types.List, types.Boolean},
		{"an operand of !", match + "my $r = !($s =~ /b/);", "$s =~ /b/", types.List, types.Boolean},
		{"an operand of not", match + "my $r = not $s =~ /b/;", "$s =~ /b/", types.List, types.Boolean},
	} {
		ty, _ := analyzeSource(t, []byte(c.src))
		if got, _ := findNodeType(ty, []byte(c.src), c.text); got != c.is {
			t.Errorf("%s\n%s is %v, was %v and should be %v: %s", c.src, c.text, got, c.is, c.should, c.why)
		}
	}
}
