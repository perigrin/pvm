// ABOUTME: Tests resolve: the scope-decided words collapsed by the subs declared in the file and imported by its use statements.
// ABOUTME: Each row states the pinned perl's verdict (/opt/perl-94e50866-debug/bin/perl -c), which forest.Parse must give.

package forest

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/lexer"
	"tamarou.com/pvm/internal/parse"
)

// testModules are the modules a row's use loads. perl's verdicts for the rows that use M, R or E were taken with this M.pm, R.pm or E.pm on @INC.
var testModules = map[string]string{
	"M": "package M;\nuse Exporter 'import';\nour @EXPORT_OK = qw(foo one nil first true false);\nsub foo {}\nsub one ($) {}\nsub nil () { 1 }\nsub first (&@) {}\nsub true {1}\nsub false () { 0 }\n1;\n",
	"R": "package R;\nuse Exporter 'import';\nour @EXPORT_OK = qw(r);\nsub r (\\@) { 1 }\n1;\n",
	// E's subs are qualified, since a bare sub ENV in package E is main's.
	"E": "package E;\nuse Exporter 'import';\nour @EXPORT = qw(ENV STDOUT);\nsub E::ENV {1}\nsub E::STDOUT {1}\n1;\n",
	// h.pl and hg.pl are required helpers, which declare into the requiring package.
	"./h.pl":  "sub STDOUT {1}\n1;\n",
	"./hg.pl": "*STDOUT = sub {1};\n1;\n",
}

// rdImports are RD's imports in the chart's types as the ratchet converts them (cmd/ratchet's rdImports): file-wide,
// each at position 0 and keyed by name as parse.Imports keys it.
func rdImports(imports map[string]parse.Import) []Import {
	var out []Import
	for _, name := range slices.Sorted(maps.Keys(imports)) {
		im := imports[name]
		out = append(out, Import{Name: name, Prototype: im.Prototype, PrototypeKnown: im.PrototypeKnown, Local: im.Local})
	}
	return out
}

// scopeOf is src's Scope as the ratchet builds it: parse.Imports over a tree from parse.ParseWithLoader, file-wide.
func scopeOf(src string) Scope {
	load := func(name string) ([]byte, bool) {
		m, ok := testModules[name]
		return []byte(m), ok
	}
	return Scope{Imports: rdImports(parse.Imports(parse.ParseWithLoader([]byte(src), load)))}
}

// checkVerdicts runs each row through forest.Parse with its own scope and holds it to perl's verdict.
func checkVerdicts(t *testing.T, rows []verdict) {
	t.Helper()
	tab := committedTables(t)
	for _, r := range rows {
		f, ref := Parse(tab, []byte(r.src), scopeOf(r.src))
		if r.accepted && f == nil {
			t.Errorf("%q is refused (%+v); perl accepts it", r.src, ref)
		}
		if !r.accepted && f != nil {
			t.Errorf("%q is accepted; perl refuses it", r.src)
		}
		if !r.accepted && f == nil && ref.Reason != "scope" && ref.Reason != "grammar" {
			t.Errorf("%q is refused for %q, want scope or grammar", r.src, ref.Reason)
		}
	}
}

// verdict is a source and whether the pinned perl -c accepts it.
type verdict struct {
	src      string
	accepted bool
}

// TestResolveScopeDecidedWords: a word whose readings scope decides keeps the ones toke.c gives it under what is
// declared or imported at its byte (yyl_just_a_word, intuit_method), and the token after it is read as toke.c's
// PL_expect leaves it. The first fourteen rows are the forms waypoint 1 deferred here (README "Indirect objects").
func TestResolveScopeDecidedWords(t *testing.T) {
	checkVerdicts(t, []verdict{
		// A bareword after a list operator that takes a filehandle is one unless a sub of that name is declared, and
		// leaves PL_expect at XTERM, so x after it is a word: "Number found where operator expected".
		{"print FH x 3;", false},
		{"print(FH x 3);", false},
		{"print STDOUT x 3;", false},
		// STDOUT in print's handle slot is decided a term, as toke.c reads it there, so its { opens an anonymous hash:
		// perl 5.42.0 deparses it as print STDOUT {}; (was a known limit while the plain lex opened a block there)
		{"print STDOUT {};", true},
		// a word in an undeclared method word's class slot is decided a term, as toke.c's intuit_method takes it, so its
		// { opens an anonymous hash: perl 5.42.0 deparses each as 'Foo'->new({...}) (were known limits while the plain
		// lex opened a block there)
		{"new Foo {};", true},
		{"meth foo {};", true},
		{"new Foo { %h };", true},
		{"sub FH () {1} print FH x 3;", true}, // a constant completes a term, so x is the operator
		{"sub FH () {1} print(FH x 3);", true},
		{"sub STDOUT () {1} print STDOUT x 3;", true},
		{"sub FH {} print FH x 3;", false}, // NOAMP leaves PL_expect at XTERM
		{"sub x {} print FH x 3;", true},   // x is then a call (see TestResolveKnownLimits)
		// intuit_method: an undeclared word before a word that is no keyword and no declared sub is a method, its
		// class forced, and PL_expect XTERM after the class.
		{"new Foo x 3;", false},
		{"sub new {} new Foo x 3;", true},
		{"foo bar x 3;", false},
		{"sub foo {} foo bar x 3;", true},
		// a block after an undeclared word is a method's, and PL_expect is XTERM after it; a hash after a declared sub
		{"foo { a => 1 } x 3;", false},
		{"sub foo {} foo { a => 1 } x 3;", true},
		// declared before, after, forward, by prototype, lexically, and not declared
		{"foo 1;", false},
		{"sub foo {} foo 1;", true},
		{"foo 1; sub foo {}", false},
		{"sub foo { foo 1; }", false}, // in scope only once its declaration completes
		{"sub foo; foo 1;", true},
		{"sub foo; sub foo { foo 1; }", true},
		{"sub foo ($) {} foo 1, 2;", true},
		{"sub foo () {} foo 1;", false},
		{"sub foo () {} foo + 1;", true},
		{"sub foo {} foo { 1 } 2;", false}, // NOAMP leaves XTERM, so the { is a hash
		{"my sub foo {} foo 1;", true},
		{"{ my sub foo {} } foo 1;", false},
		{"our sub foo {} foo 1;", true},
		// imported, with and without a prototype
		{"use M qw(foo); foo 1;", true},
		{"use M qw(one); one 1, 2;", true},
		{"use M qw(nil); nil 1;", false},
		{"use M qw(false); { use builtin qw(false); my @x = (false 1, 2); }", false},
		{"use M qw(nil); nil + 1;", true},
		{"use M qw(first); first { 1 } 2;", true},
		{"use constant FH => 1; print FH x 3;", true},
		// method calls and filehandles perl accepts
		{"foo bar;", true},
		{"sub bar {} foo bar;", false}, // intuit_method finds no class before a declared sub
		{"new Foo, 1;", true},
		{"new Foo { a => 1 };", true}, // the class intuit_method forces is no scope-decided word
		{"print FH 1;", true},
		{"print FH foo;", true},
		{"select(FH);", true},
		{"open(FH x 3);", false},
		// a declared sub before a package the file declares is a method (intuit_method's gv_stashpvn)
		{"sub new {} package Foo; package main; new Foo x 3;", false},
		{"sub new {} package Foo; package main; new Foo 1, 2;", true},
		// subs parse.Imports reports: a BEGIN's glob assignment, and an import into another package
		{"BEGIN { *foo = sub {} } my $x = foo 1;", true},
		{"package Foo; BEGIN { *plan = sub {} } plan 9;", true},
		{"use builtin qw(indexed); my @a; for my ($i, $v) (indexed @a) {}", true}, // perl.git t/perf/opcount.t
		// a glob after a call: its name is no word of scope's, and the { after its * a block or a subscript
		{"sub is {} is *_{ARRAY}, undef;", true},
		// digits name a glob, or a hash past spaces, wherever a term is expected (*2, %2), and are a factor elsewhere
		{"new Foo * 2;", true},
		{"sub foo {} foo * 2;", true},
		{"print STDOUT * 2;", true},
		{"sub foo {} foo % 2;", true},
		{"my $x = foo * 2 / 3;", true},
		{"sub foo () {1} my $x = foo * 2 % 3;", true},
		{"sub foo {} foo * 02;", false},
		{"sub foo {} foo *2 x 1;", true},
		{"sub foo {} foo *| x 1;", true},
		{"sub foo () {1} foo *| x 1;", false},
		// & after a term is the bitwise and (yyl_ampersand, PL_expect XOPERATOR), and a sub's sigil where a term is
		// expected; T1/fcntl_accmode.t's form is the first
		{"use Fcntl qw(O_RDONLY O_ACCMODE); my $x = O_RDONLY & O_ACCMODE;", true},
		{"my $x = FOO & BAR;", true},
		{"my $x = FOO & 2;", true},
		{"sub FOO () {1} my $x = FOO & 2;", true},
		{"my $x = FOO & ;", false},
		{"sub FOO () {1} my $x = FOO & ;", false},
		{"foo &bar;", true},
		{"&$code;", true},
		{"sub foo {} foo &bar;", true},
		{"sub foo {} my $x = foo & 2;", true}, // foo(&2)
		{"sub foo ($) {} my $x = foo & 2;", true},
		{"print FH &bar;", true},
		{"new Foo &bar;", true},
		{"my $x = foo &$c;", true},
		{"return &bar;", true},
	})
}

// TestResolveUseVersion: what stands after the module of a use or no is its version or opens its import list, as perl
// 5.42.0 has it. Each row was run with a module whose VERSION and import print what they are given.
func TestResolveUseVersion(t *testing.T) {
	tab := committedTables(t)
	const version, list, refused = "version", "list", "refused"
	for _, c := range []struct{ src, want string }{
		{"use Foo 1;", version}, {"no strict 1;", version}, {"use strict 99;", version}, {"use strict 1.0;", version},
		{"use strict v1;", version}, {"no Foo v1;", version}, {"use Foo v1_0;", version}, {"use strict v1.0;", version},
		{"use Foo v1.2.3;", version}, {"use Foo 1.2.3;", version}, {"use Foo 1_0;", version}, {"use Foo 007;", version},
		{"use Foo 1.;", version}, {"{ use strict 1 }", version}, {"use strict 1", version}, {"use strict 1 # c", version},
		{"use 5.010; use strict 1;", version}, {"use warnings 1;", version},
		// a space ends the version, so the list opens after it, with a sign or a glob
		{"use Foo 1 -base;", version}, {"use Foo 1 - 3;", version}, {"use Foo 1 +3;", version}, {"use Foo 1 *a;", version},
		{"use Foo 1.2 qw(a);", version}, {"use strict 1 'refs';", version}, {"use List::Util 1.4 'first';", version},
		{"use Foo v1.2 'a';", version},
		{"use Foo v1 'a';", version}, {"use Foo v1 qw(a);", version}, {"no Foo v1_0 'a';", version}, {"use Foo v1 @a;", version},
		{"use Foo v1 1;", version}, {"use Foo v1 -base;", version}, {"use Foo v1 $x;", version}, {"use Foo 1 (2);", version}, {"use Foo 1 {a=>1};", version}, {"use Foo 1 [3];", version},
		{"use Foo 1 isa => 3;", version},
		// any of the bytes that end a version does
		{"{ use Foo 1}", version}, {"{ use Foo v1}", version}, {"use Foo 1\v-base;", version}, {"use Foo 1\f-base;", version},
		{"use Foo v1\v'a';", version}, {"use Foo v1\f'a';", version},
		// any other byte after it leaves a term
		{"use Foo 1, 2;", list}, {"use strict 1, 'refs';", list}, {"use Foo 1-base;", list}, {"use strict 1# c", list},
		{"use strict (1);", list}, {"use Foo .5;", list}, {"use Foo 1e3;", list}, {"use Foo 0x10;", list}, {"use lib v1, 2;", list},
		{"use Foo 1 , 2;", refused}, {"use Foo 1 => 2;", refused}, {"use Foo 1 x 3;", refused}, {"use Foo 1.2.3.;", refused},
		// a word is no version
		{"use lib foo;", list}, {"use lib foo -1;", list}, {"use lib foo + 1;", list}, {"use lib foo, 3;", list},
		{"use lib foo => 3;", list}, {"use lib foo bar;", list}, {"use lib foo (3);", list}, {"use lib foo x 3;", list},
		{"use lib x;", list}, {"use lib Foo::Bar;", list}, {"use lib foo::;", list}, {"use lib v;", list}, {"use lib v1x;", list},
		{"use lib v1_x;", list}, {"sub X(); no strict X;", list}, {"sub X(); use lib X;", list}, {"use lib shift;", list},
		// limits: perl takes a version in each of these
		{"use Foo 1 %a;", list}, {"use Foo 1 &a;", list}, {"use Foo 1 <a>;", refused}, {"use Foo 1 /2/;", refused},
		{"use Foo 1 <<A;\nx\nA\n", list}, {"use Foo 1 .5;", refused}, {"use Foo v1 %a;", list}, {"use Foo v1 &a;", list},
		{"use Foo v1 <<A;\nx\nA\n", list}, {"use Foo v1 <a>;", refused}, {"use Foo v1 /2/;", refused}, {"use Foo v1 .5;", refused},
		// and an import list that opens with a v-string in these
		{`use Foo 1.2.3."a";`, refused}, {"use Foo 1.2.3, 2;", refused},
	} {
		got := refused
		if f, _ := Parse(tab, []byte(c.src), Scope{}); f != nil {
			got = ""
			for _, i := range reachable(f) {
				n := f.Nodes[i]
				if n.Sym < 0 || tab.Symbols[n.Sym].Name != "bare_statement_utilize" || strings.HasPrefix(c.src, "use 5") && n.From == 0 {
					continue
				}
				for x := n.Alt; x != 0; x = f.Alts[x].Next {
					if rhs := tab.Rules[f.Alts[x].Rule].RHS; tab.Symbols[rhs[3]].Name == "BAREWORD" {
						got += version
					} else {
						got += list
					}
				}
			}
		}
		if got != c.want {
			t.Errorf("%q: read as %q, want %q alone", c.src, got, c.want)
		}
	}
}

// TestResolveKnownLimits pins resolve's limits, each beside the pinned perl's verdict, which it does not give.
func TestResolveKnownLimits(t *testing.T) {
	tab := committedTables(t)
	// shortcut (xterm): after a filehandle toke.c reads a declared x as a call, which the token table gives no call
	// reading after a word (README "Scope-decided words", addStatementX), so the x operator stands and the chart
	// accepts it as print(FH x 3): perl's verdict, not perl's grouping.
	src := "sub x {} print FH x 3;"
	if f, _ := Parse(tab, []byte(src), Scope{}); f == nil {
		t.Errorf("%q is refused; perl accepts it", src)
	} else if countSym(t, tab, f, "MULOP") == 0 {
		t.Errorf("%q has no x operator left; the shortcut is gone, so drop this row", src)
	}
	for _, c := range []verdict{
		// x right after print carries no scope-decided reading in the token table, so resolve cannot read it as a
		// filehandle; perl refuses it.
		{"print x x 3;", true},
		// shortcut (lookup): a qualified name neither the file nor its imports declare keeps every reading; perl
		// refuses both.
		{"Foo::bar 1;", true},
		{"package A; sub foo {} package main; A::bar 1;", true},
		{"package Foo; { our sub ENV () {1} } package main; main::ENV 1;", true},
		// shortcut (word): a package created outside the file's package statements, here by naming Foo::bar, makes
		// new a method to perl, which refuses it.
		{"sub new {} Foo::bar(); new Foo x 3;", true},
		// toke.c leaves XTERM after a call, where < opens a <> and ** a glob's * twice and ? an old pattern match and
		// / a pattern, which the token table gives no reading after a word; perl refuses all five, the ? row for its
		// arguments and the / rows for the pattern's modifiers ("Unknown regexp modifier").
		{"sub foo {} foo < 3;", true},
		{"sub foo {} my $x = foo ** 2;", true},
		{"sub foo ($) {} foo ? 1 : 2;", true},
		{"sub foo {} foo/a/b/e;", true},
		{"my sub s { 1 } s/a/b/e;", true},
		// shortcut (lookup): RD's scope reports only a file-scope use builtin, so under it a name one imports inside a
		// block is undeclared there too (resolve applies one from its position where the scope gives it,
		// TestResolveImportsArePositional); perl accepts it.
		{"{ use builtin 'indexed'; my @a; for my ($i, $v) (indexed @a) {} }", false},
		// and where a module imports the name at file scope, the chart reads it there with the module's prototype,
		// where perl reads builtin's; perl refuses it ("Number found where operator expected").
		{"use M qw(true); { use builtin qw(true); my @x = (true 1, 2); }", true},
		// shortcut: under RD's scope, whose imports are at position 0, a sub the file declares is always the later, so
		// an import of its name, by use builtin or by a module, does not shadow it (resolve takes whichever came last
		// where the scope gives positions, TestResolveImportsArePositional); perl refuses each ("Number found where
		// operator expected").
		{"sub true {1} use builtin qw(true); my @x = (true 1, 2);", true},
		{"sub true {1} { use builtin qw(true); my @x = (true 1, 2); }", true},
		{"sub nil {} use M qw(nil); my @x = (nil 1);", true},
		// and a BEGIN glob alias of the sub's name after it does not replace it; perl and recursive descent take the
		// alias and accept both.
		{`sub ENV () {1} BEGIN { *ENV = \&CORE::length } ENV 1, 2;`, false},
		{`sub foo () {1} BEGIN { *foo = \&CORE::length } foo 1, 2;`, false},
		// shortcut (noteBeginEffects): only local *X = V is read as localized, so a glob localized by its own
		// statement and assigned after it is recorded; perl restores it when BEGIN ends and refuses the call.
		{`BEGIN { local *X; *X = sub {1} } X 1;`, true},
		// shortcut (classOnly): __CLASS__ is refused only outside a method or a field's initializer, which resolve
		// does not read; perl refuses it ("Cannot use __CLASS__ outside of a method or field initializer expression").
		{"use feature 'class'; no warnings; my $x = __CLASS__;", true},
		// internal/lexer opens a block at a { after a word and a bareword (an indirect object or a filehandle), empty or
		// not unless its first item is followed by , or => (01a1e9a2), where toke.c reads an anonymous hash, so the
		// forest holds no method-call reading of it; resolve finds the word undeclared (method's keyword reading needs
		// the class feature) and leaves no derivation, refusing with reason scope. perl 5.42.0 accepts it as
		// 'foo'->method({}). The fix-up decides no point at foo: method is a keyword, so foo is in no class slot.
		{"method foo {}", false},
		// shortcut (called): the same root after a declared sub whose prototype leaves a term expected (none, $, ;$, _,
		// +, *, @, %), where toke.c's XTERM reads the { as an anonymous hash: internal/lexer opens a block there, so the
		// token table gives the { only PERLY_BRACE_OPEN and resolve, which keeps the call's reading, leaves no
		// derivation. perl and recursive descent accept every row; a first item followed by , or => is an anonymous
		// hash to the lexer and is accepted.
		{"sub x {} x {1};", false},
		{"sub foo; foo {};", false},
		{"sub foo; my $x = foo {1};", false},
		{"sub foo {} foo {1};", false},
		{"sub foo ($); foo {1};", false},
		{"sub foo (;$); foo {1};", false},
		{"sub foo (@); foo {}, 1;", false},
		{"sub foo; foo {1}, 2;", false},
		{"sub foo; foo { %h };", false},
		// the indirect feature is not read, so a word before a variable stays a method with it off (v5.36's bundle);
		// perl refuses it ("Scalar found where operator expected").
		{`use v5.36; no feature "state"; state $x = 1;`, true},
	} {
		if f, _ := Parse(tab, []byte(c.src), scopeOf(c.src)); (f != nil) != c.accepted {
			t.Errorf("%q: accepted %v, pinned %v; the limit has moved, so move the row to the rows perl's verdict holds",
				c.src, f != nil, c.accepted)
		}
	}
}

// countSym is how many leaves named sym the derivations of f hold.
func countSym(t *testing.T, tab *grammar.Tables, f *Forest, sym string) int {
	t.Helper()
	trees, _ := f.Derivations(f.Root, 64)
	n := 0
	for _, tr := range trees {
		for _, l := range leaves(tr) {
			if tab.Symbols[l.Sym].Name == sym {
				n++
			}
		}
	}
	return n
}

// at is a positional scope over src, as the loader gives one (load.Decl): each import from the end of the statement
// written as after, the first such in src, into pkg; lexical marks a use builtin import.
type at struct {
	name, proto, after, pkg string
	lexical                 bool
}

func positional(t *testing.T, src string, imports ...at) Scope {
	t.Helper()
	var scope Scope
	for _, a := range imports {
		i := strings.Index(src, a.after)
		if i < 0 {
			t.Fatalf("%q holds no %q", src, a.after)
		}
		scope.Imports = append(scope.Imports, Import{Name: a.name, Prototype: a.proto, PrototypeKnown: true,
			Lexical: a.lexical, Pos: i + len(a.after), Package: a.pkg})
	}
	return scope
}

// positionalVerdicts holds each row, parsed under its positional scope, to perl 5.42.0's perl -c verdict.
func positionalVerdicts(t *testing.T, rows map[string]bool, imports ...at) {
	t.Helper()
	tab := committedTables(t)
	for src, accepted := range rows {
		if f, ref := Parse(tab, []byte(src), positional(t, src, imports...)); (f != nil) != accepted {
			t.Errorf("%q: accepted %v (%+v), perl 5.42.0 -c accepts %v", src, f != nil, ref, accepted)
		}
	}
}

// TestResolveImportsArePositional: an import applies from its position (M1a §5.5, perigrin: "Lift file-wide:
// positional (Recommended)"), so a call before its use reads as undeclared and one after it as imported; and where the
// file declares a sub of the imported name, whichever came last applies. Each verdict is perl 5.42.0's perl -c, with
// M's foo having no prototype and its nil ().
func TestResolveImportsArePositional(t *testing.T) {
	positionalVerdicts(t, map[string]bool{
		"foo 1;\nuse M qw(foo);\n":         false, // Number found where operator expected
		"use M qw(foo);\nfoo 1;\n":         true,
		"foo 1;\nuse M qw(foo);\nfoo 1;\n": false,
	}, at{"foo", "", "use M qw(foo);", "main", false})
	positionalVerdicts(t, map[string]bool{
		"sub nil {} use M qw(nil); my @x = (nil 1);": false, // the import's () is the later
		"use M qw(nil); sub nil {} my @x = (nil 1);": true,  // the sub's none is the later
	}, at{"nil", "()", "use M qw(nil);", "main", false})
	// A use builtin inside a block applies from its position too; perl 5.42.0's trim is ($).
	positionalVerdicts(t, map[string]bool{
		"{ my @x = (trim 1, 2); use builtin qw(trim); }": false,
		"{ use builtin qw(trim); my @x = (trim 1, 2); }": true,
	}, at{"trim", "($)", "use builtin qw(trim);", "main", true})
}

// TestResolveImportStartsAfterStatementEnd: a word inside the use statement's own argument list is not yet imported,
// since BEGIN runs the import at the statement's end. perl 5.42.0 -c refuses both ("Number found where operator
// expected"), and accepts the import's call after the ;.
func TestResolveImportStartsAfterStatementEnd(t *testing.T) {
	positionalVerdicts(t, map[string]bool{
		"use M qw(foo), foo 1;":        false,
		"use M (foo 1);":               false,
		"use M qw(foo), foo 1; foo 1;": false,
		"use M qw(foo); foo 1;":        true,
	}, at{"foo", "", ";", "main", false})
}

// TestResolveImportSurvivesClosingBrace: a sub a use inside a block imports is a glob's, which perl 5.42.0 keeps past
// the block's }: `{ use M qw(foo); } foo 1;` is accepted.
func TestResolveImportSurvivesClosingBrace(t *testing.T) {
	positionalVerdicts(t, map[string]bool{
		"{ use M qw(foo); } foo 1;":       true,
		"sub f { use M qw(foo); } foo 1;": true,
		"{ foo 1; use M qw(foo); }":       false,
	}, at{"foo", "", "use M qw(foo);", "main", false})
}

// TestResolveLexicalExportEndsAtBlock: a lexical export is in the compiling scope's pad, not a glob, so it ends at the
// } of the block enclosing its use: a bare block's, a sub body's or a control block's. perl 5.42.0 -c refuses each
// row after the block ("Number found where operator expected"), and accepts the call inside it.
func TestResolveLexicalExportEndsAtBlock(t *testing.T) {
	positionalVerdicts(t, map[string]bool{
		"{ use builtin qw(trim); } trim 1;":              false,
		"{ use builtin qw(trim); } my @x = (trim 1, 2);": false,
		"sub f { use builtin qw(trim); } trim 1;":        false,
		"if (1) { use builtin qw(trim); } trim 1;":       false,
		"{ use builtin qw(trim); trim 1; }":              true,
		"{ use builtin qw(trim); { trim 1; } }":          true,
		"use builtin qw(trim); package Q; trim 1;":       true,
	}, at{"trim", "($)", "use builtin qw(trim);", "main", true})
}

// TestResolvePackageExportNotEndedByBlock: a package export is a glob in the importing package, which no block ends:
// on perl 5.42.0 `perl -MO=Deparse -e '{ use List::Util qw(max); } max 1,2'` prints `&max(1, 2);`, and perl -c accepts
// each row.
func TestResolvePackageExportNotEndedByBlock(t *testing.T) {
	positionalVerdicts(t, map[string]bool{
		"{ use M qw(foo); } foo 1;":               true,
		"sub f { use M qw(foo); } foo 1;":         true,
		"if (1) { use M qw(foo); } foo 1;":        true,
		"package P; { use M qw(foo); } P::foo 1;": true,
	}, at{"foo", "", "use M qw(foo);", "main", false})
}

// TestResolvePackageExportNotInOtherPackage: a package export made inside a block is a glob of the package in force at
// its use, so after the block another package does not see it, where the importing package and a qualified call do.
// Each verdict is perl 5.42.0's perl -c (`package P; { use List::Util qw(max); } package Q; max 1,2;` is "Number found
// where operator expected").
func TestResolvePackageExportNotInOtherPackage(t *testing.T) {
	positionalVerdicts(t, map[string]bool{
		"package P; { use M qw(foo); } package Q; foo 1;":    false,
		"package P; { use M qw(foo); } foo 1;":               true,
		"package P; { use M qw(foo); } package Q; P::foo 1;": true,
	}, at{"foo", "", "use M qw(foo);", "P", false})
}

// TestResolveImportPackageInForce: an import applies in the package it is imported into (G4). perl 5.42.0 reads
// `package P; use M::A; package Q; $x = foo / 25 ; # /` as division, Q having no foo; the chart's lexer reads any
// undeclared word's / as a pattern (chart-m1a-branching's), so the rows observe it on `foo 1`, which perl -c refuses
// where foo is undeclared.
func TestResolveImportPackageInForce(t *testing.T) {
	positionalVerdicts(t, map[string]bool{
		"package P; use M qw(foo); package Q; foo 1;":    false,
		"package P; use M qw(foo); foo 1;":               true,
		"package P; use M qw(foo); package Q; P::foo 1;": true,
		"package P { use M qw(foo); } foo 1;":            false,
		"package P { use M qw(foo); } P::foo 1;":         true,
	}, at{"foo", "", "use M qw(foo);", "P", false})
}

// TestResolveImportPackageReentered: re-entering a package restores what was imported into it, and a package between
// never sees it. Each verdict is perl 5.42.0's perl -c.
func TestResolveImportPackageReentered(t *testing.T) {
	positionalVerdicts(t, map[string]bool{
		"package P; use M qw(foo); package Q; package P; foo 1;":    true,
		"package P; use M qw(foo); package Q; foo 1; package P;":    false,
		"package P; use M qw(foo); package main; package P; foo 1;": true,
	}, at{"foo", "", "use M qw(foo);", "P", false})
}

// TestResolveQualifiedCallBeforeUse: a fully qualified call before the use is not decided by the import: it keeps
// every reading, as a qualified name nothing declares does (TestResolveKnownLimits), where after the use the import
// decides it. perl 5.42.0 -c refuses `P::one 1, 2; package P; use M qw(one);` and accepts the call after the use.
func TestResolveQualifiedCallBeforeUse(t *testing.T) {
	tab := committedTables(t)
	const before = "P::one 1, 2; package P; use M qw(one);"
	f, _ := Parse(tab, []byte(before), positional(t, before, at{"one", "($)", "use M qw(one);", "P", false}))
	none, _ := Parse(tab, []byte(before), Scope{})
	if f == nil || none == nil || dump(f) != dump(none) {
		t.Errorf("%q: the import after it decided the qualified call", before)
	}
	const after = "package P; use M qw(one); package main; P::one 1, 2;"
	g, _ := Parse(tab, []byte(after), positional(t, after, at{"one", "($)", "use M qw(one);", "P", false}))
	unscoped, _ := Parse(tab, []byte(after), Scope{})
	if g == nil || unscoped == nil || dump(g) == dump(unscoped) {
		t.Errorf("%q: the import before it did not decide the qualified call; the row above would pin nothing", after)
	}
}

// TestResolveDefinitionNotBeforeUse: a sub a module defines (load.Result.Defined) applies from the end of the use that
// loads it, never before, so `Foo::Bar->new; use M;` keeps the class reading as a qualified name nothing declares
// does. perl 5.42.0, M defining `sub Foo::Bar`: `perl -I. -MO=Deparse -e 'Foo::Bar->new; use M; Foo::Bar->new;'`
// prints `'Foo::Bar'->new;` before the use and `Foo::Bar()->new;` after it.
func TestResolveDefinitionNotBeforeUse(t *testing.T) {
	tab := committedTables(t)
	const before = "Foo::Bar->new; use M;"
	f, _ := Parse(tab, []byte(before), positional(t, before, at{"Foo::Bar", "", "use M;", "main", false}))
	none, _ := Parse(tab, []byte(before), Scope{})
	if f == nil || none == nil || dump(f) != dump(none) {
		t.Errorf("%q: the definition after it decided the qualified name", before)
	}
	const after = "use M; Foo::Bar->new;"
	g, _ := Parse(tab, []byte(after), positional(t, after, at{"Foo::Bar", "", "use M;", "main", false}))
	unscoped, _ := Parse(tab, []byte(after), Scope{})
	if g == nil || unscoped == nil || dump(g) == dump(unscoped) {
		t.Errorf("%q: the definition before it did not decide the qualified name; the row above would pin nothing", after)
	}
}

// TestResolveKeepsKeyDecidedWords: a word whose readings its key already decided (after ->, in a hash subscript,
// before =>) is not collapsed, a declaration of that name or not: Parse's forest is Build's. The name is declared by
// an import, since resolve decides a sub statement's own readings by the signatures feature.
func TestResolveKeepsKeyDecidedWords(t *testing.T) {
	tab := committedTables(t)
	for _, src := range []string{
		"$x->foo;", "$h{foo};", "%h = (foo => 1);", "$x->foo x 3;",
		"use M qw(foo); $x->foo;", "use M qw(foo); $h{foo} x 3;", "use M qw(foo); %h = (foo => 1);", "use M qw(foo); $x->foo x 3;",
	} {
		f, ref := Parse(tab, []byte(src), scopeOf(src))
		if f == nil {
			t.Errorf("%q is refused (%+v); perl accepts it", src, ref)
			continue
		}
		if got, want := dump(f), dump(built(t, src)); got != want {
			t.Errorf("resolve changed the forest of %q:\n%s\nwant:\n%s", src, got, want)
		}
	}
}

// built is src's forest as Build makes it from the chart, before resolve.
func built(t *testing.T, src string) *Forest {
	t.Helper()
	return builtBy(t, recognize.New, src)
}

// builtBy is built with the recognizer mk makes.
func builtBy(t *testing.T, mk func(*grammar.Tables, recognize.Options) *recognize.Recognizer, src string) *Forest {
	t.Helper()
	tab := committedTables(t)
	s, _ := lex.Lex([]byte(src), tab.Tokens)
	l := lex.Linear(s)
	c, err := recognize.Recognize(mk(tab, recognize.Options{}), l)
	if err != nil {
		t.Fatal(err)
	}
	return Build(tab, c, l)
}

// TestResolvePackageScopedSubs: a sub is declared in the package its declaration is in, so a bare name finds only
// the current package's, and a qualified one its own. Each verdict is perl -c's.
func TestResolvePackageScopedSubs(t *testing.T) {
	checkVerdicts(t, []verdict{
		{"package A; sub foo {} package B; foo 1;", false},
		{"package A { sub foo {} } foo 1;", false},
		{"package A; sub foo {} package B; A::foo 1;", true},
		{"package A { sub foo {} foo 1; }", true},
		{"sub foo {} { package A; } foo 1;", true},
		{"package A; sub foo {} package main; package A; foo 1;", true},
		{"sub main::foo {} foo 1;", true},
		{"sub foo {} ::foo 1;", true},
		{"sub A::foo {} package A; foo 1;", true},
	})
}

// TestResolveEmptyScope: with no imports, nil or empty, resolve runs without panic and the file's own declarations
// still act.
func TestResolveEmptyScope(t *testing.T) {
	tab := committedTables(t)
	for _, scope := range []Scope{{}, {Imports: []Import{}}} {
		for _, c := range []verdict{{"", true}, {"print 1;", true}, {"sub foo {} foo 1;", true}, {"foo 1;", false}} {
			if f, _ := Parse(tab, []byte(c.src), scope); (f != nil) != c.accepted {
				t.Errorf("%q with %+v: accepted %v, want %v", c.src, scope, f != nil, c.accepted)
			}
		}
	}
}

// TestResolveKeepsCorpusAccepted: resolve refuses no labelled file that the pinned perl (labels/in-tree.txt,
// labels/t1.txt), recursive descent following use statements as the ratchet's verdict side does, and recognition all
// accept: the Guacamole cases, std5k.pl, edit5k.pl and T1 (T1_CORPUS, else the in-tree copy). Each file's scope is
// parse.Imports over the same use-resolving tree, the labels' PERL5LIB on its path.
func TestResolveKeepsCorpusAccepted(t *testing.T) {
	tab := committedTables(t)
	repo := filepath.Join("..", "..", "..")
	t1 := os.Getenv("T1_CORPUS")
	if t1 == "" {
		t1 = filepath.Join(repo, "testdata", "perlonjava", "unit")
	}
	stubs := filepath.Join(repo, "internal", "chart", "testdata", "guacamole", "stubs")
	checked := 0
	for _, c := range []struct{ labels, root, lib string }{{"in-tree.txt", repo, stubs}, {"t1.txt", t1, ""}} {
		for _, rel := range acceptedLabels(t, filepath.Join("..", "testdata", "labels", c.labels)) {
			p := filepath.Join(c.root, filepath.FromSlash(rel))
			src, err := os.ReadFile(p)
			if err != nil {
				t.Fatalf("%s (%s names it): %v", p, c.labels, err)
			}
			if built(t, string(src)) == nil {
				continue // recognition refuses it: not resolve's
			}
			dirs := []string{filepath.Dir(p)}
			if c.lib != "" {
				dirs = append(dirs, c.lib)
			}
			root := parse.ParseWithLoader(src, parse.DirLoader(dirs...))
			if refusedAnywhere(root) {
				continue // recursive descent refuses it
			}
			checked++
			if f, ref := Parse(tab, src, Scope{Imports: rdImports(parse.Imports(root))}); f == nil {
				t.Errorf("%s is refused at byte %d (%s); perl and recursive descent accept it", p, ref.Byte, ref.Reason)
			}
		}
	}
	t.Logf("checked %d files", checked)
	if checked < 1400 {
		t.Errorf("checked %d files; the in-tree and T1 labels name over 1,400 that perl, recursive descent and recognition accept", checked)
	}
}

// acceptedLabels is the paths a label file says the pinned perl accepts.
func acceptedLabels(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, line := range strings.Split(string(data), "\n") {
		if name, label, _ := strings.Cut(line, "\t"); label == "accept" {
			out = append(out, name)
		}
	}
	return out
}

// refusedAnywhere is whether any node of n's tree is a refusal, recursive descent's verdict.
func refusedAnywhere(n *parse.Node) bool {
	return n.Refused() || slices.ContainsFunc(n.Children, refusedAnywhere)
}

// TestResolveFeatures: a feature-gated keyword keeps its keyword readings only where its feature is in force at its
// byte, and a plain word's only where it is not (keywords.c's FEATURE_*_IS_ENABLED, yyl_just_a_word); field, method
// and ADJUST with the class feature on croak outside a class (croak_kw_unless_class); a sub's signature reading needs
// the signatures feature (yyl_sub's is_sigsub). Each verdict is the pinned perl -c's.
func TestResolveFeatures(t *testing.T) {
	checkVerdicts(t, []verdict{
		// with the feature off each is a word, and an undeclared word before a term: "Number found where operator expected"
		{"try 1;", false}, {"catch 1;", false}, {"finally 1;", false}, {"defer 1;", false}, {"given 1;", false},
		{"when 1;", false}, {"default 1;", false}, {"break 1;", false}, {"state 1;", false}, {"__SUB__ 1;", false},
		{"field 1;", false}, {"method 1;", false}, {"class 1;", false}, {"ADJUST 1;", false}, {"__CLASS__ 1;", false},
		{"any 1;", false}, {"all 1;", false}, {"fc 1;", false}, {"evalbytes 1;", false},
		{"state $x :Foo(1) = 2;", false}, {"$y = 1 when $x;", false}, {"given ($x) { 1 }", false},
		{"given ($x) { default { 1 } }", false}, {"try { 1 } catch ($e) { 2 }", false},
		// and declared, or where no term follows, the word perl accepts
		{"sub try {} try 1;", true}, {"open(try, \"/dev/null\");", true}, {"foo(catch, 1);", true},
		{"state $x = 1;", true}, {"field $x;", true}, {"my $c = method { 1 };", true},
		{"use feature 'try'; no feature 'try'; try 1;", false},
		// with the feature on each is the keyword only
		{`use feature "try"; foo(try, 1);`, false},
		{`use feature "class"; no warnings; my $x = method;`, false},
		{`use feature "try"; try 1;`, false},
		{`use feature 'try'; sub try {} try *{$x};`, false},
		{`use feature "try"; catch ($e);`, false},
		{`use feature "try"; my $x = try(1);`, false},
		// where toke.c forces a name it looks up no keyword, its feature on or off
		{`use feature "try"; $x->catch(1); sub catch ($x) {} Foo->try(1); &try(1); %h = (try => 1); $h{try}; *try = \1;`, true},
		{"use feature 'class'; no warnings; class Foo { method class { 1 } }", true},
		{`use feature "try"; no warnings; try { 1 } catch ($e) { 2 }`, true},
		{`use feature "defer"; no warnings; defer { 1 }`, true},
		{`use feature "keyword_any"; no warnings; my @a; my $x = any { $_ } @a;`, true},
		{`use v5.38; use experimental "class"; class C { field $x; method m { 1 } ADJUST { 1 } }`, true},
		// a version's bundle: switch from 5.9.5 to 5.34, state from 5.9.5, try from 5.39
		{"use v5.10; given (1) { when (1) { 1 } default { 1 } }", true},
		{"use v5.36; given (1) { }", false},
		{"use v5.36; state $x = 1;", true},
		{"use 5.010; state $x = 1;", true},
		{"use v5.9.5; my $x = state;", false}, {"use v5.9.4; my $x = state;", true}, {"use 5.009005; state $x = 1;", true},
		{"use feature ':5.10'; state $x = 1;", true},
		{"use v5.40; try { 1 } catch ($e) { 2 }", true},
		{"use v5.36; try { 1 } catch ($e) { 2 }", false},
		{"use feature 'switch'; no feature; given (1) {}", false},
		{"use feature ':all'; my $x = fc \"a\";", true},
		{"use v5.36; my $x = __SUB__;", true},
		// the class feature's keywords outside a class: "Cannot 'field' outside of a 'class'"
		{"use feature 'class'; no warnings; field $x;", false},
		{"use feature 'class'; no warnings; method m { 1 }", false},
		{"use feature 'class'; no warnings; my $c = method { 1 };", false},
		{"use feature 'class'; no warnings; ADJUST { 1 }", false},
		{"use feature 'class'; no warnings; class Foo { field $x; }", true},
		{"use feature 'class'; no warnings; class Foo v1.2.3;", true},
		{"use feature 'class'; no warnings; class Foo { method m { 1 } }", true},
		{"use feature 'class'; no warnings; class Foo { method m { my $c = method { 1 }; } }", true},
		{"use feature 'class'; no warnings; class Foo { ADJUST { 1 } }", true},
		{"use feature 'class'; no warnings; class Foo { package Bar; method m {} }", false},
		{"use feature 'class'; no warnings; class Foo {} package Foo; method m {}", true}, // the stash is a class's
		// with the feature off they are words, outside a class too: method foo; is foo->method
		{"method foo;", true},
		{"ADJUST { 1 }", true},
		// a signature after an attribute list needs the feature
		{"sub f :lvalue ($x) {}", false},
		{"sub f :prototype($) ($x) {}", false},
		// toke.c reads an attribute's argument only where ( follows its name directly
		{"sub f :Foo (bar) {}", false},
		{"my $x :shared ($y);", false},
		{"sub f :prototype ($) {}", false},
		{"sub f :lvalue prototype ($) {}", false},
		// the sub after a conditional's : is no attribute's name, so its ( may stand off: Carp, File::Path, Tie::RefHash
		{"my $u; *X = $u ? sub () { 1 } : sub () { 0 };", true},
		{"my $u; my $x = $u ? 1 : $u ? sub ($) { 1 } : sub ($$) { 0 };", true},
		{"use v5.36; my $u; my $x = $u ? 1 : sub ($x) { 0 };", true},
		{"my $u; my $x = $u ? 1 : sub :lvalue ($) { 0 };", false},
		{"sub f :prototype ($x) {}", false},
		{"sub f :prototype($) {}", true},
		{"my $s = sub :prototype($) {1};", true},
		// a use or a BEGIN block that turns no feature on leaves each as it was, so its keywords read as words; one that
		// turns some on needs the loader (TestFeatureKnownAtGatedConstruct)
		{"BEGIN { 1 } try { 1 } catch ($e) { 2 }", false},
		{"use POSIX (); try { 1 } catch ($e) { 2 }", false},
		{"use Data::Dumper; class Foo { field $x; }", false},
		{"use strict; use warnings; use constant X => 1; try 1;", false},
		{"use Carp; try 1;", false},
		{"use Carp; sub try {} try 1;", true},
		{"use POSIX; state 1;", false},
		{"use POSIX; state $x = 1;", true},
		{"use Carp; given 1;", false},
		{"use Carp; method 1;", false},
		// a BEGIN that opens no block is a hash key or a method's name
		{"my %h = (BEGIN => 1); try 1;", false},
		{"Foo->BEGIN; try 1;", false},
		{"use v5.36; sub f :lvalue ($x) {}", true},
		{"use feature 'signatures'; sub f :lvalue ($x) {}", true},
		{"use experimental 'signatures'; sub f :lvalue ($x) {}", true},
	})
}

// TestResolveFeaturesOpaqueImportLimit pins a limit: perl.git's Test-Simple t/regression/10-set_and_dne.t calls
// `field first => 42;`, field a sub Test2::Bundle::Extended exports through an import list parse.Imports cannot read,
// so resolve takes field's word reading for an undeclared word, which refuses it there, where perl accepts the file.
func TestResolveFeaturesOpaqueImportLimit(t *testing.T) {
	src, err := os.ReadFile(filepath.Join(perl5Root(), "cpan", "Test-Simple", "t", "regression", "10-set_and_dne.t"))
	if err != nil {
		t.Skip(err)
	}
	if f, _ := Parse(committedTables(t), src, Scope{Imports: rdImports(parse.Imports(parse.ParseWithLoader(src, parse.DirLoader())))}); f != nil {
		t.Error("10-set_and_dne.t is accepted; the limit is gone, so drop this test")
	}
}

// perl5Root is PERL5_CORPUS when set, else the development machine's perl5 tree, as the chart package reads it.
func perl5Root() string {
	if r := os.Getenv("PERL5_CORPUS"); r != "" {
		return r
	}
	return "/opt/corpora/perl5"
}

// TestResolveFeaturesPrototypeNotRefused: without the signatures feature a parenthesised list straight after a sub's
// name is a prototype, which perl -c accepts; only one after an attribute list is refused.
func TestResolveFeaturesPrototypeNotRefused(t *testing.T) {
	checkVerdicts(t, []verdict{
		{"sub f ($x) {}", true},
		{"sub f ($x = 1) {}", true},
		{"sub f :lvalue ($x) {}", false},
		{"use v5.36; sub f :lvalue ($x) {}", true},
	})
}

// TestResolveFeaturesLexicalScope: a use or no feature statement holds to the end of its block, as perl's hints do.
func TestResolveFeaturesLexicalScope(t *testing.T) {
	checkVerdicts(t, []verdict{
		{"{ use v5.36; } sub f :lvalue ($x) {}", false},
		{"use v5.36; { no feature 'signatures'; } sub f :lvalue ($x) {}", true},
		{"{ use v5.36; sub f :lvalue ($x) {} }", true},
		{"use v5.36; { no feature 'signatures'; sub f :lvalue ($x) {} }", false},
	})
}

// TestResolveClassScopeEnds: a class holds where its package does: over its block, or from its statement to the end
// of the enclosing block or the next package statement.
func TestResolveClassScopeEnds(t *testing.T) {
	const on = "use v5.38; use experimental 'class'; "
	checkVerdicts(t, []verdict{
		{on + "class Foo { } method m {}", false},
		{on + "{ class Foo; } method m {}", false},
		{on + "class Foo; package Bar; method m {}", false},
		{on + "class Foo; method m {}", true},
	})
}

// TestResolveFeaturesKeepCorpusAccepted: resolve refuses no Guacamole case (each under `use feature ':5.36'`) or
// std5k.pl that the pinned perl (labels/in-tree.txt) and recognition accept.
func TestResolveFeaturesKeepCorpusAccepted(t *testing.T) {
	tab := committedTables(t)
	repo := filepath.Join("..", "..", "..")
	stubs := filepath.Join(repo, "internal", "chart", "testdata", "guacamole", "stubs")
	checked := 0
	for _, rel := range acceptedLabels(t, filepath.Join("..", "testdata", "labels", "in-tree.txt")) {
		if !strings.Contains(rel, "/guacamole/") && !strings.HasSuffix(rel, "/std5k.pl") {
			continue
		}
		p := filepath.Join(repo, filepath.FromSlash(rel))
		src, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if built(t, string(src)) == nil {
			continue // recognition refuses it: not resolve's
		}
		checked++
		scope := Scope{Imports: rdImports(parse.Imports(parse.ParseWithLoader(src, parse.DirLoader(filepath.Dir(p), stubs))))}
		if f, ref := Parse(tab, src, scope); f == nil {
			t.Errorf("%s is refused at byte %d (%s); perl accepts it", p, ref.Byte, ref.Reason)
		}
	}
	t.Logf("checked %d files", checked)
	if checked < 700 {
		t.Errorf("checked %d files; the labels name over 700 Guacamole cases and std5k.pl that perl and recognition accept", checked)
	}
}

// TestResolveAlwaysMainNames: gv.c's S_gv_is_in_main puts ENV, INC, ARGV, ARGVOUT, SIG, STDIN, STDOUT, STDERR and _
// in main from every package, so a sub of one of those names declared in Foo is main's. Each name's main-ness is what
// perl -c gives on both cross-package rows. inMain is internal/lexer's copied word for word, and agrees with it: the
// lexer reads `*^R` after a word as a glob only when the word names a declared sub, so a sub declared in Foo is read
// from main exactly when the lexer's inMain holds.
func TestResolveAlwaysMainNames(t *testing.T) {
	names := []struct {
		n    string
		main bool
	}{
		{"ENV", true}, {"INC", true}, {"ARGV", true}, {"ARGVOUT", true}, {"SIG", true}, {"STDIN", true},
		{"STDOUT", true}, {"STDERR", true}, {"_", true},
		{"X", false}, {"ENVX", false}, {"env", false}, {"_x", false}, {"STDIN2", false},
	}
	var rows []verdict
	for _, c := range names {
		n := c.n
		rows = append(rows, verdict{"package Foo; sub " + n + " {1} package main; " + n + " 1;", c.main},
			verdict{"sub " + n + " {1} package Foo; " + n + " 1;", c.main},
			verdict{"package Foo; sub " + n + " {1} " + n + " 1;", true})
	}
	checkVerdicts(t, rows)
	for _, c := range names {
		n := c.n
		src := "package Foo; sub " + n + " {1} package main; " + n + " *^R;"
		toks := lexer.Tokenize([]byte(src))
		glob := slices.ContainsFunc(toks, func(tk lexer.Token) bool { return src[tk.Start:tk.End] == "^R" })
		if glob != inMain(n) {
			t.Errorf("%s: the lexer reads it in main %v, the chart's inMain %v", n, glob, inMain(n))
		}
	}
	if !inMain("") || !inMain("1") || !inMain("^W") || inMain("Foo") {
		t.Error("inMain: the empty name and names not opening as an identifier are main's, an identifier is not")
	}
}

// TestResolveAlwaysMainGlobImport: a BEGIN-time glob assignment of an always-main name puts the sub in main from
// every package (gv.c's S_gv_is_in_main), so the call is accepted wherever it is made. A name that is not always-main
// stays in the package that made it, a qualified name stays where it names, and a local glob is restored when the
// BEGIN block ends, so perl refuses those rows ("Number found where operator expected"). G2's row (input 01a1f051)
// is accepted where perl refuses it, pinned here so this test sees it move. Each verdict is the pinned perl -c's.
func TestResolveAlwaysMainGlobImport(t *testing.T) {
	checkVerdicts(t, []verdict{
		{`package Foo; BEGIN { *STDOUT = sub {1} } STDOUT 1;`, true},
		{`package Foo; BEGIN { *_ = sub {1} } _ 1;`, true},
		{`package Foo; BEGIN { *ENV = sub ($) {1} } ENV 1, 2;`, true},
		{`package Foo; BEGIN { *STDOUT = sub {1} } package main; STDOUT 1;`, true},
		{`package Foo; BEGIN { *STDOUT = sub {1} } package Bar; STDOUT 1;`, true},
		{`package Foo; BEGIN { *X = sub {1} } package main; X 1;`, false},
		{`package Foo; BEGIN { *Foo::STDOUT = sub {1} } STDOUT 1;`, false},
		{`package Foo; BEGIN { local *STDOUT = sub {1} } STDOUT 1;`, false},
		{`package Foo; BEGIN { local *ENV = sub {1} } package main; ENV 1;`, false},
		{`BEGIN { local *X = sub {1} } X 1;`, false},
		{`BEGIN { local $x = 1; *X = sub {1} } X 1;`, true},
	})
	// G2 (01a1f051): perl refuses each ("Number found where operator expected"); the chart accepts each, the second
	// through a glob assigned in a local value.
	for _, src := range []string{`BEGIN { *X = sub {1} } package Foo; X 1;`, `BEGIN { local $x = *Y = sub ($) {1} } package Foo; Y 1, 2;`} {
		if f, _ := Parse(committedTables(t), []byte(src), scopeOf(src)); f == nil {
			t.Errorf("%q is refused; G2 is fixed, so move it to the rows above as refused", src)
		}
	}
}

// TestResolveOurSubAlwaysMain: an our sub is its package's sub, an always-main name included (&Foo::ENV), with a
// lexical alias to the end of its block, which reaches across a package statement. Outside the block a bare
// always-main name reads main's, which has none, so perl -c refuses those rows ("Number found where operator
// expected"). Each verdict is the pinned perl -c's.
func TestResolveOurSubAlwaysMain(t *testing.T) {
	checkVerdicts(t, []verdict{
		{`{ package Foo; our sub ENV {1} } ENV 1;`, false},
		{`{ package Foo; our sub STDOUT {1} } STDOUT 1;`, false},
		{`package Foo; { our sub ENV {1} } package main; ENV 1;`, false},
		{`package Foo; { our sub STDOUT ($) {1} } package Bar; STDOUT 1, 2;`, false},
		{`package Foo; { our sub ENV ($) {1} } ENV 1, 2;`, false},
		{`package Foo; { our sub ENV ($) {1} ENV 1, 2; }`, true},
		{`package Foo; { our sub ENV ($) {1} } Foo::ENV 1, 2;`, true},
		{`package Foo; { our sub X ($) {1} } X 1, 2;`, true},
		{`package Foo; our sub X ($) {1} package Bar; X 1, 2;`, true},
		{`package Foo; { our sub X ($) {1} package Bar; X 1, 2; }`, true},
		// a declared sub elsewhere does not hide an import of its name into main, by a BEGIN glob, a required file or
		// a module: perl and recursive descent accept each
		{`BEGIN { *ENV = \&CORE::length } { package Foo; our sub ENV {1} } ENV 1, 2;`, true},
		{`BEGIN { *ENV = \&CORE::length } { package Foo; our sub ENV {1} } ENV 1;`, true},
		{`BEGIN { require "./h.pl" } { package Foo; our sub STDOUT {1} } STDOUT 1;`, true},
		{`package Foo; BEGIN { *ENV = \&CORE::length } { our sub ENV {1} } ENV 1, 2;`, true},
		{`package Foo; BEGIN { *ENV = \&CORE::length } { our sub ENV {1} } ENV 1;`, true},
		{`package Foo; BEGIN { *ENV = sub ($) {1} } { our sub ENV {1} } ENV 1, 2;`, true},
		{`package Foo; BEGIN { *ENV = sub ($) {1} } { our sub ENV {1} } ENV 1;`, true},
		{`package Foo; BEGIN { *ENV = sub {1} } { our sub ENV {1} } ENV 1, 2;`, true},
		{`package Foo; BEGIN { *ENV = sub {1} } { our sub ENV {1} } ENV 1;`, true},
		{`package Foo; BEGIN { *STDOUT = \&CORE::push } { our sub STDOUT ($) {1} } package Bar; my @a; STDOUT @a, 1;`, true},
		{`package Foo; BEGIN { *STDOUT = \&CORE::push } { our sub STDOUT ($) {1} } package main; my @a; STDOUT @a, 1;`, true},
		{`package Foo; BEGIN { *STDOUT = sub {1} } { our sub STDOUT {1} } STDOUT 1;`, true},
		{`package Foo; BEGIN { require "./h.pl" } { our sub STDOUT {1} } STDOUT 1;`, true},
		{`package Foo; { our sub ENV {1} } BEGIN { *ENV = sub ($) {1} } ENV 1, 2;`, true},
		{`use E; { package Foo; our sub ENV {1} } ENV 1;`, true},
		{`BEGIN { *X = \&CORE::length } { package Foo; sub X {1} } X 1;`, true},
		{`use M qw(foo); { package Foo; sub foo {1} } foo 1;`, true},
		// and an import into Foo, or Foo's own glob, is not main's: perl refuses both
		{`package Foo; BEGIN { *X = \&CORE::length } { our sub X {1} } package main; X 1;`, false},
		{`package Foo; use E; { our sub ENV {1} } ENV 1;`, false},
	})
}

// TestResolveAlwaysMainRequiredAndLocal: a required file's sub of an always-main name is main's whichever package
// requires it, and a glob assignment nested in the value of a local $x = ... is not localized, so perl -c accepts
// both; a local glob's own assignment is restored when the BEGIN block ends ("Number found where operator
// expected"). h.pl and hg.pl are in testModules. Each verdict is the pinned perl -c's.
func TestResolveAlwaysMainRequiredAndLocal(t *testing.T) {
	checkVerdicts(t, []verdict{
		{`package Foo; BEGIN { require "./h.pl" } STDOUT 1;`, true},
		{`package Foo; BEGIN { require "./h.pl" } package Bar; STDOUT 1;`, true},
		{`package Foo; BEGIN { require "./hg.pl" } STDOUT 1;`, true},
		{`BEGIN { local $x = *ENVX = sub ($) {1} } ENVX 1, 2;`, true},
		{`BEGIN { local $x = (*ENVX = sub ($) {1}) } ENVX 1, 2;`, true},
		{`BEGIN { local *X = *Y = sub {1} } Y 1;`, true},
		{`BEGIN { local *X = sub {1} } X 1;`, false},
		{`BEGIN { local *X = *Y = sub {1} } X 1;`, false},
	})
}

// TestRDAlwaysMainGlobImport: recursive descent, which reads parse.Imports as the chart does, keys an always-main
// glob alias and an always-main sub declared in any package in main, as perl does, so whichever came last holds the
// prototype, but an our sub in the package that declares it. Each verdict is the pinned perl -c's: the glob-then-sub
// rows are refused ("Array found where operator expected", "Number found where operator expected") because the sub
// declared after the alias replaces it, and the our sub called from Bar because Bar's STDOUT is main's.
func TestRDAlwaysMainGlobImport(t *testing.T) {
	for _, r := range []verdict{
		{`package Foo; BEGIN { *STDOUT = \&CORE::push } my @a; STDOUT @a, 1;`, true},
		{`package Foo; BEGIN { *ENV = \&CORE::length } ENV 1, 2;`, true},
		{`package Foo; BEGIN { *STDOUT = \&CORE::push } package main; my @a; STDOUT @a, 1;`, true},
		{`package Foo; sub STDOUT () {1} BEGIN { *STDOUT = \&CORE::push } my @a; STDOUT @a, 1;`, true},
		{`package Foo; sub ENV () {1} BEGIN { *ENV = \&CORE::length } ENV 1, 2;`, true},
		{`package Foo; BEGIN { *STDOUT = \&CORE::push } sub STDOUT () {1} my @a; STDOUT @a, 1;`, false},
		{`package Foo; BEGIN { *ENV = \&CORE::length } sub ENV () {1} ENV 1, 2;`, false},
		// an our sub is qualified explicitly, so an always-main name stays the package's
		{`package Foo; our sub ENV ($) {1} Foo::ENV 1, 2;`, true},
		{`package Foo; { our sub STDOUT ($) {1} } package Bar; STDOUT 1, 2;`, false},
	} {
		if refused := refusedAnywhere(parse.Parse([]byte(r.src))); refused == r.accepted {
			t.Errorf("recursive descent refuses %q: %v; perl accepts it: %v", r.src, refused, r.accepted)
		}
	}
}

// TestResolveAlwaysMainExporterImport: Exporter assigns a qualified glob (*{"Foo::ENV"}), so an always-main name it
// exports into Foo stays Foo's, and a bare call there reads main's, which has none: perl -c refuses both
// ("Number found where operator expected"). E is in testModules.
func TestResolveAlwaysMainExporterImport(t *testing.T) {
	checkVerdicts(t, []verdict{
		{`package Foo; use E; ENV 1;`, false},
		{`package Foo; use E; STDOUT 1;`, false},
		{`use E; ENV 1;`, true},
		{`package Foo; use E; Foo::ENV 1;`, true},
	})
}

// TestResolveSayWithoutFeatureIsPlainWord: with the say feature off, perl 5.42.0 reads `say` as a plain word, so
// `say 1;` and `say "x";` are syntax errors ("Number found where operator expected") and the chart refuses them.
func TestResolveSayWithoutFeatureIsPlainWord(t *testing.T) {
	for _, src := range []string{`say 1;`, `say "x";`} {
		if f, _ := Parse(committedTables(t), []byte(src), scopeOf(src)); f != nil {
			t.Errorf("%q is accepted; perl 5.42.0 refuses it, say being a plain word", src)
		}
	}
}
