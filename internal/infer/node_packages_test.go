// ABOUTME: Tests how AnalyzeNode reads a word in a handle slot by what the file names before it, against perl's readings.
// ABOUTME: testdata/package_names.pl recorded those. What is not known leaves the node open, and no error rests on it.

package infer_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
)

// zdynpINC is a directory holding ZDynP, a module whose own import exports what the loader cannot read, and what
// integer.pm's import does: it sets hint bits the loader does not read, and brings no sub.
func zdynpINC(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{
		"ZDynP.pm":   "package ZDynP; sub import { shift; no strict 'refs'; for my $n (@_) { *{\"main::$n\"} = sub { 1 } } } 1;\n",
		"NoGlob.pm":  "package NoGlob; sub unimport { *main::bar = sub { 1 } } 1;\n",
		"NoHint.pm":  "package NoHint; sub unimport { $^H |= 1; *main::bar = sub { 1 }; } 1;\n",
		"NoCall.pm":  "package NoCall; sub help { *main::bar = sub { 1 } } sub unimport { help() } 1;\n",
		"NoSlot.pm":  "package NoSlot; *unimport = sub { *main::bar = sub { 1 } }; 1;\n",
		"NoBits.pm":  "package NoBits; sub unimport { $^H &= ~1; } 1;\n",
		"HintSub.pm": "package HintSub; our @a; $a[0][1] = sub { *main::bar = sub { 1 }; 1 }; sub import { $^H |= $HintSub::a[0][1](1) } 1;\n",
		"HintSet.pm": "package HintSet; our ($n, $c) = ('main::bar', sub { 1 }); sub import { $^H |= !(*$n = $c) } 1;\n",
		"integer.pm": "package integer; $integer::hint_bits = 0x1; sub import { $^H |= $integer::hint_bits; } 1;\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// slotOf is how the word after byte at of src is read in the CST: "object", "call", or "open" where a node there is
// settled on neither; and the errors of src.
func slotOf(t *testing.T, src string, at int, dir string) (reads string, errs []infer.Diagnostic) {
	t.Helper()
	res, _, tree := buildCST(t, src, infer.Options{Loaded: load.Load([]byte(src), dir)})
	reads = "call"
	for _, n := range preorder(tree.Root()) {
		if n.Marks()&cst.Unsettled != 0 && n.Span().End > at {
			reads = "open"
		} else if reads == "call" && n.Symbol() == "indirob" && n.Span().Start > at {
			reads = "object"
		}
	}
	for _, d := range res.Diagnostics {
		if d.Severity == infer.Error {
			errs = append(errs, d)
		}
	}
	return reads, errs
}

// TestPackageAndImportNames: a word is settled as perl 5.42.0 reads it, or not at all, after each way of
// package_names.txt to name a package or to import a sub. No error is reported where perl has Foo's object, though the
// file's own sub new would be given too few arguments or give undef.
func TestPackageAndImportNames(t *testing.T) {
	dir := zdynpINC(t)
	settled := map[string]int{}
	for _, f := range recorded(t, "testdata/package_names.txt", 3) {
		form := strings.ReplaceAll(f[2], `\n`, "\n")
		srcs := []string{form + " print bar (1);"}
		if f[0] == "new" {
			srcs = []string{"sub new { undef } " + form + " my $x = new Foo (1); $x + 1;", "sub new ($$;$) {} " + form + " my $x = new Foo (1);"}
		}
		for _, src := range srcs {
			at := max(strings.LastIndex(src, "new Foo"), strings.LastIndex(src, "print bar"))
			got, errs := slotOf(t, src, at, dir)
			want := f[1]
			if want == "handle" {
				want = "object"
			}
			if got != want && got != "open" {
				t.Errorf("%q: settled as %s, and perl's is %s", src, got, want)
			}
			if want == "object" && len(errs) > 0 {
				t.Errorf("%q: %v, and perl compiles it", src, errs)
			}
			if got != "open" {
				settled[f[0]+" "+got]++
			}
		}
	}
	for _, kind := range []string{"new object", "new call", "import call", "import object"} {
		if settled[kind] == 0 {
			t.Errorf("no row is settled as %s, so this shows nothing of one", kind)
		}
	}
}

// TestNoErrorRestsOnUnreadImport: `print bar $u` after an import not read is read as if the import brings nothing
// (perigrin: "Build it as if Unread brings nothing"), but perl 5.42.0 runs print(bar($u)) where the module exports bar,
// so nothing is said of what the slots are given. Without the import, or with perl's own handle, it is. perl 5.42.0's `-MO=Deparse,-p` reads each row after the integer one so.
func TestNoErrorRestsOnUnreadImport(t *testing.T) {
	dir := zdynpINC(t)
	for src, want := range map[string]int{
		"use ZDynP; my $u = undef; print bar $u;":    0,
		"use ZDynP; my $u = undef; system bar $u;":   0,
		"use ZDynP; my @a = (1); binmode bar @a;":    0,
		"my $u = undef; print bar $u;":               1,
		"use ZDynP; my $u = undef; print STDERR $u;": 1,
		"use ZDynP; my $u = undef; print $u;":        1,
		// an error of both readings is reported, with the ambiguity, and one of the handle reading's own is not
		"use ZDynP; my $u = undef; my $v = undef; print bar ($u), $v + 1;": 2,
		"use ZDynP; my $u = undef; my $v = undef; print bar ($u), $v;":     2,
		"use ZDynP; my $u = undef; my $v = undef; system bar ($u), $v;":    2,
		// the sub may write what it is given
		"use ZDynP; my $u = undef; print bar ($u), $u + 1;": 1,
		"use integer; my $u = undef; print OUT $u;":         1,
		// an unimport may bring a sub as an import may
		"no NoGlob; my $u = undef; print bar $u;":                         0,
		"no NoHint; my $u = undef; print bar $u;":                         0,
		"no NoCall; my $u = undef; print bar $u;":                         0,
		"no NoSlot; my $u = undef; print bar $u;":                         0,
		"BEGIN { require NoHint; NoHint->unimport } my $u; print bar $u;": 0,
		"BEGIN { require NoGlob; NoGlob->unimport } my $u; print bar $u;": 0,
		"no if 1, 'NoHint'; my $u = undef; print bar $u;":                 0,
		"use HintSub; my $u = undef; print bar $u;":                       0,
		"use HintSet; my $u = undef; print bar $u;":                       0,
		"no NoBits; my $u = undef; print bar $u;":                         1,
		"no NoHint (); my $u = undef; print bar $u;":                      1,
	} {
		res, _, _ := buildCST(t, src, infer.Options{Loaded: load.Load([]byte(src), dir)})
		if len(res.Diagnostics) != want {
			t.Errorf("%q: %v, want %d", src, res.Diagnostics, want)
		}
	}
}
