// ABOUTME: Every feature is known, on or off, before a construct it gates is read, whatever turned it on or off.
// ABOUTME: Each verdict is perl 5.42.0's `perl -I. -c`, or beside it, for a gap, the chart's own.

package forest_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// featureModules turn features on and off for their user: V36 the 5.36 bundle, whose unimport turns say off, SayIsaOff
// both words the token table classes by a feature; Quiet none, and Comp by a computed list. On_<name>, which the test
// writes for each feature, turns that one on, and its unimport off. All turns on every feature, and Con exports a
// constant, after which a / divides.
var featureModules = map[string]string{
	"V36.pm":       "package V36;\nsub import { require feature; feature->import(':5.36') }\nsub unimport { require feature; feature->unimport('say') }\n1;\n",
	"SayIsaOff.pm": "package SayIsaOff;\nsub import { require feature; feature->unimport('say', 'isa') }\n1;\n",
	"All.pm":       "package All;\nsub import { require feature; feature->import(':all') }\nsub unimport { require feature; feature->unimport(':all') }\n1;\n",
	"Con.pm":       "package Con;\nuse Exporter 'import';\nour @EXPORT = qw(FOO);\nsub FOO () { 3 }\n1;\n",
	"Quiet.pm":     "package Quiet;\nsub import {}\n1;\n",
	"Comp.pm":      "package Comp;\nsub import { my @f = ('say'); require feature; feature->import(@f) }\n1;\n",
}

// TestFeatureKnownAtGatedConstruct: perigrin: "Nothing should be maybe on, we should know what pragmas are in effect by
// the time we see a say or any other gated construct". Each row's construct is read under the features perl has in
// force there. A construct is one a feature decides: with the feature off it is a syntax error.
func TestFeatureKnownAtGatedConstruct(t *testing.T) {
	dir := t.TempDir()
	for name, src := range featureModules {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"say", "isa", "try", "defer", "state", "class", "fc", "evalbytes", "switch", "keyword_any", "signatures"} {
		src := "package On_" + f + ";\nrequire feature;\nsub import { feature->import('" + f + "') }\nsub unimport { feature->unimport('" + f + "') }\n1;\n"
		if err := os.WriteFile(filepath.Join(dir, "On_"+f+".pm"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const try, isa = `try { 1 } catch ($e) { 2 }`, `my $x; my $y = $x isa Foo;`
	t.Run("turned on or off", func(t *testing.T) {
		settledVerdicts(t, dir, map[string]bool{
			// what a module's import turns on, from the end of its use
			`use V36; say "x";`:             true,
			`use V36; ` + isa:               true,
			`use V36; ` + try:               false, // not in the 5.36 bundle
			`use On_say; say "x";`:          true,
			`use On_isa; ` + isa:            true,
			`use On_try; ` + try:            true,
			`use On_say; ` + try:            false,
			`use On_defer; defer { 1 }`:     true,
			`use On_state; state @a = (1);`: true,
			`use On_class; class Foo { field $x; method m { 1 } }`: true,
			`use On_fc; my $x = fc "a";`:                           true,
			`use On_evalbytes; my $x = evalbytes "1";`:             true,
			`use On_switch; given (1) { when (1) { 1 } }`:          true,
			`use On_keyword_any; my @a; my $x = any { $_ } @a;`:    true,
			// and off
			`use v5.36; no V36; say "x";`:          false,
			`use v5.36; use SayIsaOff; say "x";`:   false,
			`use v5.36; use SayIsaOff; ` + isa:     false,
			`use v5.40; no On_try; ` + try:         false,
			`use V36; no V36; say "x";`:            false,
			`use V36; no V36; use V36; say "x";`:   true,
			`use v5.36; no feature; say "x";`:      false,
			`use V36; no feature "say"; say "x";`:  false,
			`use feature "say"; no On_say; say 1;`: false,
			// not before the use, nor past its block, nor where no import is called
			`say "x"; use V36;`:                     false,
			`{ say "x"; use V36; }`:                 false,
			`{ use V36; say "x"; }`:                 true,
			`{ use V36 } say "x";`:                  false,
			`use v5.36; { use SayIsaOff } say "x";`: true,
			`use V36 (); say "x";`:                  false,
			// a BEGIN block's own calls apply from its }, and what it uses inside it ends there
			`BEGIN { require feature; feature->import("say") } say "x";`:              true,
			`BEGIN { require feature; feature->import("say"); say "x"; }`:             false,
			`BEGIN { use feature "say"; say "x"; }`:                                   true,
			`BEGIN { use feature "say"; } say "x";`:                                   false,
			`BEGIN { use V36; } say "x";`:                                             false,
			`BEGIN { require V36; V36->import } say "x";`:                             true,
			`use v5.36; BEGIN { require feature; feature->unimport("say") } say "x";`: false,
			`BEGIN { eval q{use feature "say"; 1} or die } say "x";`:                  false,
			`eval q{use feature "say"}; say "x";`:                                     false,
			`BEGIN { require feature; feature->import("try") } ` + try:                true,
			// use if
			`use if 1, feature => "say"; say "x";`: true,
			`use if 0, feature => "say"; say "x";`: false,
			`use if 1, "V36"; say "x";`:            true,
			`use V36; no if 1, "V36"; say "x";`:    false,
			`use if 1, feature => "try"; ` + try:   true,
			// say with its feature off is a plain word, and perl accepts where a plain word may stand
			`use Quiet; my $fh; say $fh "x";`: true,
			`use Quiet; say STDOUT "x";`:      true,
			`sub say { 1 } say(1); say "x";`:  true,
			// signatures
			`use On_signatures; sub f ($x = 1, @r) { $x } f(3);`: true,
			`use On_signatures; sub f :lvalue ($x) { $x }`:       true,
			`{ use On_signatures; } sub f :lvalue ($x) { $x }`:   false,
		})
	})
	t.Run("controls", func(t *testing.T) {
		// a use that turns nothing on or off leaves each feature as it was
		settledVerdicts(t, dir, map[string]bool{
			`use Quiet; say "x";`:                      false,
			`use Quiet; ` + isa:                        false,
			`use Quiet; ` + try:                        false,
			`BEGIN { 1 } say "x";`:                     false,
			`use Carp; use POSIX (); say "x";`:         false,
			`use feature "say"; use Quiet; say "x";`:   true,
			`use feature "say"; use On_isa; say 1;`:    true,
			`use v5.36; use Quiet; ` + isa:             true,
			`use v5.40; use Quiet; BEGIN { 1 } ` + try: true,
			`use v5.36; { use Quiet; say "x"; }`:       true,
			// a word a feature gates may be a label, whether the feature is on or off
			`say: 1;`:                        true,
			`use V36; isa: 1;`:               true,
			`use On_isa; no On_isa; isa: 1;`: true,
			// refused only while the feature is on, which the second statement ends before the word is read
			`use On_isa; no On_isa; isa(1);`:     true,
			`use On_isa; isa(1);`:                false,
			`use feature ':all'; sub f(&) { 1 }`: false, `use On_signatures; sub f ($$) { 1 }`: false,
			`use feature ':all'; sub f($) { 1 }`: true, `use On_signatures; sub f ($=1+2) { 1 }`: true,
			`sub f ($$) { 1 }`:               true,
			`use On_isa; isa(1); no On_isa;`: false,
		})
		wantReadings(t, dir, `use Quiet; my $x; say $x;`, "say", 0, "METHCALL0")
		wantReadings(t, dir, `use V36; my $x; say $x;`, "say", 0, "LSTOP")
		wantReadings(t, dir, `use V36; my $x; $x isa Foo;`, "isa", 0, "NCRELOP")
	})
	t.Run("refused before the statement is read", func(t *testing.T) {
		// the chart refuses each file, or a path of it, under the features in force before one of its statements is
		// resolved, so the statements before the byte it is refused at are read and resolved first
		const y = `my $y = new Foo { a => 1 }; `
		settledVerdicts(t, dir, map[string]bool{
			// from the first parse, with every feature the file's imports turn on taken as off
			`use All; class Foo { } my Foo $z;`:                                              true,
			`use All; class Foo; my Foo $z;`:                                                 true,
			`use All; class Foo { field $x :param //= 1; }`:                                  true,
			`use Quiet; class Foo; my Foo $z;`:                                               false,
			`use feature "isa"; BEGIN { require feature; feature->unimport("isa") } isa(1);`: true,
			`use feature "isa"; BEGIN { require feature; feature->import("isa") } isa(1);`:   false,
			// under the hints of the statement before
			`use On_isa; my $y = 1; no On_isa; isa(1);`:  true,
			`use On_isa; my $y = 1; no On_try; isa(1);`:  false,
			`use On_isa; isa(1); no On_isa; isa(1);`:     false,
			`use On_isa; no On_isa; ` + isa:              false,
			`use On_isa; no On_isa; use On_isa; ` + isa:  true,
			`use On_isa; no On_isa; use On_isa; isa(1);`: false,
			// with a branch point, which re-reads the path
			`use On_isa; ` + y + `no On_isa; isa(1);`:                                              true,
			`use On_isa; ` + y + `isa(1);`:                                                         false,
			`use On_isa; my $y = foo {}; no On_isa; isa(1);`:                                       true,
			`use On_isa; ` + y + `{ no On_isa; isa(1); } use subs qw(bar); bar 1, 2;`:              true,
			`use On_isa; ` + y + `{ no On_isa; isa(1); } isa(1);`:                                  false,
			`use On_isa; foo { 1 } 2; no On_isa; use subs qw(bar); isa(1); bar 1, 2; sub foo(&@);`: true,
			`use On_isa; foo { 1 } 2; use subs qw(bar); isa(1); bar 1, 2; sub foo(&@);`:            false,
			// inside a block or sub still open at the byte
			`sub f { use V36; my ($x) = @_; if ($x isa Foo) { say $x } } 1;`:             true,
			`sub f { use Quiet; my ($x) = @_; if ($x isa Foo) { 1 } } 1;`:                false,
			`sub f { if (1) { use On_isa; my $x; $x isa Foo; { no On_isa; isa(1); } } }`: true,
			`sub f { if (1) { use On_isa; my $x; $x isa Foo; { no On_isa; } isa(1); } }`: false,
			`sub f { BEGIN { require V36; V36->import } my $x; $x isa Foo; }`:            true,
			`sub f { BEGIN { require V36; V36->import } } ` + isa:                        false,
			`my $s = sub { my %h = (a => do { use On_isa; my $x; $x isa Foo; }); 1 };`:   true,
			// the path read first takes the / or < after the word for a pattern or a readline, which hides what follows
			`use V36; use Con; my $q = FOO / 2; say "x";`:                                             true,
			`use Quiet; use Con; my $q = FOO / 2; say "x";`:                                           false,
			`use V36; use POSIX qw(floor DBL_MAX); sub f { my $q = DBL_MAX / 2; return $q } say "x";`: true,
			`use V36; use Con; sub f { my $q = FOO % 2; return $q } say "x";`:                         true,
			`use V36; use Con; sub f { my %h = (a => FOO < 2, b => 1); return %h } say "x";`:          true,
			`use V36; sub f { my $q = Foo::BAR / 2; return $q } say "x";`:                             true,
			`use V36; my $q = foo / 2; say "x";`:                                                      true,
			`use Quiet; my $q = foo / 2; say "x";`:                                                    false,
			`use V36; use Con; my $q = FOO / 2; ` + isa:                                               true,
		})
		// perl 5.42.0's -MO=Deparse prints `say $x` back under the feature, and `$x->say` without it
		wantReadings(t, dir, `use V36; use Con; my $q = FOO / 2; my $x; say $x;`, "say", 0, "LSTOP")
		wantReadings(t, dir, `use Quiet; use Con; my $q = FOO / 2; my $x; say $x;`, "say", 0, "METHCALL0")
	})
	t.Run("a module's own body", func(t *testing.T) {
		// a module that uses a feature its own use turned on is read, so what it exports is declared
		for body, read := range map[string]bool{
			`use V36; sub foo :prototype($$) { my $x = shift; $x isa Foo or die; 1 }`:                       true,
			`use V36; sub foo :prototype($$) { my $x = shift; if ($x isa Foo) { 1 } }`:                      true,
			`use V36; sub foo :prototype($$) { my $x = shift; return $x isa Foo; }`:                         true,
			`sub foo :prototype($$) { use V36; my $x = shift; if ($x isa Foo) { 1 } }`:                      true,
			`use On_try; sub foo :prototype($$) { ` + try + ` }`:                                            true,
			`use On_isa; sub g { my $q = new Foo { a => 1 } } no On_isa; sub foo :prototype($$) { isa(1) }`: true,
			`use Quiet; sub foo :prototype($$) { my $x = shift; $x isa Foo or die; 1 }`:                     false,
			`{ use V36; } sub foo :prototype($$) { my $x = shift; $x isa Foo or die; 1 }`:                   false,
		} {
			src := "package Body;\nuse Exporter 'import';\nour @EXPORT = qw(foo);\n" + body + "\n1;\n"
			if err := os.WriteFile(filepath.Join(dir, "Body.pm"), []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			_, _, res := loaded(t, `use Body; my $z = foo 1, 2;`, dir)
			declared := len(res.Decls) == 1 && res.Decls[0].Name == "foo" && res.Decls[0].Prototype == "($$)"
			if declared != read || (len(res.Unread) == 0) != read {
				t.Errorf("%q: declared %+v, unread %+v; want foo read %v", body, res.Decls, res.Unread, read)
			}
		}
	})
	t.Run("a literal list", func(t *testing.T) {
		// a unary + before a literal changes nothing
		settledVerdicts(t, dir, map[string]bool{
			`use feature +'say'; say "x";`:                   true,
			`use feature +('say'); say "x";`:                 true,
			`use feature + +qw(isa say); say "x";`:           true,
			`use feature ('try', +'say'); say "x";`:          true,
			`use feature 'say'; no feature +'say'; say "x";`: false,
			`use feature +'try'; say "x";`:                   false,
			`use experimental +'isa'; ` + isa:                true,
			`use if 1, +'feature' => +'say'; say "x";`:       true,
			`use subs +qw(bar); bar 1, 2;`:                   true,
		})
		if _, _, res := loaded(t, `use feature 'say' + 0; 1;`, dir); len(res.Unread) != 1 {
			t.Errorf("'say' + 0 is addition, no literal: unread %+v, want one gap", res.Unread)
		}
	})
	t.Run("gaps", func(t *testing.T) {
		// what the loader cannot read is taken as absent, with a gap at its use: perl 5.42.0 accepts each
		for _, src := range []string{
			`use Comp; say "x";`,
			`my @f; BEGIN { @f = ("say") } use feature @f; say "x";`,
			`BEGIN { require feature; eval q{feature->import("say")} } say "x";`,
		} {
			f, _, res := loaded(t, src, dir)
			if f != nil {
				t.Errorf("%q is accepted: the loader reads it now, so move it to the rows above", src)
			}
			if len(res.Unread) == 0 {
				t.Errorf("%q is refused with no gap", src)
			}
			// and what the file itself turns on stays on
			on := strings.Replace(src, ` say "x"`, ` { use feature "say"; say "x"; }`, 1)
			if f, ref, _ := loaded(t, on, dir); f == nil {
				t.Errorf("%q is refused (%+v)", on, ref)
			}
		}
	})
}
