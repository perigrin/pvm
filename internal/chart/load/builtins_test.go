// ABOUTME: Holds the loader's builtin:: prototypes and version bundle to perl 5.42.0.
// ABOUTME: Every function perl defines in builtin:: is in the table, but import, which is no builtin.

package load

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/perltest"
)

func TestBuiltinPrototypesArePerls(t *testing.T) {
	p := perltest.Perl542(t)
	run := func(code string) []string {
		// binmode: perl on Windows would write CRLF, which would fail every line.
		out, err := p.Command("-e", "binmode STDOUT; "+code).Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSpace(string(out)), "\n")
	}
	var want []string
	for _, name := range slices.Sorted(maps.Keys(builtins)) {
		want = append(want, name+" "+builtins[name])
	}
	got := run(`no warnings; for (sort keys %builtin::) { next if !defined &{"builtin::$_"} || /^(un)?import$/;
		my $p = prototype "builtin::$_"; print "$_ ", defined $p ? "($p)" : "", "\n" }`)
	if !slices.Equal(got, want) {
		t.Errorf("perl's builtin:: is\n%s\nthe table holds\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	// use v5.39 enables strict, so the names are asked for as lexical subs.
	bundle := slices.Clone(builtinBundle)
	slices.Sort(bundle)
	var probes strings.Builder
	for _, name := range slices.Sorted(maps.Keys(builtins)) {
		probes.WriteString(`print "` + name + `\n" if eval q{no warnings; defined &` + name + `};`)
	}
	if got := run("use v5.39; " + probes.String()); !slices.Equal(got, bundle) {
		t.Errorf("use v5.39 imports %v, the bundle holds %v", got, bundle)
	}
}
