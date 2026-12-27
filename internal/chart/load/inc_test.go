// ABOUTME: The loader's @INC: perl's search order, what is never searched, and when a miss is Can't locate or a gap.
// ABOUTME: Each answer is perl 5.42.0's, quoted where it is measured; the directories are ones the test writes.

package load

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/recognize"
)

// exporter is M.pm exporting one sub named name.
func exporter(name string) string {
	return fmt.Sprintf("package M;\nuse Exporter 'import';\nour @EXPORT = qw(%s);\nsub %s { 1 }\n1;\n", name, name)
}

// inDir is dirs as -I from the working directory dir, no perl resolved: perl run as `perl -I. ...` from dir.
func inDir(dir string) INC { return INC{Include: []string{dir}, Cwd: dir} }

// perlLib stands for a resolved perl's library: the pragmas the loader reads natively, each assigning perl 5.42.0's
// $VERSION as its .pm does, which a perl's default @INC always holds.
var perlLib, _ = filepath.Abs(filepath.Join("testdata", "perl"))

// known is an @INC known whole: dirs as the resolved perl's default and nothing else. A row that uses a native pragma
// passes perlLib among dirs, as a real perl's default holds it.
func known(dirs ...string) INC { return INC{Default: dirs, Known: true} }

// from is the name of the sub res declares from M, "" for none.
func from(res *Result) string {
	for _, d := range res.Decls {
		if d.Module == "M" {
			return d.Name
		}
	}
	return ""
}

// TestLoadINCInPerlOrder: @INC is the file's `use lib` and `BEGIN { unshift @INC }`, the most recent first, then -I
// as passed, then PERL5LIB, then perl's default. On 5.42.0, `PERL5LIB=/p5 perl -I/i -e 'use lib "/u"; BEGIN {
// unshift @INC, "/s" } print "@INC"'` prints `/s /u /i /p5` before the defaults. Each directory holds an M.pm
// exporting a sub named after it, and a directory leaves M out once an earlier one is shown to win.
func TestLoadINCInPerlOrder(t *testing.T) {
	names := []string{"s", "u", "l", "i1", "i2", "p1", "p2", "d"}
	for k, want := range names {
		dir := map[string]string{}
		for j, name := range names {
			files := map[string]string{"keep": ""}
			if j >= k {
				files["M.pm"] = exporter(name)
			}
			dir[name] = modules(t, files)
		}
		src := fmt.Sprintf("use lib %q;\nuse lib %q;\nBEGIN { unshift @INC, %q }\nuse M;\n", dir["l"], dir["u"], dir["s"])
		res := LoadINC([]byte(src), INC{Include: []string{dir["i1"], dir["i2"]}, PERL5LIB: []string{dir["p1"], dir["p2"]},
			Default: []string{dir["d"], perlLib}, Known: true})
		if got := from(res); got != want {
			t.Errorf("M found first in %s, want %s (unread %+v, error %+v)", got, want, res.Unread, res.Error)
		}
	}
}

// TestLoadFirstINCMatchWins: a module in two @INC entries is read from the earlier.
func TestLoadFirstINCMatchWins(t *testing.T) {
	a, b := modules(t, map[string]string{"M.pm": exporter("first")}), modules(t, map[string]string{"M.pm": exporter("second")})
	if got := from(LoadINC([]byte("use M;\n"), INC{Include: []string{a, b}, Known: true})); got != "first" {
		t.Errorf("read from %q, want the earlier entry's", got)
	}
	if got := from(LoadINC([]byte("use M;\n"), INC{Include: []string{b}, Default: []string{a}, Known: true})); got != "second" {
		t.Errorf("read from %q, want -I's over the default's", got)
	}
}

// TestLoadINCUseLibAfterUseDoesNotApply: a `use lib` after a `use` does not apply to it, in compile order as perl
// 5.42.0 has it; the miss is then Can't locate.
func TestLoadINCUseLibAfterUseDoesNotApply(t *testing.T) {
	dir := modules(t, map[string]string{"M.pm": exporter("one")})
	res := LoadINC([]byte(fmt.Sprintf("use M;\nuse lib %q;\n", dir)), known(perlLib))
	if res.Error == nil || res.Error.Module != "M" {
		t.Errorf("error %+v, decls %+v; want Can't locate M", res.Error, res.Decls)
	}
	if got := from(LoadINC([]byte(fmt.Sprintf("use lib %q;\nuse M;\n", dir)), known(perlLib))); got != "one" {
		t.Errorf("use lib before the use: read %q, want M's one", got)
	}
}

// TestLoadSearchesNoFileDirectory: a module beside the file is not found unless its directory is on @INC.
func TestLoadSearchesNoFileDirectory(t *testing.T) {
	dir := modules(t, map[string]string{"main.pl": "use M;\n", "M.pm": exporter("one")})
	src, err := os.ReadFile(filepath.Join(dir, "main.pl"))
	if err != nil {
		t.Fatal(err)
	}
	if res := LoadINC(src, known()); res.Error == nil || from(res) != "" {
		t.Errorf("error %+v, decls %+v; want M not found beside the file", res.Error, res.Decls)
	}
	if got := from(LoadINC(src, INC{Include: []string{dir}, Known: true})); got != "one" {
		t.Errorf("with its directory on @INC, read %q, want one", got)
	}
}

// TestLoadSearchesNoCurrentDirectory: neither the working directory nor `.` is searched, even holding the module, as
// perl has not since 5.26.
func TestLoadSearchesNoCurrentDirectory(t *testing.T) {
	dir := modules(t, map[string]string{"M.pm": exporter("one")})
	t.Chdir(dir)
	res := LoadINC([]byte("use M;\n"), INC{Known: true, Cwd: dir})
	if res.Error == nil || from(res) != "" {
		t.Errorf("error %+v, decls %+v; want Can't locate M", res.Error, res.Decls)
	}
}

// TestLoadRelativeIncludeAgainstCwd: a relative -I resolves against the invocation's working directory.
func TestLoadRelativeIncludeAgainstCwd(t *testing.T) {
	cwd := modules(t, map[string]string{"rel/M.pm": exporter("one")})
	if got := from(LoadINC([]byte("use M;\n"), INC{Include: []string{"rel"}, Known: true, Cwd: cwd})); got != "one" {
		t.Errorf("read %q, want rel/M.pm under the working directory", got)
	}
	other := t.TempDir()
	if res := LoadINC([]byte("use M;\n"), INC{Include: []string{"rel"}, Known: true, Cwd: other}); res.Error == nil {
		t.Errorf("from another working directory: decls %+v, want Can't locate", res.Decls)
	}
}

// TestLoadCantLocateWhenINCKnown: with the whole @INC known, a module neither found nor declared by a .tpm is perl's
// Can't locate at the use, and the rest of the file is read.
func TestLoadCantLocateWhenINCKnown(t *testing.T) {
	res := LoadINC([]byte("use List::Util qw(first);\nuse Nope::Nope;\nuse Scalar::Util qw(blessed);\n"), known(t.TempDir()))
	if res.Error == nil || res.Error.Module != "Nope::Nope" || res.Error.Line != 2 {
		t.Fatalf("error %+v, want Can't locate Nope::Nope at line 2", res.Error)
	}
	if len(decls(res, "first")) != 1 || len(decls(res, "blessed")) != 1 {
		t.Errorf("decls %+v, want first and blessed", res.Decls)
	}
}

// TestLoadCantLocateMatchesPerlWording: the message is perl 5.42.0's, the module as a path and @INC as perl lists
// it, at the line the use ends. `perl -I/i -c f.pl`, f.pl's line 2 ending `use\n
// Foo::Bar\n  qw(a);` on line 4, says `Can't locate Foo/Bar.pm in @INC (you may need to install the Foo::Bar module)
// (@INC entries checked: /i ...) at f.pl line 4.`
func TestLoadCantLocateMatchesPerlWording(t *testing.T) {
	src := "use lib 'rel';\nuse if $x, 'Q';\nuse\n  Foo::Bar\n  qw(a);\nuse Other;\n"
	res := LoadINC([]byte(src), INC{Include: []string{"/i"}, PERL5LIB: []string{"/p5"}, Default: []string{"/d1", "/d2", perlLib}, Known: true})
	want := "Can't locate Foo/Bar.pm in @INC (you may need to install the Foo::Bar module) (@INC entries checked: rel /i /p5 /d1 /d2 " + perlLib + ")"
	if res.Error == nil || res.Error.Message != want || res.Error.Line != 5 {
		t.Fatalf("error %+v, want %q at line 5", res.Error, want)
	}
}

// TestLoadGapWhenINCUnknown: with no perl resolved, or a `use lib` argument the loader cannot compute, a module not
// found is a loader gap: unread, not Can't locate.
func TestLoadGapWhenINCUnknown(t *testing.T) {
	for name, c := range map[string]struct {
		src string
		inc INC
	}{
		"no perl":          {"use Nope;\n", INC{Include: []string{t.TempDir()}}},
		"computed use lib": {"use lib \"$FindBin::Bin/lib\";\nuse Nope;\n", known(t.TempDir(), perlLib)},
	} {
		res := LoadINC([]byte(c.src), c.inc)
		if res.Error != nil || len(unread(res, "Nope")) != 1 {
			t.Errorf("%s: error %+v, unread %+v; want Nope a loader gap", name, res.Error, res.Unread)
		}
	}
	// a guarded unshift may not run: its directory is not searched, and a miss is a gap
	dir := modules(t, map[string]string{"M.pm": exporter("one")})
	res := LoadINC([]byte(fmt.Sprintf("BEGIN { unshift @INC, %q, %q if $ENV{X} }\nuse M;\n", dir, dir)), known(t.TempDir()))
	if res.Error != nil || from(res) != "" || len(unread(res, "M")) != 1 {
		t.Errorf("guarded unshift: error %+v, decls %+v, unread %+v; want M a gap", res.Error, res.Decls, res.Unread)
	}
	if res := Load([]byte("use Nope;\n")); res.Error != nil || len(unread(res, "Nope")) != 1 {
		t.Errorf("Load: error %+v, unread %+v; Load resolves no perl", res.Error, res.Unread)
	}
}

// TestLoadINCUncomputableUseLibMakesMissAGap: with -I, PERL5LIB and the default all known, one `use lib` argument the
// loader cannot compute makes a later miss a gap, and an earlier miss is still Can't locate.
func TestLoadINCUncomputableUseLibMakesMissAGap(t *testing.T) {
	inc := INC{Include: []string{t.TempDir()}, PERL5LIB: []string{t.TempDir()}, Default: []string{t.TempDir(), perlLib}, Known: true}
	res := LoadINC([]byte("use lib 'a', dirname(__FILE__);\nuse Nope;\n"), inc)
	if res.Error != nil || len(unread(res, "Nope")) != 1 || !strings.Contains(unread(res, "Nope")[0].Reason, "use lib") {
		t.Errorf("error %+v, unread %+v; want Nope a gap naming the use lib", res.Error, res.Unread)
	}
	if res := LoadINC([]byte("use Nope;\nuse lib dirname(__FILE__);\n"), inc); res.Error == nil {
		t.Errorf("a miss before the computed use lib: unread %+v, want Can't locate", res.Unread)
	}
}

// TestLoadTpmLocates: a module an embedded .tpm declares is located though no .pm for it is found, with no perl.
func TestLoadTpmLocates(t *testing.T) {
	res := LoadINC([]byte("use List::Util qw(first);\n"), INC{})
	wantProto(t, res, "first", "(&@)")
	if res.Error != nil || len(res.Unread) != 0 {
		t.Errorf("error %+v, unread %+v; want List::Util located by its .tpm", res.Error, res.Unread)
	}
}

// TestLoadTpmLocatesWithINCKnown: the same with the whole @INC known and holding no List/Util.pm: no Can't locate.
func TestLoadTpmLocatesWithINCKnown(t *testing.T) {
	res := LoadINC([]byte("use List::Util qw(first);\n"), known(t.TempDir()))
	wantProto(t, res, "first", "(&@)")
	if res.Error != nil {
		t.Errorf("error %+v; a .tpm locates", res.Error)
	}
}

// TestLoadPragmasLocatedWithoutPerl: strict, warnings and feature are detected natively, so located with no perl
// resolved, and with an @INC known that holds them as a perl's does. One known @INC that lacks them is perl's Can't
// locate (TestLoaderPragmaFollowsPerl).
func TestLoadPragmasLocatedWithoutPerl(t *testing.T) {
	src := []byte("use strict;\nuse warnings;\nuse feature 'say';\n")
	for _, inc := range []INC{{}, known(t.TempDir(), perlLib)} {
		if res := LoadINC(src, inc); res.Error != nil || len(res.Unread) != 0 {
			t.Errorf("known %v: error %+v, unread %+v; want the pragmas located", inc.Known, res.Error, res.Unread)
		}
	}
}

// TestLoadINCHookIsGap: a code reference on @INC, by `BEGIN { unshift @INC, sub {...} }` or `use lib \&f`, makes a
// module not otherwise found a gap: perl 5.42.0 asks the hook, whose answer the loader does not read.
func TestLoadINCHookIsGap(t *testing.T) {
	for _, src := range []string{
		"BEGIN { unshift @INC, sub { return } }\nuse Nope;\n",
		"BEGIN { unshift(@INC, \\&hook) }\nuse Nope;\n",
	} {
		res := LoadINC([]byte(src), known(t.TempDir()))
		if res.Error != nil || len(unread(res, "Nope")) != 1 || !strings.Contains(unread(res, "Nope")[0].Reason, "hook") {
			t.Errorf("%q: error %+v, unread %+v; want Nope a gap naming the hook", src, res.Error, res.Unread)
		}
	}
}

// TestLoadINCWriteLocates: a literal `$INC{'M.pm'}` write in a BEGIN block before `use M` locates M from the package M
// of the same file, as perl 5.42.0 has compiled it by then: the subs declared before the use, its own import making
// it dynamic. `perl -c` compiles each of these. A `BEGIN { X->import }` requires nothing, so X is the same file's
// package too.
func TestLoadINCWriteLocates(t *testing.T) {
	inc := known(t.TempDir())
	src := "BEGIN {\n  package Src;\n  $INC{'Src.pm'} = __FILE__;\n  sub import { 1 }\n}\n{ use Src; }\n"
	res := LoadINC([]byte(src), inc)
	if res.Error != nil || len(unread(res, "Src")) != 1 || !strings.Contains(unread(res, "Src")[0].Reason, "own import") {
		t.Errorf("own import: error %+v, unread %+v; want Src located and dynamic", res.Error, res.Unread)
	}
	// Exporter's import with @EXPORT set in the BEGIN block: the assignment ran, and is not read, so a gap.
	src = "BEGIN { package E; use Exporter 'import'; our @EXPORT = qw(e); sub e ($) { 1 } }\nBEGIN { $INC{\"E.pm\"} = 1 }\nuse E;\n"
	if res := LoadINC([]byte(src), inc); res.Error != nil || len(unread(res, "E")) != 1 {
		t.Errorf("exporter: error %+v, unread %+v; want E located, its export list unread", res.Error, res.Unread)
	}
	// @EXPORT assigned at the top level has not run when the use imports, so nothing is imported (5.42.0: `package
	// M; use Exporter "import"; our @EXPORT = ("f"); sub f($){1} package main; BEGIN{$INC{"M.pm"}=1} use M;` leaves
	// main::f undefined).
	src = "package M;\nuse Exporter 'import';\nour @EXPORT = qw(f);\nsub f ($) { 1 }\npackage main;\nBEGIN { $INC{'M.pm'} = 1 }\nuse M;\n"
	if res := LoadINC([]byte(src), inc); res.Error != nil || len(otherUnread(res.Unread)) != 0 || len(decls(res, "f")) != 0 {
		t.Errorf("top-level @EXPORT: error %+v, unread %+v, decls %+v; want M located, nothing imported", res.Error, res.Unread, res.Decls)
	}
	// Another package's import is not M's.
	src = "sub import { 1 }\npackage Other;\nsub import { 1 }\npackage main;\nBEGIN { $INC{'M.pm'} = 1 }\nuse M;\n"
	if res := LoadINC([]byte(src), inc); res.Error != nil || len(res.Unread) != 0 {
		t.Errorf("other packages: error %+v, unread %+v; want M's facts alone", res.Error, res.Unread)
	}
	src = "BEGIN {\n  package X;\n  sub import { 1 }\n}\n{\n  package Y;\n  BEGIN { X->import; }\n}\n"
	if res := LoadINC([]byte(src), inc); res.Error != nil || len(unread(res, "X")) != 1 || !strings.Contains(unread(res, "X")[0].Reason, "own import") {
		t.Errorf("X->import: error %+v, unread %+v; want X the same file's package", res.Error, res.Unread)
	}
}

// TestLoadINCWriteUncomputableIsGap: a %INC write whose key the loader cannot compute makes a later miss a gap.
func TestLoadINCWriteUncomputableIsGap(t *testing.T) {
	res := LoadINC([]byte("BEGIN { $INC{$name} = 1 }\nuse Nope;\n"), known(t.TempDir()))
	if res.Error != nil || len(unread(res, "Nope")) != 1 || !strings.Contains(unread(res, "Nope")[0].Reason, "%INC") {
		t.Errorf("error %+v, unread %+v; want Nope a gap naming the %%INC write", res.Error, res.Unread)
	}
}

// TestLoadINCWriteExportListMentionIsGap: an export list or @ISA of the %INC-written package mentioned in a BEGIN
// block before the use, by push in the package or qualified from another, has run and is not read, so the use is a
// gap and never a wrong import. On 5.42.0, `package M; use Exporter "import"; sub f ($) { 1 } package main; BEGIN {
// push @M::EXPORT, "f"; $INC{"M.pm"} = 1 } use M;` gives main::f prototype `$`, as does `push @EXPORT, "f"` in M.
func TestLoadINCWriteExportListMentionIsGap(t *testing.T) {
	inc := known(t.TempDir())
	for _, src := range []string{
		"package M;\nuse Exporter 'import';\nsub f ($) { 1 }\npackage main;\nBEGIN { push @M::EXPORT, 'f'; $INC{'M.pm'} = 1 }\nuse M;\n",
		"package M;\nuse Exporter 'import';\nsub f ($) { 1 }\nBEGIN { push @EXPORT, 'f'; $INC{'M.pm'} = 1 }\npackage main;\nuse M;\n",
		"package M;\nsub f ($) { 1 }\npackage main;\nBEGIN { @M::ISA = ('Exporter'); $INC{'M.pm'} = 1 }\nuse M;\n",
		"package M;\nuse Exporter 'import';\nsub f ($) { 1 }\npackage main;\nBEGIN { $M::EXPORT_TAGS{all} = ['f']; $INC{'M.pm'} = 1 }\nuse M;\n",
		// globs naming M from another package: perl 5.42.0 imports main::f for both
		"package M;\nuse Exporter 'import';\nsub f ($) { 1 }\npackage main;\nBEGIN { *M::EXPORT = ['f']; $INC{'M.pm'} = 1 }\nuse M;\n",
		"package M;\nsub f ($) { 1 }\npackage main;\nBEGIN { *M::import = sub { *{caller() . '::f'} = \\&M::f }; $INC{'M.pm'} = 1 }\nuse M;\n",
	} {
		res := LoadINC([]byte(src), inc)
		if res.Error != nil || len(unread(res, "M")) != 1 {
			t.Errorf("%q: error %+v, unread %+v, decls %+v; want M a gap", src, res.Error, res.Unread, res.Decls)
		}
	}
	// another package's export list is not M's: the push is an unknown write to N, the block's own gap (amendment
	// §3.3), and M stays static
	src := "package M;\nsub f ($) { 1 }\npackage N;\nBEGIN { push @EXPORT, 'g'; push @N::EXPORT, 'g'; $INC{'M.pm'} = 1 }\npackage main;\nuse M;\n"
	if res := LoadINC([]byte(src), inc); res.Error != nil || len(unread(res, "M")) != 0 || len(unread(res, "BEGIN")) == 0 {
		t.Errorf("N's export list: error %+v, unread %+v; want M static and the push a gap", res.Error, res.Unread)
	}
}

// TestLoadUseInsideBeginSeesINCBeforeIt: a use inside a BEGIN block compiles before the block runs, so it does not
// see the block's unshift. perl 5.42.0: `BEGIN { unshift @INC, "x/lib"; use Q; }` is Can't locate Q.pm, where
// `BEGIN { unshift @INC, "x/lib" } use Q;` finds x/lib/Q.pm.
func TestLoadUseInsideBeginSeesINCBeforeIt(t *testing.T) {
	dir := modules(t, map[string]string{"Q.pm": "package Q;\n1;\n"})
	res := LoadINC([]byte(fmt.Sprintf("BEGIN { unshift @INC, %q; use Q; }\n", dir)), known())
	if res.Error == nil || res.Error.Module != "Q" {
		t.Errorf("error %+v, loaded %v; want Can't locate Q", res.Error, res.Loaded)
	}
	res = LoadINC([]byte(fmt.Sprintf("BEGIN { unshift @INC, %q }\nuse Q;\n", dir)), known())
	if res.Error != nil {
		t.Errorf("use after the block: error %+v, want Q found", res.Error)
	}
}

// TestLoadCantLocateHintFollowsPerl: perl 5.42.0 gives "(you may need to install the X module)" except where the
// module's path before .pm is one character: `use Q;` and `use _;` have no hint; `use Ab;`, `use Q1;`, `use A::Q;`
// and `use Q::R;` have it.
func TestLoadCantLocateHintFollowsPerl(t *testing.T) {
	for module, want := range map[string]string{
		"Q":    "Can't locate Q.pm in @INC (@INC entries checked: /d)",
		"_":    "Can't locate _.pm in @INC (@INC entries checked: /d)",
		"Ab":   "Can't locate Ab.pm in @INC (you may need to install the Ab module) (@INC entries checked: /d)",
		"A::Q": "Can't locate A/Q.pm in @INC (you may need to install the A::Q module) (@INC entries checked: /d)",
		"Q::R": "Can't locate Q/R.pm in @INC (you may need to install the Q::R module) (@INC entries checked: /d)",
	} {
		res := LoadINC([]byte("use "+module+";\n"), known("/d"))
		if res.Error == nil || res.Error.Message != want {
			t.Errorf("use %s: error %+v, want %q", module, res.Error, want)
		}
	}
}

// TestLoadCantLocateOldPackageSeparator: `use Q'R` names Q::R, and perl 5.42.0 says `Can't locate Q/R.pm in @INC (you
// may need to install the Q::R module)`.
func TestLoadCantLocateOldPackageSeparator(t *testing.T) {
	res := LoadINC([]byte("use Q'R;\n"), known("/d"))
	want := "Can't locate Q/R.pm in @INC (you may need to install the Q::R module) (@INC entries checked: /d)"
	if res.Error == nil || res.Error.Message != want {
		t.Errorf("error %+v, want %q", res.Error, want)
	}
}

// TestLoaderOldSeparatorGlobIsDynamic: a BEGIN block naming a same-file %INC package's import or export list with the
// old separator, `*M'import` or `*M'EXPORT`, before `use M` makes M dynamic, as `*M::import` does: perl 5.42.0's
// default apostrophe_as_package_separator reads `M'x` as M::x. On 5.42.0, `perl -MO=Deparse,-p -e 'package M; sub f
// ($) { 1 } package main; BEGIN { *M'EXPORT = ["f"]; @M::ISA = ("Exporter"); require Exporter; $INC{"M.pm"} = 1 } use
// M; $y = f 1, 2;'` reads `(($y = f(1)), '???')`, f imported with its prototype.
func TestLoaderOldSeparatorGlobIsDynamic(t *testing.T) {
	inc := known(t.TempDir())
	for _, w := range []string{"*M'EXPORT = ['f']", "*M'import = sub { 1 }", "push @M'EXPORT, 'f'"} {
		src := "package M;\nsub f ($) { 1 }\npackage main;\nBEGIN { " + w + "; $INC{'M.pm'} = 1 }\nuse M;\n"
		res := LoadINC([]byte(src), inc)
		if u := unread(res, "M"); res.Error != nil || len(u) != 1 || !strings.Contains(u[0].Reason, "may define") {
			t.Errorf("%q: error %+v, unread %+v; want M dynamic, a gap at the use", w, res.Error, res.Unread)
		}
	}
}

// TestLoaderINCEditsFollowPerl: push, shift, pop, `@INC = LIST` and `no lib` edit @INC as perl does, each where its
// statement compiles. perl 5.42.0: `perl -I/a -I/b -e 'BEGIN { shift @INC; push @INC, "/z" } no lib "/b"; print
// "@INC"'` prints perl's default followed by /z. Each directory holds an M.pm exporting a sub named after it.
func TestLoaderINCEditsFollowPerl(t *testing.T) {
	dirs := map[string]string{}
	for _, n := range []string{"a", "b", "z", "d", "s"} {
		dirs[n] = modules(t, map[string]string{"M.pm": exporter(n)})
	}
	inc := INC{Include: []string{dirs["a"], dirs["b"]}, Default: []string{dirs["d"], perlLib}, Known: true}
	for src, want := range map[string]string{
		"BEGIN { shift @INC; push @INC, '" + dirs["z"] + "' }\nno lib '" + dirs["b"] + "';\nuse M;\n": "d",
		"BEGIN { shift @INC; shift @INC; shift @INC; push @INC, '" + dirs["z"] + "' }\nuse M;\n":      "z",
		"BEGIN { @INC = ('" + dirs["s"] + "', '" + dirs["a"] + "') }\nuse M;\n":                       "s",
		"BEGIN { pop @INC; pop @INC; pop @INC; pop @INC; }\nuse M;\n":                                 "",
		"BEGIN { push(@INC, '" + dirs["z"] + "'); unshift @INC, '" + dirs["s"] + "' }\nuse M;\n":      "s",
	} {
		res := LoadINC([]byte(src), inc)
		switch got := from(res); {
		case want == "" && (res.Error == nil || res.Error.Module != "M"):
			t.Errorf("%q: error %+v, decls %+v; want Can't locate M, @INC emptied", src, res.Error, res.Decls)
		case want != "" && got != want:
			t.Errorf("%q: M from %q, want %q; unread %+v, error %+v", src, got, want, res.Unread, res.Error)
		}
	}
	// use M before the edit sees @INC as it was
	if res := LoadINC([]byte("use M;\nBEGIN { shift @INC }\n"), inc); from(res) != "a" {
		t.Errorf("use before the edit: M from %q, want a", from(res))
	}
}

// TestLoaderNoMissingModuleCantLocate: `no M` loads M as `use M` does, so with the whole @INC known a module not
// found is perl's Can't locate at the `no`. perl 5.42.0: `perl -e 'no Missing::Module;'` dies `Can't locate
// Missing/Module.pm in @INC (you may need to install the Missing::Module module) (@INC entries checked: ...)`.
func TestLoaderNoMissingModuleCantLocate(t *testing.T) {
	src := "use strict;\nno Missing::Module;\n"
	res := LoadINC([]byte(src), known(t.TempDir(), perlLib))
	if res.Error == nil || res.Error.Module != "Missing::Module" || res.Error.Line != 2 || !strings.HasPrefix(res.Error.Message, "Can't locate Missing/Module.pm") {
		t.Errorf("error %+v, want Can't locate Missing::Module at line 2", res.Error)
	}
}

// TestLoaderUnknownINCWriteSuspendsCantLocate: after an unknown write that may reach @INC or %INC, or a write to
// CORE::GLOBAL::require the loader does not read, a module not found is a loader gap at its use, never Can't locate
// (amendment §3.3), since the write may have made it locatable. perl 5.42.0: `perl -e 'BEGIN { *CORE::GLOBAL::require
// = sub {1} } use Nonexistent; print "ok\n"'` prints ok.
func TestLoaderUnknownINCWriteSuspendsCantLocate(t *testing.T) {
	for _, src := range []string{
		"BEGIN { eval q{unshift @INC, 'lib'} }\nuse Foo;\n",
		"BEGIN { *CORE::GLOBAL::require = sub {1} }\nuse Nonexistent;\n",
		"BEGIN { frob() }\nuse Foo;\n",
	} {
		res := LoadINC([]byte(src), known(t.TempDir()))
		var gap bool
		for _, u := range res.Unread {
			gap = gap || u.Pos == len(src)-1 && strings.Contains(u.Reason, "not found")
		}
		if res.Error != nil || !gap {
			t.Errorf("%q: error %+v, unread %+v; want a gap at the use and no Can't locate", src, res.Error, res.Unread)
		}
	}
}

// TestLoaderINCEditsWithoutPerl: with no perl resolved, @INC is still edited as perl edits it; only the default's
// entries are unknown. perl 5.42.0, IM.pm in a: `perl -Ia -e 'BEGIN { @INC = ("/nonexistent") } use IM;'` dies Can't
// locate IM.pm (@INC entries checked: /nonexistent), and so do `BEGIN { shift @INC } use IM;` and `no lib "a"; use
// IM;`, whose @INC is then the default alone. That default is not known here, so the last two are gaps, never IM read
// from a.
func TestLoaderINCEditsWithoutPerl(t *testing.T) {
	a, b := modules(t, map[string]string{"IM.pm": exporter("ima")}), modules(t, map[string]string{"IM.pm": exporter("imb")})
	inc := INC{Include: []string{a}}
	res := LoadINC([]byte("BEGIN { @INC = ('/nonexistent') }\nuse IM;\n"), inc)
	if res.Error == nil || res.Error.Module != "IM" || !strings.Contains(res.Error.Message, "(@INC entries checked: /nonexistent)") {
		t.Errorf("@INC = LIST: error %+v; want Can't locate IM.pm checking /nonexistent", res.Error)
	}
	if res := LoadINC([]byte("BEGIN { @INC = ('"+b+"') }\nuse IM;\n"), inc); len(decls(res, "imb")) != 1 || len(decls(res, "ima")) != 0 {
		t.Errorf("@INC = (b): decls %+v, error %+v; want IM read from b", res.Decls, res.Error)
	}
	for _, src := range []string{"BEGIN { shift @INC }\nuse IM;\n", "no lib '" + a + "';\nuse IM;\n"} {
		res := LoadINC([]byte(src), inc)
		if res.Error != nil || len(res.Decls) != 0 || !slices.ContainsFunc(unread(res, "IM"), func(u Unread) bool { return strings.Contains(u.Reason, notFound) }) {
			t.Errorf("%q: decls %+v, unread %+v, error %+v; want IM not found, a gap", src, res.Decls, res.Unread, res.Error)
		}
	}
}

// TestLoaderDotPathsFromWorkingDirectory: perl resolves a require, do or @INC entry beginning ./ or ../ against its
// working directory, never through @INC. perl 5.42.0, from w/t with w/t/test.pl defining `sub tp ($)`: `perl -e
// 'BEGIN { @INC = "../lib"; require "./test.pl" } print tp 1, 2'` prints 12; from w with -It, `perl -It -e 'BEGIN {
// require "./test.pl" }'` dies `Can't locate ./test.pl`.
func TestLoaderDotPathsFromWorkingDirectory(t *testing.T) {
	w := t.TempDir()
	os.MkdirAll(filepath.Join(w, "t"), 0o755)
	os.WriteFile(filepath.Join(w, "t", "test.pl"), []byte("sub tp ($) { 1 }\n1;\n"), 0o644)
	src := "BEGIN { @INC = '../lib'; require './test.pl' }\n"
	if res := LoadINC([]byte(src), INC{Include: []string{t.TempDir()}, Cwd: filepath.Join(w, "t")}); len(decls(res, "tp")) != 1 || res.Error != nil {
		t.Errorf("from w/t: decls %+v, unread %+v, error %+v; want tp from ./test.pl", res.Decls, res.Unread, res.Error)
	}
	res := LoadINC([]byte("BEGIN { require './test.pl' }\n"), INC{Include: []string{filepath.Join(w, "t")}, Cwd: w})
	if res.Error == nil || res.Error.Message != "Can't locate ./test.pl" || len(res.Decls) != 0 {
		t.Errorf("from w with -It: decls %+v, error %+v; want Can't locate ./test.pl", res.Decls, res.Error)
	}
	if res := LoadINC([]byte("BEGIN { do './test.pl' }\n"), INC{Include: []string{filepath.Join(w, "t")}, Cwd: w}); res.Error != nil || len(res.Decls) != 0 {
		t.Errorf("do from w: decls %+v, error %+v; want nothing and no error", res.Decls, res.Error)
	}
}

// TestLoaderChdirFollowed: a compile-time chdir with a literal argument, guarded or not by a file test on a literal,
// moves the working directory as perl's does; any other is an unknown write to it, after which a ./ require is a gap.
// perl 5.42.0, w/t/test.pl defining tp and w/t/lib/M.pm: from w and from w/t alike, `BEGIN { chdir "t" if -d "t";
// require "./test.pl" } print tp 1, 2` prints 12; from w, `BEGIN { chdir "t" } use lib "lib"; use M;` reads w/t/lib/M.pm.
func TestLoaderChdirFollowed(t *testing.T) {
	w := t.TempDir()
	os.MkdirAll(filepath.Join(w, "t", "lib"), 0o755)
	os.WriteFile(filepath.Join(w, "t", "test.pl"), []byte("sub tp ($) { 1 }\n1;\n"), 0o644)
	os.WriteFile(filepath.Join(w, "t", "lib", "M.pm"), []byte(exporter("tl")), 0o644)
	for _, c := range []struct{ src, cwd string }{
		{"BEGIN { chdir 't' if -d 't'; require './test.pl' }\n", w},
		{"BEGIN { chdir 't' if -d 't'; require './test.pl' }\n", filepath.Join(w, "t")},
		{"BEGIN { chdir('t'); require './test.pl' }\n", w},
		{"BEGIN { chdir '..' unless -d 't'; chdir 't'; require './test.pl' }\n", filepath.Join(w, "t")},
	} {
		if res := LoadINC([]byte(c.src), INC{Cwd: c.cwd}); len(decls(res, "tp")) != 1 || res.Error != nil {
			t.Errorf("%q from %s: decls %+v, unread %+v, error %+v; want tp", c.src, c.cwd, res.Decls, res.Unread, res.Error)
		}
	}
	// perl.git's t/mro preamble: from w, `BEGIN { unless (-d "blib") { chdir "t" if -d "t"; } require "./test.pl" }`
	// reads w/t/test.pl, and with w/blib present dies `Can't locate ./test.pl`
	guarded := "BEGIN { unless (-d 'blib') { chdir 't' if -d 't'; } require './test.pl' }\n"
	if res := LoadINC([]byte(guarded), INC{Cwd: w}); len(decls(res, "tp")) != 1 || res.Error != nil || len(res.Unread) != 0 {
		t.Errorf("guarded chdir: decls %+v, unread %+v, error %+v; want tp and nothing unread", res.Decls, res.Unread, res.Error)
	}
	blib := t.TempDir()
	os.MkdirAll(filepath.Join(blib, "blib"), 0o755)
	os.MkdirAll(filepath.Join(blib, "t"), 0o755)
	os.WriteFile(filepath.Join(blib, "t", "test.pl"), []byte("sub tp ($) { 1 }\n1;\n"), 0o644)
	if res := LoadINC([]byte(guarded), INC{Cwd: blib}); res.Error == nil || res.Error.Module != "./test.pl" {
		t.Errorf("guarded chdir with blib: decls %+v, error %+v; want Can't locate ./test.pl", res.Decls, res.Error)
	}
	if res := LoadINC([]byte("BEGIN { chdir 't' }\nuse lib 'lib';\nuse M;\n"), INC{Cwd: w}); len(decls(res, "tl")) != 1 {
		t.Errorf("use lib after chdir: decls %+v, unread %+v, error %+v; want M from w/t/lib", res.Decls, res.Unread, res.Error)
	}
	res := LoadINC([]byte("BEGIN { chdir $d; require './test.pl' }\n"), INC{Cwd: filepath.Join(w, "t")})
	if res.Error != nil || len(res.Decls) != 0 || len(res.Unread) == 0 {
		t.Errorf("computed chdir: decls %+v, unread %+v, error %+v; want a gap and no tp", res.Decls, res.Unread, res.Error)
	}
}

// TestLoaderMissingRequiredFileCantLocate: with the whole @INC known, a required file not found on it is perl's Can't
// locate, as a module not located is; a do of one is no error, and with @INC not known in full it is a gap. perl
// 5.42.0: `perl -e 'BEGIN { @INC = ("/x") } BEGIN { require "nosuch.pl" }'` dies `Can't locate nosuch.pl in @INC
// (@INC entries checked: /x)`.
func TestLoaderMissingRequiredFileCantLocate(t *testing.T) {
	res := LoadINC([]byte("BEGIN { require 'nosuch.pl' }\n"), known("/x"))
	if res.Error == nil || res.Error.Module != "nosuch.pl" || res.Error.Message != "Can't locate nosuch.pl in @INC (@INC entries checked: /x)" {
		t.Errorf("error %+v; want Can't locate nosuch.pl in @INC (@INC entries checked: /x)", res.Error)
	}
	for _, src := range []string{"BEGIN { do 'nosuch.pl' }\n", "BEGIN { frob() }\nBEGIN { require 'nosuch.pl' }\n"} {
		if res := LoadINC([]byte(src), known("/x")); res.Error != nil {
			t.Errorf("%q: error %+v; want none", src, res.Error)
		}
	}
}

// TestMissingModuleKeepsTheTree: a module missing from a known @INC is perl's error at each statement that loads it,
// and the rest of the file is read as after any import not followed: what comes later is declared, what the module would
// declare is a gap at the statement, and the file has a tree. perl 5.42.0 dies at each of these with that message.
func TestMissingModuleKeepsTheTree(t *testing.T) {
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	dir := modules(t, map[string]string{
		"parent.pm":  "package parent;\nour $VERSION = '0.242';\n1;\n",
		"feature.pm": "package feature;\nour $VERSION = '1.97';\n1;\n",
	})
	for _, src := range []string{
		"use Nope;", "use Nope 'plan';", "no Nope;", "use parent 'Nope';", "BEGIN { require Nope }",
		"BEGIN { require Nope; Nope->import('plan') }", "use feature 'class'; class K :isa(Nope) {}",
	} {
		full := src + "\nuse List::Util 'first';\nmy $x = first { $_ } 1, 2;\n"
		res := LoadINC([]byte(full), known(dir))
		if len(res.Errors) != 1 || res.Error != res.Errors[0] || res.Error.Module != "Nope" || res.Error.Line != 1 ||
			!strings.HasPrefix(res.Error.Message, "Can't locate Nope.pm in @INC (you may need to install the Nope module) (@INC entries checked: ") {
			t.Errorf("%s: errors %+v, want one Can't locate Nope.pm at line 1", src, res.Errors)
		}
		if len(decls(res, "first")) != 1 {
			t.Errorf("%s: decls %+v, want first, imported after it", src, res.Decls)
		}
		if !slices.ContainsFunc(res.Unread, func(u Unread) bool { return u.Name == "" && strings.Contains(u.Reason, notFound) }) {
			t.Errorf("%s: unread %+v, want a gap for what Nope would declare", src, res.Unread)
		}
		if f, ref := res.Parse(tab, []byte(full)); f == nil {
			t.Errorf("%s: no tree: %+v", src, ref)
		}
	}
}

// TestMissingModuleBeforeItsCalls: a call to what a missing module would have given changes nothing: perl 5.42.0 dies at
// the use, before it reads the call, with Can't locate and the module.
func TestMissingModuleBeforeItsCalls(t *testing.T) {
	dir := modules(t, map[string]string{
		"Foo/Bar.pm": "package Foo::Bar;\nrequire XSLoader;\nXSLoader::load();\n1;\n",
		"Foo/Bar.xs": "MODULE = Foo::Bar\t\tPACKAGE = Foo::Unzip\n\nvoid\nnew(class, a, b)\n\tchar * class\n",
	})
	for src, module := range map[string]string{
		"use No::Such::Module;\n1;":                                       "No::Such::Module",
		"use NotThere; my $f; s2 $f;":                                     "NotThere",
		"use Nowhere::To::Be::Found;\nsubtest 'x' => sub { 1 };\n":        "Nowhere::To::Be::Found",
		"use NotThere; use Foo::Bar; my ($u, $e) = new Foo::Unzip(1, 1);": "NotThere",
	} {
		res := LoadINC([]byte(src), known(dir, perlLib))
		if len(res.Errors) != 1 || res.Error.Module != module || !strings.HasPrefix(res.Error.Message, "Can't locate ") {
			t.Errorf("%q: errors %+v, want Can't locate %s alone", src, res.Errors, module)
		}
	}
}

// TestTwoMissingModules: each statement that loads a missing module or file has its own error, in file order, and Error
// is the first, the one perl gives.
func TestTwoMissingModules(t *testing.T) {
	inc := known(t.TempDir())
	inc.Cwd = t.TempDir()
	res := LoadINC([]byte("use Nope;\nuse Gone::Too;\nBEGIN { require './gone.pl' }\n1;\n"), inc)
	var got []string
	for _, e := range res.Errors {
		got = append(got, fmt.Sprintf("%s:%d", e.Module, e.Line))
	}
	if want := []string{"Nope:1", "Gone::Too:2", "./gone.pl:3"}; !slices.Equal(got, want) || res.Error != res.Errors[0] {
		t.Errorf("errors %v, want %v", got, want)
	}
}

// TestOnePartVersion: a one-part v-string is a version after use, no and require, and a longer word that starts like
// one is a module. perl 5.42.0 compiles each of the first rows and dies of the others with Can't locate.
func TestOnePartVersion(t *testing.T) {
	inc := known(t.TempDir())
	for _, src := range []string{
		"use v5;", "no v7;", "use v5.36;", "use v5 ;", "use v5\n;", "use v5_;", "{ use v5 }", "BEGIN { require v5 }",
		"BEGIN { require v5 or die }",
	} {
		if res := LoadINC([]byte(src+"\n1;\n"), inc); len(res.Errors) != 0 || len(res.Unread) != 0 || len(res.Skipped) != 0 {
			t.Errorf("%s: errors %+v, unread %+v, skipped %+v; want none", src, res.Errors, res.Unread, res.Skipped)
		}
	}
	for src, module := range map[string]string{
		"use v5x;": "v5x", "use v5::x;": "v5::x", "use v_5;": "v_5", "BEGIN { require v5x }": "v5x",
	} {
		if res := LoadINC([]byte(src+"\n1;\n"), inc); len(res.Errors) != 1 || res.Error.Module != module {
			t.Errorf("%s: errors %+v, want %s's alone", src, res.Errors, module)
		}
	}
}

// TestUseParentTwoMissing: one use parent of two missing modules has an error for each; perl 5.42.0 dies at Nope.
func TestUseParentTwoMissing(t *testing.T) {
	dir := modules(t, map[string]string{"parent.pm": "package parent;\nour $VERSION = '0.242';\n1;\n"})
	res := LoadINC([]byte("use parent 'Nope', 'Gone';\n1;\n"), known(dir))
	if len(res.Errors) != 2 || res.Error.Module != "Nope" || res.Errors[1].Module != "Gone" {
		t.Errorf("errors %+v, want Nope's and Gone's", res.Errors)
	}
}
