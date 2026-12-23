// ABOUTME: A sub's parentheses and a class's package follow the feature in force there, whatever turned it on or off.
// ABOUTME: Each verdict is perl 5.42.0's `perl -I. -c`; a module that turns either on or off has the file lexed again.

package forest_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// hookModules: Sg turns signatures on, and its unimport off; Cls does so for class, and M for every feature. Hd exports
// hd, and Con a constant, after which a / divides.
func hookModules(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	toggle := func(pkg, names string) string {
		return "package " + pkg + ";\nrequire feature;\nsub import { feature->import(" + names + ") }\nsub unimport { feature->unimport(" + names + ") }\n1;\n"
	}
	for name, src := range map[string]string{
		"Sg.pm": toggle("Sg", "'signatures'"), "Cls.pm": toggle("Cls", "'class'"), "M.pm": toggle("M", "':all'"),
		"Hd.pm": featureModules["Hd.pm"], "Con.pm": featureModules["Con.pm"], "Quiet.pm": featureModules["Quiet.pm"],
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// TestSignaturesFollowModules: whether `sub f (...)` holds a signature or a prototype follows the signatures feature in
// force at the sub, whatever turned it on or off, and ends with its block.
func TestSignaturesFollowModules(t *testing.T) {
	dir := hookModules(t)
	settledVerdicts(t, dir, map[string]bool{
		`{ use v5.36; } sub f ($$) {}`:                                 true,
		`use v5.36; no Sg; sub f ($$) {}`:                              true,
		`{ use feature "signatures"; } sub f($$) { 1 }`:                true,
		`use v5.36; no feature; sub f ($$) { 1 }`:                      true,
		`use v5.36; no feature ":all"; sub f ($$) { 1 }`:               true,
		`use Sg; sub f ($x, $y = "a)b") { $y }`:                        true,
		`use Sg; sub f ($$) {}`:                                        false,
		`use Sg; sub f ($x) {}`:                                        true,
		`{ use Sg; } sub f($$) { 1 }`:                                  true,
		`{ use Sg; sub f($$) { 1 } }`:                                  false,
		`use Sg; { no Sg; sub f($$) { 1 } } sub g($x) { $x }`:          true,
		`use Sg; { no Sg; } sub f($$) { 1 }`:                           false,
		`use Sg; no Sg; sub f ($$) { 1 }`:                              true,
		`use Sg; no Sg; use Sg; sub f ($$) { 1 }`:                      false,
		`use feature ":all"; sub f ($$) { 1 }`:                         false,
		`use experimental "signatures"; sub f ($$) { 1 }`:              false,
		`use Sg; my $f = sub ($$) { 1 };`:                              false,
		`use Sg; my $f = sub ($x, $y) { $x };`:                         true,
		`use Sg; sub f :prototype($$) ($x, $y) { $x }`:                 true,
		`use Quiet; sub f ($$) { 1 }`:                                  true,
		`use Sg (); sub f ($$) { 1 }`:                                  true,
		`sub f ($$) { 1 } use Sg;`:                                     true,
		`sub f ($$) { 1 } use Sg; sub g ($x) { $x }`:                   true,
		`BEGIN { require Sg; Sg->import } sub f ($$) { 1 }`:            false,
		`BEGIN { require Sg; Sg->import } sub f ($x) { $x }`:           true,
		`BEGIN { use Sg; sub f ($x) { $x } } sub g ($$) { 1 }`:         true,
		`BEGIN { use Sg; } sub f ($$) { 1 }`:                           true,
		`sub f { use Sg; my $g = sub ($x) { $x } } sub g ($$) { 1 }`:   true,
		`sub f { use Sg; my $g = sub ($$) { 1 } }`:                     false,
		`use M; class P { no Sg; sub f ($$) { 1 } } sub g ($x) { $x }`: true,
		`use M; class P { no Sg; method m ($x) { $x } }`:               true,
	})
	at := func(src string) string {
		f, ref, _ := loaded(t, src, dir)
		if f == nil {
			t.Fatalf("%q is refused (%+v)", src, ref)
		}
		k := strings.LastIndex(src, "sub")
		return strings.Join(tokenReadings(t, committed(t), f, k), " ")
	}
	const sig, proto = `use v5.36; sub f ($x) {}`, `sub f ($$) {}`
	if at(sig) == at(proto) {
		t.Fatal("a sub reads alike with a signature and a prototype")
	}
	for src, like := range map[string]string{
		`use Sg; sub f ($x) {}`: sig, `use Sg; sub f ($) {}`: sig, `use Sg; no Sg; sub f ($) {}`: proto, `{ use Sg; } sub f ($) {}`: proto,
	} {
		if got, want := at(src), at(like); got != want {
			t.Errorf("%q: its sub reads %q, want %q", src, got, want)
		}
	}
}

// TestClassSubsFollowTheFeature: a class is a package, and so holds its subs, where the class feature is in force.
func TestClassSubsFollowTheFeature(t *testing.T) {
	const div, term = `my $z = hd / 25; my $q = 1 / 2; `, `my @z = (hd / 25; # /, 1); `
	rows := map[string]bool{
		`{ use feature "class"; } sub class {1} sub P {1} sub method {1} method (1);`: true,
		`use M; no feature "class"; sub method {1} my $z = method (1);`:               true,
		`use M; class P { sub hd() {1} my $z = hd / 25; my $q = 1 / 2; }`:             false,
		`use Cls; class P { method m ($x, $y = 1) { $x / $y } }`:                      true,
	}
	for _, on := range []string{`use feature "class"; `, `use experimental "class"; `, `use Cls; `, `use M; `,
		`BEGIN { require Cls; Cls->import } `, `use Cls; no Cls; use Cls; `, `use Cls; { no Cls; } `} {
		rows[on+`class P { sub hd {1} } `+div] = true
		rows[on+`class P { sub hd {1} } `+term] = false
		rows[on+`class P { sub hd {1} `+term+`}`] = true
		rows[on+`class P { sub hd {1} `+div+`}`] = false
		rows[on+`class P; sub hd {1} package main; `+div] = true
	}
	// where class is off, P's block is no class and the file does not compile
	for _, off := range []string{`{ use Cls; } `, `use Cls; no Cls; `, `use M; no feature "class"; `} {
		rows[off+`class P { sub hd {1} } `+div] = false
	}
	settledVerdicts(t, hookModules(t), rows)
}
