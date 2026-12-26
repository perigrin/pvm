// ABOUTME: Tests what the value of a string eval satisfies, plain and through each operator that gives one of two values.
// ABOUTME: Each program is recorded from perl 5.42.0 -w.

package infer_test

import (
	"os/exec"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/perltest"
)

// TestNodeStringEvalIsAnyValue: what a string gives is not known, so none of its uses is an error: perl 5.42.0 -w is
// silent on each program.
func TestNodeStringEvalIsAnyValue(t *testing.T) {
	var silent []string
	for _, eval := range []string{
		`my $s = "1"; my $v = eval $s;`,
		`$_ = "1"; my $v = eval;`,
		`use v5.16; my $s = "1"; my $v = evalbytes $s;`,
		`my $s = "1"; my @v = eval $s; my $v = $v[0];`,
		`our $VERSION = "1"; $VERSION = eval $VERSION; my $v = $VERSION;`,
		`my $f = "/dev/null"; my $v = (do $f) || 1;`,
		`sub f { eval $_[0] } my $v = f("1");`,
	} {
		for _, w := range []string{`$v`, `$v || 1`, `$v // 1`, `$v && $v`, `$v ? $v : 1`, `defined $v ? $v : 1`} {
			for _, use := range []string{`print $w + 1;`, `print $w . "a";`, `print "a" x $w;`} {
				silent = append(silent, eval+` my $w = (`+w+`); `+use)
			}
		}
	}
	for _, w := range []string{`$v`, `$v || []`, `$v // {}`, `$v && $v`} {
		silent = append(silent, `my $s = "[]"; my $v = eval $s; my $w = (`+w+`); bless $w, "F";`)
	}
	silent = append(silent,
		`my $v = eval "1"; my $w = $v; $w //= 1; print $w + 1;`,
		`my $v = eval "1"; my $w = $v; $w ||= 1; print uc $w;`,
		`my $s = "1"; my $v = eval $s; unlink($v || "zz");`,
	)
	for _, src := range silent {
		if res, _ := analyzeNode(t, src); len(res.Diagnostics) > 0 {
			t.Errorf("%s: %v, want nothing", src, res.Diagnostics)
		}
	}
	perl := perltest.Perl542(t)
	for _, src := range silent {
		if out, err := exec.Command(perl.Path, "-we", src+` print "\n"`).CombinedOutput(); err != nil || strings.Contains(string(out), " at -e line") {
			t.Errorf("%s: perl says %v %s", src, err, out)
		}
	}
}
