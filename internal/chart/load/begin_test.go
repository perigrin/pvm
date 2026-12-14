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
	res := Load([]byte(src), dir)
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
	res := Load([]byte(src), dir)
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
		"BEGIN { do './t.pl'; }\n":                              "a do FILE",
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

// TestLoaderBeginRequireMissingFileUnread: a BEGIN block's require of a file not found is unread with the reason,
// never a name with no prototype. (perl 5.42.0 dies at `Can't locate`; the loader's search is not perl's @INC.)
func TestLoaderBeginRequireMissingFileUnread(t *testing.T) {
	res := Load([]byte("BEGIN { require './nope.pl' }\nfoo(1);\n"), t.TempDir())
	u := unread(res, "./nope.pl")
	if len(res.Decls) != 0 || len(u) != 1 || u[0].Name != "" || u[0].Reason != notFound {
		t.Errorf("decls %+v, unread %+v; want ./nope.pl unread, not found", res.Decls, res.Unread)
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

// TestLoaderInertBeginGivesNothing: a BEGIN block that neither requires nor imports gives nothing and is not skipped.
// perl 5.42.0: `perl -MO=Deparse,-p -e 'BEGIN { $x = 1 } $y = foo / 25 ; # /; 1'` reads `($y = ('foo' / 25))`.
func TestLoaderInertBeginGivesNothing(t *testing.T) {
	res := Load([]byte("BEGIN { $x = 1 }\nBEGIN { chdir 't' if -d 't'; @INC = ('../lib'); }\nBEGIN { require strict; }\n"))
	if len(res.Decls) != 0 || len(res.Unread) != 0 || len(res.Skipped) != 0 {
		t.Errorf("decls %+v, unread %+v, skipped %+v; want nothing", res.Decls, res.Unread, res.Skipped)
	}
}

// TestLoaderSplitsBuildAndLoad: the file's use statements and BEGIN blocks are read from its own forest, built before
// anything loads (residual A4): a file the chart refuses loads nothing; a require after an inner block, which a
// brace-counting pattern takes for run-time (residual F6), and a `sub BEGIN` block are each read as the tree holds
// them. perl 5.42.0: `perl -MO=Deparse,-p -e 'sub BEGIN { require "./t.pl" } $x = foo / 25 ; # /; 1'` reads
// `foo(/ 25 ; # /)`.
func TestLoaderSplitsBuildAndLoad(t *testing.T) {
	dir := modules(t, map[string]string{"t.pl": helper, "Mod.pm": fromSource})
	refused := Build([]byte("use Mod;\nBEGIN { require './t.pl' }\n) foo (;\n"))
	if refused.Forest != nil || refused.Refusal.Reason == "" {
		t.Fatalf("the refused file: forest %v, refusal %+v; want no forest and a refusal", refused.Forest != nil, refused.Refusal)
	}
	if res := refused.Load(dir); len(res.Loaded) != 0 || len(res.Decls) != 0 || len(res.Unread) != 0 {
		t.Errorf("a refused file: loaded %v, decls %+v, unread %+v; want nothing loaded", res.Loaded, res.Decls, res.Unread)
	}
	b := Build([]byte("use Mod;\nBEGIN { if ($x) { $y = 1 } require './t.pl' }\nsub BEGIN { require './t.pl' }\n"))
	if b.Forest == nil {
		t.Fatalf("refused: %+v", b.Refusal)
	}
	res := b.Load(dir)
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
	res := Load([]byte("use M;\n"), dir)
	wantProto(t, res, "foo", "")
	wantProto(t, res, "bar", "($)")
	wantProto(t, res, "first", "(&@)")
	if len(otherUnread(res.Unread)) != 0 {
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
	root := filepath.Join("..", "..", "..")
	type file struct{ key, path string }
	var files []file
	for _, c := range []struct{ list, prefix, base string }{
		{"in-tree.txt", "", root},
		{"t1.txt", "T1/", t1},
		{"perlgit.txt", "perlgit/", filepath.Join(perl5, "t")},
	} {
		f, err := os.Open(filepath.Join(root, "internal", "chart", "testdata", "oracle", c.list))
		if err != nil {
			t.Fatal(err)
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(nil, 1<<24)
		for sc.Scan() {
			if line := sc.Text(); line != "" && !strings.HasPrefix(line, "#") {
				key, _, _ := strings.Cut(line, "\t")
				files = append(files, file{key, filepath.Join(c.base, strings.TrimPrefix(key, c.prefix))})
			}
		}
		f.Close()
	}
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
				for _, blk := range b.statements(scan(src), false).begins {
					if len(blk.skip) > 0 {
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
		if f, reason, ok := ModuleFacts("R", dir); !ok || !f.Dynamic {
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
	wantProto(t, Load([]byte("use Q;\n"), dir), "bar", "($$)")
	wantProto(t, Load([]byte("use Q2;\n"), dir), "bar", "($)")
	wantProto(t, Load([]byte("use Q5;\n"), dir), "bar", "($)")
	wantProto(t, Load([]byte("use Q7;\n"), dir), "bar", "($)")
}
