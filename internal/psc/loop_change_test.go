// ABOUTME: A change of the array a loop runs over: each row of the table of issue ed7e6e88, as perl 5.42.0 and 5.44.0
// ABOUTME: run it, and the forms in which perl does nothing wrong, of which psc check says nothing.

package psc

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/perltest"
)

// loopReports is the loop-changes-array diagnostics of src, each as its severity, the text it is at, and what perl does.
func loopReports(t *testing.T, src string) []string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "x.pl")
	c, _ := newChartChecker(path, nil, infer.Options{})
	diags, err := c.check(path, []byte(src))
	require.NoError(t, err)
	var out []string
	for _, d := range diags {
		if d.Code != CodeLoopChangesArray {
			continue
		}
		what := "?"
		for word, short := range map[string]string{"skips": "skips", "ends before": "short", "same position": "assigned", "freed value": "freed"} {
			if strings.Contains(d.Message, word) {
				what = short
			}
		}
		out = append(out, d.Severity.String()+" "+src[d.StartByte:d.EndByte]+" "+what)
	}
	return out
}

// TestChangeInLoopHint: the way out keeps the whole list, and is not offered where a copy would lose what the body
// writes its variable.
func TestChangeInLoopHint(t *testing.T) {
	const plain = "loop over a copy, `for my $x (my @copy = @a)`, or take the elements with `while (@a) { my $x = shift @a; ... }`"
	for src, want := range map[string]string{
		"for (@a) { shift @a }":                 plain,
		"for (reverse @a) { shift @a }":         "loop over a copy, `for my $x (my @copy = (reverse @a))`",
		"for (@a, @b) { shift @b }":             "loop over a copy, `for my $x (my @copy = (@a, @b))`",
		"for (@a) { $_ = 1; shift @a }":         "",
		"for (@a) { s/x//; shift @a }":          "",
		"for my $x (@a) { $x++; shift @a }":     "",
		"for my $x (@a) { chomp $x; shift @a }": "",
		"$_++, shift @a for @a;":                "",
	} {
		path := filepath.Join(t.TempDir(), "x.pl")
		c, _ := newChartChecker(path, nil, infer.Options{})
		diags, err := c.check(path, []byte("my (@a, @b);\n"+src+"\n"))
		require.NoError(t, err)
		require.Len(t, diags, 1, src)
		assert.Equal(t, want, diags[0].Suggestion, src)
	}
}

// loopPerlDepends are the cases of testdata/loop_change_cases.txt that psc reports though perl does the same there
// with the loop over a copy: whether it does harm rests on data psc does not read.
var loopPerlDepends = map[string]string{
	`my @a=1..4; for my $x (<<@a>>) { V($x); if ($x==4) { pop @a } }`:                                                      "pop at the last element",
	`my @a=1..4; for my $x (<<@a>>) { V($x); my @save=@a; @a=@save }`:                                                      "what is assigned is what was there",
	`my @a=1..4; my @b=@a; for my $x (<<@a>>) { V($x); @a=(1,2,3,4) }`:                                                     "what is assigned is what was there",
	`my @a=1..4; for my $x (<<@a>>) { V($x); @a=map { $_ } @a }`:                                                           "what is assigned is what was there",
	`my @a=1..4; for my $x (<<@a>>) { V($x); @a=(@a,9) if $x==1; @a=@a[0..3] }`:                                            "what is assigned is what was there",
	`my @a=1..6; for my $x (<<@a>>) { V($x); sort { $a <=> $b } @a; @a = sort { $a <=> $b } @a; }`:                         "what is assigned is what was there",
	`my @a=1..4; for my $x (<<@a>>) { V($x); $#a=-1 if $x==4 }`:                                                            "the end goes at the last element",
	`my @a=1..4; for my $x (<<@a>>) { V($x); splice(@a,1,1,()) if 0 }`:                                                     "the change never runs",
	`my @a=1..4; for my $x (<<@a>>) { V($x); if (0) { shift @a } }`:                                                        "the change never runs",
	`my @a=1..4; my @b=1..4; for my $x (<<@a>>) { V($x); (\@a)==(\@b) and shift @a }`:                                      "the change never runs",
	`use strict; my @a=1..4; for my $x (<<@a>>) { V($x); if ($x==2) { shift @a; fail("x") } } sub fail { done(); exit 0 }`: "a sub of the file exits",
	`my @a=1..4; for my $x (<<@a>>) { V($x); if ($x==2) { shift @a; done(); kill 9,$$; } }`:                                "the process is killed",
	`my @a=1..6; for my $x (<<sort @a>>) { V($x); shift @a }`:                                                              "only elements already visited are freed",
	`my @a=1..6; for my $x (<<grep { $_>1 } @a>>) { V($x); shift @a }`:                                                     "only elements already visited are freed",
	`my @a=1..6; for my $x (<<@a>>) { V($x); if ($x==2) { shift @a; redo } }`:                                              "neither run ends",
	`my @a=1..6; my @s; for my $x (<<@a>>) { V($x); push @s, shift @a if $x>9; }`:                                          "the change never runs",
	`my $r=[1..4]; my $n=[7,8]; for my $x (<<@$r>>) { V($x); set($r,$n); shift @$r } sub set { $_[0]=$_[1] }`:              "a sub writes $r through @_, which is not looked for",
}

// TestChangeInLoopAgainstPerl has perl 5.42.0 judge each case of testdata/loop_change_cases.txt, a program whose loop
// runs over the list in `<<>>`, or a program with no foreach: it is run as it is and with the loop over a copy of the list, and where both print the
// same, psc check must say nothing of it, but for loopPerlDepends.
func TestChangeInLoopAgainstPerl(t *testing.T) {
	p := perltest.Perl542(t)
	cases, err := os.ReadFile(filepath.Join("testdata", "loop_change_cases.txt"))
	require.NoError(t, err)
	const head = "use v5.36; no warnings; my @V; sub V { push @V, map { ref($_) || ($_ // 'undef') } @_; 1 } " +
		"my $D; sub done { $D++ or print join(',', @V), \"\\n\"; $| = 1 } END { done() }\n"
	list := regexp.MustCompile(`<<(.*?)>>([^>]|$)`)
	dir := t.TempDir()
	path := filepath.Join(dir, "x.pl")
	run := func(src string) string {
		require.NoError(t, os.WriteFile(path, []byte(src), 0o644))
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, p.Path, path)
		var out, errs limitedBuffer
		cmd.Stdout, cmd.Stderr, cmd.Dir = &out, &errs, dir
		_ = cmd.Run() // a case may die, which is a result too
		if ctx.Err() != nil {
			return "no end"
		}
		return out.String() + errs.String()
	}
	hits := 0
	depends := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(string(cases)), "\n") {
		asIs := head + list.ReplaceAllString(line, "$1$2") + "\n"
		copied := head + list.ReplaceAllString(line, "@{[$1]}$2") + "\n"
		said := len(loopReports(t, asIs)) > 0
		harm := run(asIs) != run(copied)
		switch {
		case said && harm:
			hits++
		case said && loopPerlDepends[line] != "":
			depends[line] = true
		case said:
			t.Errorf("psc reports though perl does the same over a copy:\n%s", line)
		}
	}
	assert.Len(t, depends, len(loopPerlDepends), "a named exception that is none now")
	assert.GreaterOrEqual(t, hits, loopPerlHits, "psc reports fewer of the cases that perl gets wrong")
}

// loopPerlHits is how many of the cases psc reports and perl gets wrong. Raise it when there are more.
const loopPerlHits = 45

// limitedBuffer keeps the first 4 kB of what is written to it: a case that goes wrong may print without end.
type limitedBuffer struct{ strings.Builder }

func (b *limitedBuffer) Write(p []byte) (int, error) {
	b.Builder.Write(p[:max(0, min(len(p), 4096-b.Len()))])
	return len(p), nil
}

func TestChangeInLoop(t *testing.T) {
	const head = "use v5.36; use experimental 'for_list'; my (@a, @b, $r, $s, $self, $c, $i); our @o;\n"
	for _, tc := range []struct {
		src  string
		want []string
	}{
		// the table of the issue
		{"for my $x (@a) { shift @a }", []string{"warning shift @a skips"}},
		{"for my $x (@a) { unshift @a, 1 }", []string{"warning unshift @a, 1 skips"}},
		{"for my $x (@a) { splice(@a, 0, 1) }", []string{"warning splice(@a, 0, 1) skips"}},
		{"for my $x (@a) { @a = (1, 2) }", []string{"warning @a = (1, 2) assigned"}},
		{"for my $x (@a) { pop @a }", []string{"warning pop @a short"}},
		{"for my $x (@a) { push @a, $x }", nil},
		{"for my $x (@a, @b) { shift @a }", nil},
		{"for (@a, @b) { shift @a; shift @a }", []string{"warning shift @a freed", "warning shift @a freed"}},
		{"for (@a, @b) { for (1, 2) { shift @a } }", []string{"warning shift @a freed"}},
		{"for (@a, @b) { shift @b }", []string{"warning shift @b freed"}},
		{"for ((), @a) { shift @a }", nil},
		{"for my $x (@a, @b) { pop @b }", []string{"warning pop @b freed"}},
		{"for (reverse @a) { splice @a, 0, 1 }", []string{"warning splice @a, 0, 1 freed"}},
		{"for (reverse(@a)) { @a = () }", []string{"warning @a = () freed"}},
		{"for (sort @a) { pop @a }", []string{"warning pop @a freed"}},
		{"for (sort { $a <=> $b } @a) { shift(@a) }", []string{"warning shift(@a) freed"}},
		{"for (reverse sort @a) { shift @a }", []string{"warning shift @a freed"}},
		{"for (1, @a) { shift @a }", []string{"warning shift @a freed"}},
		{"for (@a, @b) { push @a, 1 }", nil},
		{"for ((), @a) { pop @a }", []string{"warning pop @a freed"}},
		{"for (@a, ()) { push @a, 1 }", nil},
		{"for (@a,) { shift @a }", []string{"warning shift @a skips"}},
		{"for (reverse @a) { push @a, 1; unshift @a, 2 }", nil},
		{"for (sort @a) { push @a, 1 }", nil},
		{"for (@{[@a]}) { shift @a; push @a, 1 }", nil},
		{"my @c = @a; for (@c) { shift @a; push @a, 1; @a = () }", nil},
		{"for (@a) { shift @a; last }", nil},
		// the other forms
		{"for (grep { $_ } @a) { shift @a }", []string{"warning shift @a freed"}},
		{"for (grep($_, @a)) { shift @a }", []string{"warning shift @a freed"}},
		{"for (map { $_ } @a) { shift @a; push @a, 1; @a = () }", nil},
		{"for ((@a)) { shift @a }", []string{"warning shift @a skips"}},
		{"shift @a for @a;", []string{"warning shift @a skips"}},
		{"push @a, 1 for reverse @a;", nil},
		{"for my ($x, $y) (@a) { shift @a }", []string{"warning shift @a skips"}},
		{"foreach (@a) { shift @a }", []string{"warning shift @a skips"}},
		{"for $i (@a) { shift @a }", []string{"warning shift @a skips"}},
		{"for (@$r) { shift @$r }", []string{"warning shift @$r skips"}},
		{"for ($r->@*) { push @{$r}, 1 }", nil},
		{"for ($r->@*) { shift @{$r} }", []string{"warning shift @{$r} skips"}},
		{"for (@$r) { $#{$r} = -1 }", []string{"warning $#{$r} = -1 short"}},
		{"for (@$r) { shift @$s }", nil},
		{"for (@$r) { $r = $s; shift @$r }", nil},
		{"for (@$r) { ($r, $i) = ($s, 1); shift @$r }", nil},
		{"for (@$r) { my $r = []; shift @$r }", nil},
		{"for (@{ $self->{list} }) { shift @{ $self->{list} } }", nil},
		{"for (@$$s) { shift @$$s }", nil},
		{"for (@ARGV) { shift @ARGV }", nil},
		{"for (@o) { shift @o }", []string{"warning shift @o skips"}},
		{"for (@o) { local @o; shift @o }", nil},
		{"for (@a) { my @a = (1); shift @a }", nil},
		{"for (@a) { shift @b }", nil},
		{"for (@a) { for (@b) { shift @a } }", []string{"warning shift @a skips"}},
		{"for (@a) { for (@a) { shift @a } }", []string{"warning shift @a skips"}},
		{"for (@a) { my $f = sub { shift @a } }", nil},
		{"for (@a) { sub f { shift @a } }", nil},
		{"for (@a) { delete $a[0] }", nil},
		{"for (@a) { $#a = 0 }", []string{"warning $#a = 0 short"}},
		{"for (@a) { $#a-- }", []string{"warning $#a-- short"}},
		{"for (@a) { $#a = $i }", nil},
		{"for (@a) { undef @a }", []string{"warning undef @a short"}},
		{"for (@a) { local @o; @a = () }", []string{"warning @a = () assigned"}},
		{"for (@a) { ($i, @a) = @b }", []string{"warning ($i, @a) = @b assigned"}},
		{"for (@a) { @a = @a }", nil},
		{"for (@a) { @a = sort @a }", []string{"warning @a = sort @a assigned"}},
		{"for (@a) { splice(@a, $i, 1, 'z') }", nil},
		{"for (@a) { splice(@a, $i, 2, $c, 'z') }", nil},
		{"for (@a) { splice(@a, $i, 1, @b) }", nil},
		{"for (@a) { splice(@a, $i, 0) }", nil},
		{"for (@a) { splice(@a, $i, 0, 'z') }", []string{"warning splice(@a, $i, 0, 'z') skips"}},
		{"for (@a) { splice(@a, $i, 1, 'y', 'z') }", []string{"warning splice(@a, $i, 1, 'y', 'z') skips"}},
		{"for (@a) { splice(@a, $i) }", []string{"warning splice(@a, $i) short"}},
		{"for (reverse @a) { splice(@a, $i, 1, 'z') }", []string{"warning splice(@a, $i, 1, 'z') freed"}},
		{"for (reverse @a) { splice(@a, $i, 0, 'z') }", nil},
		{"for (@a) { @a[0, 1] = (1, 2) }", nil},
		{"for (@a[0, 1]) { shift @a }", nil},
		{"for (@a) { push @a }", nil},
		{"for (@a) { push @a, 1; pop @a }", nil},
		{"for (@a) { pop @a; push @a, 1 }", nil},
		{"for (@a) { $i = shift @a; unshift @a, $i }", nil},
		{"for (;;) { shift @a }", nil},
		{"for (my $j = 0; $j < @a; $j++) { shift @a }", nil},
		{"while (@a) { my $x = shift @a; push @a, 1 }", nil},
		{"for my $x (my @copy = @a) { shift @a }", nil},
		{"for (@a) { } continue { shift @a }", []string{"warning shift @a skips"}},
		// the loop is always left after the change
		{"sub f { for (@a) { shift @a; return } }", nil},
		{"sub f { for (@a) { return shift @a } }", nil},
		{"for (@a) { shift @a; die 'x' }", nil},
		{"for (@a) { die 'x' . shift @a }", nil},
		{"for (@a) { shift @a; exit 1 }", nil},
		{"for (@a) { if ($i) { shift @a; last } }", nil},
		{"for (@a) { if ($i) { shift @a } $c++; last }", nil},
		{"for (@a) { shift @a; if ($i) { last } else { return } }", nil},
		{"O: for (@b) { for (@a) { shift @a; next O } }", nil},
		{"O: for (@a) { for (@b) { shift @a; last O } }", nil},
		{"for (@a) { { shift @a } last }", nil},
		{"for (@a) { shift @a; last if $i }", nil},
		{"for (@a) { shift @a if $i; last }", nil},
		{"for (@a) { last if shift @a }", nil},
		{"for (@a) { shift @a; next }", []string{"warning shift @a skips"}},
		{"for (@a) { shift @a; next if $i; last }", nil},
		{"for (@a) { shift @a; redo if $i; last }", nil},
		{"for (@a) { for (@b) { shift @a; last } }", []string{"warning shift @a skips"}},
		{"for (@a) { while ($i) { shift @a; last } }", []string{"warning shift @a skips"}},
		{"for (@a) { { shift @a; last } }", []string{"warning shift @a skips"}},
		{"for (@a) { eval { shift @a; die 'x' } }", nil},
		{"for (@a) { if ($i) { shift @a } elsif ($c) { last } }", nil},
		// what may leave the loop, anywhere from the change on; a miss is wanted before a warning where perl does no harm
		{"use Carp; for (@a) { shift @a; Carp::croak('x') }", nil},
		{"use Carp; for (@a) { shift @a; confess 'x' }", nil},
		{"for (@a) { shift @a; exec 'true' }", nil},
		{"for (@a) { shift @a; goto DONE } DONE: 1;", nil},
		{"for (@a) { die 'x' if $i; shift @a }", []string{"warning shift @a skips"}},
		{"for (@a) { shift @a; my %h = (next => 1, last => 2); $c->next; my $f = sub { last } }", []string{"warning shift @a skips"}},
		{"O: for (@b) { for (@a) { shift @a; last O } }", nil},
		{"O: for (@a) { shift @a; next O }", []string{"warning shift @a skips"}},
		{"for (@a) { last } continue { shift @a }", nil},
		// a foreach writes its variable
		{"for my $x (@$r) { for $r ($s) { shift @$r } }", nil},
		{"for $r (@$r) { shift @$r }", nil},
		{"for (@$r) { \\$r; shift @$r }", nil},
		{"for (@$r) { undef $r; shift @$r }", nil},
		{"for (@$r) { local $r; shift @$r }", nil},
		{"for (@$r) { $r--; shift @$r }", nil},
		// an element that is moved
		{"for (@a) { splice(@a, $i, 1); unshift @a, $c }", nil},
		{"for (@a) { push @a, shift @a }", nil},
		{"for (@a) { pop @a; unshift @a, 1 }", nil},
		// an assignment that only adds
		{"for (@a) { @a = (@a, 1) }", nil},
		{"for (@a) { @a = (0, @a) }", []string{"warning @a = (0, @a) skips"}},
		{"for (@a) { @a = (7, 8, 9) }", []string{"warning @a = (7, 8, 9) assigned"}},
		{"for (reverse @a) { @a = (@a, 1) }", []string{"warning @a = (@a, 1) freed"}},
		// @_, which nothing declares
		{"sub f { for (@_) { shift @_ } }", []string{"warning shift @_ skips"}},
		// grep's test expression is not what the loop runs over
		{"for (grep(scalar(@a), @b)) { shift @a }", nil},
		{"for (grep { scalar(@a) } @b) { shift @a }", nil},
		// a syntax error: a `last` that was not read may leave the loop
		{"for (@a) {\n    shift @a;\n    last = = ;\n}", nil},
		{"for (@a) {\n    shift @a;\n}\nmy $z = = ;", []string{"warning shift @a skips"}},
	} {
		assert.Equal(t, tc.want, loopReports(t, head+tc.src+"\n"), tc.src)
	}
}
