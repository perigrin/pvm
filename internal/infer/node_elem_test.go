// ABOUTME: Tests of what AnalyzeNode holds an aggregate's elements, a foreach's variable and a match's groups to be.
// ABOUTME: perl 5.42.0 gave each row its value: the type covers what it prints, and a row that is silent warns nothing.

package infer_test

import (
	"testing"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
	ptypes "tamarou.com/pvm/internal/types"
)

// TestElementTypes: $e is what perl 5.42.0 gives it, whatever fills the aggregate it is read from.
func TestElementTypes(t *testing.T) {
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
	} {
		res := nodeInfer(t, nodeSPPF(t, c.src).Root(), c.src, infer.Options{Loaded: load.Load([]byte(c.src))})
		if got := len(res.Diagnostics) > 0; got != c.reported {
			t.Errorf("%q: reported %v, want %v: %v", c.src, got, c.reported, res.Diagnostics)
		}
	}
}
