// ABOUTME: Tests of what AnalyzeNode holds an aggregate's elements, a foreach's variable and a match's groups to be.
// ABOUTME: perl 5.42.0 gave each row its value: the type covers what it prints, and a row that is silent warns nothing.

package infer_test

import (
	"fmt"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
	ptypes "tamarou.com/pvm/internal/types"
)

// TestElementTypeOfListBuiltins: $e is what perl 5.42.0 gives it, whatever fills the aggregate it is read from.
func TestElementTypeOfListBuiltins(t *testing.T) {
	str, num, scalar := ptypes.Str, ptypes.Int, ptypes.Scalar
	for _, c := range []struct {
		src  string
		want ptypes.Type
	}{
		// What a builtin gives an array is its elements, not its count.
		{`my %h = (k => 1); my @a = keys %h; my $e = $a[0];`, str},
		{`my %h = (k => 1); my @a = values %h; my $e = $a[0];`, num},
		{`my %h = (k => 1); my @a = %h; my $e = $a[0];`, str},
		{`my @n = ("b", "a"); my @a = sort @n; my $e = $a[0];`, str},
		{`my @n = ("b", "a"); my @a = reverse sort @n; my $e = $a[0];`, str},
		{`my @n = ("b", "a"); my @a = grep { 1 } @n; my $e = $a[0];`, str},
		{`my @n = ("b", "a"); my @a = grep 1, @n; my $e = $a[0];`, str},
		{`my @n = (3, 1); my @a = map { "v$_" } @n; my $e = $a[0];`, str},
		{`my @n = (3, 1); my @a = map { if (1) { "x" } } @n; my $e = $a[0];`, scalar},
		{`my @n = (3, 1); my @a = map { 1; "x" if $_ } @n; my $e = $a[0];`, scalar},
		{`my @n = (3, 1); my @a = splice(@n, 0, 1, "x"); my $e = $a[0];`, num},
		{`my $r = ["x"]; my @a = @$r; my $e = $a[0];`, scalar},
		{`my @a = qw(x y); my $e = $a[0];`, str},
		{`my @a = ("x") x 2; my $e = $a[0];`, str},
		{`my @a = "a" .. "c"; my $e = $a[0];`, str},
		{`my @a = 0.5 .. 2; my $e = $a[0];`, num},
		{`my @n = ("x"); my @a = (1, @n); my $e = $a[1];`, str},
		{`my @a = (1, @ARGV, $0); my $e = $a[1];`, scalar},
		{`my @a = [1]; my $e = $a[0];`, ptypes.ArrayRef},
		{`my ($e) = keys %{ { k => 1 } };`, str},
		// A slice, and an element through a reference, are of what holds them.
		{`my %h = (k => 1); my @a = %h{k}; my $e = $a[0];`, str},
		{`my @n = (1, 2); my @a = @n[0, 1]; my $e = $a[0];`, num},
		{`my $r = [1, 2]; my @a = $r->@[0, 1]; my $e = $a[0];`, num},
		{`my $r = [1, 2]; my @a = @{$r}[0, 1]; my $e = $a[0];`, num},
		{`my @a = ("x", "y")[0, 1]; my $e = $a[0];`, str},
		{`my $r = [1]; my $e = $r->[0];`, num},
		{`my $r = [1]; my $e = ${$r}[0];`, num},
		{`my %r = (k => 1); my $r = { k => "x" }; my $e = $r->{k};`, str},
		// A later write is what it holds then.
		{`my $r = { k => 1 }; $r->{k} = "x"; my $e = $r->{k};`, str},
		{`my $r = { k => 1 }; $r->{k} .= "x"; my $e = $r->{k};`, str},
		{`my $r = { k => 1 }; $r = { k => "x" }; my $e = $r->{k};`, str},
		{`my $r = [1]; $r = \@ARGV; my $e = $r->[0];`, scalar},
		{`my %h = (k => 1); if (@ARGV == 0) { $h{k} = "x" } my $e = $h{k};`, str},
		{`my %h = (k => "x"); if (@ARGV) { $h{k} = 1 } my $e = $h{k};`, str},
		{`my %h = (k => "x"); if (@ARGV) { $h{l} = 1 } my $e = $h{l} // "x";`, str},
		{`my @a = (1); push @a, "x"; my $e = $a[1];`, str},
		{`my @a = (1); unshift @a, "x"; my $e = $a[0];`, str},
		{`my @a = (1); splice(@a, 0, 1, "x"); my $e = $a[0];`, str},
		{`my @a = (1); @a = ("x"); my $e = $a[0];`, str},
		{`my @a = (1); for my $x (@a) { $x = "x" } my $e = $a[0];`, str},
		{`my $e = 1; for ($e) { $_ = "x" }`, str},
		// $_ in a map block is not the loop's around it.
		{`my $e; for (my $n = 1) { my @a = map { $_ } "x"; $e = $a[0] }`, scalar},
		// The groups of the last match are in force to the end of its block.
		{`"a1" =~ /(\d)/; my $e = $1;`, num},
		{`"a1" =~ /([a-z])/; { "a1" =~ /(\d)/ } my $e = $1;`, str},
		{`"a1" =~ /(?<l>[a-z])(\d)/; my $e = $1;`, str},
		{`"a1" =~ /(?|([a-z])|(\d))/; my $e = $1;`, str},
		{`my $p = "([a-z])"; "a1" =~ /$p(\d)/; my $e = $1;`, str},
		{`"a1" =~ /(\d)/; my $p = "([a-z])"; "a1" =~ $p; my $e = $1;`, str},
		{`"a1" =~ /([a-z])/; my @w = split /(\d)/, "a1b"; my $e = $1;`, str},
		{`my $e = 0; $e = $1 if "a7" =~ /(\d+)/;`, num},
		{`my ($d, $e) = ("x42" =~ /([a-z])(\d+)/);`, str},
		{`my $e = \&CORE::length;`, ptypes.CodeRef},
		{`my $e = \*STDOUT;`, ptypes.GlobRef},
		{`my @a = (1, 2); my $e = \(@a);`, ptypes.ScalarRef},
		{`my @a; my $e = \(@a);`, ptypes.ScalarRef},
		{`my @a = (1, 2); my @r = \(@a); my $e = $r[0];`, ptypes.ScalarRef},
		{`my $e = sprintf("%05d", 42);`, num},
		{`my $e = sprintf("%-5d", 42);`, str},
	} {
		res := nodeInfer(t, nodeSPPF(t, c.src).Root(), c.src, infer.Options{Loaded: load.Load([]byte(c.src))})
		sym, ok := res.Symbols.Lookup("$e")
		// `(1, "x")` holds Int|Str, and a loop's variable may keep what it held: wider than perl's value is no error.
		if !ok || !ptypes.IsSubtype(c.want, sym.Type) || c.want != scalar && ptypes.IsSubtype(scalar, sym.Type) {
			t.Errorf("%q: $e is %v (declared %v), want %v", c.src, sym.Type, ok, c.want)
		}
	}
}

// TestWrittenSlots: a slot CORE.tpm says a builtin writes may hold undef or nothing before the call, and holds what the
// builtin put there after. perl 5.42.0 -w runs each row in silence but those reported, which die under strict refs: 0 and
// ” are a handle's name, and the others no handle. An array with one of those as an element, `my @a = (0);
// open($a[0], ...)`, dies too and is not reported, since which element holds it is not known.
func TestWrittenSlots(t *testing.T) {
	const null, sock = "'<', '/dev/null'", "PF_INET, SOCK_STREAM, 0"
	for _, c := range []struct {
		src      string
		reported bool
	}{
		{"my $f = undef; open($f, " + null + "); close $f;", false},
		{"my $f = undef; open($f, " + null + "); close $f; $f = undef; open($f, " + null + "); close $f;", false},
		{"my $o = {n => 1}; open($o->{fh}, " + null + "); close $o->{fh}; open($o->{fh}, " + null + "); close $o->{fh};", false},
		{"my $o = {n => 1, fh => undef}; open($o->{fh}, '>', '/dev/null'); print { $o->{fh} } 'x'; close $o->{fh}; print $o->{n} + 1;", false},
		{"my $o = {n => 1}; my $k = 'fh'; open($o->{$k}, " + null + "); close $o->{$k};", false},
		{"my %h = (n => 1); open($h{fh}, " + null + "); close $h{fh}; $h{fh} = undef; open($h{fh}, " + null + "); close $h{fh};", false},
		{"my @a = (1); open($a[1], " + null + "); close $a[1];", false},
		{"my @a = ('x', undef); open($a[1], " + null + "); close $a[1];", false},
		{"my $r; open($r = undef, " + null + "); close $r;", false},
		{"open(my $r = undef, " + null + "); close $r;", false},
		{"my $d = undef; opendir($d, '/'); my @e = readdir($d); closedir $d;", false},
		{"my $o = {n => 1}; opendir($o->{d}, '/'); closedir $o->{d};", false},
		{"use Fcntl; my $f = undef; sysopen($f, '/dev/null', O_RDONLY); close $f;", false},
		{"use Socket; my $s = undef; socket($s, " + sock + "); close $s;", false},
		{"use Socket; my $o = {n => 1}; socket($o->{l}, " + sock + "); listen($o->{l}, 1); if (0) { accept($o->{c}, $o->{l}); close $o->{c} }", false},
		{"use Socket; my @p = (1); socketpair($p[1], $p[2], AF_UNIX, SOCK_STREAM, 0); close $p[1]; close $p[2];", false},
		{"my ($r, $w) = (undef, undef); pipe($r, $w); close $w; close $r;", false},
		{"my $o = {n => 1}; pipe($o->{r}, $o->{w}); print { $o->{w} } 'x'; close $o->{w}; close $o->{r};", false},
		{"open(F, '<', '/etc/passwd'); my $b = undef; read(F, $b, 3); print $b . 'x'; $b = undef; sysread(F, $b, 3); print $b . 'x';", false},
		{"my $x = undef; open(($x), " + null + "); close $x;", false},
		{"my %h = (n => 1); open(($h{fh}), " + null + "); close $h{fh};", false},
		{"my %h = (fh => 'F'); delete $h{fh}; open($h{fh}, " + null + "); close $h{fh};", false},
		{"my $o = {fh => 0}; delete $o->{fh}; open($o->{fh}, " + null + "); close $o->{fh};", false},
		{"open(undef, " + null + ");", true}, // perl dies "Can't use an undefined value as a symbol reference"
		{"my $o = {fh => 0}; open($o->{fh}, " + null + ");", true},
		{"my $o = {fh => ''}; open($o->{fh}, " + null + ");", true},
		{"my %h = (fh => []); open($h{fh}, " + null + ");", true}, // perl dies "Not a GLOB reference"
		{"my $f = []; open($f, " + null + ");", true},             // so here
		{"my $f = undef; close $f;", true},                        // and "Can't use an undefined value as a symbol reference"
		{"my %h = (n => 1); $h{fh} = 5; close $h{fh};", true},
		{"use Keys; my %h = (fh => []); open($h{+fh}, " + null + ");", false}, // Keys may declare fh
	} {
		src := "use strict; " + c.src
		res := nodeInfer(t, nodeSPPF(t, src).Root(), src, infer.Options{Loaded: load.Load([]byte(src))})
		if got := len(res.Diagnostics) > 0; got != c.reported {
			t.Errorf("%q: reported %v, want %v: %v", c.src, got, c.reported, res.Diagnostics)
		}
	}
}

// TestElementsReported: an element is judged by what the aggregate holds, and what perl 5.42.0 -w runs in silence is not
// reported.
func TestElementsReported(t *testing.T) {
	for _, c := range []struct {
		src      string
		reported bool
	}{
		{`my @a = (1, 2); my $r = [0]; print $a[$r];`, true}, // perl warns "Use of reference ... as array index"
		{`my %h = (k => undef); $h{k} = "x"; print $h{k} . "y";`, false},
		{`my $h = { k => undef }; $h->{k} = "x"; print $h->{k} . "y";`, false},
		{`my $h = { k => undef }; sub fill { $_[0]{k} = 1 } fill($h); print $h->{k} + 1;`, false},
		{`my @a = (undef, 5); print $a[1] + 1;`, false},
		{`my @a = (undef, undef); $_ = 3 for @a; print $a[0] + 1;`, false},
		{`my %h = (a => 1); my @k = keys %h; my @l = map { $_ . "x" } @k; print $l[0] . "y";`, false},
		{`my %h = (a => 1); my @k = sort keys %h; print grep { $_ } @k;`, false},
		{`my %h = (a => 1); my @k = keys %h; print $h{$k[0]} + 1;`, false},
		{`my $h = { a => 1 }; print keys +($h // {})->%*; print values +%$h; push +($h->{l} //= [])->@*, 2;`, false},
		{`my @t = (1, 2); my @d = (1); splice @t, 0, +@d; my $n = +@d; print $n + 1;`, false},
		{`use File::Spec; my @t = (1, 2); my @d = File::Spec->splitdir("a"); splice @t, 0, @d; splice @t, 0, +@d;`, false},
		{`sub d { local($v) = shift; if (ref \$v eq 'GLOB') { print fileno(\$v) } } d(*STDOUT);`, false},
		{`my $v = "x"; print fileno(\$v);`, true}, // perl dies "Not a GLOB reference"
		{`my @a = (1); print length(+@a);`, true}, // perl warns "length() used on @a"
	} {
		res := nodeInfer(t, nodeSPPF(t, c.src).Root(), c.src, infer.Options{Loaded: load.Load([]byte(c.src))})
		if got := len(res.Diagnostics) > 0; got != c.reported {
			t.Errorf("%q: reported %v, want %v: %v", c.src, got, c.reported, res.Diagnostics)
		}
	}
}

// TestNodeInferEscapedElements: what an array or a hash holds is not known once code out of sight may write it, through
// a reference, the @_ of a sub given it, a loop's or a map's variable, or a sub that names it. perl 5.42.0 -w runs each
// of the first without a word, and warns of the rest, where nothing has written the element.
func TestNodeInferEscapedElements(t *testing.T) {
	const fh = "open(my $fh, '<', '/dev/null') or die; "
	for src, want := range map[string]int{
		`my @l = ([]); my $r = \@l; @$r = ($fh); close $l[0];`:                   0,
		`my @l = ([]); my $r = \$l[0]; $$r = $fh; close $l[0];`:                  0,
		`my @l = ([]); sub c { $_[0] = $fh } c(@l); close $l[0];`:                0,
		`my %o = (a => []); sub m4 { $_[0]{a} = $fh } m4(\%o); close $o{a};`:     0,
		`my $o = {a => []}; sub m2 { $_[0]{a} = $fh } m2($o); close $o->{a};`:    0,
		`my %o = (a => []); sub m5 { $o{a} = $fh } m5(); close $o{a};`:           0,
		`my @l = ([]); for (@l) { $_ = $fh } close $l[0];`:                       0,
		`my @h = (5); my @g = (6); for my $e (@h, @g) { $e = $fh } close $h[0];`: 0,
		`my @h = (5); map { $_ = $fh } @h; close $h[0];`:                         0,
		`my @l = ([]); close $l[0];`:                                             1,
		`my @h = (5); my @s = map { $_ + 1 } @h; close $h[0];`:                   1,
		`my %o = (a => []); sub m6 { return $o{a} } m6(); close $o{a};`:          1,
	} {
		if _, res, _ := indexed(t, load.INC{}, fh+src); len(res.Diagnostics) != want {
			t.Errorf("%s\n%v, want %d", src, res.Diagnostics, want)
		}
	}
}

// TestInPlaceChangeGivesANewType: `++`, `--`, s/// and tr/// may leave a number or a string where there was a reference or
// an undef. Under -w perl 5.42.0 is silent on each program that wants 0, and warns "Use of reference ... as array index" on
// those that want 1, but for the undef.
func TestInPlaceChangeGivesANewType(t *testing.T) {
	for src, want := range map[string]int{
		`my @a = (5); my $x = {}; $x++; my $v = $a[$x];`:                                                   0,
		`my @a = (5); my $x = {}; $x =~ s/.*/0/; my $v = $a[$x];`:                                          0,
		`my @a = (5); my $x = {}; if (@a) { $x++ } my $v = $a[$x];`:                                        0,
		`my @a = (5); my $x = {}; (my $y = $x) =~ s/.*/0/; my $v = $a[$y];`:                                0,
		`my @a = (5); my @r = ({}); $r[0]++; my $v = $a[$r[0]];`:                                           0,
		`my @a = (5); my @r = ({}); --$r[0]; my $v = $a[$r[0]];`:                                           0,
		`my @a = (5); my @r = ({}); $r[0] =~ tr/0-9a-zA-Z()/0/d; my $v = $a[$r[0]];`:                       0,
		`my @a = (5); my @r = ({}); for my $e (@r) { $e++ } my $v = $a[$r[0]];`:                            0,
		`my @a = (5); my @r = ({}); s/.*/0/ for @r; my $v = $a[$r[0]];`:                                    0,
		`my @a = (5); my %h = (n => {}); $h{n}++; my $v = $a[$h{n}];`:                                      0,
		`my @a = (5); my $x = {n => {}}; $x->{n}++; my $v = $a[$x->{n}];`:                                  0,
		`my $x = undef; $x++; print $x + 1;`:                                                               0,
		`my @a = (5); my $x = {}; my $y = $x =~ s/.*/0/r; my $v = $a[$x];`:                                 1, // /r changes nothing
		`my $x = {}; $x =~ s/z/5/; bless $x, "F";`:                                                         0, // no z is found
		`package P { use overload "++" => sub { $_[0] } } my $x = {}; bless $x, "P"; $x++; bless $x, "Q";`: 0,
		`my $y = undef; $y =~ tr/a/b/;`:                                                                    1, // "Use of uninitialized value $y in transliteration (tr///)"
		`my @a = (5); my @r = ({}); my $t = "a"; $t =~ s/a/b/ for @r; my $v = $a[$r[0]];`:                  1, // writes no element
		// The first five change a copy, or nothing.
		`my @a = (5); my @r = ({}); for (@r) { (my $t = $_) =~ s/A/B/; } my $v = $a[$r[0]];`:            1,
		`my @a = (5); my @r = ({}); my @m = map { (my $t = $_) =~ tr/A/B/; $t } @r; my $v = $a[$r[0]];`: 1,
		`my @a = (5); my $x = {}; my $n = ($x =~ tr/a-z//); my $v = $a[$x];`:                            1,
		`my @a = (5); my $x = {}; my $n = ($x =~ y{a-z\/}{}c); my $v = $a[$x];`:                         1,
		`my @a = (5); my @r = ({}); for (@r) { my $n = tr/a-z//; } my $v = $a[$r[0]];`:                  1,
		`my @a = (5); my $x = {}; $x =~ tr/0-9//cd; my $v = $a[$x];`:                                    0,
		`my @a = (5); my $x = {}; $x =~ tr{0-9}{}cds; my $v = $a[$x];`:                                  0,
	} {
		if _, res, _ := indexed(t, load.INC{}, src); len(res.Diagnostics) != want {
			t.Errorf("%s\n%v, want %d", src, res.Diagnostics, want)
		}
	}
}

// TestNodeOpenOnMaybeUndef: open makes a handle of an undef, also of one a loop or an if may have replaced. Perl 5.42.0 -w
// is silent on each program that wants 0, and dies "Not a GLOB reference" on the other.
func TestNodeOpenOnMaybeUndef(t *testing.T) {
	const open = ` open($y, '<', '/dev/null') or die;`
	for src, want := range map[string]int{
		`my $y = undef; my @a = (); for (@a) { my $z = $y->{k} }` + open: 0,
		`my $y = undef; if (@ARGV) { my $z = $y->{k} }` + open:           0,
		`my $y = {};` + open: 1,
	} {
		if _, res, _ := indexed(t, load.INC{}, src); len(res.Diagnostics) != want {
			t.Errorf("%s\n%v, want %d", src, res.Diagnostics, want)
		}
	}
}

// TestListBlockMayNotRun: the block of a map, a grep or a sort runs no times over an empty list, so what it writes only may
// have been written. Perl 5.42.0 runs each of the first programs and says nothing, and dies "Can't bless non-reference
// value" on the others, whose undef is only possible here and reported only under WarnPossibleUndef.
func TestListBlockMayNotRun(t *testing.T) {
	const open = ` open($y, '<', '/dev/null') or die; close $y;`
	checkDiags(t, infer.Options{}, []diagCase{
		{`my $y = undef; my @a = (); my @m = map { $y->{k} } @a;` + open, nil},
		{`my $y = undef; my @a = (); my @m = map $y->{k}, @a;` + open, nil},
		{`my $y = undef; my @a = (); my @m = grep { $y->{$_} } @a;` + open, nil},
		{`my $y = undef; my @a = (); my @m = sort { $y->{$a} cmp $y->{$b} } @a;` + open, nil},
		{`my $f = \*STDOUT; my @a = (); my @m = map { $f = {}; 1 } @a; close $f;`, nil},
	})
	possible := []string{"type-mismatch call to bless: argument 1 expects Ref, got Undef|HashRef"}
	checkDiags(t, infer.Options{WarnPossibleUndef: true}, []diagCase{
		{`my @a = (); my $y = undef; my @m = map { $y->{k} } @a; bless $y, 'Foo';`, possible},
		{`my @a = (); my $y = undef; my @m = grep { $y->{$_} } @a; bless $y, 'Foo';`, possible},
		{`my $c = 0; my $y = $c ? {} : undef; my @l = (); my @m = map { defined $y ? 1 : $y->{k} } @l; bless $y, 'Foo';`, possible},
	})
}

// TestElementsAnArmForgets: elements that a branch, a loop or a list block may have written in a way out of sight are not
// known after it. Perl 5.42.0 -w runs each program of the first group without a word, and warns "Use of reference ... as array index" on
// the last.
func TestElementsAnArmForgets(t *testing.T) {
	const z = `sub z { $_[0] = \*STDOUT } my $c = 1; `
	checkDiags(t, infer.Options{}, []diagCase{
		{z + `my %h = (n => []); my @m = map { z($h{n}); 1 } values %h; print fileno($h{n});`, nil},
		{z + `my %h = (n => []); if ($c) { z($h{n}) } print fileno($h{n});`, nil},
		{z + `my @r = ([]); for (1) { z($r[0]) } print fileno($r[0]);`, nil},
		{`my %h = (n => 1); my $r = \$h{n}; $h{n} = []; $$r = \*STDOUT; print fileno($h{n});`, nil},
	})
	checkDiags(t, infer.Options{}, []diagCase{
		{`my $c = 1; my @a = (5); my @r = ({}); if ($c) { $r[0] = []; } my $v = $a[$r[0]];`,
			[]string{"type-mismatch array index expects Num, got ArrayRef|HashRef"}},
	})
}

// TestNodeValueOfAnEarlierTurn: a use that a loop's first turn may skip may find what an earlier turn assigned, so an undef
// from before the loop is only possible there. One that the first turn comes to finds the undef. Perl 5.42.0 -w runs each
// program of the first group and says nothing, and dies "Can't bless non-reference value" on those of the second.
func TestNodeValueOfAnEarlierTurn(t *testing.T) {
	const undef = "type-mismatch call to bless: argument 1 expects Ref, got Undef"
	for _, src := range []string{
		`my $x = undef; for my $i (1, 2) { bless($x, 'F') if $i == 2; $x = {} }`,
		`my $x = undef; for (my $i = 1; $i < 3; $i++) { if ($i == 2) { bless($x, 'F') } $x = {} }`,
		`my $x = undef; my $i = 0; while ($i++ < 2) { $i == 2 && bless($x, 'F'); $x = {} }`,
		`my $x = undef; my $i = 0; until ($i++ > 1) { $i == 1 || bless($x, 'F'); $x = {} }`,
		`my $x = undef; my $i = 0; do { $i++ ? bless($x, 'F') : 1; $x = {} } while $i < 2;`,
		`my $x = undef; ($_ == 2 and bless($x, 'F')), $x = {} for 1, 2;`,
		`my $x = undef; for (1, 2) { if ($_ == 1) { $x = {}; next } bless($x, 'F'); }`,
		`my $x = undef; O: for (1, 2) { for my $i (1) { if ($_ == 1) { $x = {}; next O } } bless($x, 'F'); }`,
		`my $x = undef; for (1, 2) { if ($_ == 1) { $x = {}; next } { bless($x, 'F') } }`,
		`my $x = undef; for (1, 2) { do { if ($_ == 1) { $x = {}; next } } while 0; bless($x, 'F') }`,
	} {
		checkDiags(t, infer.Options{}, []diagCase{{src, nil}})
	}
	checkDiags(t, infer.Options{WarnPossibleUndef: true}, []diagCase{
		{`my $x = undef; for my $i (1, 2) { bless($x, 'F') if $i == 2; $x = {} }`, []string{undef}},
	})
	checkDiags(t, infer.Options{}, []diagCase{
		{`my $x = undef; for (1, 2) { bless($x, 'F'); $x = {} }`, []string{undef}},
		{`my $x = undef; my $i = 0; do { bless($x, 'F'); $x = {} } while $i++ < 2;`, []string{undef}},
		{`my $x = undef; for (1, 2) { for my $i (1) { next if $i } bless($x, 'F'); $x = {} }`, []string{undef}},
		{`my $x = undef; for (1, 2) { bless($x, 'F') if @ARGV == 0 }`, []string{undef}},
		{`my $x = {}; for (1, 2) { $x = undef; bless($x, 'F') if $_; $x = {} }`, []string{undef}},
		{`my $x = undef; for (1, 2) { bless($x, 'F') if $_; my $x = {}; }`, []string{undef}},
		{`my $x = undef; my %h; for (1, 2) { bless($x, 'F') if $_; $h{$x} = 1 }`, []string{undef}},
		{`my $x = undef; O: for (1, 2) { I: for my $i (1, 2) { next I if $i == 1 } bless($x, 'F'); $x = {} }`, []string{undef}},
		{`my $x = undef; for (1, 2) { sub h { next } bless($x, 'F'); $x = {} }`, []string{undef}},
		{`my $x = undef; for (1, 2) { undef $x; bless($x, 'F') if $_; $x = {} }`, []string{undef}},
		{`my $x = undef; for (1, 2) { bless($x, 'F') if !defined $x; $x = {} }`, []string{undef}},
		{`my $x = undef; for (1, 2) { if (defined $x) { 1 } else { bless($x, 'F') } $x = {} }`, []string{undef}},
		{`my $x = undef; while (bless($x, 'F')) { $x = {}; last }`, []string{undef}},
		{`my $x = undef; for (1) { $x = {} if @ARGV; } bless($x, 'F');`, []string{undef + "|HashRef; line 1 gives the undef, on one path of several"}},
		{`my $x = undef; { for (1) { $x = {} if @ARGV; last if $x } } bless($x, 'F');`, []string{undef + "|HashRef; line 1 gives the undef, on one path of several"}},
	})
	// As in Sys::Syslog, which sets both at the end of a turn.
	checkDiags(t, infer.Options{}, []diagCase{
		{`my $f; my $t = undef; for (1, 2) { print 1 if $f && 5 - $t > 60; $f = 1; $t = 3 }`, nil},
	})
}

// TestNoFalseErrorOnUnitForms: what a handle's name, a ternary's arm, an invocant left out and a returned list are read
// as. perl 5.42.0 -w runs in silence each that wants 0, but for "used only once", and dies or warns on the others, but
// for a match against a reference, which it reads as its address: a lossy coercion, so the flag is on.
func TestNoFalseErrorOnUnitForms(t *testing.T) {
	const null = `"<", "/dev/null"`
	for src, want := range map[string]int{
		// A string names the handle to open; one in a variable is a symbolic reference, which strict refs forbids.
		`use strict; open("F", ` + null + `); opendir("D", "/"); pipe("R", "W"); open("a" . "b", ` + null + `);`: 0,
		`use strict; open(3, ` + null + `); open(@ARGV ? "F" : "G", ` + null + `);`:                              0,
		`my $d = "D"; opendir($d, "/");`:                      0,
		`use strict; my $d = "D"; opendir($d, "/");`:          1,
		`use strict; my %h = (a => "D"); opendir($h{a}, "/")`: 1,
		`use strict; my $x = "F"; open("$x", ` + null + `);`:  1,
		`my $x = "F"; open("$x", ` + null + `);`:              0,
		`use strict; open([], ` + null + `);`:                 1,

		// Either arm of a ternary is read in the context of the whole.
		`sub n { bless({}, @_ > 1 ? $_[1] : caller()) } n(1);`:               0,
		`sub n { bless({}, @_ > 1 ? $_[1] : @_ ? "x" : (caller)) } n(1);`:    0,
		`my @a = (1); my $l = length(@ARGV ? @a : "x");`:                     1,
		`sub n { my @a = (1); length(@_ > 1 ? $_[1] : @_ ? "x" : @a) } n();`: 1,

		`use IO::File; IO::File::new_tmpfile(); IO::File->new_tmpfile; IO::File::new_tmpfile("IO::File");`: 0,
		`use FileHandle; FileHandle::new_tmpfile();`:                                                       0,
		`use IO::File; IO::File::new_tmpfile(1, 2);`:                                                       1,

		// The first variable of a list takes the first value returned, and a scalar the last.
		`sub f { my $r = eval "qr/a/"; return ($r, $@, []) } my ($r, $e) = f(); print "x" =~ $r;`: 0,
		`sub f { return ("a", []) } my ($r) = f(); print "x" =~ $r;`:                              0,
		`sub f { ("a", []) } sub g { return f() } my ($r) = @ARGV ? f() : g(); print "x" =~ $r;`:  0,
		`sub f { return $_[0] ? ("a", []) : ("b", []) } my ($r) = f(); print "x" =~ $r;`:          0,
		`sub f { my @a = (1); return (@a, []) } my ($r) = f(); print "x" =~ $r;`:                  0,
		`package P; sub f { return ("a", []) } package main; my ($r) = P->f; print "x" =~ $r;`:    0,
		`sub f { return (1, undef) } my ($r) = f(); print $r + 1;`:                                0,
		`sub f { return ([], "a") } my $r = f(); print "x" =~ $r;`:                                0,
		`sub f { return ("a", []) } my $r = f(); print "x" =~ $r;`:                                1,
		`sub f { return ([], "a") } my ($r) = f(); print "x" =~ $r;`:                              1,
		`sub f { return [] } my ($r) = f(); print "x" =~ $r;`:                                     1,
		`sub f { return $_[0] ? (1, 2) : ([], 2) } my ($r) = f(1); print "x" =~ $r;`:              0,
		`sub f { return [], 1 if $_[0]; return ("a", 1) } my ($r) = f(); print substr($r, 0);`:    1,
		`sub f { my %h = (a => 1); return (%h, []) } my ($r) = f(); print "x" =~ $r;`:             0,
		`sub g { return } sub f { return (g(), "a", []) } my ($r) = f(); print "x" =~ $r;`:        0,
		`sub f { return wantarray ? ("a", []) : [] } my ($r) = f(); print "x" =~ $r;`:             0,
		`sub f { return ("a", 1) if wantarray; return [] } my ($r) = f(); print "x" =~ $r;`:       0,
		`sub f { if (wantarray) { return ("a", 1) } [] } my ($r) = f(); print "x" =~ $r;`:         0,
		`sub f { return ("a", "b", []) } my ($x, $y) = f(); print "x" =~ $y;`:                     0,
		`sub f { return ("a", []) } my $r; ($r) = f(); print "x" =~ $r;`:                          0,
		`sub f { return ("a", []) } print "x" =~ (f())[0]; my $r = (f())[0]; print "x" =~ $r;`:    0,
		`sub f { return } my ($r) = f(); print $r + 1;`:                                           1,
	} {
		if _, res, _ := indexed(t, load.INC{}, src, infer.Options{WarnLossyCoercion: true}); len(res.Diagnostics) != want {
			t.Errorf("%s: %v, want %d", src, res.Diagnostics, want)
		}
	}
}

// TestReturnedListKeepsPositions: each variable of a list assignment takes the item at its place, wherever the list was
// written: 1 is a program perl 5.42.0 -w warns of, or that matches against a reference, a lossy
// coercion, and 0 one it is silent on. Of a sub that may return nothing 1 is a note, whichever path the call takes.
func TestReturnedListKeepsPositions(t *testing.T) {
	const f = `sub f { return (1, undef, []) } `
	for src, want := range map[string]int{
		f + `my ($r) = f(); print $r + 1;`:                       0,
		f + `my ($r, $s) = f(); print $r + 1;`:                   0,
		f + `my ($r, $s) = f(); print $s + 1;`:                   1,
		f + `my ($r, $s); ($r, $s) = f(); print $s + 1;`:         1,
		f + `my (undef, $s) = f(); print $s + 1;`:                1,
		f + `my ($r, $s, $t) = f(); print "x" =~ $t;`:            1,
		f + `my ($r, $s, $t, $u) = f(); print $u + 1;`:           1,
		f + `my ($r, @s) = f(); print "x" =~ $r;`:                0,
		f + `my $r = f(); print "x" =~ $r;`:                      1,
		f + `print((f())[1] + 1);`:                               1,
		f + `print((f())[0] + 1);`:                               0,
		f + `print "x" =~ (f())[-1];`:                            1,
		f + `sub g { return f() } my ($r, $s) = g(); $s + 1;`:    1,
		f + `sub g { f() } my ($r, $s) = g(); $s + 1;`:           1,
		f + `sub g { (0, f()) } my ($q, $r, $s) = g(); $s + 1;`:  1,
		f + `my ($r, $s) = @ARGV ? f() : (1, undef); $s + 1;`:    1,
		f + `my ($r, $s) = do { f() }; $s + 1;`:                  1,
		`my ($r, $s) = (1, []); "x" =~ $s;`:                      1,
		`my ($r, $s, $t) = (1, (2, undef)); $t + 1;`:             1,
		`my ($r, $s) = (1); $s + 1;`:                             1,
		`my ($r, $s, $t) = qw(1 2); lc $s; $t + 1;`:              1,
		`my $r = (1, undef); $r + 1;`:                            1,
		`my ($r, $s) = (1, undef); ($r, $s) = ($s, $r); $r + 1;`: 1,
		`my ($r, $s) = (1, undef); ($r, $s) = ($s, $r); $s + 1;`: 0,

		// perl runs a return in the context of the call, so the last item is not what one value takes of a call or an array.
		`sub g { return } sub f { return (1, g()) } my $x = f(); $x + 1;`:             1,
		`sub g { return } sub f { return (1, g()) } my ($x) = f(); $x + 1;`:           0,
		`sub g { return } sub f { return (1, g()) } my ($x, $y) = f(); $y + 1;`:       1,
		`my @a = ([]); sub f { return (1, @a) } my $x = f(); "x" =~ $x;`:              0,
		`my @a = ([]); sub f { return (1, @a) } my ($x) = f(); "x" =~ $x;`:            0,
		`sub f { my @a = ([]); return (1, @a) } my ($x, $y) = f(); "x" =~ $y;`:        1,
		`sub f { my @a = ([]); (1, @a) } my ($x, $y) = f(); "x" =~ $y;`:               1,
		`sub f { my @a = ([]); return (@a, "a") } my ($x, $y) = f(); "x" =~ $y;`:      0,
		`sub f { return wantarray ? (undef, []) : 2 } my ($x, $y) = f(); "x" =~ $x;`:  0,
		`sub f { return if $_[0]; return (1, 2) } my ($x) = f(0); $x + 1;`:            1,
		`sub f { return (1, 2) if $_[0]; return ([], 2) } my ($x, $y) = f(); $y + 1;`: 0,

		// No place is known behind a list that may end before it.
		`my ($x, $fh) = ((@ARGV ? (1, 5) : 1), \*STDOUT); close $fh;`:                                                    0,
		`sub f { return if !$_[0]; return (undef, 1) } my ($x, $y) = (f(0), 2); $x + 1;`:                                 0,
		`sub f { return if !$_[0]; return (undef) } sub g { return if $_[0]; return 3 } my ($x) = (f(0), g(0)); $x + 1;`: 0,

		// What a reference or a loop variable names may be given a value out of sight.
		`my ($v, $n) = (0, undef); sub s2 { ${$_[1]} = 2 } s2(\$v, \$n); $n + 1;`: 0,
		`my ($v, $n) = (0); sub s2 { ${$_[1]} = 2 } s2(\($v, $n)); $n + 1;`:       0,
		`my $n = undef; sub s1 { ${$_[0]} = 2 } s1(\$n); $n + 1;`:                 0,
		`my ($v, $n) = (0, undef); my $r = \$v; $n + 1;`:                          1,
		`my $v = undef; my $r = \$v; $v + 1;`:                                     1,
		`my ($p, $q) = (undef, undef); for ($p, $q) { $_ = 1 } $q + 1;`:           0,
		`my ($p, $q) = (undef, undef); for my $v ($p, $q) { $v = 1 } $q + 1;`:     0,
		`my ($p, $q) = (undef, undef); $_ = 1 for $p, $q; $q + 1;`:                0,
		`my $p = undef; for ($p) { $_ = 1 } $p + 1;`:                              0,
		`my ($p, $q) = (undef, undef); for ($p, $q) { print "x" } $q + 1;`:        1,

		// Nothing is known of a sub that calls itself, or is declared after the call.
		`sub f { my $n = shift; return ("a", undef) if $n; return f(1) } my ($x, $y) = f(0); "x" =~ $x;`: 0,
		`my ($x, $y) = f(); $x + 1; $y + 1; sub f { return (1, undef) }`:                                 0,
	} {
		if _, res, _ := indexed(t, load.INC{}, src, infer.Options{WarnLossyCoercion: true}); len(res.Diagnostics) != want {
			t.Errorf("%s: %v, want %d", src, res.Diagnostics, want)
		}
	}
}

// TestStringIsCompiledToPattern: perl makes a string of what stands where it wants a pattern and compiles it, so only an
// undef is an error there: perl 5.42.0 -w is silent on each program but those with $u. A reference is lost on the way, on
// the left as on the right, and only --warn-lossy-coercion says so; a string or a number loses nothing. psc cannot see
// that an object overloads qr, so it says nothing of one.
func TestStringIsCompiledToPattern(t *testing.T) {
	const vars = `my ($str, $int, $ref, $u) = ("a", 5, [], undef); my $mix = @ARGV ? "a" : []; my $xim = @ARGV ? [] : "a"; ` +
		`my @y = ("a", []); my $obj = bless({}, "O"); { package O; use overload "qr" => sub { qr/a/ } } `
	const silent, lossy, err = "", "lossy-coercion", "error"
	right := map[string]string{
		`'text'`: silent, `$str`: silent, `$int`: silent, `qr/a/`: silent, `/a/`: silent, `$obj`: silent, `(3 > 2)`: silent, `@y`: silent,
		`$ref`: lossy, `$mix`: lossy, `$xim`: lossy, `$y[0]`: lossy, `$u`: err,
	}
	check := func(src string, left, want string) {
		t.Helper()
		_, res, _ := indexed(t, load.INC{}, vars+src)
		if got := len(res.Diagnostics); got != 0 && want != err || got != 1 && want == err {
			t.Errorf("%s: %v, want an error: %t", src, res.Diagnostics, want == err)
		}
		_, res, _ = indexed(t, load.INC{}, vars+src, infer.Options{WarnLossyCoercion: true})
		n := 0
		for _, w := range []string{left, want} {
			if w == lossy {
				n++
			}
		}
		for _, d := range res.Diagnostics {
			if d.Code == infer.CodeLossyCoercion {
				n--
			}
		}
		if n != 0 {
			t.Errorf("%s under the flag: %v, %d too few", src, res.Diagnostics, n)
		}
	}
	for r, want := range right {
		if r != `/a/` {
			check(`my @r = split `+r+`, "a1b";`, silent, want)
			check(`use File::Basename; my $n = fileparse("/a/b.c", `+r+`);`, silent, want)
		}
		for l, left := range map[string]string{`$str`: silent, `$int`: silent, `$ref`: lossy} {
			for _, op := range []string{"=~", "!~"} {
				check("my $r = "+l+" "+op+" "+r+";", left, want)
			}
		}
	}
}

// TestReturnedListIsBounded: each sub returns the one before twice, so the last returns 2**40 items.
func TestReturnedListIsBounded(t *testing.T) {
	src := "sub f0 { return (1, 2) }\n"
	for i := 1; i < 40; i++ {
		src += fmt.Sprintf("sub f%d { return (f%d(), f%d()) }\n", i, i-1, i-1)
	}
	if _, res, _ := indexed(t, load.INC{}, src+"my ($x) = f39(); $x + 1;"); len(res.Diagnostics) != 0 {
		t.Error(res.Diagnostics)
	}
}

// TestUndefKeepsItsPlaceInAList: an undef a list gives on one path of several is a note that names the line that gives it,
// wherever the list goes, and one it gives on each is an error. perl 5.42.0 -w warns of each where that path is taken.
func TestUndefKeepsItsPlaceInAList(t *testing.T) {
	const note = "Undef|%s; line 1 gives the undef, on one path of several"
	for src, want := range map[string]string{
		"sub f { return if $_[0]; return (1, 2) }\nmy ($r) = f(1); $r + 1":         `left operand of "+": expected Num, got ` + fmt.Sprintf(note, "Int"),
		"sub f { return 5 if $_[0]; return (1, 2) }\nmy ($r, $s) = f(1); $s + 1":   `left operand of "+": expected Num, got ` + fmt.Sprintf(note, "Int"),
		"sub f { if (@ARGV) { return (1, undef) } return (1, 2) }\n(f())[1] + 1":   `left operand of "+": expected Num, got ` + fmt.Sprintf(note, "Int"),
		"my ($p, $q) = @ARGV ? (1) : (1, 2);\n$q + 1":                              `left operand of "+": expected Num, got ` + fmt.Sprintf(note, "Int"),
		"my ($p, $q) = (1);\nif (@ARGV) { ($p, $q) = (1, 2) } $q + 1":              `left operand of "+": expected Num, got ` + fmt.Sprintf(note, "Int"),
		"my ($h, $n) = @ARGV ? (undef, 1) : (\"b\", 1);\n\"a\" =~ $h":              `right operand of "=~": expected Regex, got ` + fmt.Sprintf(note, "Str"),
		"my ($h, $n) = @ARGV ? (undef, 1) : (\"b\", 1);\n\"a\" !~ $h":              `right operand of "!~": expected Regex, got ` + fmt.Sprintf(note, "Str"),
		"my ($h, $n) = @ARGV ? (undef, 1) : (\"b\", 1);\nmy @r = split $h, \"a\";": `call to split: argument 1 expects Regex, got ` + fmt.Sprintf(note, "Str"),
		"my $h = @ARGV ? undef : \"b\";\n\"a\" =~ $h":                              `right operand of "=~": expected Regex, got ` + fmt.Sprintf(note, "Str"),
		"my ($p, $q) = (1);\n$q + 1":                                               `left operand of "+": expected Num, got Undef`,
		"sub f { return (1, undef) }\nmy ($p, $q) = f(); $q + 1":                   `left operand of "+": expected Num, got Undef`,
	} {
		_, res, _ := indexed(t, load.INC{}, src)
		severity := infer.Error
		if strings.Contains(want, "on one path") {
			severity = infer.Info
		}
		if d := res.Diagnostics; len(d) != 1 || d[0].Message != want || d[0].Severity != severity {
			t.Errorf("%s: %v, want %q", src, d, want)
		}
	}
}

// TestListAssignmentCounts: as a scalar a list assignment is the count of its right side, and in a list the variables
// on its left. 1 is a program perl 5.42.0 -w warns of, and 0 one it is silent on.
func TestListAssignmentCounts(t *testing.T) {
	const f = `sub f { return undef } my @a = ({}, {}); my ($x, $y, $n, $r, %h); `
	const g = f + `sub g { return unless $_[0]; return (1, 2) } `
	for src, want := range map[string]int{
		f + `$n = (my ($q) = f()); $n + 1;`:                     0,
		f + `$n = ($x) = (undef); $n + 1;`:                      0,
		f + `$n = (((my ($q) = (undef)))); $n + 1;`:             0,
		f + `$n = (local ($_) = (undef)); $n + 1;`:              0,
		f + `$n = (@h{"a"} = (undef)); $n + 1;`:                 0,
		f + `$r = []; $n = (@$r = (undef)); $n + 1;`:            0,
		f + `$n = (my ($p, $q) = @a); chdir $n;`:                0,
		f + `$n = (my ($q) = @a) || 0; chdir $n;`:               0,
		f + `$n = 1 ? (my ($q) = @a) : 0; chdir $n;`:            0,
		f + `$n = scalar(my ($q) = f()); $n + 1;`:               0,
		f + `$n = () = f(); $n + 1;`:                            0,
		f + `if ((my ($q) = (undef)) + 1) { }`:                  0,
		f + `if ((($x) = f()) > 0) { }`:                         0,
		f + `print "a" . (($x) = f());`:                         0,
		f + `print "a" x (($x) = f());`:                         0,
		f + `print chr(my ($q) = f());`:                         0,
		f + `chdir(my ($q) = @a);`:                              0,
		f + `sub g { my ($q) = @a } $n = g(); chdir $n;`:        0,
		f + `sub g { return my ($q) = @a } $n = g(); chdir $n;`: 0,

		// One value on the left takes one, and it is what the assignment is.
		f + `$n = ($x = f()); $n + 1;`:                1,
		f + `$r = []; $n = ($$r[0] = undef); $n + 1;`: 1,

		// In a list it is the variables, each with its own type.
		f + `($x, $y) = my ($p, $q) = (1, undef); $x + 1;`:                      0,
		f + `($x, $y) = my ($p, $q) = (1, undef); $y + 1;`:                      1,
		f + `sub g { my ($p, $q) = (1, undef) } ($x, $y) = g(); $x + 1;`:        0,
		f + `sub g { my ($p, $q) = (1, undef) } ($x, $y) = g(); $y + 1;`:        1,
		f + `sub g { return my ($p, $q) = (1, undef) } ($x, $y) = g(); $y + 1;`: 1,
		f + `%h = (k => (my ($q) = \*STDOUT)); close $h{k};`:                    0,
		f + `$r = {k => (my ($q) = \*STDOUT)}; close $r->{k};`:                  0,

		// Where it is true something was returned, so a return of nothing is not where an undef is from.
		g + `my ($p, $q) = g(1) or die; $p + 1; $q + 1;`:                                                   0,
		g + `(my ($p, $q) = g(1)) || die; $q + 1;`:                                                         0,
		g + `if (my ($p, $q) = g(1)) { $p + 1; $q + 1 }`:                                                   0,
		g + `if (($x, $y) = g(1)) { $x + 1; $y + 1 }`:                                                      0,
		g + `unless (my ($p, $q) = g(1)) { die } else { $q + 1 }`:                                          0,
		g + `die unless ($x, $y) = g(1); $y + 1;`:                                                          0,
		g + `(($x, $y) = g(1)) && $y + 1;`:                                                                 0,
		g + `while (my ($p, $q) = g(1)) { $q + 1; last }`:                                                  0,
		g + `my ($p, $q) = @ARGV ? () : (1, 2) or die; $q + 1;`:                                            0,
		g + `my ($p, $q) = g(0); $p + 1;`:                                                                  1,
		g + `if (!(($x, $y) = g(0))) { $x + 1 }`:                                                           1,
		g + `if (($x, $y) = g(1) and !(($x, $y) = g(0))) { $x + 1 }`:                                       1,
		g + `my ($p, $q, $s) = g(1) or die; $s + 1;`:                                                       1,
		f + `sub h { return unless $_[0]; return (undef, 1) } ($x) = h(1) or die; $x + 1;`:                 1,
		f + `sub h { return unless $_[0]; return 1 if $_[0] < 2; (1, 2) } ($x, $y) = h(1) or die; $x + 1;`: 0,
		f + `sub h { return unless $_[0]; return 1 if $_[0] < 2; (1, 2) } ($x, $y) = h(1) or die; $y + 1;`: 1,
	} {
		if _, res, _ := indexed(t, load.INC{}, src, infer.Options{}); len(res.Diagnostics) != want {
			t.Errorf("%s: %v, want %d", src, res.Diagnostics, want)
		}
	}
	res, _ := analyzeNode(t, `my @a = ({}, {}); my $n = (my ($q) = @a);`)
	for name, want := range map[string]ptypes.Type{"$n": ptypes.Int, "$q": ptypes.HashRef} {
		if sym, _ := res.Symbols.Lookup(name); sym.Type != want {
			t.Errorf("%s is %v, want %v", name, sym.Type, want)
		}
	}
}

// TestOneParenthesizedVariableWithAttribute: perl 5.42.0 assigns to one scalar in parentheses with an attribute as to a
// scalar, so $e is the count of @n. Two variables, an array, or no attribute make it a list assignment.
func TestOneParenthesizedVariableWithAttribute(t *testing.T) {
	const n = `my @n = ({}, {}); `
	for src, want := range map[string]ptypes.Type{
		n + `my ($e) :shared = @n; chdir $e;`:  ptypes.Int,
		n + `our ($e) :shared = @n; chdir $e;`: ptypes.Int,
		n + `my ($e, $f) :shared = @n;`:        ptypes.HashRef,
		n + `my ($e) = @n;`:                    ptypes.HashRef,
	} {
		res, _ := analyzeNode(t, src)
		if sym, _ := res.Symbols.Lookup("$e"); sym.Type != want || len(res.Diagnostics) != 0 {
			t.Errorf("%s: $e is %v, want %v; %v", src, sym.Type, want, res.Diagnostics)
		}
	}
}
