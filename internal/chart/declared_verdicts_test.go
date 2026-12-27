// ABOUTME: Holds the chart to perl on sources whose modules it knows from their declarations alone, no module being found.
// ABOUTME: Beside it: modules known from their .xs, the declaration language being no perl, and the keywords declarations add.

package chart

import (
	"encoding/json"
	"os/exec"
	"regexp"
	"slices"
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

		// the keywords a declaration states
		"use Future::AsyncAwait; async sub f { my ($g) = @_; await $g; } f(1);":    "",
		"use Future::AsyncAwait; async sub g { my $f; CANCEL { 1 } print \"x\"; }": "",
		"use Future::AsyncAwait; async sub g { CANCEL { 1 } print \"x\"; }":        "",
		"use Future::AsyncAwait; my $x; my $c = async sub { await $x };":           "",
		"use Future::AsyncAwait; async sub f { my $f; my $r = await $f + 1, 2; }":  "",
		"use Future::AsyncAwait; async sub f;":                                     "",
		"use Future::AsyncAwait; async sub Pkg::name { 1 }":                        "",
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

// declaredKeywords are programs after `use Future::AsyncAwait;`, whose declaration states a keyword of each kind the chart
// reads, each with whether perl 5.42.0 with the module's 0.73 compiles it. What the module itself refuses (await outside
// an async sub) is not listed: the chart accepts it.
var declaredKeywords = map[string]bool{
	// a prefix, before a sub alone
	"async sub f { 1 } f(1);":                                               true,
	"async\n# why\nsub f { 1 }":                                             true,
	"async async sub f { 1 }":                                               true,
	"my async sub f { 1 } f(1);":                                            true,
	"L: async sub f { 1 }":                                                  true,
	"async sub f { 1 } 1;":                                                  true, // a named one is a statement
	"my $c = async sub { 1 };":                                              true,
	"print async sub { 1 }, 2;":                                             true,
	"async sub { 1 }->();":                                                  true,
	"async sub f :prototype($$) { 1 } f(1, 2);":                             true,
	"async sub f () { 1 } f(1, 2);":                                         true, // its parentheses are a signature, so it has no prototype
	"async sub f () { 1 } f / 2; #/;":                                       true,
	"use v5.36; async sub f ($x, $y = 1) { $x }":                            true,
	"use v5.36; my $c = async sub ($x) { $x };":                             true,
	"use v5.38; use experimental 'class'; class A { async method m { 1 } }": true,
	"async sub f :prototype() { 1 } f(1, 2);":                               false,
	"async sub { 1 } 1;":                                                    false,
	"our async sub f { 1 }":                                                 false,
	"async my sub f { 1 }":                                                  false,
	"async { 1 };":                                                          false,
	"async foo;":                                                            false,
	"async;":                                                                false,

	// a term keyword
	"async sub f { await /x/; await {a=>1}; await [1]; await -1; await <STDIN>; my %h; await %h; await *h; }": true,
	"async sub f { my $x; my @a = (await $x, 1); print await $x; print {await $x} 1; return await $x; }":      true,
	"async sub f { my $x; await $x if $x; await $x or 1; L: await $x; my %h; $h{await $x}; }":                 true,
	"async sub f { my $x; await <<E, 2;\nx\nE\n}":                                                             true,
	"async sub f { await await 1; await do { 1 } + 1; await sub { 1 }; await my $x = 1; await not 1; }":       true,
	"sub await { 1 } async sub f { await 1; await(1, 2); }":                                                   true, // it wins over a sub
	"async sub f { my $x; my $y = $x await $x; }":                                                             false,
	"async sub f { my $x; await $x /2; await $x <<2; await $x x3; print STDOUT await $x /2; }":                true, // no handle's slot
	"sub foo; async sub f { my $x; await $x &foo; }":                                                          true,
	"async sub f { my $x; await $x /2/ 1; }":                                                                  true,
	"async sub f { my $x; await foo Bar { a => 1 }; await foo { $x } 1; }":                                    true,
	"async sub f { my $x; await $x \"a\"; }":                                                                  false,
	"async sub f { await; }":                                                                                  false,
	"async sub f { await: 1 }":                                                                                false,
	"async sub f { my $x; await($x)[0] }":                                                                     false,

	// a statement keyword
	"async sub g { CANCEL { 1 } }":                                                  true,
	"async sub g { CANCEL\n{ 1 }; 2 }":                                              true,
	"async sub g { if (1) { CANCEL { return } } /x/ }":                              true,
	"async sub g { L: CANCEL {} }":                                                  true,
	"async sub g { CANCEL # why\n{ 1 } }":                                           true,
	"my async sub g { CANCEL # {\n # why\n\n{ 1 } 2 }":                              true,
	"async sub g { CANCEL\n=pod\n\n=cut\n{ 1 } }":                                   false, // the module's parser reads no POD
	"use v5.36; async sub g { CANCEL { 1 } }":                                       true,
	"use v5.36; async sub g { my $x; CANCEL { a => 1 } CANCEL { my $y; $y } /x/; }": true,
	"async sub g { my $x = CANCEL { 1 } }":                                          false,
	"async sub g { CANCEL { 1 } if 1; }":                                            false,
	"async sub g { CANCEL; }":                                                       false,
	"async sub g { CANCEL ($x) { 1 } }":                                             false,

	// where toke.c reads a name, each stays one
	"my %h = (async => 1, await => 2, CANCEL => 3); $h{await}; $h{ async }; $h{-await}; @h{CANCEL};": true,
	"my $o; $o->await(1); $o->async; $o->CANCEL; &await; *await = sub { 1 }; Foo::await(1);":         true,
	"sub await { 1 } sub async; sub CANCEL { 1 }":                                                    true,
	"package async; sort await 1, 2; for (1) { next await }":                                         true,
	"await\n=> 1;":    false,
	"new async(1);":   true, // an indirect object's class
	"foo await 1, 2;": true,

	// a prefix keyword too, where nothing declares the word before it, and else it is the sub's prefix
	"foo async sub { 1 };":                                                true,
	"new async sub { 1 }, 2;":                                             true,
	"Foo::bar async sub { 1 };":                                           true,
	"go async sub { sub {} }->();":                                        true,
	"foo async async sub { 1 };":                                          true,
	"foo bar async sub { 1 };":                                            true,
	"foo bar baz async sub { 1 };":                                        true,
	"my %h; foo async sub { 1 }; bar { %h } 1; foo async sub { 1 };":      true,
	"{ no feature 'indirect'; 1 } foo async sub { 1 };":                   true,
	"{ package P; sub foo; } foo async sub { 1 };":                        true,
	"sub foo; foo async sub { 1 }; { package P; foo async sub { 1 }; }":   true,
	"sub async { 1 } sub foo; foo async sub { 1 };":                       true,
	"use POSIX; floor async sub { 1 };":                                   true,
	"print FOO async sub { 1 }, 2;":                                       true,
	"sort foo async sub { 1 };":                                           true,
	"BEGIN { package Foo; $INC{'Foo.pm'} = 1; } use Foo async sub { 1 };": true,
	"use v5.36; foo async sub { 1 };":                                     false,
	"no feature 'indirect'; foo async sub { 1 };":                         false,
	"sub async { 1 } foo async sub { 1 };":                                false,
	"foo async sub f { 1 }":                                               false,

	"foo async sub { 1 }; my $y = zork / 2; use POSIX; my $z = floor 3;": true, // the use is reached

	// what a later statement turns off is off from there
	"bar { $_ } 1; BEGIN { feature->unimport('indirect') } foo async sub { 1 };":    false,
	"bar { $_ } 1; no Future::AsyncAwait; foo async sub { 1 };":                     true,
	"foo async sub { 1 }; bar { $_ } 1; BEGIN { feature->unimport('indirect') } 1;": true,

	// and a statement keyword
	"go CANCEL { a => 1 };": true,
	"go CANCEL $x /2; go await $x /2; print FOO bar { 1 }, 2;": true,
	"go CANCEL { 1 }, 2;":               true,
	"go foo CANCEL { 1 };":              false,
	"sub go; go CANCEL { 1 };":          false,
	"sub CANCEL; go CANCEL { a => 1 };": false,
	"use v5.36; go CANCEL { 1 };":       false,

	// the word is one in the use's scope alone
	"{ no Future::AsyncAwait; sub await { 1 } await 1, 2; await(1)->[0]; } async sub f { await 1 }": true,
	"no Future::AsyncAwait; async sub f { 1 }":                                                      false,
	"no Future::AsyncAwait (); async sub f { 1 }":                                                   true,
	"package Foo; async sub f { 1 }":                                                                true,
}

// TestDeclaredKeywordVerdicts: the words a module's declaration makes keywords are read where perl reads them so.
func TestDeclaredKeywordVerdicts(t *testing.T) {
	declaredVerdicts(t, "Future::AsyncAwait", func(src string) string { return src })
}

func declaredVerdicts(t *testing.T, module string, words func(string) string) {
	t.Helper()
	for src, ok := range declaredKeywords {
		src = "use " + module + "; " + words(src)
		if _, why, err := verdictOf(src, load.INC{}); err != nil || (why == "") != ok {
			t.Errorf("%q: %q, %v; perl compiles it: %v", src, why, err, ok)
		}
	}
}

// declaredGroupings are statements of an async sub with $f and $x declared, each with the chart's grouping and the
// operators perl 5.42.0's B::Concise,-exec runs for it, in order: an await after the operator that takes its operand.
var declaredGroupings = []struct{ src, want, ops string }{
	{"await $f + 1, 2", "(await ($f + 1) , 2)", "padsv const add await const"},
	{"await($f) + 1", "(await ( $f ) + 1)", "padsv await const add"},
	{"await\n ($f) + 1", "(await ( $f ) + 1)", "padsv await const add"},
	{"await +($f) + 1", "await (+ ( $f ) + 1)", "padsv const add await"},
	{"-await $f + 1", "- await ($f + 1)", "padsv const add await negate"},
	{"2 ** await $f + 1", "(2 ** await ($f + 1))", "const padsv const add await pow"},
	{"7 * await $f + 1", "(7 * await ($f + 1))", "const padsv const add await multiply"},
	{"2 ** await($f) ** 3", "(2 ** (await ( $f ) ** 3))", "const padsv await const pow pow"},
	{"$x = await $f = 3", "($x = await ($f = 3))", "const padsv sassign await padsv sassign"},
	{"await $f /2", "await ($f / 2)", "padsv const divide await"},
	{"await $f and 5", "(await $f and 5)", "padsv await and const"},
	{"await($f)->foo", "(await ( $f ) -> foo)", "padsv await method_named"},
	{"return await $f + 1, 2", "return (await ($f + 1) , 2)", "padsv const add await const return"},
}

// TestDeclaredKeywordGrouping: a term keyword's operand is all that binds tighter than a comma, or the parentheses right
// after it alone, as perl groups it. The operators are asked of perl too, where 5.42.0 has the module (PERL5LIB).
func TestDeclaredKeywordGrouping(t *testing.T) {
	const perl = "/opt/perl-5.42.0/bin/perl"
	live := exec.Command(perl, "-MFuture::AsyncAwait", "-e1").Run() == nil
	for _, c := range declaredGroupings {
		declaredGrouping(t, "use Future::AsyncAwait; my ($f, $x); async sub f { "+c.src+" }", c.want)
		if !live {
			continue
		}
		out, err := exec.Command(perl, "-MO=Concise,-exec,f", "-e", "use Future::AsyncAwait; my ($f, $x); async sub f { "+c.src+" }").CombinedOutput()
		if err != nil {
			t.Errorf("%q: %v\n%s", c.src, err, out)
			continue
		}
		var ops []string
		for _, m := range regexp.MustCompile(`(?m)^\S+ +<.> (\w+)`).FindAllStringSubmatch(string(out), -1) {
			if !slices.Contains([]string{"nextstate", "pushmark", "enter", "entertry", "enterasync", "leavetry", "leaveasync", "leavesub", "entersub"}, m[1]) {
				ops = append(ops, m[1])
			}
		}
		if got := strings.Join(ops, " "); got != c.ops {
			t.Errorf("%q: perl runs %s, listed %s", c.src, got, c.ops)
		}
	}
}

// declaredGrouping holds the chart's grouping of the one statement in src's last sub body to want.
func declaredGrouping(t *testing.T, src, want string) {
	t.Helper()
	a, why, err := verdictOf(src, load.INC{})
	if err != nil || why != "" {
		t.Errorf("%q: %q, %v", src, why, err)
	} else if got := groupingOf(a, src); !strings.HasSuffix(got, "sub f { "+want+" }") {
		t.Errorf("%q: %s, want %s", src, got, want)
	}
}

// TestDeclaredKeywordsOfAnotherModule: another module's words need its declaration alone. Its words are read as the ones
// of the same kinds above, and those are plain words under it. A word of a kind the chart has no grammar for stays one.
func TestDeclaredKeywordsOfAnotherModule(t *testing.T) {
	t.Cleanup(declarations.OverlayDeclarations(fstest.MapFS{"declarations/Slow/Motion.tpm": {Data: []byte(`package Slow::Motion;
sub later :sublike(PREFIX);
sub hold :keyword(TERMEXPR);
sub ABORT :statement(ANONSUB);
sub again :statement(BLOCK);
`)}}))
	words := strings.NewReplacer("async", "later", "await", "hold", "CANCEL", "ABORT", "Future::AsyncAwait", "Slow::Motion").Replace
	declaredVerdicts(t, "Slow::Motion", words)
	for _, c := range declaredGroupings {
		declaredGrouping(t, "use Slow::Motion; my ($f, $x); later sub f { "+words(c.src)+" }", words(c.want))
	}
	for src, ok := range map[string]bool{
		"use Slow::Motion; sub again { 1 } again(1);": true,
		"use Slow::Motion; async sub f { 1 }":         false,
	} {
		if _, why, err := verdictOf(src, load.INC{}); err != nil || (why == "") != ok {
			t.Errorf("%q: %q, %v; want accepted: %v", src, why, err, ok)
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
