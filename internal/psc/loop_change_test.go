// ABOUTME: A change of the array a loop runs over: each row of the table of issue ed7e6e88, as perl 5.42.0 and 5.44.0
// ABOUTME: run it, and the forms in which perl does nothing wrong, of which psc check says nothing.

package psc

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"tamarou.com/pvm/internal/infer"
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
		for word, short := range map[string]string{"skips": "skips", "ends before": "short", "freed value": "freed"} {
			if strings.Contains(d.Message, word) {
				what = short
			}
		}
		out = append(out, d.Severity.String()+" "+src[d.StartByte:d.EndByte]+" "+what)
	}
	return out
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
		{"for my $x (@a) { @a = (1, 2) }", []string{"warning @a = (1, 2) skips"}},
		{"for my $x (@a) { pop @a }", []string{"warning pop @a short"}},
		{"for my $x (@a) { push @a, $x }", nil},
		{"for my $x (@a, @b) { shift @a }", []string{"warning shift @a freed"}},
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
		{"for (@a) { local @o; @a = () }", []string{"warning @a = () short"}},
		{"for (@a) { ($i, @a) = @b }", []string{"warning ($i, @a) = @b skips"}},
		{"for (@a) { @a = @a }", nil},
		{"for (@a) { @a = sort @a }", []string{"warning @a = sort @a skips"}},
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
		{"for (@a) { shift @a; last if $i }", []string{"warning shift @a skips"}},
		{"for (@a) { shift @a if $i; last }", nil},
		{"for (@a) { last if shift @a }", []string{"warning shift @a skips"}},
		{"for (@a) { shift @a; next }", []string{"warning shift @a skips"}},
		{"for (@a) { shift @a; next if $i; last }", []string{"warning shift @a skips"}},
		{"for (@a) { shift @a; redo if $i; last }", []string{"warning shift @a skips"}},
		{"for (@a) { for (@b) { shift @a; last } }", []string{"warning shift @a skips"}},
		{"for (@a) { while ($i) { shift @a; last } }", []string{"warning shift @a skips"}},
		{"for (@a) { { shift @a; last } }", []string{"warning shift @a skips"}},
		{"for (@a) { eval { shift @a; die 'x' } }", []string{"warning shift @a skips"}},
		{"for (@a) { if ($i) { shift @a } elsif ($c) { last } }", []string{"warning shift @a skips"}},
		// a syntax error: a `last` that was not read may leave the loop
		{"for (@a) {\n    shift @a;\n    last = = ;\n}", nil},
		{"for (@a) {\n    shift @a;\n}\nmy $z = = ;", []string{"warning shift @a skips"}},
	} {
		assert.Equal(t, tc.want, loopReports(t, head+tc.src+"\n"), tc.src)
	}
}
