// ABOUTME: The loader's compile-time effects: BEGIN blocks, use if, and a loaded file's own top-level requires.
// ABOUTME: Each perl reading is observed on perl 5.42.0 with perl -MO=Deparse,-p, the one-liner kept in the test's comment.

package load

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"tamarou.com/pvm/internal/chart/recognize"
)

// helper is a required file as perl's suite writes one: no package, a plain sub and a prototyped one.
const helper = "sub foo { 1 }\nsub bar ($) { 1 }\n1;\n"

// endOf is the byte after the first occurrence of s in src.
func endOf(t *testing.T, src, s string) int {
	t.Helper()
	i := strings.Index(src, s)
	if i < 0 {
		t.Fatalf("%q not in %q", s, src)
	}
	return i + len(s)
}

// TestLoaderBeginRequireAppliesAtBlockEnd: `BEGIN { require './t.pl' }` declares t.pl's subs, with their prototypes,
// from the block's }, in the package in force. perl 5.42.0, t.pl declaring `sub foo`: `perl -MO=Deparse,-p -e '$y =
// foo / 25 ; # /; 1' -e 'BEGIN { require "./t.pl" } $x = foo / 25 ; # /; 1'` reads `('foo' / 25)` before the block
// and `foo(/ 25 ; # /)` after it.
func TestLoaderBeginRequireAppliesAtBlockEnd(t *testing.T) {
	dir := modules(t, map[string]string{"t.pl": helper})
	src := "package P;\nfoo(1);\nBEGIN { require './t.pl' }\nfoo(2);\n"
	res := LoadINC([]byte(src), inDir(dir))
	wantProto(t, res, "foo", "")
	wantProto(t, res, "bar", "($)")
	end := endOf(t, src, "BEGIN { require './t.pl' }")
	for _, name := range []string{"foo", "bar"} {
		if d := only(t, res, name); d.Pos != end || d.Package != "P" || d.Module != "./t.pl" {
			t.Errorf("%s: at %d in %s from %q, want %d in P from ./t.pl", name, d.Pos, d.Package, d.Module, end)
		}
	}
	if len(res.Unread) != 0 || len(res.Skipped) != 0 {
		t.Errorf("unread %+v, skipped %+v; want none", res.Unread, res.Skipped)
	}
}

// TestLoaderBeginRequireNotBeforeBlockEnd: the fact does not reach a call before the block or inside it: its position
// is the block's }, past both. perl 5.42.0: `perl -MO=Deparse,-p -e 'BEGIN { $x = foo / 25 ; # /; 1' -e ' require
// "./t.pl" }'` reads `($x = ('foo' / 25))` inside the block, before and after the require alike.
func TestLoaderBeginRequireNotBeforeBlockEnd(t *testing.T) {
	dir := modules(t, map[string]string{"t.pl": helper})
	src := "foo(1);\nBEGIN { foo(2); require './t.pl'; foo(3) }\nfoo(4);\n"
	res := LoadINC([]byte(src), inDir(dir))
	d := only(t, res, "foo")
	for _, call := range []string{"foo(1)", "foo(2)", "foo(3)"} {
		if at := strings.Index(src, call); d.Pos <= at {
			t.Errorf("foo applies from %d, at or before %s at %d", d.Pos, call, at)
		}
	}
	if at := strings.Index(src, "foo(4)"); d.Pos > at || d.Pos != endOf(t, src, "foo(3) }") {
		t.Errorf("foo applies from %d, want the block's end, before foo(4) at %d", d.Pos, at)
	}
}

// TestLoaderRuntimeRequireGivesNothing: a top-level `require './t.pl';` in the parsed file gives nothing, and the file
// is not read. perl 5.42.0: `perl -MO=Deparse,-p -e 'require "./t.pl"; $x = foo / 25 ; # /; 1'` reads `($x = ('foo' /
// 25))`.
func TestLoaderRuntimeRequireGivesNothing(t *testing.T) {
	dir := modules(t, map[string]string{"t.pl": helper})
	res := Load([]byte("require './t.pl';\nfoo(1);\n{ require './t.pl'; }\n"), dir)
	if len(res.Decls) != 0 || len(res.Unread) != 0 || slices.Contains(res.Loaded, "./t.pl") {
		t.Errorf("a run-time require: decls %+v, unread %+v, loaded %v; want nothing", res.Decls, res.Unread, res.Loaded)
	}
}

// TestLoaderRequireInSubOrEvalGivesNothing: a require in a sub body or a string eval in the parsed file gives nothing,
// and a sub declared in a BEGIN block does not run there. perl 5.42.0: `perl -MO=Deparse,-p -e 'sub g { require
// "./t.pl" } eval q{require "./t.pl"}; $x = foo / 25 ; # /; 1'` reads `($x = ('foo' / 25))`.
func TestLoaderRequireInSubOrEvalGivesNothing(t *testing.T) {
	dir := modules(t, map[string]string{"t.pl": helper})
	res := Load([]byte("sub g { require './t.pl' }\neval q{require './t.pl'};\nBEGIN { sub h { require './t.pl' } }\nfoo(1);\n"), dir)
	if len(res.Decls) != 0 || len(res.Unread) != 0 || len(res.Skipped) != 0 || slices.Contains(res.Loaded, "./t.pl") {
		t.Errorf("decls %+v, unread %+v, skipped %+v, loaded %v; want nothing", res.Decls, res.Unread, res.Skipped, res.Loaded)
	}
}

// TestLoaderEvalRequiresPath: a required file's subs are there after an eval that holds the require alone, in a file that
// cannot die. perl 5.42.0 compiles `my $x = pl1 3;` after it.
func TestLoaderEvalRequiresPath(t *testing.T) {
	dir := modules(t, map[string]string{"x.pl": "sub pl1 ($) {1}\n1;\n"})
	res := LoadINC([]byte("BEGIN { eval { require './x.pl' } }\nmy $x = pl1 3;\n"), INC{Cwd: dir})
	wantProto(t, res, "pl1", "($)")
	if len(res.Unread) != 0 {
		t.Errorf("unread %+v; want nothing", res.Unread)
	}
}

// TestLoaderGuardedBeginRequireIsUnknown: a require guarded in a BEGIN block, by a modifier, a block or an eval, is
// not read: the block is skipped with the reason and unread from its end, so a word after it cannot be known (residual
// G3). perl 5.42.0: `perl -MO=Deparse,-p -e 'BEGIN { require "./t.pl" if $ENV{NOPE} } $x = foo / 25 ; # /; 1'` reads
// `($x = ('foo' / 25))`, the BEGIN block deparsing as `($ENV{'NOPE'} and (require './t.pl'))`.
func TestLoaderGuardedBeginRequireIsUnknown(t *testing.T) {
	dir := modules(t, map[string]string{"t.pl": helper})
	for src, why := range map[string]string{
		"BEGIN { require './t.pl' if $ENV{NOPE} }\n":            "guarded by if",
		"BEGIN { unless ($x) { require './t.pl' } }\n":          "under unless",
		"BEGIN { eval { require './t.pl'; 1 } or die; }\n":      "not its statement's own",
		"BEGIN { $ENV{NOPE} and require './t.pl'; }\n":          "not its statement's own",
		"BEGIN { Foo->import(1) if $x }\n":                      "guarded by if",
		"BEGIN { eval 'sub foo {1}'; }\n":                       "a string eval",
		"BEGIN { do './t.pl' if $x; }\n":                        "guarded by if",
		"BEGIN { no strict 'refs'; *{'main::foo'} = sub {} }\n": "a computed glob",
	} {
		res := Load([]byte(src+"foo(1);\n"), dir)
		end := endOf(t, src, "}\n") - 1
		u := unread(res, "BEGIN")
		if len(res.Decls) != 0 || len(u) != 1 || u[0].Pos != end || !strings.Contains(u[0].Reason, why) {
			t.Errorf("%q: decls %+v, unread %+v; want it unread from %d saying %q", src, res.Decls, res.Unread, end, why)
		}
		if len(res.Skipped) != 1 || res.Skipped[0].Line != 1 || !strings.Contains(res.Skipped[0].Reason, why) {
			t.Errorf("%q: skipped %+v, want the block at line 1 saying %q", src, res.Skipped, why)
		}
	}
}

// TestLoaderBeginRequireMissingFileUnread: a BEGIN block's require of a file not found on @INC is unread with the
// reason, never a name with no prototype. (A ./ file not found in the working directory is perl's Can't locate,
// TestLoaderDotPathsFromWorkingDirectory's.)
func TestLoaderBeginRequireMissingFileUnread(t *testing.T) {
	res := Load([]byte("BEGIN { require 'nope.pl' }\nfoo(1);\n"), t.TempDir())
	u := unread(res, "nope.pl")
	if len(res.Decls) != 0 || len(u) != 1 || u[0].Name != "" || u[0].Reason != notFound {
		t.Errorf("decls %+v, unread %+v; want nope.pl unread, not found", res.Decls, res.Unread)
	}
	if len(res.Skipped) != 0 {
		t.Errorf("skipped %+v; the block was read, its file not found", res.Skipped)
	}
}

// TestLoaderGlobAliasInBegin: `BEGIN { *foo = \&bar }` declares foo with bar's prototype, where bar is a sub the file
// declares before the block, CORE's, or an import in scope; `*v = \$x` declares nothing; an alias whose target is not
// known is declared with its prototype unknown and unread. perl 5.42.0: `perl -MO=Deparse,-p -e 'sub bar ($) {1}
// BEGIN { *foo = \&bar } $y = foo 1, 2;'` reads `(($y = &foo(1)), '???')`, and with sub bar after the block, `perl
// -MO=Deparse,-p -e 'BEGIN { *foo = \&bar } $y = foo / 25 ; # /;' -e 'sub bar ($) {1}'` reads `&foo(/ 25 ; # /)`.
func TestLoaderGlobAliasInBegin(t *testing.T) {
	src := "use List::Util qw(first);\nsub bar ($) { 1 }\nBEGIN { *foo = \\&bar; *qux = \\&CORE::lc; *fst = \\&first; *v = \\$x; *w = \\&later; *g = *bar }\nsub later ($$) { 1 }\n"
	res := Load([]byte(src))
	wantProto(t, res, "foo", "($)")
	wantProto(t, res, "qux", "(_)")
	wantProto(t, res, "fst", "(&@)")
	wantProto(t, res, "g", "($)")
	if len(decls(res, "v")) != 0 {
		t.Errorf("v: %+v, want nothing for a variable's reference", decls(res, "v"))
	}
	if d := only(t, res, "w"); d.PrototypeKnown {
		t.Errorf("w: prototype %q known, want unknown", d.Prototype)
	}
	if u := unread(res, "BEGIN"); len(u) != 1 || u[0].Name != "w" {
		t.Errorf("unread %+v, want w's alone", u)
	}
	if end := endOf(t, src, "*g = *bar }"); only(t, res, "foo").Pos != end {
		t.Errorf("foo at %d, want the block's end %d", only(t, res, "foo").Pos, end)
	}
}

// TestLoaderInertBeginGivesNothing: a BEGIN block that neither requires nor imports gives nothing and is not skipped;
// strict, required from an @INC without it, is perl's Can't locate and a gap, and no more.
// perl 5.42.0: `perl -MO=Deparse,-p -e 'BEGIN { $x = 1 } $y = foo / 25 ; # /; 1'` reads `($y = ('foo' / 25))`. `@INC =
// LIST` is evaluated; a chdir, which moves what a relative @INC entry names, is not on the allow-list and is an unknown
// write (amendment §3.1), so it left this test when the loader came to follow perl's compile-time state.
func TestLoaderInertBeginGivesNothing(t *testing.T) {
	res := Load([]byte("BEGIN { $x = 1 }\nBEGIN { @INC = ('../lib'); }\nBEGIN { require strict; }\n"))
	if len(res.Decls) != 0 || len(res.Skipped) != 0 {
		t.Errorf("decls %+v, skipped %+v; want nothing", res.Decls, res.Skipped)
	}
	if len(res.Errors) != 1 || res.Error.Module != "strict" || len(res.Unread) != 1 || res.Unread[0].Module != "strict" {
		t.Errorf("errors %+v, unread %+v; want strict's alone", res.Errors, res.Unread)
	}
}

// TestLoaderSplitsBuildAndLoad: the file's use statements and BEGIN blocks are read from its own forest, built before
// anything loads (residual A4): of a file the chart refuses, those before the byte it is refused at load, as perl
// compiles each before it reads on, and each later one is a gap (perigrin: "Follow perl (Recommended)"); a require after an inner block, which a
// brace-counting pattern takes for run-time (residual F6), and a `sub BEGIN` block are each read as the tree holds
// them. perl 5.42.0: `perl -MO=Deparse,-p -e 'sub BEGIN { require "./t.pl" } $x = foo / 25 ; # /; 1'` reads
// `foo(/ 25 ; # /)`.
func TestLoaderSplitsBuildAndLoad(t *testing.T) {
	dir := modules(t, map[string]string{"t.pl": helper, "Mod.pm": fromSource})
	refused := Build([]byte("use Mod;\nBEGIN { require './t.pl' }\n) foo (;\nuse After;\nBEGIN { require './u.pl' }\n"))
	if refused.Forest != nil || refused.Refusal.Reason == "" {
		t.Fatalf("the refused file: forest %v, refusal %+v; want no forest and a refusal", refused.Forest != nil, refused.Refusal)
	}
	if res := refused.LoadINC(inDir(dir)); !slices.Contains(res.Loaded, "Mod") || len(decls(res, "one")) != 1 || len(decls(res, "bar")) != 1 ||
		len(res.Unread) != 1 || len(unread(res, "After")) != 1 || len(res.Skipped) != 1 || res.Skipped[0].Line != 5 {
		t.Errorf("a refused file: loaded %v, decls %+v, unread %+v, skipped %+v; want Mod and ./t.pl loaded, After a gap and the BEGIN block after it skipped",
			res.Loaded, res.Decls, res.Unread, res.Skipped)
	}
	// a BEGIN inside an expression is no statement of the chart's, though the file is refused only after it; perl
	// 5.42.0 -c dies at it: `syntax error at -e line 1, near "{ BEGIN "`
	if res := Load([]byte("$h{ BEGIN {} } + ;")); len(res.Skipped) != 1 || res.Skipped[0].Reason != "the chart reads no such statement there" {
		t.Errorf("a BEGIN in a hash subscript: skipped %+v, want it skipped as no statement", res.Skipped)
	}
	b := Build([]byte("use Mod;\nBEGIN { if ($x) { $y = 1 } require './t.pl' }\nsub BEGIN { require './t.pl' }\n"))
	if b.Forest == nil {
		t.Fatalf("refused: %+v", b.Refusal)
	}
	res := b.LoadINC(inDir(dir))
	wantProto(t, res, "one", "($)")
	if ds := decls(res, "bar"); len(ds) != 2 {
		t.Errorf("bar: %+v, want one from each BEGIN block", ds)
	}
	if m, f := slices.Index(res.Loaded, "Mod"), slices.Index(res.Loaded, "./t.pl"); m < 0 || f < m {
		t.Errorf("loaded %v, want Mod and then ./t.pl, in statement order", res.Loaded)
	}
}

// TestLoaderUseIf: `use if COND, MODULE => LIST` is `use MODULE LIST` where COND is a literal perl holds true. perl
// 5.42.0, M.pm exporting bar: `perl -I. -MO=Deparse,-p -e 'use if 1, M => qw(bar); $y = bar 1, 2;'` reads `(($y =
// &bar(1)), '???')`, and so does `use if "0.0", ...`'s true string. An empty LIST is the bare `use MODULE`, since if.pm
// calls `MODULE->import` with it: perl 5.42.0, Mo.pm exporting `one ($)` by @EXPORT: `perl -I. -MO=Deparse,-p -e 'use
// if 1, Mo => (); $y = one 1, 2;'` reads `(($y = &one(1)), '???')`, where `use Mo (); $y = one 1, 2;` refuses `one 1`;
// `use if 1, Mo => qw(); $y = one 1, 2;` and `use if 1, Mo => (()); $y = one 1, 2;` each read `(($y = &one(1)), '???')`.
func TestLoaderUseIf(t *testing.T) {
	dir := modules(t, map[string]string{"Mod.pm": fromSource})
	res := Load([]byte("use if 1, Mod => qw(two PI);\nuse if '0.0', 'Mod';\n"), dir)
	wantProto(t, res, "two", "")
	wantProto(t, res, "PI", "()")
	wantProto(t, res, "one", "($)")
	src := "use if 1, Mod => qw(two PI);"
	if d := only(t, res, "two"); d.Module != "Mod" || d.Pos != len(src) {
		t.Errorf("two: from %q at %d, want Mod at %d", d.Module, d.Pos, len(src))
	}
	if len(res.Unread) != 0 {
		t.Errorf("unread %+v, want none", res.Unread)
	}
	for _, src := range []string{"use if 1, Mod => ();\n", "use if 1, Mod => qw();\n", "use if 1, Mod => (());\n"} {
		res = Load([]byte(src), dir)
		if ds := decls(res, "one"); len(ds) != 1 || ds[0].Prototype != "($)" || len(res.Unread) != 0 {
			t.Errorf("%q: one %+v, unread %+v; want one ($) and nothing unread", src, ds, res.Unread)
		}
	}
}

// TestLoaderEmptyUseListForms: a plain use whose list is one literally empty element, `()`, `qw()` or `(())`, loads
// the module and imports nothing, the same isEmptyList judgement use if's rest takes. perl 5.42.0, Mo.pm exporting
// `one ($)` by @EXPORT: `perl -I. -MO=Deparse,-p -e 'use Mo qw(); $y = one 1, 2;'` refuses `one 1` (Number found
// where operator expected) and deparses the use as `use Mo ()`; `()`, `(())`, `qw( )`, `qw//` and `( () )` read the
// same. Only a single empty element skips import: a list of several empty elements imports the defaults, so the
// loader must give them or leave the list unread, never nothing. perl 5.42.0: `perl -I. -MO=Deparse,-p -e 'use Mo
// ((),()); $y = one 1, 2;'`, `use Mo (), (); $y = one 1, 2;` and `BEGIN { require Mo; Mo->import((),()) } $y = one
// 1, 2;` each read `(($y = &one(1)), '???')`.
func TestLoaderEmptyUseListForms(t *testing.T) {
	dir := modules(t, map[string]string{"Mod.pm": fromSource})
	for _, src := range []string{
		"use Mod ();\n", "use Mod qw();\n", "use Mod (());\n", "use Mod qw( );\n", "use Mod qw//;\n", "use Mod ( () );\n",
	} {
		if res := Load([]byte(src), dir); !slices.Contains(res.Loaded, "Mod") || len(res.Decls) != 0 || len(res.Unread) != 0 {
			t.Errorf("%q: loaded %v, decls %+v, unread %+v; want Mod loaded and nothing imported", src, res.Loaded, res.Decls, res.Unread)
		}
	}
	for _, src := range []string{"use Mod ((),());\n", "use Mod (), ();\n", "BEGIN { require Mod; Mod->import((),()) }\n"} {
		res := Load([]byte(src), dir)
		if len(decls(res, "one")) == 0 && len(unread(res, "Mod")) == 0 {
			t.Errorf("%q: decls %+v, unread %+v; want Mod's defaults or Mod unread, not nothing", src, res.Decls, res.Unread)
		}
	}
}

// TestLoaderUseIfFalseAndUnknownCondition: a condition perl holds false imports nothing and loads nothing; one not
// known statically is unread. perl 5.42.0: `perl -I. -MO=Deparse,-p -e 'use if 0, M => qw(bar); $y = bar 1, 2;'`
// refuses `bar 1` (Number found where operator expected), and `use if $] > 5, "M", qw(bar)` reads `&bar(1)`.
func TestLoaderUseIfFalseAndUnknownCondition(t *testing.T) {
	dir := modules(t, map[string]string{"Mod.pm": fromSource})
	for _, src := range []string{"use if 0, Mod => qw(one);\n", "use if '0', Mod => qw(one);\n", "use if '', 'Mod';\n", "use if 0.0, Mod => 'one';\n"} {
		if res := Load([]byte(src), dir); len(res.Decls) != 0 || len(res.Unread) != 0 || len(res.Loaded) != 0 {
			t.Errorf("%q: decls %+v, unread %+v, loaded %v; want nothing", src, res.Decls, res.Unread, res.Loaded)
		}
	}
	for _, src := range []string{"use if $] > 5, Mod => qw(one);\n", "use if \"$x\", 'Mod';\n", "use if !1, 'Mod';\n"} {
		res := Load([]byte(src), dir)
		if u := unread(res, "Mod"); len(res.Decls) != 0 || len(u) != 1 || !strings.Contains(u[0].Reason, "not known statically") {
			t.Errorf("%q: decls %+v, unread %+v; want Mod unread, its condition not known statically", src, res.Decls, res.Unread)
		}
	}
}

// TestLoaderLoadedModuleTopLevelRequireApplies: a loaded module's own top-level require of a `.pl` file and its import
// calls have run by the end of the use that loads it (residual A12 = D19), so what they define is the module's.
// perl 5.42.0, M.pm requiring ./t.pl and calling `List::Util->import("first")` at its top level and exporting foo,
// bar and first: `perl -I. -MO=Deparse,-p -e 'use M; $y = bar 1, 2; $w = first { 1 } 1;'` reads `&bar(1)` and
// `&first(sub { 1; }, 1)`: bar has t.pl's `($)` and first List::Util's `(&@)`, which an Exporter stub alone would not give.
func TestLoaderLoadedModuleTopLevelRequireApplies(t *testing.T) {
	dir := modules(t, map[string]string{
		"t.pl": helper,
		"M.pm": "package M;\nuse Exporter 'import';\nour @EXPORT = qw(foo bar first);\nrequire './t.pl';\nrequire List::Util;\nList::Util->import('first');\n1;\n",
	})
	res := LoadINC([]byte("use M;\n"), inDir(dir))
	wantProto(t, res, "foo", "")
	wantProto(t, res, "bar", "($)")
	wantProto(t, res, "first", "(&@)")
	if len(res.Unread) != 0 {
		t.Errorf("unread %+v, want none", res.Unread)
	}
}

// TestLoaderLoadedModuleSubBodyRequireGivesNothing: a loaded module's require in one of its sub bodies has not run by
// the end of the use, so it gives nothing. perl 5.42.0, M.pm exporting baz and holding `sub inner { require "./u.pl"
// }` with u.pl declaring `sub baz ($)`: `perl -I. -MO=Deparse,-p -e 'use M; $z = baz 1, 2;'` reads `($z = baz(1, 2))`,
// baz known through Exporter's stub and without u.pl's `($)`.
func TestLoaderLoadedModuleSubBodyRequireGivesNothing(t *testing.T) {
	dir := modules(t, map[string]string{
		"u.pl": "sub baz ($) { 1 }\n1;\n",
		"M.pm": "package M;\nuse Exporter 'import';\nour @EXPORT = qw(baz);\nsub inner { require './u.pl' }\n1;\n",
	})
	res := Load([]byte("use M;\n"), dir)
	if d := only(t, res, "baz"); d.Prototype == "($)" || slices.Contains(res.Loaded, "./u.pl") {
		t.Errorf("baz: %+v, loaded %v; want u.pl unread and baz without its prototype", d, res.Loaded)
	}
}

// skippedBeginFile lists every BEGIN block skipped over the three oracle corpora: the file as the oracle keys it, the
// block's line, and why, tab-separated. A file the chart refuses has no block read; where its text holds BEGIN it is
// listed with line 0.
const skippedBeginFile = "../testdata/m1a/skipped-begin.txt"

// oracleFile is one oracle corpus file: the key its list names it by, and its path.
type oracleFile struct{ key, path string }

// oracleFiles are the files the oracle corpora's lists name: the in-tree ones, T1's under t1 and perl.git's under
// perl5, each of the last two left out where its root is "".
func oracleFiles(t *testing.T, t1, perl5 string) []oracleFile {
	t.Helper()
	root := filepath.Join("..", "..", "..")
	var files []oracleFile
	for _, c := range []struct{ list, prefix, base string }{
		{"in-tree.txt", "", root},
		{"t1.txt", "T1/", t1},
		{"perlgit.txt", "perlgit/", filepath.Join(perl5, "t")},
	} {
		if c.prefix == "T1/" && t1 == "" || c.prefix == "perlgit/" && perl5 == "" {
			continue
		}
		f, err := os.Open(filepath.Join(root, "internal", "chart", "testdata", "oracle", c.list))
		if err != nil {
			t.Fatal(err)
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(nil, 1<<24)
		for sc.Scan() {
			if line := sc.Text(); line != "" && !strings.HasPrefix(line, "#") {
				key, _, _ := strings.Cut(line, "\t")
				files = append(files, oracleFile{key, filepath.Join(c.base, strings.TrimPrefix(key, c.prefix))})
			}
		}
		f.Close()
	}
	return files
}

// TestLoaderSkippedBeginListed: every BEGIN block the loader skips over the three oracle corpora, read from each
// file's own forest, is listed in skipped-begin.txt with its reason, and the list is exactly the run's.
func TestLoaderSkippedBeginListed(t *testing.T) {
	t1 := os.Getenv("T1_CORPUS")
	perl5 := cmp.Or(os.Getenv("PERL5_CORPUS"), "/opt/corpora/perl5")
	if t1 == "" {
		t.Skip("T1_CORPUS is unset")
	}
	if _, err := os.Stat(filepath.Join(perl5, "t", "test.pl")); err != nil {
		t.Skip("no perl.git corpus at " + perl5)
	}
	files := oracleFiles(t, t1, perl5)
	got := make([][]string, len(files))
	var wg sync.WaitGroup
	next := make(chan int)
	for range runtime.GOMAXPROCS(0) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				src, err := os.ReadFile(files[i].path)
				if err != nil || !strings.Contains(string(src), "BEGIN") {
					continue
				}
				b := Build(src)
				if b.Forest == nil {
					got[i] = []string{fmt.Sprintf("%s\t0\tthe chart refuses the file, so no BEGIN block is read", files[i].key)}
					continue
				}
				for _, blk := range b.statements(scan(src), false, nil).begins {
					if len(blk.skip) > 0 && blk.what == "" {
						got[i] = append(got[i], fmt.Sprintf("%s\t%d\t%s", files[i].key, blk.line, strings.Join(blk.skip, "; ")))
					}
				}
			}
		}()
	}
	for i := range files {
		next <- i
	}
	close(next)
	wg.Wait()
	run := slices.Concat(got...)
	if len(run) == 0 {
		t.Fatal("no BEGIN block skipped over the three corpora: the run read nothing")
	}
	data, err := os.ReadFile(skippedBeginFile)
	if err != nil {
		t.Fatal(err)
	}
	var listed []string
	for _, line := range strings.Split(string(data), "\n") {
		if line != "" && !strings.HasPrefix(line, "#") {
			listed = append(listed, line)
		}
	}
	for _, line := range run {
		if !slices.Contains(listed, line) {
			t.Errorf("skipped and not listed: %s", line)
		}
	}
	for _, line := range listed {
		if !slices.Contains(run, line) {
			t.Errorf("listed and not skipped: %s", line)
		}
	}
}

// TestLoaderModuleBeginUnreadMakesItDynamic: what a loaded module's BEGIN block leaves unread may define subs no list
// shows, so the module is dynamic: a required file that is itself dynamic, one not found, and a block skipped. perl
// 5.42.0, R.pm exporting foo and holding `BEGIN { require "./d.pl" }`, d.pl assigning `*{"main::" . "x"} = sub { 1 }`:
// `perl -I. -MO=Deparse,-p -e 'use R; $y = x 1, 2;'` reads `($y = x(1, 2))`, x a sub no list names.
func TestLoaderModuleBeginUnreadMakesItDynamic(t *testing.T) {
	head := "package R;\nuse Exporter 'import';\nour @EXPORT = qw(foo);\n"
	for name, body := range map[string]string{
		"dynamic file": "BEGIN { require './d.pl' }\n",
		"missing file": "BEGIN { require './nope.pl' }\n",
		"skipped":      "BEGIN { eval 'require \"./d.pl\"' }\n",
	} {
		dir := modules(t, map[string]string{
			"d.pl": "sub foo ($) { 1 }\n*{\"main::\" . \"x\"} = sub { 1 };\n1;\n",
			"R.pm": head + body + "1;\n",
		})
		if f, reason, ok := ModuleFacts("R", inDir(dir)); !ok || !f.Dynamic {
			t.Errorf("%s: facts %+v (%q, %v); want R dynamic", name, f, reason, ok)
		}
	}
}

// TestLoaderModuleOwnSubAfterBeginRequireKeepsItsPrototype: a sub the module declares after a BEGIN block whose require
// declared the same name is the module's, with its own prototype; one declared before it is the required file's.
// perl 5.42.0, Q.pm `BEGIN { require "./t.pl" }` then `sub bar ($$)`: `perl -I. -MO=Deparse,-p -e 'use Q; $y = bar 1,
// 2;'` reads `($y = &bar(1, 2))`; Q2.pm with the two the other way round reads `(($y = &bar(1)), '???')`. A later
// same-named sub in another package is not the module's, and a run-time require runs after the module's subs are
// declared, so its file's prototype wins: Q5.pm declaring `sub bar ($$)` under `package Other` after the block, and
// Q7.pm with a run-time `require "./t.pl"` before `sub bar ($$)`, each read `(($y = &bar(1)), '???')` for `use Q5;
// $y = bar 1, 2;` and `use Q7; $y = bar 1, 2;`.
func TestLoaderModuleOwnSubAfterBeginRequireKeepsItsPrototype(t *testing.T) {
	tail := "our @EXPORT = qw(bar);\nuse Exporter 'import';\n1;\n"
	dir := modules(t, map[string]string{
		"t.pl":  helper,
		"Q.pm":  "package Q;\nBEGIN { require './t.pl' }\nsub bar ($$) { 1 }\n" + tail,
		"Q2.pm": "package Q2;\nsub bar ($$) { 1 }\nBEGIN { require './t.pl' }\n" + tail,
		"Q5.pm": "package Q5;\nBEGIN { require './t.pl' }\npackage Other;\nsub bar ($$) { 1 }\npackage Q5;\n" + tail,
		"Q7.pm": "package Q7;\nrequire './t.pl';\nsub bar ($$) { 1 }\n" + tail,
	})
	wantProto(t, LoadINC([]byte("use Q;\n"), inDir(dir)), "bar", "($$)")
	wantProto(t, LoadINC([]byte("use Q2;\n"), inDir(dir)), "bar", "($)")
	wantProto(t, LoadINC([]byte("use Q5;\n"), inDir(dir)), "bar", "($)")
	wantProto(t, LoadINC([]byte("use Q7;\n"), inDir(dir)), "bar", "($)")
}

// TestLoaderUseIfStatic: use if's condition `$] OP NUMBER` is evaluated against the resolved perl's `$]`, a numeric
// comparison. perl 5.42.0, M.pm exporting `bar ($)` by @EXPORT_OK: `perl -I. -MO=Deparse,-p -e 'use if $] >= 5.036, M
// => qw(bar); $y = bar 1, 2;'` reads `(($y = &bar(1)), '???')`, and so does `use if $] > 5.008_001, ...`; `use if $] <
// 5.036, "Missing::Module"` and `use if $] != 5.042, "Missing::Module"` compile, loading nothing; `use if $] == 5.042,
// "Missing::Module"` dies Can't locate, since `$]` is 5.042000.
func TestLoaderUseIfStatic(t *testing.T) {
	dir := modules(t, map[string]string{"Mod.pm": fromSource})
	inc := INC{Default: []string{dir}, Known: true, Version: "5.042000"}
	for _, src := range []string{"use if $] >= 5.036, Mod => qw(two);\n", "use if $] > 5.008_001, Mod => qw(two);\n", "use if $] == 5.042, Mod => qw(two);\n"} {
		res := LoadINC([]byte(src), inc)
		if d := decls(res, "two"); len(d) != 1 || len(res.Unread) != 0 {
			t.Errorf("%q: two %+v, unread %+v; want two imported and nothing unread", src, d, res.Unread)
		}
	}
	for _, src := range []string{"use if $] < 5.036, 'Missing::Module';\n", "use if $] != 5.042, 'Missing::Module';\n"} {
		if res := LoadINC([]byte(src), inc); len(res.Decls) != 0 || len(res.Unread) != 0 || len(res.Loaded) != 0 {
			t.Errorf("%q: decls %+v, unread %+v, loaded %v; want nothing", src, res.Decls, res.Unread, res.Loaded)
		}
	}
	// with no perl resolved, `$]` is not known
	if res := LoadINC([]byte("use if $] >= 5.036, Mod => qw(two);\n"), INC{Default: []string{dir}, Known: true}); len(unread(res, "Mod")) != 1 {
		t.Errorf("no version: unread %+v, want Mod unread", res.Unread)
	}
}

// TestLoaderUnknownWriteIsGap: a statement of compile-time code the loader neither evaluates nor allow-lists is an
// unknown write (amendment §3.1), and gives exactly one gap: in the analysed file at the write, its BEGIN block's end;
// in a module, its top level or a BEGIN block, one per module at the analysed file's use, through other modules too,
// naming the writes, with the module's Dynamic line beside it and not counted. perl 5.42.0, TB.pm holding `eval
// q{*main::h = sub {1}}` and TA.pm `use TB;`: `perl -I. -e 'use TA; h 1, 2;'` compiles.
func TestLoaderUnknownWriteIsGap(t *testing.T) {
	src := "BEGIN { $x = 1; frob(1); }\nfoo 1;\n"
	res := Load([]byte(src))
	if u := res.Unread; len(u) != 1 || u[0].Pos != endOf(t, src, "}") || !strings.Contains(u[0].Reason, "line 1: a call to frob") {
		t.Errorf("analysed file: unread %+v, want one gap at %d naming the call to frob", u, endOf(t, src, "}"))
	}
	dir := modules(t, map[string]string{
		"M.pm":  "package M;\nuse Exporter 'import';\nour @EXPORT = qw(m);\nsub m { 1 }\nBEGIN { frob(1) }\nfrob(2);\n1;\n",
		"TB.pm": "package TB;\neval q{*main::h = sub {1}};\n1;\n",
		"TA.pm": "package TA;\nuse TB;\n1;\n",
	})
	for _, c := range []struct{ src, module, why string }{
		{"use M;\n", "M", "a call to frob"},
		{"use TA;\n", "TA", "a string eval"},
	} {
		res := Load([]byte(c.src), dir)
		var gaps []Unread
		for _, u := range res.Unread {
			if strings.Contains(u.Reason, "may define a sub that is not read") {
				gaps = append(gaps, u)
			}
		}
		if len(gaps) != 1 || gaps[0].Module != c.module || gaps[0].Pos != len(c.src)-1 || !strings.Contains(gaps[0].Reason, c.why) {
			t.Errorf("%q: gaps %+v (all unread %+v), want one for %s at the use naming %q", c.src, gaps, res.Unread, c.module, c.why)
		}
	}
}

// TestLoaderBeginRequireImport: `BEGIN { require M; M->import(LIST) }` is `use M LIST`, its imports declared at the
// block's end. perl 5.42.0, Mod.pm exporting `two` by @EXPORT_OK: `perl -I. -MO=Deparse,-p -e 'BEGIN { require Mod;
// Mod->import("two") } $y = two 1, 2;'` reads `two(1, 2)` as a call, two's prototype the module's.
func TestLoaderBeginRequireImport(t *testing.T) {
	dir := modules(t, map[string]string{"Mod.pm": fromSource})
	src := "BEGIN { require Mod; Mod->import('two', 'PI') }\n"
	res := Load([]byte(src), dir)
	wantProto(t, res, "two", "")
	wantProto(t, res, "PI", "()")
	if d := only(t, res, "PI"); d.Pos != endOf(t, src, "}") || d.Module != "Mod" {
		t.Errorf("PI from %s at %d, want Mod at the block's end %d", d.Module, d.Pos, endOf(t, src, "}"))
	}
	if !slices.Contains(res.Loaded, "Mod") || len(res.Unread) != 0 {
		t.Errorf("loaded %v, unread %+v; want Mod loaded and nothing unread", res.Loaded, res.Unread)
	}
}

// TestLoaderNoModuleUnimports: `no M LIST` loads M as `use M` does, imports nothing, and calls M's unimport, whose hint
// calls apply. perl 5.42.0, NM.pm `sub unimport { warnings->unimport("once") }` and `sub nm ($) { 1 }`: `perl -I.
// -MO=Deparse,-p -e 'use warnings; no NM; $y = NM::nm 1, 2;'` reads `&NM::nm(1)`, and the warning bits after `no NM`
// leave `once` off.
func TestLoaderNoModuleUnimports(t *testing.T) {
	dir := modules(t, map[string]string{
		"NM.pm":  "package NM;\nuse Exporter 'import';\nour @EXPORT = qw(nm);\nsub unimport { warnings->unimport('once') }\nsub nm ($) { 1 }\n1;\n",
		"Mod.pm": fromSource,
	})
	src := "no NM;\n"
	res := Load([]byte(src), dir)
	wantHints(t, res, fmt.Sprintf("NM: no warnings once @%d", len(src)-1))
	if !slices.Contains(res.Loaded, "NM") || len(decls(res, "nm")) != 0 || len(res.Unread) != 0 {
		t.Errorf("loaded %v, decls %+v, unread %+v; want NM loaded, nothing imported, nothing unread", res.Loaded, res.Decls, res.Unread)
	}
	if d := definedAs(res, "NM::nm"); len(d) != 1 || d[0].Prototype != "($)" {
		t.Errorf("NM::nm defined %+v, want ($)", d)
	}
	// a module with no unimport: perl's `no Mod` is a no-op call, Mod still loaded
	if res := Load([]byte("no Mod qw(one);\n"), dir); !slices.Contains(res.Loaded, "Mod") || len(res.Decls) != 0 || len(res.Unread) != 0 {
		t.Errorf("no Mod: loaded %v, decls %+v, unread %+v; want Mod loaded alone", res.Loaded, res.Decls, res.Unread)
	}
}

// TestLoaderCompileTimeRequireAndDo: a BEGIN block's `require "Foo/Bar.pm"` loads Foo::Bar as `require Foo::Bar`
// does, and its `do FILE` reads the file as a require does. perl 5.42.0: `perl -MO=Deparse,-p -e 'BEGIN { do "./t.pl";
// } $y = foo 1, 2;'`, t.pl declaring `sub foo ($)`, reads `(($y = &foo(1)), '???')`.
func TestLoaderCompileTimeRequireAndDo(t *testing.T) {
	dir := modules(t, map[string]string{"t.pl": helper, "Foo/Bar.pm": "package Foo::Bar;\nsub fb ($) { 1 }\n1;\n"})
	res := LoadINC([]byte("BEGIN { require 'Foo/Bar.pm'; do './t.pl'; }\n"), inDir(dir))
	if !slices.Contains(res.Loaded, "Foo::Bar") || len(definedAs(res, "Foo::Bar::fb")) != 1 {
		t.Errorf("loaded %v, defined %+v; want Foo::Bar loaded and Foo::Bar::fb defined", res.Loaded, definedAs(res, "Foo::Bar::fb"))
	}
	wantProto(t, res, "bar", "($)")
	if len(res.Unread) != 0 || len(res.Skipped) != 0 {
		t.Errorf("unread %+v, skipped %+v; want none", res.Unread, res.Skipped)
	}
}

// TestLoaderBeginGlobAssignment: a glob assignment in a BEGIN block declares its name, as the analysed file's own:
// `sub (PROTO) {...}` with its prototype, `\&g` with g's, an old-separator name `M'f` as M::f, and `$x` with the
// prototype unknown, the name declared and its value a gap (amendment §3.2, to one name). perl 5.42.0: `perl
// -MO=Deparse,-p -e 'BEGIN { *f = sub ($) { 1 } } $y = f 1, 2;'` reads `(($y = &f(1)), '???')`.
func TestLoaderBeginGlobAssignment(t *testing.T) {
	src := "sub g ($$) { 1 }\nBEGIN { *f = sub ($) { 1 }; *h = \\&g; *M'q = sub { 1 }; *u = $x; }\n"
	res := Load([]byte(src))
	wantProto(t, res, "f", "($)")
	wantProto(t, res, "h", "($$)")
	if d := only(t, res, "u"); d.PrototypeKnown {
		t.Errorf("u: %+v, want its prototype unknown", d)
	}
	if d := decls(res, "M::q"); len(d) != 1 {
		t.Errorf("M::q: %+v, want M'q declared as M::q", d)
	}
}

// TestLoaderBeginGlobAppliesAfterBlock: a BEGIN block's glob assignment applies from the block's end, not before it:
// a word before the block is not the sub. perl 5.42.0: `perl -MO=Deparse,-p -e '$z = f / 25 ; # /;' -e 'BEGIN { *f =
// sub ($) { 1 } }'` reads `($z = ('f' / 25))`.
func TestLoaderBeginGlobAppliesAfterBlock(t *testing.T) {
	src := "$z = 1;\nBEGIN { *f = sub ($) { 1 } }\n"
	res := Load([]byte(src))
	if d := only(t, res, "f"); d.Pos != endOf(t, src, "} }") {
		t.Errorf("f at %d, want the block's end %d", d.Pos, endOf(t, src, "} }"))
	}
}

// TestLoaderRequireInSubNotCompileTime: a require in a sub's body in the analysed file does not run at compile time,
// so it loads nothing and is no gap. perl 5.42.0: `perl -MO=Deparse,-p -e 'sub l { require "./t.pl" } $y = foo / 25
// ; # /;'` reads `($y = ('foo' / 25))`.
func TestLoaderRequireInSubNotCompileTime(t *testing.T) {
	dir := modules(t, map[string]string{"t.pl": helper})
	res := Load([]byte("sub l { require './t.pl'; frob() }\nBEGIN { my $f = sub { require './t.pl' }; }\n"), dir)
	if len(res.Decls) != 0 || len(res.Unread) != 0 || len(res.Loaded) != 0 {
		t.Errorf("decls %+v, unread %+v, loaded %v; want nothing", res.Decls, res.Unread, res.Loaded)
	}
}

// TestLoaderRuntimeStringEvalNotGap: a string eval in the analysed file's run-time code is no compile-time code, so it
// is no gap. perl 5.42.0: `perl -MO=Deparse,-p -e 'eval q{*main::h = sub ($) {1}}; $y = h / 25 ; # /;'` reads `($y
// = ('h' / 25))`.
func TestLoaderRuntimeStringEvalNotGap(t *testing.T) {
	res := Load([]byte("eval q{*main::h = sub ($) {1}};\nfrob();\n"))
	if len(res.Decls) != 0 || len(res.Unread) != 0 || len(res.Skipped) != 0 {
		t.Errorf("decls %+v, unread %+v, skipped %+v; want nothing", res.Decls, res.Unread, res.Skipped)
	}
}

// TestLoaderUseIfFalseLoadsNothing: a use if condition perl holds false loads nothing, so a module not found is no
// Can't locate. perl 5.42.0: `perl -e 'use if 0, "Missing::Module"; print "ok\n"'` prints ok, and so does `no if 0,
// "Missing::Module"`.
func TestLoaderUseIfFalseLoadsNothing(t *testing.T) {
	inc := INC{Default: []string{t.TempDir()}, Known: true, Version: "5.042000"}
	for _, src := range []string{"use if 0, 'Missing::Module';\n", "no if 0, 'Missing::Module';\n", "use if $] < 5.010, 'Missing::Module';\n"} {
		if res := LoadINC([]byte(src), inc); res.Error != nil || len(res.Unread) != 0 || len(res.Loaded) != 0 {
			t.Errorf("%q: error %+v, unread %+v, loaded %v; want nothing", src, res.Error, res.Unread, res.Loaded)
		}
	}
}

// TestLoaderUseIfDynamicIsGap: a use if condition the loader cannot decide is a gap at the use, and never Can't
// locate: perl may load the module or not. perl 5.42.0: `perl -e 'use if $ENV{NOPE}, "Missing::Module"; print
// "ok\n"'` prints ok, and with NOPE=1 dies Can't locate.
func TestLoaderUseIfDynamicIsGap(t *testing.T) {
	inc := INC{Default: []string{t.TempDir()}, Known: true}
	for _, src := range []string{"use if $ENV{NOPE}, 'Missing::Module';\n", "use if $] >= 5.010, 'Missing::Module';\n", "no if $x, 'Missing::Module';\n"} {
		res := LoadINC([]byte(src), inc)
		if u := unread(res, "Missing::Module"); res.Error != nil || len(u) != 1 || u[0].Pos != len(src)-1 || !strings.Contains(u[0].Reason, "not known statically") {
			t.Errorf("%q: error %+v, unread %+v; want one gap at the use", src, res.Error, res.Unread)
		}
	}
}

// TestLoaderAmendmentRoutes: each input of the amendment's §5 goal 2 gives perl 5.42.0's fact or a gap. perl is the
// recorded result of `perl -I. -Mstrict=vars -e SRC` on 5.42.0 with the files beside it. A row whose answer is read
// where qualified names are settled (an unrecorded name read from an open package, §3.3's last paragraph) is eb70's,
// in resolve, and is recorded here with no check.
func TestLoaderAmendmentRoutes(t *testing.T) {
	files := map[string]string{
		"TB.pm":      "package TB;\neval q{*main::h = sub {1}};\n1;\n",
		"TA.pm":      "package TA;\nuse TB;\n1;\n",
		"VM.pm":      "package VM;\nsub VERSION { *main::v = sub {1}; 9 }\n1;\n",
		"IsaBase.pm": "use v5.38;\nuse experimental 'class';\nclass IsaBase;\nsub ib { 1 }\nsub import { *main::ii = sub {1} }\n1;\n",
		"M.pm":       "package M;\nuse Exporter 'import';\nour @EXPORT;\nsub f ($) { 1 }\n1;\n",
		"MI.pm":      "package MI;\nsub f ($) { 1 }\n1;\n",
		"MH.pm":      "package MH;\nsub helper { return 1 }\nsub import { helper(); require feature; feature->import('say') }\n1;\n",
		"MN.pm":      "package MN;\nmy $n = \"MN::f1\";\n*$n = sub {1};\n1;\n",
		"MB.pm":      "package MB;\nBEGIN { if (1) { *b3 = sub {1} } }\n1;\n",
	}
	dir := modules(t, files)
	inc := INC{Default: []string{dir, perlLib}, Known: true, Version: "5.042000"}
	gap := func(res *Result) string {
		if res.Error != nil || len(res.Unread) == 0 {
			return fmt.Sprintf("error %+v, unread %+v; want a gap", res.Error, res.Unread)
		}
		return ""
	}
	none := func(name string) func(*Result) string {
		return func(res *Result) string {
			if len(decls(res, name)) != 0 || len(res.Unread) != 0 || res.Error != nil {
				return fmt.Sprintf("decls %+v, unread %+v, error %+v; want %s undeclared and nothing else", res.Decls, res.Unread, res.Error, name)
			}
			return ""
		}
	}
	for _, row := range []struct {
		src, perl string
		check     func(*Result) string // nil: eb70's, read side
	}{
		{"BEGIN { $main::{PI} = \\3 }\n", "PI + 1 prints 4", gap},
		{"sub f ($) {1}\nBEGIN { delete $main::{f} }\n", "f 1, 2 is a syntax error", gap},
		{"eval q{sub g ($) {1}};\n", "g 1, 2 is a syntax error: a top-level string eval runs at run time", none("g")},
		{"BEGIN { my $c = sub { *main::k = sub {1} }; $c->() }\n", "k 1, 2 compiles", gap},
		{"BEGIN { *UNIVERSAL::import = sub { *main::ui = sub {1} } }\n", "use TS; ui 1, 2 compiles", gap},
		{"BEGIN { eval q{unshift @INC, 'lib'} }\nuse Foo;\n", "Can't locate Foo.pm, @INC checked from lib", gap},
		{"BEGIN { *CORE::GLOBAL::require = sub {1} }\nuse Nonexistent;\n", "compiles", gap},
		{"use TA;\n", "h 1, 2 compiles", func(res *Result) string {
			if u := unread(res, "TA"); len(u) != 1 || !strings.Contains(u[0].Reason, "a string eval") {
				return fmt.Sprintf("unread %+v; want one gap at use TA naming TB's string eval", res.Unread)
			}
			return ""
		}},
		{"use Scalar::Util ();\nList::Util::max 1, 2;\n", "compiles", nil},
		{"our $x :Foo;\n", "with MODIFY_SCALAR_ATTRIBUTES in scope defining ma, ma 1, 2 compiles", func(res *Result) string {
			if u := unread(res, "attribute"); len(u) != 1 || u[0].Pos != len("our $x :Foo") {
				return fmt.Sprintf("unread %+v; want one gap at the declaration", res.Unread)
			}
			return ""
		}},
		{"use warnings;\nBEGIN { $SIG{__WARN__} = sub { *main::h = sub {1} } }\nmy $x; my $x;\n", "h 1, 2 compiles", gap},
		{"use experimental 'class';\nclass Kid :isa(IsaBase) {}\n", "IsaBase::ib 1, 2 compiles; ii 1, 2 is a syntax error", func(res *Result) string {
			if len(definedAs(res, "IsaBase::ib")) != 1 || len(decls(res, "ii")) != 0 || res.Error != nil {
				return fmt.Sprintf("defined %+v, decls %+v, error %+v; want IsaBase::ib defined and ii not imported", res.Defined, res.Decls, res.Error)
			}
			return ""
		}},
		{"use experimental 'class';\nclass K2 :isa(NoSuchBase) {}\n", "Can't locate NoSuchBase.pm", func(res *Result) string {
			if res.Error == nil || res.Error.Module != "NoSuchBase" {
				return fmt.Sprintf("error %+v; want Can't locate NoSuchBase", res.Error)
			}
			return ""
		}},
		{"UNITCHECK { *main::uu = sub {1} }\n", "uu 1, 2 is a syntax error", none("uu")},
		{"BEGIN { *bytes::mine = sub {1} }\nuse Data::Dumper ();\nbytes::import 1, 2;\n", "compiles", nil},
		{"BEGIN { require Scalar::Util }\nList::Util::max 1, 2;\n", "compiles", nil},
		{"use TS;\nList::Util::max 1, 2;\n", "compiles, TS holding use Scalar::Util ()", nil},
		{"use VM 1;\n", "v 1, 2 compiles", func(res *Result) string {
			if u := unread(res, "VM"); len(u) != 1 || !strings.Contains(u[0].Reason, "VERSION") {
				return fmt.Sprintf("unread %+v; want a gap at the use naming VM's VERSION", res.Unread)
			}
			return ""
		}},
		{"BEGIN { *UNIVERSAL::VERSION = sub { *main::w = sub {1}; 9 } }\nuse strict 1;\n", "w 1, 2 compiles", gap},
		{"utf8::encode 1, 2;\n", "compiles (utf8:: is filled at start-up)", nil},
		// §1.3's statement kinds, each observed on perl 5.42.0 with the module beside it
		{"BEGIN { push @M::EXPORT, 'f' }\nuse M;\n", "imports f", gap},
		{"BEGIN { *MI::import = sub { *main::f = \\&MI::f } }\nuse MI;\n", "imports f", gap},
		{"use MH;\n", "say is on: the helper's return ends the helper, not the import", func(res *Result) string {
			if len(res.Hints) != 1 || hintText(res.Hints[0]) != fmt.Sprintf("MH: feature say @%d", len("use MH;")) || res.Error != nil {
				return fmt.Sprintf("hints %+v, unread %+v, error %+v; want say on from MH", res.Hints, res.Unread, res.Error)
			}
			return ""
		}},
		{"use MN;\n", "defines MN::f1", func(res *Result) string {
			if len(definedAs(res, "MN::f1")) == 0 && len(unread(res, "MN")) == 0 {
				return fmt.Sprintf("defined %+v, unread %+v; want MN::f1 defined or a gap at use MN", res.Defined, res.Unread)
			}
			return ""
		}},
		{"use MB;\n", "defines MB::b3", func(res *Result) string {
			if len(definedAs(res, "MB::b3")) == 0 && len(unread(res, "MB")) == 0 {
				return fmt.Sprintf("defined %+v, unread %+v; want MB::b3 defined or a gap at use MB", res.Defined, res.Unread)
			}
			return ""
		}},
	} {
		if row.check == nil {
			t.Logf("%q: perl 5.42.0 %s; read side, eb70's", row.src, row.perl)
			continue
		}
		if why := row.check(LoadINC([]byte(row.src), inc)); why != "" {
			t.Errorf("%q (perl 5.42.0: %s): %s", row.src, row.perl, why)
		}
	}
}

// TestLoaderLocalStatementIsChecked: a `local` statement is compile-time code like any other, so what it calls or runs
// is an unknown write. perl 5.42.0 compiles each of these, the sub g or h defined by the time the call is parsed;
// `BEGIN { local $x = 1 }` and `BEGIN { local *STDOUT }` write nothing perl reads later.
func TestLoaderLocalStatementIsChecked(t *testing.T) {
	for _, src := range []string{
		"BEGIN { local $y = eval q{*main::g = sub {1}; 1} }\n",
		"BEGIN { local $SIG{__WARN__} = sub { *main::h = sub {1} }; warn 1 }\n",
		"sub frob { *main::g = sub {1} }\nBEGIN { local $y = frob() }\n",
		"BEGIN { local *STDOUT; frob() }\n",
	} {
		if res := Load([]byte(src)); res.Error != nil || len(res.Unread) == 0 {
			t.Errorf("%q: error %+v, unread %+v; want a gap", src, res.Error, res.Unread)
		}
	}
	for _, src := range []string{"BEGIN { local $x = 1 }\n", "BEGIN { local *STDOUT }\n"} {
		if res := Load([]byte(src)); len(res.Unread) != 0 {
			t.Errorf("%q: unread %+v; want none", src, res.Unread)
		}
	}
}

// TestLoaderDoMissingFileIsNotRefused: perl's do FILE returns undef for a file it cannot find, where require dies.
// perl 5.42.0 compiles `BEGIN { do "No/Such.pm" } print 1;`, and refuses `BEGIN { require "No/Such.pm" }` with Can't
// locate No/Such.pm.
func TestLoaderDoMissingFileIsNotRefused(t *testing.T) {
	inc := known(t.TempDir())
	if res := LoadINC([]byte("BEGIN { do \"No/Such.pm\" }\nprint 1;\n"), inc); res.Error != nil || len(res.Unread) == 0 {
		t.Errorf("do: error %+v, unread %+v; want no refusal and a gap", res.Error, res.Unread)
	}
	if res := LoadINC([]byte("BEGIN { require \"No/Such.pm\" }\nprint 1;\n"), inc); res.Error == nil || res.Error.Module != "No::Such" {
		t.Errorf("require: error %+v; want Can't locate No/Such.pm", res.Error)
	}
}

// TestLoaderClassWordsWithoutFeatureAreCalls: without the class feature, class, field and method are sub calls, so
// at compile time each is an unknown write. perl 5.42.0 compiles `sub field { *main::g = sub ($) {1} } BEGIN { field
// $x } g 1, 2;`, the same with method, and `use FM; g 1, 2;` with FM.pm's top level calling `field $x;`.
func TestLoaderClassWordsWithoutFeatureAreCalls(t *testing.T) {
	for _, word := range []string{"field", "method", "class"} {
		src := "sub " + word + " { *main::g = sub ($) {1} }\nBEGIN { " + word + " $x }\n"
		if res := Load([]byte(src)); res.Error != nil || len(res.Unread) == 0 {
			t.Errorf("%q: error %+v, unread %+v; want a gap", src, res.Error, res.Unread)
		}
	}
	// the feature is lexical: perl 5.42.0 compiles each of these followed by `g 1, 2;`, field a sub call
	for _, src := range []string{
		"use feature 'class';\nno feature 'class';\nsub field { *main::g = sub ($) {1} }\nBEGIN { field $x }\n",
		"{ use feature 'class'; }\nsub field { *main::g = sub ($) {1} }\nBEGIN { field $x }\n",
		"use feature 'class';\nno feature;\nsub field { *main::g = sub ($) {1} }\nBEGIN { field $x }\n",
		// use VERSION resets the features to its bundle, which holds no class
		"use feature 'class';\nuse v5.38;\nsub field { *main::g = sub ($) {1} }\nBEGIN { field our $x }\n",
	} {
		if res := Load([]byte(src)); res.Error != nil || len(res.Unread) == 0 {
			t.Errorf("%q: error %+v, unread %+v; want a gap", src, res.Error, res.Unread)
		}
	}
	dir := modules(t, map[string]string{"FM.pm": "package FM;\nsub field { *main::g = sub ($) {1} }\nfield $x;\n1;\n"})
	if res := Load([]byte("use FM;\n"), dir); !slices.ContainsFunc(unread(res, "FM"), func(u Unread) bool { return strings.Contains(u.Reason, "field") }) {
		t.Errorf("use FM: unread %+v; want a gap at the use naming the call to field", res.Unread)
	}
	// with the feature they are declarations, which write nothing perl reads later
	src := "use v5.38;\nuse experimental 'class';\nBEGIN { 1 }\nclass C { field $x; method m { 1 } }\n"
	if res := LoadINC([]byte(src), INC{Default: []string{t.TempDir()}, Known: true, Version: "5.042000"}); len(res.Unread) != 0 {
		t.Errorf("%q: unread %+v; want none", src, res.Unread)
	}
}

// TestLoaderQuietSeesQuotesAndSymbolicNames: code an interpolated quote or heredoc runs, in any form, and a write
// through a dereference, whose name may be symbolic, are unknown writes. perl 5.42.0 compiles each of the first three followed by `g 1, 2;`, g defined by
// the eval; `sub f ($) {1} BEGIN { no strict "refs"; delete ${"main::"}{f} } f 1, 2;` is a syntax error; and the push
// writes main's @ISA through a computed name.
func TestLoaderQuietSeesQuotesAndSymbolicNames(t *testing.T) {
	for _, src := range []string{
		"BEGIN { my $s = \"@{ [ eval q{*main::g = sub {1}} ] }\" }\n",
		"BEGIN { my $s = \"${ \\ eval q{*main::g = sub {1}} }\" }\n",
		"BEGIN { my @a; my $s = \"$a[eval q{*main::g = sub {1}; 0}]\" }\n",
		"sub f ($) {1}\nBEGIN { no strict \"refs\"; delete ${\"main::\"}{f} }\n",
		"BEGIN { no strict 'refs'; push @{__PACKAGE__ . '::ISA'}, 'Exporter' }\n",
		// a symbolic name held in a variable: perl 5.42.0 refuses `f 1, 2` after each
		"sub f ($) {1}\nBEGIN { my $n = \"main::\"; no strict \"refs\"; delete ${$n}{f} }\n",
		"sub f ($) {1}\nBEGIN { my $n = \"main::\"; delete $$n{f} }\n",
		"BEGIN { my $r; push @{$r}, 1 }\n",
		// an interpolating heredoc's body runs as a quote's does: perl 5.42.0 compiles `g 1, 2` after it
		"BEGIN { my $s = <<\"E\";\n@{ [ eval q{*main::g = sub {1}} ] }\nE\n}\n",
	} {
		if res := Load([]byte(src)); res.Error != nil || len(res.Unread) == 0 {
			t.Errorf("%q: error %+v, unread %+v; want a gap", src, res.Error, res.Unread)
		}
	}
	for _, src := range []string{
		"BEGIN { my %h; my @a; my $i; my $s = \"$h{key} $a[0] $a[$i] ${name} @{$r} $h{'k'} $a[-1]\" }\n",
		// a non-interpolating heredoc runs nothing: perl 5.42.0 refuses `g 1, 2` after it
		"BEGIN { my $s = <<'E';\n@{ [ eval q{*main::g = sub {1}} ] }\nE\n}\n",
	} {
		if res := Load([]byte(src)); len(res.Unread) != 0 {
			t.Errorf("%q: unread %+v; want none", src, res.Unread)
		}
	}
}

// TestLoaderInheritedUnimportIsGap: `no M` calls the unimport M inherits through @ISA (amendment §3.2), which the
// loader does not read. perl 5.42.0, NU.pm `our @ISA = ("NB"); require NB;` and NB.pm `sub unimport { require
// feature; feature->import("say") }`: `perl -I. -e 'no NU; say 1;'` prints 1.
func TestLoaderInheritedUnimportIsGap(t *testing.T) {
	dir := modules(t, map[string]string{
		"NB.pm": "package NB;\nsub unimport { require feature; feature->import('say') }\n1;\n",
		"NU.pm": "package NU;\nour @ISA = ('NB');\nrequire NB;\n1;\n",
		// a base in the same file, whose unimport is not NU2's own: perl 5.42.0 reads `no NU2; say 1;` as say
		"NU2.pm": "package NU2;\nrequire feature;\nour @ISA=(\"NB3\");\npackage NB3;\nsub unimport { feature->import(\"say\") }\n1;\n",
		"NP.pm":  "package NP;\nrequire feature;\nuse parent -norequire, 'NB2';\npackage NB2;\nsub unimport { feature->import('say') }\n1;\n",
	})
	for _, m := range []string{"NU", "NU2", "NP"} {
		res := Load([]byte("no "+m+";\n"), dir)
		if len(res.Hints) == 0 && !slices.ContainsFunc(unread(res, m), func(u Unread) bool { return strings.Contains(u.Reason, "unimport") }) {
			t.Errorf("no %s: hints %+v, unread %+v; want say on or a gap at the no naming the inherited unimport", m, res.Hints, res.Unread)
		}
	}
}

// TestLoaderBeginPackage: what a statement of a BEGIN block sets goes to the package in force at that statement, not at
// the block, and a label before `package` changes nothing. Each row's want is the packages `defined &{"${p}::f"}` finds
// f in on perl 5.42.0, Ex.pm being an Exporter of f and h.pl a file of `sub f ($$)` with no package.
func TestLoaderBeginPackage(t *testing.T) {
	dir := modules(t, map[string]string{
		"Ex.pm": "package Ex;\nuse Exporter 'import';\nour @EXPORT = 'f';\nsub f ($$) { 1 }\n1;\n",
		"h.pl":  "sub f ($$) { 1 }\n1;\n",
	})
	for _, c := range []struct {
		src  string
		want []string
	}{
		{"BEGIN { package P; *f = sub ($$) { 1 } }", []string{"P"}},
		{"BEGIN { *f = sub ($$) { 1 }; package P; }", []string{"main"}},
		{"BEGIN { package P; *main::f = sub ($$) { 1 } }", []string{"main"}},
		{"package Q; BEGIN { package P; *f = sub ($$) { 1 } }", []string{"P"}},
		{"BEGIN { package P { *f = sub ($$) { 1 } } }", []string{"P"}},
		{"BEGIN { { package P; } *f = sub ($$) { 1 } }", []string{"main"}},
		{"BEGIN { L: package P; *f = sub ($$) { 1 } }", []string{"P"}},
		{"sub P::g ($$) { 1 } BEGIN { package P; *f = \\&g }", []string{"P"}},
		{"BEGIN { package P; require Ex; Ex->import }", []string{"P"}},
		{"BEGIN { require Ex; { package P; Ex->import } }", []string{"P"}},
		{"BEGIN { require Ex; package P; Ex->import; package Q; *f = sub ($$) { 1 } }", []string{"P", "Q"}},
		{"BEGIN { package P; require './h.pl' }", []string{"P"}},
		{"BEGIN { package P; if (-e './h.pl') { require './h.pl' } }", []string{"P"}},
		{"L: package P; BEGIN { *f = sub ($$) { 1 } }", []string{"P"}},
		{"BEGIN { package P; if (@ARGV) { *f = sub ($$) { 1 } } else { *f = sub ($$) { 2 } } }", []string{"P"}},
		{"BEGIN { package P { if (@ARGV) { *f = sub ($$) { 1 } } else { *f = sub ($$) { 2 } } } }", []string{"P"}},
		{"BEGIN { package P; if (@ARGV) { *main::f = sub ($$) { 1 } } else { *main::f = sub ($$) { 2 } } }", []string{"main"}},
		{"BEGIN { package P; *f = sub ($$) { 1 } unless defined &f }", []string{"P"}},
		{"sub f ($$) { 1 } BEGIN { package P; *f = sub ($$) { 1 } unless defined &f }", []string{"P"}},
		{"BEGIN { package P; eval { require './h.pl' }; }", []string{"P"}},
		{"L: M: package P; use Ex;", []string{"P"}},
	} {
		res := LoadINC([]byte(c.src+"\n1;\n"), inDir(dir))
		var got []string
		for _, d := range res.Decls {
			pkg, name := d.Package, d.Name
			if i := strings.LastIndex(name, "::"); i >= 0 {
				pkg, name = name[:i], name[i+2:]
			}
			if name == "f" && d.PrototypeKnown && d.Prototype == "($$)" {
				got = append(got, pkg)
			}
		}
		if slices.Sort(got); !slices.Equal(got, c.want) || len(res.Skipped) != 0 {
			t.Errorf("%s: f in %v, skipped %+v; want %v", c.src, got, res.Skipped, c.want)
		}
	}
}

// TestLoaderGapPackages: what is unread of a file or a module may define a sub in any package, and what is unread of a
// BEGIN block in any or in the package its statement names, so a word there that nothing declares is taken as
// its sub. One whose package is known, and is another, leaves the word refused. perl 5.42.0 accepts and refuses the same.
func TestLoaderGapPackages(t *testing.T) {
	dir := modules(t, map[string]string{
		"comp.pl": `package main; no strict "refs"; *{"main::$_"} = sub ($$) { 1 } for "f"; 1;`,
		"dyn.pl":  `package main; eval "sub f (\$\$) { 1 }"; 1;`,
		"h.pl":    `sub f ($$) { 1 } 1;`,
		"Dyn.pm":  `package Dyn; no strict "refs"; *{"main::$_"} = sub ($$) { 1 } for "f"; sub import { *{"main::h"} = sub ($$) { 1 } } 1;`,
		"Bad.pm":  `package Bad; 1; BEGIN { eval "sub main::f { 1 }" } 1;`,
		"Ex.pm":   `package Ex; use Exporter 'import'; our @EXPORT = 'f'; sub f ($$) { 1 } 1;`,
	})
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	for want, srcs := range map[bool][]string{
		true: {
			`BEGIN { package P; require './comp.pl' } f 1, 2;`,
			`BEGIN { package P; do './comp.pl' } f 1, 2;`,
			`BEGIN { package P; require './dyn.pl' } f 1, 2;`,
			`BEGIN { package P; if (-e './comp.pl') { require './comp.pl' } } f 1, 2;`,
			`BEGIN { { package P; require './comp.pl' } } f 1, 2;`,
			`BEGIN { package P; require Dyn } f 1, 2;`,
			`BEGIN { package P { require Dyn } } f 1, 2;`,
			`BEGIN { package P; require Bad } f 1, 2;`,
			`BEGIN { package P; require Dyn; Dyn->import } h 1, 2;`,
			`package P; BEGIN { require './comp.pl' } package main; f 1, 2;`,
			`package P; use Dyn; package main; f 1, 2;`,
			`BEGIN { package P; no strict 'refs'; *{"f"} = sub ($$) { 1 } } package P; f 1, 2;`,
			`BEGIN { package P; *f = sub ($$) { 1 } if !@ARGV } package P; f 1, 2;`,
			`BEGIN { package P; eval { require Ex; Ex->import; 1 } } package P; f 1, 2;`,
			`BEGIN { package P; if (@ARGV) { *f = sub ($$) { 1 } } else { *f = sub ($) { 1 } } } package P; f 1;`,
			`BEGIN { package P; if (@ARGV) { *Q::f = sub ($$) { 1 } } else { *Q::f = sub ($) { 1 } } } package Q; f 1;`,
			`package P; use if $ENV{HOME}, 'Dyn'; package main; f 1, 2;`,
		},
		false: {
			`BEGIN { package P; require './h.pl' } f 1, 2;`,
			`BEGIN { package P; *f = sub ($$) { 1 } } f 1, 2;`,
			`BEGIN { package P; require Ex; Ex->import } f 1, 2;`,
			`BEGIN { package P; if (@ARGV) { *f = sub ($$) { 1 } } else { *f = sub ($) { 1 } } } package R; f 1;`,
			`BEGIN { package P; if (@ARGV) { *f = sub ($$) { 1 } } else { *f = sub ($) { 1 } } } f 1;`,
		},
	} {
		for _, src := range srcs {
			res := LoadINC([]byte(src+"\n"), inDir(dir))
			if f, ref := res.Parse(tab, []byte(src+"\n")); (f != nil) != want {
				t.Errorf("%s: a tree %v, want %v; refusal %+v, unread %+v", src, f != nil, want, ref, res.Unread)
			}
		}
	}
}
