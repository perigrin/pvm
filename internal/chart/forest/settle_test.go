// ABOUTME: resolve under the loader's scope settles each maybe feature, qualified name and sub's name to one reading.
// ABOUTME: Modules are written per test; each verdict and reading beside it is the one perl gives, its version named.

package forest_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/load"
)

// settleModules are the modules the tests below load: Try's and NoTry's import turn feature try on and off, St's
// state on and Isa's isa on; Quiet's sets nothing; Comp's passes a computed list, which the loader cannot tag;
// M defines sub Foo::Bar; T3 defines main::foo and T4 Bar::foo; h.pl defines helper in the package requiring it,
// o.pl defines Other::helper, m.pl main::mhelper under an explicit package main, and NoPkg.pm nopkgx in the package
// using it.
var settleModules = map[string]string{
	"Try.pm":   "package Try;\nsub import { require feature; feature->import(\"try\") }\n1;\n",
	"NoTry.pm": "package NoTry;\nsub import { require feature; feature->unimport(\"try\") }\n1;\n",
	"Quiet.pm": "package Quiet;\nsub import {}\n1;\n",
	"Comp.pm":  "package Comp;\nsub import { my @f = (\"try\", \"state\"); require feature; feature->import(@f) }\n1;\n",
	"St.pm":    "package St;\nsub import { require feature; feature->import(\"state\") }\n1;\n",
	"Isa.pm":   "package Isa;\nsub import { require feature; feature->import(\"isa\") }\n1;\n",
	"M.pm":     "package M;\nsub Foo::Bar { \"Foo\" }\n1;\n",
	"T3.pm":    "package T3;\npackage main;\nsub foo {}\n1;\n",
	"T4.pm":    "package T4;\npackage Bar;\nsub foo {}\n1;\n",
	"Ex.pm":    "package Ex;\nuse Exporter 'import';\nour @EXPORT = qw(foo);\nsub foo {}\n1;\n",
	"h.pl":     "sub helper {}\n1;\n",
	"o.pl":     "package Other;\nsub helper {}\n1;\n",
	"m.pl":     "package main;\nsub mhelper {}\n1;\n",
	"NoPkg.pm": "sub nopkgx {}\n1;\n",
}

// settleDir is a directory holding settleModules.
func settleDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, src := range settleModules {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// loaded parses src under the loader's scope over it, the modules in dir, as the ratchet's chartScope gives it; a
// relative require resolves against dir, as perl's does from its working directory.
func loaded(t *testing.T, src, dir string) (*forest.Forest, forest.Refusal, *load.Result) {
	t.Helper()
	res := load.LoadINC([]byte(src), load.INC{Include: []string{dir}, Cwd: dir})
	f, ref := forest.Parse(committed(t), []byte(src), res.Scope())
	return f, ref, res
}

// settledVerdicts holds each row, parsed under the loader's scope, to its perl 5.42.0 `perl -I. -c` verdict.
func settledVerdicts(t *testing.T, dir string, rows map[string]bool) {
	t.Helper()
	for src, accepted := range rows {
		if f, ref, res := loaded(t, src, dir); (f != nil) != accepted {
			t.Errorf("%q: accepted %v (%+v) under hints %+v, unread %+v; perl 5.42.0 -c accepts %v", src, f != nil, ref,
				res.Hints, res.Unread, accepted)
		}
	}
}

// tokenReadings are the readings f's derivations give the token at byte at, as sets of terminal names, each set
// sorted and the sets in order; at most 64 derivations are read.
func tokenReadings(t *testing.T, tab *grammar.Tables, f *forest.Forest, at int) []string {
	t.Helper()
	tok := slices.IndexFunc(f.Spans, func(s forest.Span) bool { return int(s.Start) == at })
	if tok < 0 {
		t.Fatalf("no token starts at byte %d", at)
	}
	trees, _ := f.Derivations(f.Root, 64)
	var out []string
	for _, tr := range trees {
		var names []string
		var walk func(n *forest.Tree)
		walk = func(n *forest.Tree) {
			if n.Kids == nil && n.Rule == -1 && n.From == tok && n.To == tok+1 {
				names = append(names, tab.Symbols[n.Sym].Name)
			}
			for _, k := range n.Kids {
				walk(k)
			}
		}
		walk(tr)
		slices.Sort(names)
		if s := strings.Join(names, " "); !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	slices.Sort(out)
	return out
}

// wantReadings holds the token of src at its first occurrence of word (after skip bytes) to want, the readings its
// derivations give it under the loader's scope over dir.
func wantReadings(t *testing.T, dir, src, word string, skip int, want ...string) {
	t.Helper()
	f, ref, _ := loaded(t, src, dir)
	if f == nil {
		t.Errorf("%q is refused (%+v)", src, ref)
		return
	}
	at := skip + strings.Index(src[skip:], word)
	if got := tokenReadings(t, committed(t), f, at); !slices.Equal(got, want) {
		t.Errorf("%q: %q at byte %d reads %q, want %q", src, word, at, got, want)
	}
}

// TestResolveSettlesMaybeFromTags: a use of a module that is no quiet pragma leaves every feature maybe, and the
// module's tags settle each on or off from the end of the use; one no tag names keeps its value. On 5.42.0, with the
// modules above on -I: `use Try; try {...} catch ($e) {...}` compiles and `use Quiet;` before it does not; `use
// v5.40; use NoTry;` before it does not and `use v5.40; use Quiet;` does; `use Isa; my $x; $x isa Foo;` compiles and
// `use Quiet;` before it does not; and -MO=Deparse prints `use St; state $x;` back as `state $x;` and `use Quiet;
// state $x;` as `$x->state;`.
func TestResolveSettlesMaybeFromTags(t *testing.T) {
	dir := settleDir(t)
	settledVerdicts(t, dir, map[string]bool{
		"use Try; try { 1 } catch ($e) { 2 }":              true,
		"use Quiet; try { 1 } catch ($e) { 2 }":            false,
		"use v5.40; use NoTry; try { 1 } catch ($e) { 2 }": false,
		"use v5.40; use Quiet; try { 1 } catch ($e) { 2 }": true,
		"use Isa; my $x; $x isa Foo;":                      true,
		"use Quiet; my $x; $x isa Foo;":                    false,
	})
	// the lexer gives isa both readings while its feature is maybe; settled, it keeps one side's
	wantReadings(t, dir, "use Isa; my $x; $x isa Foo;", "isa", 4, "NCRELOP")
	wantReadings(t, dir, "use St; state $x;", "state", 0, "KW_MY")
	wantReadings(t, dir, "use Quiet; state $x;", "state", 0, "METHCALL0")
}

// TestResolveTagSettlesOnlyOverHintSpan: a hint lasts to the end of the block enclosing its use, so a tag from a use
// inside a block settles nothing after its }. On 5.42.0, `{ use Try; } try {...} catch ($e) {...}` is a syntax error
// and `{ use Try; try {...} catch ($e) {...} }` compiles.
func TestResolveTagSettlesOnlyOverHintSpan(t *testing.T) {
	settledVerdicts(t, settleDir(t), map[string]bool{
		"{ use Try; } try { 1 } catch ($e) { 2 }":            false,
		"{ use Try; try { 1 } catch ($e) { 2 } }":            true,
		"use Try; { use Quiet; } try { 1 } catch ($e) { 2 }": true,
	})
}

// TestResolvePackageExportSettlesPastBlock: an export is a glob in the importing package, which no block ends. On
// 5.42.0, `{ use Ex; } foo 1, 2;` compiles, and `{ use Ex; } package Q; foo 1, 2;` does not.
func TestResolvePackageExportSettlesPastBlock(t *testing.T) {
	settledVerdicts(t, settleDir(t), map[string]bool{
		"{ use Ex; } foo 1, 2;":            true,
		"{ use Ex; } package Q; foo 1, 2;": false,
	})
}

// TestResolveUndetectedFactAbsent: what the loader cannot detect is taken as absent, its gap at the use: Comp's
// import passes feature->import a computed list, so after `use Comp` try and state keep the values they had. perl
// 5.42.0 compiles the first row; the chart refuses it, as the forest is built as if Comp brings nothing.
func TestResolveUndetectedFactAbsent(t *testing.T) {
	dir := settleDir(t)
	if _, _, res := loaded(t, "use Comp;", dir); len(res.Unread) == 0 {
		t.Fatalf("use Comp; leaves no gap, so its hints were read: %+v", res.Hints)
	}
	settledVerdicts(t, dir, map[string]bool{
		"use Comp; try { 1 } catch ($e) { 2 }":            false,
		"use v5.40; use Comp; try { 1 } catch ($e) { 2 }": true,
	})
}

// TestResolveGapFactKeepsOneReading: a site resting on a fact the loader could not detect keeps one reading, never
// both: after `use Comp`, `state $x;` reads as a method call only (perl 5.42.0's reading has it a declaration),
// where without the loader's scope it keeps the declaration's reading too.
func TestResolveGapFactKeepsOneReading(t *testing.T) {
	dir := settleDir(t)
	const src = "use Comp; state $x;"
	wantReadings(t, dir, src, "state", 0, "METHCALL0")
	if f, _ := forest.Parse(committed(t), []byte(src), forest.Scope{}); f == nil {
		t.Fatalf("%q is refused with no scope", src)
	} else if got := tokenReadings(t, committed(t), f, 10); len(got) < 2 {
		t.Errorf("%q with no scope reads state as %q, one reading, so the row above pins nothing", src, got)
	}
}

// TestResolveSameFactSameAnswerEverySite: two sites resting on one fact settle alike, once: after `use St` both
// states read as declarations, after `use Comp` both as method calls.
func TestResolveSameFactSameAnswerEverySite(t *testing.T) {
	dir := settleDir(t)
	for mod, want := range map[string]string{"St": "KW_MY", "Comp": "METHCALL0"} {
		src := "use " + mod + "; state $x; state $y;"
		wantReadings(t, dir, src, "state", 0, want)
		wantReadings(t, dir, src, "state", strings.Index(src, "state")+1, want)
	}
}

// TestResolveQualifiedNameSubness: a qualified name is a call once a loaded module defines a sub of that name before
// it, and a class's name before. On 5.42.0, with M defining sub Foo::Bar, `perl -I. -MO=Deparse -e 'use M;
// Foo::Bar->new'` prints `Foo::Bar()->new;`, and without the use `'Foo::Bar'->new;`.
func TestResolveQualifiedNameSubness(t *testing.T) {
	dir := settleDir(t)
	wantReadings(t, dir, "use M; Foo::Bar->new;", "Foo::Bar", 0, "NOAMP")
	wantReadings(t, dir, "Foo::Bar->new;", "Foo::Bar", 0, "BAREWORD")
	wantReadings(t, dir, "Foo::Bar->new; use M;", "Foo::Bar", 0, "BAREWORD")
	// a sub perl defines at start-up is recorded: on 5.42.0, `my $x = utf8::encode;` deparses to `utf8::encode()` and
	// `my $x = utf8::nosuch;` to `'utf8::nosuch'`
	wantReadings(t, dir, "my $x = utf8::encode;", "utf8::encode", 0, "NOAMP")
	wantReadings(t, dir, "my $x = utf8::nosuch;", "utf8::nosuch", 0, "BAREWORD")
}

// TestResolveQualifiedNameDefinedLaterInFile: a sub the file defines after the site does not count. On 5.42.0,
// `perl -MO=Deparse -e 'Foo::Bar->new; sub Foo::Bar {}'` prints `'Foo::Bar'->new;`.
func TestResolveQualifiedNameDefinedLaterInFile(t *testing.T) {
	wantReadings(t, settleDir(t), "Foo::Bar->new; sub Foo::Bar {}", "Foo::Bar", 0, "BAREWORD")
}

// TestResolveSubnameSettled: `subname ::= BAREWORD | PRIVATEREF` keeps one: PRIVATEREF after my sub, or where a my
// sub or a lexical export of the name is in scope, else BAREWORD. perl 5.45.0's -Dp (the pinned debugging perl)
// shifts BAREWORD for `sub foo {1}` and `our sub foo; sub foo {1}`'s second name, and PRIVATEREF for `my sub foo; sub
// foo {1}`'s second name and for `use builtin "trim"; sub trim {1}`; 5.42.0 compiles each.
func TestResolveSubnameSettled(t *testing.T) {
	dir := settleDir(t)
	for src, want := range map[string]string{
		"sub foo {1}":                                   "BAREWORD",
		"our sub foo; sub foo {1}":                      "BAREWORD",
		"my sub foo; sub foo {1}":                       "PRIVATEREF",
		"use builtin 'trim'; sub trim {1}":              "PRIVATEREF",
		"{ my sub foo; } sub foo {1}":                   "BAREWORD",
		"package P; my sub foo; package Q; sub foo {1}": "PRIVATEREF",
	} {
		i := strings.LastIndex(src, "sub ") + len("sub ")
		wantReadings(t, dir, src, src[i:i+strings.IndexAny(src[i:], " ;")], i, want)
	}
}

// TestResolveEarlierFileSamePackage: a sub a file compiled earlier defines in the package in force counts as before
// the site. On 5.42.0, with h.pl defining helper, `BEGIN { require "./h.pl" } helper 1, 2;` compiles.
func TestResolveEarlierFileSamePackage(t *testing.T) {
	dir := settleDir(t)
	settledVerdicts(t, dir, map[string]bool{
		`BEGIN { require "./h.pl" } helper 1, 2;`:                   true,
		`package Foo; BEGIN { require "./h.pl" } Foo::helper 1, 2;`: true,
		`helper 1, 2; BEGIN { require "./h.pl" }`:                   false,
	})
}

// TestResolveEarlierFileOtherPackageDoesNotCount: a sub a file compiled earlier defines in another package is not
// the site's. On 5.42.0, with o.pl defining Other::helper, `BEGIN { require "./o.pl" } helper 1, 2;` is a syntax
// error, and `Other::helper 1, 2;` after it compiles.
// An explicit `package main` is main's: with m.pl holding one, `package Foo; BEGIN { require "./m.pl" } mhelper 1, 2;`
// is a syntax error and `... main::mhelper 1, 2;` compiles. A used module's sub under no package statement is the
// using package's: `package Foo; use NoPkg; nopkgx 1, 2;` compiles and `package Foo; use NoPkg; package main; nopkgx
// 1, 2;` does not.
func TestResolveEarlierFileOtherPackageDoesNotCount(t *testing.T) {
	settledVerdicts(t, settleDir(t), map[string]bool{
		`BEGIN { require "./o.pl" } helper 1, 2;`:                     false,
		`BEGIN { require "./o.pl" } Other::helper 1, 2;`:              true,
		`package Foo; BEGIN { require "./m.pl" } mhelper 1, 2;`:       false,
		`package Foo; BEGIN { require "./m.pl" } main::mhelper 1, 2;`: true,
		`package Foo; use NoPkg; nopkgx 1, 2;`:                        true,
		`package Foo; use NoPkg; package main; nopkgx 1, 2;`:          false,
	})
}

// TestResolveDefinedInOtherPackageUnqualified: a sub a loaded module defines in package P is a sub in P, whichever
// package the use ran in. On 5.42.0, `package Foo; use T3; package main; foo 1, 2;` compiles with T3 defining
// main::foo, and is a syntax error with T4 defining Bar::foo instead.
func TestResolveDefinedInOtherPackageUnqualified(t *testing.T) {
	settledVerdicts(t, settleDir(t), map[string]bool{
		"package Foo; use T3; package main; foo 1, 2;": true,
		"package Foo; use T4; package main; foo 1, 2;": false,
		"package Foo; use T4; package Bar; foo 1, 2;":  true,
	})
}

// TestResolveOpenPackageUnrecordedNameIsGap: a qualified name nothing records, read from an open package, is a loader
// gap: once a module is loaded from its .tpm, at the statement that loaded it, whether the chart then accepts the file
// or refuses it. On 5.42.0 -c accepts `use Scalar::Util (); List::Util::max 1, 2;`, as Scalar::Util loads List::Util,
// and refuses `List::Util::max 1, 2;` alone (syntax error near "List::Util::max 1"). A recorded name gives none:
// List::Util's own max after `use List::Util ()`, and `utf8::encode 1, 2;`, which 5.42.0 -c accepts as a call of the
// sub perl defines at start-up; and neither does a name in a package no load opened.
func TestResolveOpenPackageUnrecordedNameIsGap(t *testing.T) {
	dir := settleDir(t)
	const use = "use Scalar::Util ();"
	for src, want := range map[string][]forest.Gap{
		use + " List::Util::max 1, 2;":             {{Pos: len(use), Name: "List::Util::max"}},
		"utf8::encode 1, 2;":                       nil,
		"use List::Util (); List::Util::max 1, 2;": nil,
		"my $x = Foo::bar;":                        nil,
	} {
		f, ref, _ := loaded(t, src, dir)
		gaps := ref.Gaps
		if f != nil {
			gaps = f.Gaps
		}
		if !slices.Equal(gaps, want) {
			t.Errorf("%q: gaps %+v (forest %v, refusal %+v), want %+v", src, gaps, f != nil, ref, want)
		}
	}
	wantReadings(t, dir, "utf8::encode 1, 2;", "utf8::encode", 0, "NOAMP") // a call of the start-up sub
}

// TestLoaderGapSurvivesRefusal: a read-side gap reaches the loader's Unread whether the chart accepts the file or
// refuses it (perigrin: "Refusal.Gaps + loader channel (Recommended)"). Perl 5.42.0 -c accepts both rows: Scalar::Util
// loads List::Util, and Carp loads warnings, neither of which the loader records. The chart refuses each, with the
// reason and the gap at the end of the use's statement.
func TestLoaderGapSurvivesRefusal(t *testing.T) {
	dir := settleDir(t)
	for src, name := range map[string]string{
		"use Scalar::Util (); List::Util::max 1, 2;": "List::Util::max",
		`use Carp; warnings::warnif "a", "b";`:       "warnings::warnif",
	} {
		res := load.LoadINC([]byte(src), load.INC{Include: []string{dir}, Cwd: dir})
		f, ref := res.Parse(committed(t), []byte(src))
		if f != nil || ref.Reason == "" {
			t.Errorf("%q: accepted %v, refusal %+v; want a refusal", src, f != nil, ref)
		}
		at := strings.Index(src, ";") + 1
		if want := []forest.Gap{{Pos: at, Name: name}}; !slices.Equal(ref.Gaps, want) {
			t.Errorf("%q: refusal gaps %+v, want %+v", src, ref.Gaps, want)
		}
		i := slices.IndexFunc(res.Unread, func(u load.Unread) bool { return u.Name == name && u.Pos == at })
		if i < 0 || res.Unread[i].Reason == "" {
			t.Errorf("%q: unread %+v, want %s at byte %d with a reason", src, res.Unread, name, at)
		}
	}
}

// TestResolveQuietPragmaSubsRecorded: a quiet pragma's use defines the subs perl defines when it loads the pragma,
// which the loader does not read (perigrin: "Record them, follow perl (Recommended)"); perl.git's re/overload.t line
// 65 is the first row's call. On 5.42.0 `perl -c` accepts `use overload; BEGIN { overload::constant qr => sub {...} }`
// and `use warnings; my $x = warnings::enabled "void";`, and refuses each without its use. constant, experimental and
// subs, which the loader models without reading, load warnings too: `use constant X => 1; warnings::warnif "a", "b";`
// and `use experimental "signatures"; warnings::warnif "a", "b";` compile; so do `use if 1, strict => (); if::work 1,
// 2;` and `use if 0, X => (); strict::bits 1, 2;`, as if.pm defines if::work and loads strict. strict:: holds no sub at start-up:
// `strict::bits 1, 2;` is a syntax error, and compiles after `use strict; no strict "vars";`.
func TestResolveQuietPragmaSubsRecorded(t *testing.T) {
	settledVerdicts(t, settleDir(t), map[string]bool{
		`use constant X => 1; warnings::warnif "a", "b";`:           true,
		`use experimental "signatures"; warnings::warnif "a", "b";`: true,
		`strict::bits 1, 2;`:                                             false,
		`use if 1, strict => (); if::work 1, 2;`:                         true,
		`use if 0, X => (); strict::bits 1, 2;`:                          true,
		`use strict; no strict "vars"; strict::bits 1, 2;`:               true,
		"use overload; BEGIN { overload::constant qr => sub { $_[1] } }": true,
		"BEGIN { overload::constant qr => sub { $_[1] } }":               false,
		`use warnings; my $x = warnings::enabled "void";`:                true,
		`my $x = warnings::enabled "void";`:                              false,
	})
}

// TestResolveSettledOffSayKeepsKeywordKnownLimit pins a known limit so it is noticed when it ends: a say that the
// loader's scope settles off keeps its keyword reading, where perl 5.42.0 reads a plain word (`use Quiet; say 1;` is
// a syntax error there, "Number found where operator expected"). internal/lexer marks the scalar after say as its
// filehandle, and a maybe say's two readings share that one mark, so dropping the keyword would leave a plain word
// whose successor reads as a handle's, and refuse `use Test::More; say $fh 'x';`, which perl reads as `$fh->say('x')`.
func TestResolveSettledOffSayKeepsKeywordKnownLimit(t *testing.T) {
	settledVerdicts(t, settleDir(t), map[string]bool{
		"use Quiet; say 1;":               true,
		"use Quiet; my $fh; say $fh 'x';": true,
		"use v5.10; use Quiet; say 1;":    true,
	})
}
