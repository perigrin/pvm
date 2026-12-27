// ABOUTME: Holds the chart to perl on sources whose modules it knows from their declarations alone, no module being found.
// ABOUTME: Beside it: modules known from their .xs, the declaration language being no perl, and declared keywords not read yet.

package chart

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/declarations"
)

// TestDeclaredModuleVerdicts: a prototype a declaration states or derives refuses the calls perl refuses, and nothing a
// declaration says refuses a call perl compiles. M is the one module-verdicts.txt holds from its source. perl's answers
// are 5.42.0's `perl -c`; those of Moose, Moose::Role and Mojolicious::Lite are the modules' own documented programs.
func TestDeclaredModuleVerdicts(t *testing.T) {
	t.Cleanup(declarations.OverlayDeclarations(fstest.MapFS{"declarations/M.tpm": {Data: []byte(`package M;
sub two :export (Int $x, Int $y) Int;
sub sref :export (Scalar \$x) Any;
multi sub f :export (Int $x) Int;
multi sub f :export (Int $x, Int $y) Int;
`)}}))
	for src, want := range map[string]string{
		"use M; two(1);\n":          "Not enough arguments for M::two",
		"use M; two(1, 2);\n":       "",
		"use M; sref(1);\n":         "Type of arg 1 to M::sref must be scalar (not constant item)",
		"use M; my $x; sref($x);\n": "",
		"use M; f();\n":             "", // a multi derives no prototype
		"use M; f(1, 2, 3);\n":      "",

		// An import overrides the builtin of its name, but not its CORE:: spelling, and `()` imports nothing.
		"use Time::HiRes qw(alarm); alarm(1, 0.5);\n":     "",
		"use Time::HiRes qw(sleep); sleep(1, 2);\n":       "",
		"use POSIX qw(abs); abs(1, 2);\n":                 "",
		"use POSIX qw(localtime); localtime(1, 2);\n":     "",
		"use subs qw(each); each();\n":                    "",
		"use subs \"localtime\"; localtime(1, 2);\n":      "",
		"use Time::HiRes qw(sleep); CORE::sleep(1, 2);\n": "Too many arguments for sleep",
		"use POSIX (); localtime(1, 2);\n":                "Too many arguments for localtime",
		"use POSIX; printf STDOUT \"x\";\n":               "", // POSIX's printf is not imported

		"use Moose::Role; requires 'PROVIDED'; my $x;":                                   "",
		"package P; use Moose; with qw(A B);":                                            "",
		"use Mojolicious::Lite; get '/hello' => sub { shift->render(text => 'hello') };": "",
		"use Mojolicious::Lite; group { get '/x' => sub { 1 } };":                        "",
	} {
		if _, got, err := verdictOf(src, load.INC{}); err != nil || got != want {
			t.Errorf("%q: %q, %v; want %q", src, got, err, want)
		}
	}
}

// TestDeclarationLanguageIsNoPerl: what a .tpm adds to perl is refused in a program, as perl 5.42.0 refuses each.
// `sub f (Ref $x)` with no signatures feature is a prototype, a row of perl-verdicts.txt.
func TestDeclarationLanguageIsNoPerl(t *testing.T) {
	for _, src := range []string{
		"use v5.36; sub f (Ref $x) { 1 }\n",
		"multi sub f { 1 }\n",
		"sub + :infix(ADD) (Num $x, Num $y) Num;\n",
		"our Hash[Str|Undef] %Config :export;\n",
		"async sub f { 1 }\n",
		"use Future::AsyncAwait (); async sub f { 1 }\n", // `()` calls no import, so there is no keyword
	} {
		if _, why, err := verdictOf(src, load.INC{}); err != nil || why == "" {
			t.Errorf("%q: accepted, %v; perl refuses it", src, err)
		}
	}
}

// TestDeclaredKeywordsNotRead: known false refusals. perl 5.42.0 with Future::AsyncAwait 0.71 compiles each source, and
// the module's declaration states its keywords, but the chart reads no declared keyword and refuses them. A source that
// is accepted moves to TestDeclaredModuleVerdicts, with `await $f + 1, 2` read as (await($f + 1), 2).
func TestDeclaredKeywordsNotRead(t *testing.T) {
	for _, src := range []string{
		"async sub f { my ($g) = @_; await $g; } f(1);",
		"async sub g { my $f; CANCEL { 1 } print \"x\"; }",
		"async sub g { CANCEL { 1 } print \"x\"; }",
		"my $x; my $c = async sub { await $x };",
		"async sub f { my $f; my $r = await $f + 1, 2; }",
		"async sub f;",
		"async sub Pkg::name { 1 }",
	} {
		if _, why, err := verdictOf("use Future::AsyncAwait; "+src, load.INC{}); err != nil || why == "" {
			t.Errorf("%q: %q, %v; it is listed as refused", src, why, err)
		}
	}
}

// xsModule is a module whose subs are C: the loader reads their names and prototypes from the .xs beside it.
var xsModule = map[string]string{
	"Foo/Bar.pm": `package Foo::Bar;
use Exporter 'import';
our @EXPORT = qw(dump_it);
require XSLoader;
XSLoader::load();
1;
`,
	"Foo/Bar.xs": `MODULE = Foo::Bar		PACKAGE = Foo::Bar

PROTOTYPES: ENABLE

NV
nap(useconds)
    NV useconds
    CODE:
        RETVAL = 0;
    OUTPUT:
        RETVAL

void
dump_it(sv,lim=4)
SV *	sv
I32	lim
PPCODE:
{
    helper(1);
}

MODULE = Foo::Bar		PACKAGE = Foo::Other		PREFIX = fo_

void
fo_isarev(...)
  PROTOTYPE: $

MODULE = Foo::Bar		PACKAGE = Foo::Unzip

void
new(class, a, b)
	char * class
`,
}

// TestXSModuleVerdicts: a call of an XS sub is held to the prototype xsubpp gives it, and `new` on a package only the
// .xs declares is a method call. perl's answers are 5.42.0's `perl -c` with this module built by ExtUtils::MakeMaker,
// what its C calls defined before the first MODULE line.
func TestXSModuleVerdicts(t *testing.T) {
	files, err := json.Marshal(xsModule)
	if err != nil {
		t.Fatal(err)
	}
	inc := filesINC(t, string(files))
	if got, want := mainSubs([]byte("use Foo::Bar;"), inc), "dump_it($;$)"; got != want {
		t.Errorf("main gets the subs %s, want %s", got, want)
	}
	for src, want := range map[string]string{
		`use Foo::Bar; my %hash; dump_it \%hash;`:                         "",
		`use Foo::Bar; my $d; Foo::Bar::nap $d;`:                          "",
		`use Foo::Bar; my @args; my @x = @{Foo::Other::isarev $args[0]};`: "",
		`use Foo::Bar; my ($u, $e) = new Foo::Unzip(1, 1);`:               "",
		`use Foo::Bar; dump_it(1, 2, 3);`:                                 "Too many arguments for Foo::Bar::dump_it",
		`use Foo::Bar; Foo::Bar::nap(1, 2);`:                              "Too many arguments for Foo::Bar::nap",
		`use Foo::Bar; Foo::Other::isarev(1, 2);`:                         "Too many arguments for Foo::Other::isarev",
	} {
		a, got, err := verdictOf(src, inc)
		if err != nil || got != want {
			t.Errorf("%q: %q, %v; want %q", src, got, err, want)
		} else if want == "" && strings.Contains(groupingOf(a, src), "?") {
			t.Errorf("%q: more than one reading is left: %s", src, groupingOf(a, src))
		}
	}
}
