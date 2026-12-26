// ABOUTME: Tests `&`, `|`, `^` and `~` on strings and on numbers, under the bitwise feature and without it.
// ABOUTME: Each row holds what perl 5.42.0 -w gives and whether it warns, and the test asks perl again.

package infer_test

import (
	"os/exec"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/perltest"
	ptypes "tamarou.com/pvm/internal/types"
)

// TestBitOperatorsOnStrings: perl combines two strings character by character, takes both operands as numbers where
// one is a number or the bitwise feature is on, and psc reports a string only there. What perl runs in silence is not
// reported. A row says so where perl warns and psc cannot tell.
func TestBitOperatorsOnStrings(t *testing.T) {
	const (
		str, num = ptypes.Str, ptypes.Int
		open     = ptypes.Scalar
	)
	type row struct {
		src, gives      string
		warns, reported bool
		want            ptypes.Type
	}
	rows := []row{
		// Two strings, two numbers, one of each.
		{`my $r = "a" | "b";`, "c", false, false, str},
		{`my $r = "a" & "b";`, "`", false, false, str},
		{`my $r = "ab" ^ "  ";`, "AB", false, false, str},
		{`my $r = ~~"a";`, "a", false, false, str},
		{`my $r = "12" | "3";`, "32", false, false, str},
		{`my $r = ("a" | "b") | "d";`, "g", false, false, str},
		{`my $i = 5; my $r = "$i" | "3";`, "7", false, false, str},
		{`my $r = 5 . "" | "3";`, "7", false, false, str},
		{`my $r = 12 | 3;`, "15", false, false, num},
		{`my $r = ~5 & 7;`, "2", false, false, num},
		{`my $r = "12" | 3;`, "15", false, false, num},
		{`my $r = 12 | "3";`, "15", false, false, num},
		{`my $r = "abc" | 3;`, "3", true, true, num},
		{`my $r = (1 == 1) | "a";`, "1", true, true, num},
		{`my @a = (1, 2); my $r = @a | "b";`, "2", true, true, num},
		{`my $r = length("abc") | "b";`, "3", true, true, num},
		{`my $r = "12" | "b" | 1;`, "1", true, false, num}, // the string is no literal, a lossy coercion
		// The assignments.
		{`my $r = "a"; $r |= "b";`, "c", false, false, open},
		{`my $r = "a"; $r &= "b";`, "`", false, false, open},
		{`my $r = "ab"; $r ^= "  ";`, "AB", false, false, open},
		{`my $r; $r |= "b";`, "b", false, false, open},
		{`my $r = "12"; $r |= 3;`, "15", false, false, num},
		{`my $r = 5; $r |= "3";`, "7", false, false, num},
		{`my $r = 5; $r |= "b";`, "5", true, false, num}, // no assignment's operand is checked
		{`use v5.28; my $r = "12"; $r |= "3";`, "15", false, false, num},
		// An operand that may be either: a string used as a number is one from then on.
		{`my $s = "12"; my $r = $s | "3";`, "32", false, false, open},
		{`my $s = "12"; my $n = $s + 0; my $r = $s | "3";`, "15", false, false, open},
		{`my $s = "x"; my $r = $s | "b";`, "z", false, false, open},
		{`my @a = ("x"); my $r = $a[0] | "b";`, "z", false, false, open},
		{`my @a = (5); my $r = $a[0] | "b";`, "5", true, false, open}, // what an element was made as is not kept
		{`sub f { return $_[0] } my $r = f("x") | "b";`, "z", false, false, open},
		// A string of digits is typed an Int and is a string still.
		{`my $s = "12"; my $r = ""; if ($s =~ /^\d+$/) { $r = $s | "b" }`, "s2", false, false, open},
		{`"12" =~ /(\d+)/; my $r = $1 | "b";`, "s2", false, false, open},
		{`"12" =~ /(\d+)/; my $s = $1; my $r = $s | "b";`, "s2", false, false, open},
		{`my $r = sprintf("%d", 12) | "b";`, "s2", false, false, open},
		{`my $r = scalar("12") | "b";`, "s2", false, false, open},
		{`my $r = +"12" | "b";`, "s2", false, false, str},
		{`my $r = -"foo" | "b";`, "ofoo", false, false, open},
		{`my $s = "12"; $s ||= 5; my $r = $s | "b";`, "s2", false, false, open},
		// A variable that holds a number, until something else is written in it.
		{`my $n = 5; my $r = $n | "b";`, "5", true, true, num},
		{`my $n = 5; my $m = $n; my $r = $m | "b";`, "5", true, true, num},
		{`my $n = "5"; $n += 1; my $r = $n | "b";`, "6", true, true, num},
		{`my @a = (1, 2); my $n = @a; my $r = $n | "b";`, "2", true, true, num},
		{`my $n = () = (5, 6); my $r = $n | "b";`, "2", true, true, num},
		{`my $r = (my ($y) = ("a")) | "b";`, "1", true, true, num},
		{`my $y; my $r = ($y = "a") | "b";`, "c", false, false, open},
		{`my $n = 5; ($n) = ("x"); my $r = $n | "b";`, "z", false, false, open},
		{`my $n = 5; $n = "x"; my $r = $n | "b";`, "z", false, false, open},
		{`my $n = 5; $n =~ s/5/6/; my $r = $n | "b";`, "v", false, false, open},
		{`my $n = 5; $n = "x" if @ARGV == 0; my $r = $n | "b";`, "z", false, false, open},
		{`my $n = 5; for (1, 2) { $n = "x" } my $r = $n | "b";`, "z", false, false, open},
		{`my $n = 5; my $f = sub { $n = "x" }; $f->(); my $r = $n | "b";`, "z", false, false, open},
		{`my $n = 5; if (@ARGV) { $n = 6 } else { $n = "x" } my $r = $n | "b";`, "z", false, false, open},
		// What a loop's jumps leave is a number where each leaves one.
		{`my $n = 5; while (1) { if (!@ARGV) { $n = "x"; last } $n = 6 } my $r = $n | "b";`, "z", false, false, open},
		{`my $n = 5; for my $i (1, 2) { $n = "x"; next if $i == 2; $n = 6 } my $r = $n | "b";`, "z", false, false, open},
		{`my $n = 5; while (1) { if (!@ARGV) { $n = 7; last } $n = 6 } my $r = $n | "b";`, "7", true, true, num},
		// An undef is one to both forms.
		{`my $u = undef; my $r = $u | "a";`, "a", true, true, open},
		{`my $u = undef; my $r = $u | 3;`, "3", true, true, num},
		// The bitwise feature on: numbers only.
		{`use feature 'bitwise'; my $r = "12" | "3";`, "15", false, false, num},
		{`use feature 'bitwise'; my $r = "a" | "b";`, "0", true, true, num},
		{`use feature 'bitwise'; my $s = "a"; my $r = $s & 7;`, "0", true, false, num},
		{`use feature 'bitwise'; my $r = ~"5" & 7;`, "2", false, false, num},
		{`use feature 'bitwise'; my $r = 12 |. 3;`, "32", false, false, str},
		{`use feature qw(say bitwise); my $r = "a" | "b";`, "0", true, true, num},
		{`use feature ':5.28'; my $r = "a" | "b";`, "0", true, true, num},
		{`use feature ':all'; my $r = "a" | "b";`, "0", true, true, num},
		{`use experimental 'bitwise'; my $r = "a" | "b";`, "0", true, true, num},
		{`use v5.28; my $r = "a" | "b";`, "0", true, true, num},
		{`use 5.028; my $r = "a" | "b";`, "0", true, true, num},
		{`use v5.27; my $r = "a" | "b";`, "0", true, true, num},
		{`use v5.28; use feature 'say'; my $r = "a" | "b";`, "0", true, true, num},
		{`use v5.28; no feature 'say'; my $r = "a" | "b";`, "0", true, true, num},
		{`use v5.28; no feature ':5.26'; my $r = "a" | "b";`, "0", true, true, num},
		{`use v5.28; no feature (); my $r = "a" | "b";`, "0", true, true, num},
		{`use v5.28; { no feature 'bitwise'; } my $r = "a" | "b";`, "0", true, true, num},
		{`BEGIN { require feature; feature->import('bitwise') } my $r = "a" | "b";`, "0", true, true, num},
		{`use feature 'bitwise'; sub f { "a" | "b" } my $r = f();`, "0", true, true, num},
		// Off, or off again.
		{`use v5.26; my $r = "a" | "b";`, "c", false, false, str},
		{`use feature ':5.26'; my $r = "a" | "b";`, "c", false, false, str},
		{`use feature ':5.10'; my $r = "a" | "b";`, "c", false, false, str},
		{`use experimental 'signatures'; my $r = "a" | "b";`, "c", false, false, str},
		{`use v5.28; no feature 'bitwise'; my $r = "a" | "b";`, "c", false, false, str},
		{`use v5.28; no feature ':all'; my $r = "a" | "b";`, "c", false, false, str},
		{`use v5.28; no feature ':5.28'; my $r = "a" | "b";`, "c", false, false, str},
		{`use v5.28; no feature; my $r = "a" | "b";`, "c", false, false, str},
		{`use v5.28; no experimental 'bitwise'; my $r = "a" | "b";`, "c", false, false, str},
		{`use feature 'bitwise'; use v5.10; my $r = "a" | "b";`, "c", false, false, str},
		{`{ use v5.28; } my $r = "a" | "b";`, "c", false, false, str},
		{`sub f { use v5.28; } my $r = "a" | "b";`, "c", false, false, str},
		// An import that may have set it: not known.
		{`use if @ARGV == 0, feature => 'bitwise'; my $r = "12" | "3";`, "15", false, false, open},
		{`use if @ARGV > 0, feature => 'bitwise'; my $r = "a" | "b";`, "c", false, false, open},
		{`use if @ARGV == 0, feature => 'bitwise'; my $r = "a" | 3;`, "3", true, true, num},
	}
	for _, c := range rows {
		res := nodeInfer(t, nodeSPPF(t, c.src).Root(), c.src, infer.Options{Loaded: load.Load([]byte(c.src))})
		if got := len(res.Diagnostics) > 0; got != c.reported || got && !c.warns {
			t.Errorf("%s: reported %v, want %v: %v", c.src, got, c.reported, res.Diagnostics)
		}
		if sym, ok := res.Symbols.Lookup("$r"); !ok || sym.Type != c.want {
			t.Errorf("%s: $r is %v (declared %v), want %v", c.src, sym.Type, ok, c.want)
		}
	}
	perl := perltest.Perl542(t)
	for _, c := range rows {
		var warned strings.Builder
		cmd := exec.Command(perl.Path, "-we", c.src+` print $r;`)
		cmd.Stderr = &warned
		if out, err := cmd.Output(); err != nil || string(out) != c.gives || warned.Len() > 0 != c.warns {
			t.Errorf("%s: perl gives %q (%v) and says %q, want %q and a warning %v", c.src, out, err, warned.String(), c.gives, c.warns)
		}
	}
	// Without the feature `|.` is no operator, but `|` and a number with a dot in front.
	for _, src := range []string{`my ($x, $y) = (1, 2); $x |. $y`, `my $x = "a"; ~.$x`, `my $x = "a"; $x |.= "b"`} {
		if out, err := exec.Command(perl.Path, "-we", src).CombinedOutput(); err == nil || !strings.HasPrefix(string(out), "syntax error") {
			t.Errorf("%s: perl says %v %s, want a syntax error", src, err, out)
		}
	}
}

// TestNumberNamesAHandle: fileno and eof take a number as a handle's name, and perl 5.42.0 -w is silent where no handle
// has it. A reference to no glob dies there, "Not a GLOB reference".
func TestNumberNamesAHandle(t *testing.T) {
	perl := perltest.Perl542(t)
	for src, dies := range map[string]bool{
		`my $v = 5; my @r = (fileno($v));`:          false,
		`my $v = 5.5; my @r = (fileno($v));`:        false,
		`my $v = "nosuch"; print fileno($v) // "";`: false,
		`my @r = (fileno(1 == 1));`:                 false,
		`my $v = 5; my @r = (eof($v));`:             false,
		`my @r = (fileno(*STDOUT));`:                false,
		`my @r = (fileno({}));`:                     true,
		`my @r = (fileno([]));`:                     true,
		`my @r = (eof({}));`:                        true,
		`my $u = undef; my @r = fileno($u);`:        true,
	} {
		res := nodeInfer(t, nodeSPPF(t, src).Root(), src, infer.Options{Loaded: load.Load([]byte(src))})
		if got := len(res.Diagnostics) > 0; got != dies {
			t.Errorf("%s: reported %v, want %v: %v", src, got, dies, res.Diagnostics)
		}
		if out, err := exec.Command(perl.Path, "-Mstrict", "-we", src).CombinedOutput(); (err != nil) != dies || !dies && len(out) > 0 {
			t.Errorf("%s: perl says %v %s, want it to die %v", src, err, out, dies)
		}
	}
}
