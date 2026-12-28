// ABOUTME: The hint tags' tests: each hint call a module's import makes on the compiling scope, as perl 5.42.0 has it.
// ABOUTME: Direct, unimport, import::into, flags, transitive, BEGIN, lexical exports, readings, gaps, cycles and .tpm tags.

package load

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
)

// hintText is one hint as `Module: [no ]pragma args [flag] @pos`.
func hintText(h Hint) string {
	s := h.Module + ": "
	if !h.On {
		s += "no "
	}
	s += strings.TrimSpace(h.Pragma + " " + strings.Join(h.Args, " "))
	return s + " @" + fmt.Sprint(h.Pos)
}

// wantHints fails unless res's hints are want, in order.
func wantHints(t *testing.T, res *Result, want ...string) {
	t.Helper()
	var got []string
	for _, h := range res.Hints {
		got = append(got, hintText(h))
	}
	if !slices.Equal(got, want) {
		t.Errorf("hints %q, want %q; unread %+v, refused %+v", got, want, res.Unread, res.Refused)
	}
}

// wantGap fails unless res has an unread record for module whose reason holds want.
func wantGap(t *testing.T, res *Result, module, want string) {
	t.Helper()
	if !slices.ContainsFunc(unread(res, module), func(u Unread) bool { return strings.Contains(u.Reason, want) }) {
		t.Errorf("unread %+v, want a gap at %s saying %q", res.Unread, module, want)
	}
}

// noGaps fails if res has an unread record other than a module with its own import being dynamic, which says its
// import may define subs no list shows.
func noGaps(t *testing.T, res *Result) {
	t.Helper()
	for _, u := range res.Unread {
		if !strings.Contains(u.Reason, "may define subs in its caller") {
			t.Errorf("unread %+v, want no gap", u)
		}
	}
}

// TestLoaderTagsFeatureImport: `feature->import('signatures')` in a module's import is tagged as turning signatures on
// in the caller's scope, from the end of the use. On 5.42.0, with Sig.pm below, `use Sig; sub f ($x) { $x }` compiles.
func TestLoaderTagsFeatureImport(t *testing.T) {
	dir := modules(t, map[string]string{"Sig.pm": "package Sig;\nrequire feature;\nsub import { feature->import('signatures') }\n1;\n"})
	src := "use Sig;\nsub f ($x) { $x }\n"
	res := Load([]byte(src), dir)
	wantHints(t, res, "Sig: feature signatures @8")
	if len(res.Hints) > 0 && (res.Hints[0].Package != "main" || res.Hints[0].Flag != "") {
		t.Errorf("hint %+v, want in main with no flag", res.Hints[0])
	}
	noGaps(t, res)
}

// TestLoaderTagsUnimport: `->unimport` of a feature, strict or warnings is tagged as turning it off. On 5.42.0, `use
// strict; use Off; BEGIN { print $^H & 0x2 ? "refs" : "norefs" }` prints norefs with Off.pm below.
func TestLoaderTagsUnimport(t *testing.T) {
	dir := modules(t, map[string]string{"Off.pm": "package Off;\nuse strict;\nuse warnings;\nrequire feature;\n" +
		"sub import { feature->unimport('indirect'); strict->unimport('refs'); warnings->unimport }\n1;\n"})
	res := Load([]byte("use Off;\n"), dir)
	wantHints(t, res, "Off: no feature indirect @8", "Off: no strict refs @8", "Off: no warnings @8")
}

// TestLoaderTagsImportInto: hint calls through Import::Into's `->import::into($target, ...)` are tagged, the target
// dropped: for a pragma the hints go to the scope compiling. Import::Into is not installed here; on 5.42.0, Into.pm
// below, with its own `sub import::into` and `sub unimport::out_of` calling `$class->import(@args)` and
// `->unimport(@args)` as Import::Into does, turns say on and strict vars off after `use strict; use Into;`.
func TestLoaderTagsImportInto(t *testing.T) {
	dir := modules(t, map[string]string{"Into.pm": "package Into;\nrequire feature;\nrequire strict;\n" +
		"sub import { my $target = caller; feature->import::into($target, 'say'); strict->unimport::out_of(1, 'vars') }\n" +
		"sub import::into { my ($c, $t, @a) = @_; $c->import(@a) }\nsub unimport::out_of { my ($c, $t, @a) = @_; $c->unimport(@a) }\n1;\n"})
	res := Load([]byte("use Into;\n"), dir)
	wantHints(t, res, "Into: feature say @9", "Into: no strict vars @9")
}

// mojoBase is Mojo::Base's shape: each flag in the use list selects the hint calls under its test. On 5.42.0,
// `use Mojo::Base -signatures; sub f ($x) {}` compiles with this file, and `use Mojo::Base -strict; sub f ($x) {}`
// warns "Illegal character in prototype for main::f : $x", signatures being off.
const mojoBase = `package Mojo::Base;
use strict;
use warnings;
require feature;
sub import {
  my ($class, @flags) = @_;
  for my $flag (@flags) {
    if ($flag eq '-strict') { strict->import; warnings->import }
    elsif ($flag eq '-signatures') { feature->import('signatures') }
    elsif ('-async' eq $flag) { feature->import('try') }
  }
}
1;
`

// TestLoaderTagsFlagArgument: `use Mojo::Base -signatures` is tagged by which flag selects which call: the calls under
// `$flag eq '-signatures'` apply, those under another flag do not.
func TestLoaderTagsFlagArgument(t *testing.T) {
	dir := modules(t, map[string]string{"Mojo/Base.pm": mojoBase})
	res := Load([]byte("use Mojo::Base -signatures;\n"), dir)
	wantHints(t, res, "Mojo::Base: feature signatures @27")
	if len(res.Hints) > 0 && res.Hints[0].Flag != "-signatures" {
		t.Errorf("flag %q, want -signatures", res.Hints[0].Flag)
	}
	res = Load([]byte("use Mojo::Base qw(-strict -async);\n"), dir)
	wantHints(t, res, "Mojo::Base: strict @34", "Mojo::Base: warnings @34", "Mojo::Base: feature try @34")
	res = Load([]byte("use Mojo::Base;\n"), dir)
	wantHints(t, res)
}

// TestLoaderTagsTransitiveImport: a hint set by another module's import called from this one's is tagged, the list it
// passes selecting that module's flags. On 5.42.0, `use Outer; sub f ($x) {} say 1` compiles with the files below.
// Mojo is mojoBase under an unqualified name: a qualified one is a gap (TestLoaderHintInSomeReadingsIsGap).
func TestLoaderTagsTransitiveImport(t *testing.T) {
	dir := modules(t, map[string]string{
		"Mojo.pm":  strings.Replace(mojoBase, "package Mojo::Base", "package Mojo", 1),
		"Inner.pm": "package Inner;\nrequire feature;\nsub import { feature->import('say') }\n1;\n",
		"Outer.pm": "package Outer;\nuse Inner ();\nuse Mojo ();\nsub import { Inner->import; Mojo->import('-signatures') }\n1;\n",
	})
	res := Load([]byte("use Outer;\n"), dir)
	wantHints(t, res, "Outer: feature say @10", "Outer: feature signatures @10")
}

// TestLoaderTagsBeginImport: `BEGIN { X->import }` applies X's tags at the block's end, and a BEGIN block's own
// `feature->import` is a hint there too. Hints set inside a BEGIN block of a module stay in the module's own scope,
// while its top level's run-time hint calls reach the scope that first loads it. On 5.42.0: `BEGIN { require Sig }
// BEGIN { Sig->import } sub f ($x) {}` compiles; `use Bb; say 1` with Bb.pm's `BEGIN { feature->import("say") }` is
// "String found where operator expected"; `use Bt; say 1` with Bt.pm's top-level `feature->import("say")` prints 1.
func TestLoaderTagsBeginImport(t *testing.T) {
	dir := modules(t, map[string]string{
		"Sig.pm": "package Sig;\nrequire feature;\nsub import { feature->import('signatures') }\n1;\n",
		"Bb.pm":  "package Bb;\nBEGIN { require feature; feature->import('say') }\nsub import {}\nsay 'in Bb';\n1;\n",
		"Bt.pm":  "package Bt;\nrequire feature;\nfeature->import('say');\nsub import {}\n1;\n",
	})
	src := "BEGIN { require Sig }\nBEGIN { Sig->import }\nBEGIN { require feature; feature->import('state') }\n"
	res := Load([]byte(src), dir)
	wantHints(t, res, "Sig: feature signatures @43", "feature: feature state @95")
	res = Load([]byte("use Bb;\n"), dir)
	wantHints(t, res)
	res = Load([]byte("use Bt;\nuse Bt;\n"), dir)
	wantHints(t, res, "Bt: feature say @7")
}

// TestLoaderTagsExportLexically: `builtin::export_lexically` is tagged as a lexical export, with the prototype of the
// sub it names. On 5.42.0, with Lex.pm below, `use Lex; print foo 1, 2` prints 72 (foo's ($) takes one argument), and
// `{ use Lex; } foo(1)` dies "Undefined subroutine &main::foo".
func TestLoaderTagsExportLexically(t *testing.T) {
	dir := modules(t, map[string]string{"Lex.pm": "package Lex;\nuse builtin;\n" +
		"sub import { builtin::export_lexically(foo => \\&foo, '$x' => \\my $v, bar => sub { 1 }) }\nsub foo ($) { 7 }\n1;\n"})
	res := Load([]byte("use Lex;\n"), dir)
	foo := only(t, res, "foo")
	if !foo.Lexical || !foo.PrototypeKnown || foo.Prototype != "($)" || foo.Module != "Lex" || foo.Pos != 8 {
		t.Errorf("foo %+v, want a lexical export with prototype ($) at the use's end", foo)
	}
	if bar := only(t, res, "bar"); !bar.Lexical || bar.PrototypeKnown {
		t.Errorf("bar %+v, want a lexical export whose prototype is unknown", bar)
	}
	if len(decls(res, "$x")) != 0 {
		t.Errorf("a lexical variable declared %+v, want nothing", res.Decls)
	}
	wantGap(t, res, "Lex", "exports bar lexically")
}

// TestLoaderHintInSomeReadingsIsGap: `Inner::Mod->import` reads as Inner::Mod's import called and as the import of
// whatever a sub Inner::Mod returns. It is the class where the file loads Inner::Mod and declares no such sub before it,
// with a gap where what precedes it is not all read; elsewhere the call is taken as absent, its gap at the use.
// feature's call reads one way and is. say is what perl 5.42.0 has on after `use Amb`, where Un.pm declares no sub.
func TestLoaderHintInSomeReadingsIsGap(t *testing.T) {
	const unsure = "calls Inner::Mod->import at a statement that reads more than one way"
	const returned = "calls the import of whatever the sub Inner::Mod returns"
	const imports = "sub import {\n  feature->unimport('indirect');\n  Inner::Mod->import;\n}\n"
	for _, c := range []struct {
		name, body string
		perl, read bool // whether say is on for perl, and for the loader
		gap        string
	}{
		{"loaded, no sub", "use Inner::Mod ();\n" + imports, true, true, ""},
		{"loaded after", imports + "use Inner::Mod ();\n", true, true, ""},
		{"a sub before", "use Inner::Mod ();\nsub Inner::Mod { 'x' }\n" + imports, false, false, returned},
		{"a forward declaration before", "use Inner::Mod ();\nsub Inner::Mod;\n" + imports, false, false, returned},
		{"a sub after", "use Inner::Mod ();\n" + imports + "sub Inner::Mod { 'x' }\n", true, true, ""},
		{"the class written Inner::Mod::", "use Inner::Mod ();\nsub Inner::Mod { 'x' }\n" + strings.Replace(imports, "Mod->", "Mod::->", 1), true, true, ""},
		{"an unread load before", "use Un ();\nuse Inner::Mod ();\n" + imports, true, true, "reads Inner::Mod as the class, and what is not read before it may declare a sub of that name: Un"},
		{"an unread load after", "use Inner::Mod ();\n" + imports + "use Un ();\n", true, true, ""},
		{"a hint alone unread before", "use Inner::Mod ();\nuse feature $] > 5 ? 'fc' : 'fc';\n" + imports, true, true, ""},
		{"not loaded here", "BEGIN { eval { require Inner::Mod } }\n" + imports, true, false, unsure},
	} {
		dir := modules(t, map[string]string{
			"Inner/Mod.pm": "package Inner::Mod;\nrequire feature;\nsub import { feature->import('say') }\n1;\n",
			"Un.pm":        "package Un;\nBEGIN { *{'Inner::Mod'} = sub { 'x' } if $ENV{SUBMOD} }\n1;\n",
			"Amb.pm":       "package Amb;\nrequire feature;\n" + c.body + "1;\n",
		})
		res := Load([]byte("use Amb;\n"), dir)
		want := []string{"Amb: no feature indirect @8"}
		if c.read {
			want = append(want, "Amb: feature say @8")
		}
		t.Run(c.name, func(t *testing.T) {
			wantHints(t, res, want...)
			// what Amb.pm defines is another gap
			gaps := slices.DeleteFunc(hintGaps(res), func(g string) bool { return strings.HasPrefix(g, "Amb may define a sub") })
			if (c.gap == "") != (len(gaps) == 0) || !strings.Contains(strings.Join(gaps, "\n"), c.gap) {
				t.Errorf("gaps %q, want %q", gaps, c.gap)
			}
			if c.perl != c.read && c.gap == "" {
				t.Errorf("say is %v for perl, and read as %v with no gap", c.perl, c.read)
			}
		})
	}
}

// TestLoaderComputedFeatureListIsGap: `use feature @f` and `no feature @f` turn on and off what the loader does not
// read, so each is a gap at the use; a quoted list, an empty one and a version are read whole and are none. On 5.42.0,
// `my @f; BEGIN { @f = ("say") } use feature @f; say 1` prints 1.
func TestLoaderComputedFeatureListIsGap(t *testing.T) {
	for src, gap := range map[string]bool{
		"use feature @f;":           true,
		"no feature @f;":            true,
		"use feature 'say', $x;":    true,
		"use feature 'say';":        false,
		"use feature qw(say isa);":  false,
		"use feature ('say');":      false,
		"no feature;":               false,
		"no feature ();":            false,
		"use feature 'say', 'isa';": false,
	} {
		res := Load([]byte(src))
		if !gap {
			noGaps(t, res)
			continue
		}
		wantGap(t, res, "feature", "feature's list is computed")
		if len(res.Unread) > 0 && res.Unread[0].Pos != len(src) {
			t.Errorf("%q: gap %+v, want it at the statement's end", src, res.Unread[0])
		}
	}
}

// TestLoaderTagsWarningBits: warnings tags carry the categories as the call names them, FATAL included, which are what
// perl keeps in ${^WARNING_BITS}. On 5.42.0, with W.pm below, `use warnings; use W; my $x; $x;` dies at "Useless use
// of private variable in void context", and `use warnings; use W; $y = 1;` warns nothing.
func TestLoaderTagsWarningBits(t *testing.T) {
	dir := modules(t, map[string]string{"W.pm": "package W;\nuse warnings;\n" +
		"sub import { warnings->import(FATAL => 'void'); warnings->unimport(qw(once)) }\n1;\n"})
	res := Load([]byte("use W;\n"), dir)
	wantHints(t, res, "W: warnings FATAL void @6", "W: no warnings once @6")
}

// TestLoaderEmptyImportListNoHints: `use M ()` calls no import, so M's hint calls are not applied. On 5.42.0, with
// Say.pm below, `use Say (); say 1` and `use Say qw(); say 1` are "Number found where operator expected", and `use
// Say; say 1` prints 1.
func TestLoaderEmptyImportListNoHints(t *testing.T) {
	dir := modules(t, map[string]string{"Say.pm": "package Say;\nrequire feature;\nsub import { feature->import('say') }\n1;\n"})
	for _, src := range []string{"use Say ();\n", "use Say qw();\n"} {
		res := Load([]byte(src), dir)
		wantHints(t, res)
	}
	wantHints(t, Load([]byte("use Say;\n"), dir), "Say: feature say @8")
}

// TestLoaderRuntimeRequireNoHints: a run-time `require M` brings no hints into the requiring scope, nor a run-time
// `M->import`. On 5.42.0, with Say.pm below, `require Say; Say->import; say 1` is "Number found where operator
// expected", and `BEGIN { require Say } BEGIN { Say->import } say 1` prints 1.
func TestLoaderRuntimeRequireNoHints(t *testing.T) {
	dir := modules(t, map[string]string{"Say.pm": "package Say;\nrequire feature;\nsub import { feature->import('say') }\n1;\n"})
	res := Load([]byte("require Say;\nSay->import;\n"), dir)
	wantHints(t, res)
	wantHints(t, Load([]byte("BEGIN { require Say }\nBEGIN { Say->import }\n"), dir), "Say: feature say @43")
}

// TestLoaderHintOutsideImportNotTagged: a hint call in a sub that import never calls is not tagged, and one in a sub
// it calls is. On 5.42.0, with G.pm below, `use G; say 1` compiles and `use G; state $x` does not.
func TestLoaderHintOutsideImportNotTagged(t *testing.T) {
	dir := modules(t, map[string]string{"G.pm": "package G;\nrequire feature;\nsub import { helper() }\n" +
		"sub helper { feature->import('say') }\nsub other { feature->import('state') }\n1;\n"})
	res := Load([]byte("use G;\n"), dir)
	wantHints(t, res, "G: feature say @6")
	noGaps(t, res)
}

// TestLoaderConditionalHintIsGap: a hint call guarded by a condition the loader cannot decide statically is a loader
// gap at the use and taken as absent, not tagged on, whichever way perl would run it. On 5.42.0 with NOPE unset, `use
// H; say 1` is "Number found where operator expected", and `use Hb; say 1` and `use Hr; say 1` print 1: only running
// the condition says which. A base's import reached through SUPER:: is a call through the class the import was
// given, a gap the same way.
func TestLoaderConditionalHintIsGap(t *testing.T) {
	dir := modules(t, map[string]string{
		"H.pm":  "package H;\nrequire feature;\nsub import { feature->import('say') if $ENV{NOPE} }\n1;\n",
		"Hb.pm": "package Hb;\nrequire feature;\nsub import { if ($] >= 5.036) { feature->import('say') } }\n1;\n",
		"Hr.pm": "package Hr;\nrequire feature;\nsub import { return if $ENV{NOPE}; feature->import('say') }\n1;\n",
		"Hs.pm": "package Hs;\nuse parent -norequire, 'Say';\nsub import { my $class = shift; $class->SUPER::import(@_) }\n1;\n",
	})
	for _, m := range []string{"H", "Hb", "Hr", "Hs"} {
		res := Load([]byte("use "+m+";\n"), dir)
		wantHints(t, res)
		wantGap(t, res, m, m+": ")
	}
}

// TestLoaderComputedFlagArgumentIsGap: a flag argument computed at BEGIN time is a loader gap, not read as any flag;
// the calls no flag selects still apply. On 5.42.0, `my $f; BEGIN { $f = '-signatures' } use Mojo::Base $f; sub g ($x)
// {}` compiles: only running the BEGIN block says which flag it passes.
func TestLoaderComputedFlagArgumentIsGap(t *testing.T) {
	dir := modules(t, map[string]string{
		"Mojo/Base.pm": mojoBase,
		"Both.pm":      "package Both;\nrequire feature;\nsub import { feature->import('say'); for my $f (@_) { if ($f eq '-s') { feature->import('state') } } }\n1;\n",
	})
	res := Load([]byte("my $f;\nBEGIN { $f = '-signatures' }\nuse Mojo::Base $f;\n"), dir)
	wantHints(t, res)
	wantGap(t, res, "Mojo::Base", "the use list is computed")
	res = Load([]byte("use Both @ARGV;\n"), dir)
	wantHints(t, res, "Both: feature say @15")
	wantGap(t, res, "Both", "tests its list for -s")
}

// TestLoaderTransitiveImportCycleTerminates: modules whose imports call each other are tagged once each and the loader
// terminates, as perl's compile order answers the cycle: Pb's `use Pa` runs while Pa compiles, before Pa's import
// exists, and Pa's import is defined by the time Pb's is called from the file. On 5.42.0, `use Pb; say 1; state $x`
// compiles and `use Pa; state $x` does not. Imports that call each other with nothing to stop them never return in
// perl, a gap.
func TestLoaderTransitiveImportCycleTerminates(t *testing.T) {
	dir := modules(t, map[string]string{
		"Pa.pm": "package Pa;\nrequire feature;\nuse Pb;\nsub import { feature->import('say') }\n1;\n",
		"Pb.pm": "package Pb;\nrequire feature;\nuse Pa;\nsub import { Pa->import; feature->import('state') }\n1;\n",
		"Ca.pm": "package Ca;\nrequire feature;\nuse Cb ();\nsub import { Cb->import; feature->import('say') }\n1;\n",
		"Cb.pm": "package Cb;\nrequire feature;\nuse Ca ();\nsub import { Ca->import; feature->import('state') }\n1;\n",
	})
	wantHints(t, Load([]byte("use Pb;\n"), dir), "Pb: feature say @7", "Pb: feature state @7")
	wantHints(t, Load([]byte("use Pa;\n"), dir), "Pa: feature say @7")
	res := Load([]byte("use Ca;\n"), dir)
	wantHints(t, res, "Ca: feature state @7", "Ca: feature say @7")
	wantGap(t, res, "Ca", "calls it back")
}

// TestLoaderTpmHintTagsWithoutPm: a .tpm's hint tags apply when the module's .pm is not found, since the .tpm locates
// it, and govern where a .pm is found too: the .pm is not read.
func TestLoaderTpmHintTagsWithoutPm(t *testing.T) {
	decl := func(name string) ([]byte, bool) {
		if name == "Hinty" {
			return []byte("package Hinty;\nsub import :hint('feature say') :hint('-sig => feature signatures') :hint(utf8) (Str $class: List @args) Void;\n"), true
		}
		return nil, false
	}
	load := func(src string, dirs ...string) *Result {
		s := newSession(INC{Include: dirs, Known: true}, decl)
		return s.load([]byte(src))
	}
	res := load("use Hinty -sig;\n")
	if res.Error != nil {
		t.Fatalf("refused: %+v", res.Error)
	}
	wantHints(t, res, "Hinty: feature say @15", "Hinty: feature signatures @15")
	noGap(t, res, "no :hint")
	wantGap(t, res, "Hinty", "sets utf8's hints, which the loader does not tag")
	dir := modules(t, map[string]string{"Hinty.pm": "package Hinty;\nrequire feature;\nsub import { feature->import('state') }\n1;\n"})
	wantHints(t, load("use Hinty;\n", dir), "Hinty: feature say @10")
}

// TestLoaderFlagTestOnlyOverArguments: a test `$var eq 'LIT'` selects by the use list only where $var ranges over the
// import's arguments, a loop over @_ or an array taken from it; any other test is a gap. On 5.42.0, with NOPE unset
// and on Linux, `use Os; say 1` and `use Cl; say 1` print 1 (their tests are of $^O and the caller), and `use Pos qw(x
// -s); say 1` is "Number found where operator expected" while `use Pos qw(-s); say 1` prints 1 (Pos tests its first
// argument alone).
func TestLoaderFlagTestOnlyOverArguments(t *testing.T) {
	dir := modules(t, map[string]string{
		"Os.pm":  "package Os;\nrequire feature;\nsub import { if ($^O eq 'linux') { feature->import('say') } }\n1;\n",
		"Cl.pm":  "package Cl;\nrequire feature;\nsub import { my $pkg = caller; if ($pkg eq 'main') { feature->import('say') } }\n1;\n",
		"Pos.pm": "package Pos;\nrequire feature;\nsub import { my ($c, $flag) = @_; if ($flag eq '-s') { feature->import('say') } }\n1;\n",
		"Wh.pm":  "package Wh;\nrequire feature;\nsub import { my ($c, @f) = @_; while (my $f = shift @f) { if ($f eq '-s') { feature->import('say') } } }\n1;\n",
	})
	for module, src := range map[string]string{"Os": "use Os;\n", "Cl": "use Cl;\n", "Pos": "use Pos qw(x -s);\n"} {
		res := Load([]byte(src), dir)
		wantHints(t, res)
		wantGap(t, res, module, "not over the import's arguments")
	}
	wantHints(t, Load([]byte("use Wh qw(-s);\n"), dir), "Wh: feature say @14")
}

// TestLoaderHelperReturnLeavesHelperOnly: a return in a sub import calls ends that sub, not import. On 5.42.0, with
// Hr.pm below, `use Hr; say 1` prints 1.
func TestLoaderHelperReturnLeavesHelperOnly(t *testing.T) {
	dir := modules(t, map[string]string{"Hr.pm": "package Hr;\nrequire feature;\nsub import { helper(); feature->import('say') }\nsub helper { return 1 }\n1;\n"})
	res := Load([]byte("use Hr;\n"), dir)
	wantHints(t, res, "Hr: feature say @7")
	noGaps(t, res)
}

// TestLoaderTopLevelHintCalls: a module's top level is read as its import is, its hint calls reaching the scope that
// first loads it, a BEGIN block's require included: a call in a bare block or a sub the top level calls is tagged, a
// guarded one is a gap, and a second load applies nothing. On 5.42.0, with the files below, `use Tb; say 1`, `use Bt2;
// say 1`, `use Tg; say 1` and `BEGIN { require Bt } say 1` each print 1, and `BEGIN { require Bt } no feature "say";
// use Bt; say 1` is "Number found where operator expected".
func TestLoaderTopLevelHintCalls(t *testing.T) {
	dir := modules(t, map[string]string{
		"Bt.pm":  "package Bt;\nrequire feature;\nfeature->import('say');\nsub import {}\n1;\n",
		"Bt2.pm": "package Bt2;\nrequire feature;\nsub init { feature->import('say') }\ninit();\nsub import {}\n1;\n",
		"Tb.pm":  "package Tb;\nrequire feature;\n{ feature->import('say'); }\nsub import {}\n1;\n",
		"Tg.pm":  "package Tg;\nrequire feature;\nfeature->import('say') if 1;\nsub import {}\n1;\n",
	})
	wantHints(t, Load([]byte("use Tb;\n"), dir), "Tb: feature say @7")
	wantHints(t, Load([]byte("use Bt2;\n"), dir), "Bt2: feature say @8")
	res := Load([]byte("use Tg;\n"), dir)
	wantHints(t, res)
	wantGap(t, res, "Tg", "guarded by if")
	wantHints(t, Load([]byte("BEGIN { require Bt }\nuse Bt;\n"), dir), "Bt: feature say @20")
}

// TestLoaderTpmWithoutHintIsGap: a .tpm that declares an import with no :hint says nothing of the hints that import
// sets, so a use that calls it records a loader gap, taken as absent (perigrin's ruling "Hints a shipped .tpm cannot
// yet carry", 2026-12-14: "read a .tpm import with no :hint as a loader gap at the use rather than as setting none").
// Moose and Moose::Role turn on strict and warnings through Moose::Exporter's import, and their .tpm files do not
// say so yet. `use M ()` calls no import, so it has no gap, and a .tpm declaring no import keeps
// Exporter's, which sets none (on 5.42.0, `use List::Util` leaves $^H, %^H and ${^WARNING_BITS} unchanged).
func TestLoaderTpmWithoutHintIsGap(t *testing.T) {
	for _, m := range []string{"Moose", "Moose::Role"} {
		res := Load([]byte("use " + m + ";\n"))
		wantHints(t, res)
		wantGap(t, res, m, "'s import sets is not read")
		noGap(t, Load([]byte("use "+m+" ();\n")), "'s import sets")
	}
	res := Load([]byte("use List::Util qw(first);\n"))
	wantHints(t, res)
	noGap(t, res, "no :hint")
}

// noGap fails if res has an unread record saying want.
func noGap(t *testing.T, res *Result, want string) {
	t.Helper()
	for _, u := range res.Unread {
		if strings.Contains(u.Reason, want) {
			t.Errorf("unread %+v, want no gap saying %q", u, want)
		}
	}
}

// TestLoaderExperimentalEvaluated: on perl 5.42.0, `use experimental LIST` is evaluated as experimental.pm 0.035's
// import does it: for each name, warnings off for its experimental:: category where 5.42.0 has one, its feature on
// where 5.42.0 has one, then the names %additional pairs with it; `no experimental` the reverse. A name experimental
// croaks on is a gap. On 5.42.0, `use experimental "class"; class Foo {}` compiles, `use experimental "nope"` dies
// "Can't enable unknown feature nope", and `use experimental "array_base"` dies "has been removed". With no perl
// resolved, experimental.pm's import is not evaluated.
func TestLoaderExperimentalEvaluated(t *testing.T) {
	inc := INC{Known: true, Version: "5.042000"}
	src := "use experimental 'class';\n"
	res := LoadINC([]byte(src), inc)
	e := len(src) - 1
	wantHints(t, res, fmt.Sprintf("experimental: no warnings experimental::class @%d", e), fmt.Sprintf("experimental: feature class @%d", e))
	if len(res.Unread) != 0 || res.Error != nil {
		t.Errorf("unread %+v, error %v; want none", res.Unread, res.Error)
	}
	src = "use experimental qw(declared_refs switch);\n"
	e = len(src) - 1
	wantHints(t, LoadINC([]byte(src), inc),
		fmt.Sprintf("experimental: no warnings experimental::declared_refs @%d", e), fmt.Sprintf("experimental: feature declared_refs @%d", e),
		fmt.Sprintf("experimental: no warnings experimental::refaliasing @%d", e), fmt.Sprintf("experimental: feature refaliasing @%d", e),
		fmt.Sprintf("experimental: feature switch @%d", e), fmt.Sprintf("experimental: feature smartmatch @%d", e))
	src = "no experimental 'try';\n"
	e = len(src) - 1
	wantHints(t, LoadINC([]byte(src), inc), fmt.Sprintf("experimental: warnings experimental::try @%d", e), fmt.Sprintf("experimental: no feature try @%d", e))
	for src, why := range map[string]string{"use experimental 'nope';\n": "unknown feature nope", "use experimental 'array_base';\n": "removed", "use experimental @x;\n": "computed"} {
		wantGap(t, LoadINC([]byte(src), inc), "experimental", why)
	}
	if res := LoadINC([]byte("use experimental 'class';\n"), INC{Known: true}); len(res.Hints) != 0 {
		t.Errorf("no perl resolved: hints %+v, want none", res.Hints)
	}
}

// TestLoaderSourceFilterIsGap: a source filter rewrites the source after the use that installs it, which the loader
// does not read, so the use is a gap: a module whose import calls filter_add, or one that uses Filter::Simple. perl
// 5.42.0, F.pm `use Filter::Util::Call; sub import { filter_add(sub { my $s = filter_read(); s/zork/1/g if $s > 0; $s
// }) }`: `perl -I. -e 'use F;' -e 'print zork, "\n"'` prints 1.
func TestLoaderSourceFilterIsGap(t *testing.T) {
	dir := modules(t, map[string]string{
		"F.pm":  "package F;\nuse Filter::Util::Call;\nsub import { filter_add(sub { my $s = filter_read(); s/zork/1/g if $s > 0; $s }) }\n1;\n",
		"FS.pm": "package FS;\nuse Filter::Simple sub { s/zork/1/g };\n1;\n",
	})
	for _, m := range []string{"F", "FS"} {
		src := "use " + m + ";\n"
		res := Load([]byte(src), dir)
		if !slices.ContainsFunc(unread(res, m), func(u Unread) bool { return u.Pos == len(src)-1 && strings.Contains(u.Reason, "source filter") }) {
			t.Errorf("%s: unread %+v, want a gap at the use naming a source filter", m, res.Unread)
		}
	}
}

// TestLoaderSameFileINCPackageHints: a same-file package whose %INC entry a BEGIN block wrote is the module a later
// use loads, and its import's hint calls are tagged as a file module's are, where the import is declared before the
// use. perl 5.42.0: `perl -e 'BEGIN{$INC{"Foo.pm"}=1} package Foo; BEGIN{require feature} sub
// import{feature->import("say")} package main; use Foo; say 1'` prints 1.
func TestLoaderSameFileINCPackageHints(t *testing.T) {
	src := "BEGIN{$INC{'Foo.pm'}=1}\npackage Foo;\nBEGIN{require feature}\nsub import{feature->import('say')}\npackage main;\nuse Foo;\nsay 1;\n"
	res := LoadINC([]byte(src), known(modules(t, map[string]string{"feature.pm": "package feature;\n1;\n"})))
	// the analysed file's forest is read un-narrowed, where `feature->import` reads more than one way: a hint gap at
	// the use rather than a hint holding both readings
	wantHints(t, res)
	wantGap(t, res, "Foo", "more than one way")
	if res.Error != nil {
		t.Errorf("error %+v, want none", res.Error)
	}
	// an import declared after the use has not been compiled when perl calls it
	src = "BEGIN{$INC{'Foo.pm'}=1}\npackage main;\nuse Foo;\npackage Foo;\nsub import{feature->import('say')}\n"
	if res := LoadINC([]byte(src), known(t.TempDir())); len(res.Hints) != 0 {
		t.Errorf("import after the use: hints %+v, want none", res.Hints)
	}
}

// TestUnreadHintsHideNoName: the gap of an import whose .tpm declares its names is one of hints alone, and any other
// may hide a name: a module not found, a hint call its source makes that is not read, a BEGIN block's unknown write.
func TestUnreadHintsHideNoName(t *testing.T) {
	dir := modules(t, map[string]string{"H.pm": "package H;\nsub import { feature->import($_[1]) }\n1;\n"})
	for src, hints := range map[string]bool{
		"use Test::More;\n":                  true,
		"use NoSuchModule;\n":                false,
		"use H 'say';\n":                     false,
		"BEGIN { *{$ENV{N}} = sub { 1 } }\n": false,
	} {
		if res := Load([]byte(src), dir); len(res.Unread) == 0 || slices.ContainsFunc(res.Unread, func(u Unread) bool { return u.Hints != hints }) {
			t.Errorf("%q: unread %+v, want gaps, each with Hints %v", src, res.Unread, hints)
		}
	}
}

// TestUnreadConditional: the gap of a use if perl may not run is conditional, whether its module is known or computed,
// and that of an import perl runs is not.
func TestUnreadConditional(t *testing.T) {
	for src, conditional := range map[string]bool{
		"use if $ENV{X}, NoSuchModule => 'f';\n": true,
		"use if $ENV{X}, $ENV{M} => 'f';\n":      true,
		"use if 1, $ENV{M} => 'f';\n":            false,
		"use if 1, NoSuchModule => 'f';\n":       false,
		"use NoSuchModule 'f';\n":                false,
	} {
		if res := Load([]byte(src)); len(res.Unread) != 1 || res.Unread[0].Conditional != conditional {
			t.Errorf("%q: unread %+v, want one with Conditional %v", src, res.Unread, conditional)
		}
	}
}

// declaredWordsIn is each word of src the chart reads as a keyword Future::AsyncAwait's declaration adds, as WORD@BYTE: a
// term or a statement keyword by its token's terminals, a prefix by the sub after it.
func declaredWordsIn(t *testing.T, src string, dirs ...string) (got []string) {
	t.Helper()
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	res := Load([]byte(src), dirs...)
	if res.File == nil || res.File.Stream == nil {
		t.Fatalf("%q: no stream: error %v, refused %v", src, res.Error, res.Refused)
	}
	s := res.File.Stream
	for _, tok := range s.Tokens {
		raw := s.Raw[tok.Index]
		if s.Declared[raw.Start] == lex.PrefixKeyword {
			got = append(got, fmt.Sprintf("prefix@%d", raw.Start))
		}
		for _, x := range tab.TerminalSets[tok.TerminalSet] {
			if w := src[raw.Start:raw.End]; slices.Contains([]string{"await", "CANCEL"}, w) &&
				slices.Contains([]string{"PLUGEXPR", "FUNC1", "PLUGSTMT"}, tab.Symbols[x].Name) {
				got = append(got, fmt.Sprintf("%s@%d", w, raw.Start))
			}
		}
	}
	return got
}

// TestDeclaredKeywordScope: the words a declaration makes keywords are ones from the end of a use that imports to the end
// of the block it is in, or to a no; elsewhere they are plain words. Each is what perl 5.42.0 with Future::AsyncAwait
// 0.73 does: a sub await of the file's own is called where the word is plain.
func TestDeclaredKeywordScope(t *testing.T) {
	const plain = "sub await { 1 } "
	word := func(src, w string, nth int) string { // the nth w of src, from 0
		at := -1
		for range nth + 1 {
			at += 1 + strings.Index(src[at+1:], w)
		}
		if w == "sub" {
			return fmt.Sprintf("prefix@%d", at)
		}
		return fmt.Sprintf("%s@%d", w, at)
	}
	dir := writeTree(t, map[string]string{"Through.pm": "package Through; use Future::AsyncAwait; async sub f { await 1 } 1;"})
	for _, c := range []struct {
		src  string
		want []any // word, its place among the words so written, ...
	}{
		{plain + "await 1, 2;", nil},
		{"use Future::AsyncAwait (); " + plain + "await 1, 2;", nil},
		{"require Future::AsyncAwait; " + plain + "await 1, 2;", nil},
		{"use Future::AsyncAwait; await 1;", []any{"await", 0}},
		{"use Future::AsyncAwait 0.50; await 1;", []any{"await", 0}},
		{"BEGIN { require Future::AsyncAwait; Future::AsyncAwait->import } await 1;", []any{"await", 0}},
		{plain + "await 1; use Future::AsyncAwait; await 1;", []any{"await", 2}},
		{plain + "{ use Future::AsyncAwait; await 1; } await 1;", []any{"await", 1}},
		{plain + "sub g { use Future::AsyncAwait; await 1; } await 1;", []any{"await", 1}},
		{plain + "use Future::AsyncAwait; { no Future::AsyncAwait; await 1; } await 1;", []any{"await", 2}},
		{plain + "use Future::AsyncAwait; no Future::AsyncAwait; await 1;", nil},
		{"use Future::AsyncAwait; no Future::AsyncAwait (); await 1;", []any{"await", 0}},
		{"use Future::AsyncAwait; { { await 1; } await 2; } await 3;", []any{"await", 0, "await", 1, "await", 2}},
		{"use Future::AsyncAwait; package Q; async sub g { CANCEL { 1 } }", []any{"sub", 0, "CANCEL", 0}},
		{"use Future::AsyncAwait; async # why\n sub g { }  sub h { }", []any{"sub", 0}},
		{plain + "use Through; await 1, 2;", nil}, // a module's own use reaches its own file alone
	} {
		var want []string
		for i := 0; i < len(c.want); i += 2 {
			want = append(want, word(c.src, c.want[i].(string), c.want[i+1].(int)))
		}
		if got := declaredWordsIn(t, c.src, dir); !slices.Equal(got, want) {
			t.Errorf("%q: keywords %q, want %q", c.src, got, want)
		}
	}
}
