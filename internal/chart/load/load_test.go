// ABOUTME: The loader's tests: a use resolved from a .tpm or from source the chart parses, positions, cycles, unread imports.
// ABOUTME: Each module is a file the test writes, so nothing depends on what is installed.

package load

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/declarations"
)

// modules writes each file, by its path under a new directory, and returns the directory.
func modules(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, src := range files {
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// decls are res's declarations of name.
func decls(res *Result, name string) []Decl {
	var out []Decl
	for _, d := range res.Decls {
		if d.Name == name {
			out = append(out, d)
		}
	}
	return out
}

// only is res's one declaration of name, failing unless there is exactly one.
func only(t *testing.T, res *Result, name string) Decl {
	t.Helper()
	ds := decls(res, name)
	if len(ds) != 1 {
		t.Fatalf("%s: %d declarations %+v, want 1; all: %+v", name, len(ds), ds, res.Decls)
	}
	return ds[0]
}

// unread are res's unread records for module.
func unread(res *Result, module string) []Unread {
	var out []Unread
	for _, u := range res.Unread {
		if u.Module == module {
			out = append(out, u)
		}
	}
	return out
}

// otherUnread are us but the hint gap a .tpm declaring an import with no :hint gives (perigrin's ruling "Hints a
// shipped .tpm cannot yet carry", 2026-12-14), which
// TestLoaderTpmWithoutHintIsGap tests, so a test of something else reads past it.
func otherUnread(us []Unread) []Unread {
	return slices.DeleteFunc(slices.Clone(us), func(u Unread) bool { return strings.Contains(u.Reason, "'s import sets is not read") })
}

func wantProto(t *testing.T, res *Result, name, proto string) {
	t.Helper()
	if d := only(t, res, name); !d.PrototypeKnown || d.Prototype != proto {
		t.Errorf("%s: prototype %q known %v, want %q known", name, d.Prototype, d.PrototypeKnown, proto)
	}
}

// TestLoaderResolvesUseFromTPM: `use List::Util qw(first)` declares first with the prototype List/Util.tpm writes,
// &@, from the embedded .tpm.
func TestLoaderResolvesUseFromTPM(t *testing.T) {
	src := "use List::Util qw(first);\nmy $x = first { $_ } @a;\n"
	res := Load([]byte(src))
	wantProto(t, res, "first", "(&@)")
	if d := only(t, res, "first"); d.Module != "List::Util" || len(d.Signatures) == 0 {
		t.Errorf("first: module %q, %d signatures; want List::Util with the .tpm's", d.Module, len(d.Signatures))
	}
	if !slices.Contains(res.Loaded, "List::Util") || len(res.Unread) != 0 {
		t.Errorf("loaded %v, unread %+v; want List::Util read, nothing unread", res.Loaded, res.Unread)
	}
}

// fromSource is a module with no .tpm: @EXPORT, @EXPORT_OK, a use constant and a prototyped sub.
const fromSource = `package Mod;
use Exporter 'import';
our @EXPORT = qw(one);
our @EXPORT_OK = qw(two PI);
use constant PI => 3;
sub one ($) { 1 }
sub two { 2 }
sub hidden ($$) { 3 }
1;
`

// TestLoaderResolvesUseFromSource: a module with no .tpm, parsed by the chart, gives its @EXPORT on a bare use and
// what a list names from @EXPORT_OK: the prototyped sub's ($), the plain sub's none, and the constant's (), as perl
// 5.42.0 gives `prototype "Mod::PI"` "".
func TestLoaderResolvesUseFromSource(t *testing.T) {
	dir := modules(t, map[string]string{"Mod.pm": fromSource})
	res := Load([]byte("use Mod;\n"), dir)
	wantProto(t, res, "one", "($)")
	if len(res.Decls) != 1 {
		t.Errorf("a bare use declares %+v, want @EXPORT's one alone", res.Decls)
	}
	res = Load([]byte("use Mod qw(one two PI);\n"), dir)
	wantProto(t, res, "one", "($)")
	wantProto(t, res, "two", "")
	wantProto(t, res, "PI", "()")
	if !slices.Contains(res.Loaded, "Mod") || len(res.Unread) != 0 || len(res.Refused) != 0 {
		t.Errorf("loaded %v, unread %+v, refused %+v; want Mod read and nothing unread or refused", res.Loaded, res.Unread, res.Refused)
	}
}

// TestLoaderExporterTagsAndDefault: :DEFAULT names @EXPORT, a :tag its %EXPORT_TAGS list, an @EXPORT_OK built from a
// tag reads as the tag's names, and a tag the module does not hold leaves the import unread.
func TestLoaderExporterTagsAndDefault(t *testing.T) {
	dir := modules(t, map[string]string{"Tags.pm": `package Tags;
use Exporter 'import';
our %EXPORT_TAGS = (all => [qw(a b)], one => ['c']);
our @EXPORT = qw(a);
our @EXPORT_OK = (@{ $EXPORT_TAGS{all} }, 'c');
sub a ($) { 1 } sub b { 2 } sub c () { 3 }
1;
`})
	res := Load([]byte("use Tags qw(:DEFAULT :one);\n"), dir)
	wantProto(t, res, "a", "($)")
	wantProto(t, res, "c", "()")
	if len(res.Decls) != 2 || len(res.Unread) != 0 {
		t.Errorf(":DEFAULT :one declares %+v, unread %+v; want a and c", res.Decls, res.Unread)
	}
	res = Load([]byte("use Tags qw(:all);\n"), dir)
	wantProto(t, res, "a", "($)")
	wantProto(t, res, "b", "")
	res = Load([]byte("use Tags qw(:nope);\n"), dir)
	if u := unread(res, "Tags"); len(u) != 1 || !strings.Contains(u[0].Reason, ":nope") {
		t.Errorf(":nope: unread %+v, want one naming the tag", u)
	}
}

// TestLoaderXSPrototypes: an XS module's prototypes come from its .xs (xsSubs), and a name it exports that
// neither Perl nor XS declares has no known prototype and is recorded unread.
func TestLoaderXSPrototypes(t *testing.T) {
	dir := modules(t, map[string]string{
		"Mod/XS.pm": "package Mod::XS;\nuse Exporter 'import';\nour @EXPORT_OK = qw(xf yf);\nrequire XSLoader;\nXSLoader::load();\n1;\n",
		"Mod/XS.xs": "#include \"EXTERN.h\"\nMODULE = Mod::XS  PACKAGE = Mod::XS\nPROTOTYPES: ENABLE\n\nint\nxf(a, b)\n    int a\n    int b\n",
	})
	res := Load([]byte("use Mod::XS qw(xf yf);\n"), dir)
	wantProto(t, res, "xf", "($$)")
	if d := only(t, res, "yf"); d.PrototypeKnown {
		t.Errorf("yf: prototype %q known, want unknown: the module loads C", d.Prototype)
	}
	if u := unread(res, "Mod::XS"); len(u) != 1 || u[0].Name != "yf" {
		t.Errorf("unread %+v, want yf's alone", u)
	}
}

// TestLoaderCustomAndInheritedImport: a base of Exporter keeps the lists' word; another base, or the module's own
// import, leaves the import unread beside what the lists say; a Test::Builder::Module subclass imports its
// `import => [...]` names; a .tpm's import signature takes the list as arguments, and its key leaves it unread.
func TestLoaderCustomAndInheritedImport(t *testing.T) {
	dir := modules(t, map[string]string{
		"ViaParent.pm": "package ViaParent;\nuse parent 'Exporter';\nour @EXPORT = qw(p);\nsub p ($) { 1 }\n1;\n",
		"ViaISA.pm":    "package ViaISA;\nrequire Exporter;\nour @ISA = ('Exporter');\nour @EXPORT = qw(i);\nsub i () { 1 }\n1;\n",
		"OtherBase.pm": "package OtherBase;\nuse base 'Some::Class';\nour @EXPORT = qw(o);\nsub o ($) { 1 }\n1;\n",
		"OwnImport.pm": "package OwnImport;\nsub import { }\n1;\n",
		"TB.pm":        "package TB;\nuse parent 'Test::Builder::Module';\nour @EXPORT = qw(t1 t2);\nsub t1 ($) { 1 } sub t2 { 2 }\n1;\n",
		// use parent loads its base, as perl 5.42.0's parent.pm 0.244 requires it
		"Test/Builder/Module.pm": "package Test::Builder::Module;\n1;\n",
	})
	res := Load([]byte("use ViaParent;\nuse ViaISA;\n"), dir)
	wantProto(t, res, "p", "($)")
	wantProto(t, res, "i", "()")
	if len(res.Unread) != 0 {
		t.Errorf("an Exporter base: unread %+v, want none", res.Unread)
	}
	res = Load([]byte("use OtherBase;\nuse OwnImport;\n"), dir)
	wantProto(t, res, "o", "($)")
	for _, m := range []string{"OtherBase", "OwnImport"} {
		if u := unread(res, m); len(u) != 1 || u[0].Name != "" {
			t.Errorf("%s: unread %+v, want the whole import", m, u)
		}
	}
	res = Load([]byte("use TB tests => 1, import => ['t1'];\n"), dir)
	wantProto(t, res, "t1", "($)")
	if len(decls(res, "t2")) != 0 || len(res.Unread) != 0 {
		t.Errorf("import => ['t1']: %+v, unread %+v; want t1 alone", res.Decls, res.Unread)
	}
	res = Load([]byte("use TB import => [$x];\n"), dir)
	if u := unread(res, "TB"); len(u) != 1 || len(res.Decls) != 0 {
		t.Errorf("a computed import => list: %+v, unread %+v; want it unread", res.Decls, u)
	}
	res = Load([]byte("use Test::More tests => 3;\n"))
	if len(decls(res, "ok")) != 1 || len(otherUnread(res.Unread)) != 0 {
		t.Errorf("Test::More tests => 3: ok %+v, unread %+v; want its defaults", decls(res, "ok"), res.Unread)
	}
	res = Load([]byte("use Test::More import => ['ok'];\n"))
	if u := otherUnread(unread(res, "Test::More")); len(u) != 1 || !strings.Contains(u[0].Reason, "import") || len(res.Decls) != 0 {
		t.Errorf("Test::More import => [...]: %+v, unread %+v; want it unread by its import key", res.Decls, u)
	}
}

// TestLoaderUseBuiltin: `use builtin LIST` imports each name builtin.c defines, lexically, a :5.N bundle from 5.39
// and `use VERSION` from 5.39 the 13 bundled ones; `use v5.36` imports none.
func TestLoaderUseBuiltin(t *testing.T) {
	res := Load([]byte("use builtin qw(true trim nope);\n"))
	wantProto(t, res, "true", "()")
	wantProto(t, res, "trim", "($)")
	if len(res.Decls) != 2 || !only(t, res, "trim").Lexical {
		t.Errorf("use builtin: %+v, want true and trim, lexical", res.Decls)
	}
	for _, src := range []string{"use builtin ':5.40';\n", "use v5.40;\n", "use 5.040;\n"} {
		res = Load([]byte(src))
		if len(res.Decls) != len(builtinBundle) {
			t.Errorf("%q declares %d, want the bundle's %d", src, len(res.Decls), len(builtinBundle))
		}
		wantProto(t, res, "blessed", "($)")
	}
	if res = Load([]byte("use v5.36;\nuse builtin ':5.38';\n")); len(res.Decls) != 0 {
		t.Errorf("use v5.36 and :5.38: %+v, want none", res.Decls)
	}
}

// TestBuiltinsArePerls: the prototype of each function of builtin, and the ones a version bundle imports, by `use builtin`
// and by `use VERSION`, are what perl 5.42.0 gives: `prototype "builtin::NAME"`, and the names defined after each `use`.
// 5.42.0 has no bundle under :5.39, and each from there imports the same 13. "" is no prototype.
func TestBuiltinsArePerls(t *testing.T) {
	protos := map[string]string{
		"true": "()", "false": "()", "inf": "()", "nan": "()", "is_bool": "($)", "weaken": "($)", "unweaken": "($)",
		"is_weak": "($)", "blessed": "($)", "refaddr": "($)", "reftype": "($)", "ceil": "($)", "floor": "($)",
		"is_tainted": "($)", "trim": "($)", "stringify": "($)", "created_as_string": "($)", "created_as_number": "($)",
		"indexed": "(@)", "export_lexically": "", "load_module": "($)",
	}
	declares := func(src string, names []string) {
		t.Helper()
		got, want := map[string]string{}, map[string]string{}
		for _, d := range Load([]byte(src)).Decls {
			got[d.Name] = d.Prototype
		}
		for _, name := range names {
			want[name] = protos[name]
		}
		if !maps.Equal(got, want) {
			t.Errorf("%q declares %v, perl %v", src, got, want)
		}
	}
	all := slices.Sorted(maps.Keys(protos))
	declares("use builtin qw("+strings.Join(all, " ")+");\n", all)
	if len(builtins) != len(all) {
		t.Errorf("the loader has %d functions of builtin, perl %d", len(builtins), len(all))
	}
	bundle := []string{"true", "false", "weaken", "unweaken", "is_weak", "blessed", "refaddr", "reftype", "ceil", "floor",
		"is_tainted", "trim", "indexed"}
	for _, v := range []string{"5.39", "5.40", "5.41", "5.42"} {
		declares("use builtin ':"+v+"';\n", bundle)
		declares("use v"+v+";\n", bundle)
	}
}

// TestLoaderSearchOrder: the embedded .tpm before any directory, the directories in order, `My-Mod/Mod.pm` after
// `My/Mod.pm`, and a candidate over the 16 MB cap passed over for a later one.
func TestLoaderSearchOrder(t *testing.T) {
	shadow := modules(t, map[string]string{"List/Util.pm": "package List::Util;\nour @EXPORT_OK = qw(first);\nsub first ($) { 1 }\n1;\n"})
	if res := Load([]byte("use List::Util qw(first);\n"), shadow); only(t, res, "first").Prototype != "(&@)" {
		t.Errorf("first: %+v, want the .tpm's (&@) before the directory's ($)", only(t, res, "first"))
	}
	one := modules(t, map[string]string{"Mod.pm": "package Mod;\nour @EXPORT = qw(f);\nsub f ($) { 1 }\n1;\n"})
	two := modules(t, map[string]string{
		"Mod.pm":        "package Mod;\nour @EXPORT = qw(f);\nsub f ($$) { 1 }\n1;\n",
		"My-Mod/Mod.pm": "package My::Mod;\nour @EXPORT = qw(g);\nsub g (&) { 1 }\n1;\n",
	})
	wantProto(t, Load([]byte("use Mod;\n"), one, two), "f", "($)")
	wantProto(t, Load([]byte("use Mod;\n"), two, one), "f", "($$)")
	wantProto(t, Load([]byte("use My::Mod;\n"), two), "g", "(&)")
	big := t.TempDir()
	oversize(t, filepath.Join(big, "Mod.pm"))
	if res := Load([]byte("use Mod;\n"), big, one); len(res.Unread) != 0 {
		t.Errorf("an oversize Mod.pm before a readable one: unread %+v, want the second read", res.Unread)
	} else {
		wantProto(t, res, "f", "($)")
	}
}

// oversize writes a file one byte over maxSourceBytes, sparse.
func oversize(t *testing.T, path string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := f.Truncate(maxSourceBytes + 1); err != nil {
		t.Fatal(err)
	}
}

// cycle is CycA using CycB using CycA. Measured on perl 5.42.0, with the same files as A.pm and B.pm (package A and
// package B): `perl -I. -e 'use A; BEGIN { print defined(&main::fa) ? "main: fa imported\n" : "main: fa not
// imported\n" }'`, B.pm holding `BEGIN { print defined(&B::fa) ? "B: fa imported\n" : "B: fa not imported\n" }`,
// prints "B: fa not imported" then "main: fa imported": A's @EXPORT is assigned at its run time, after B compiles.
var cycle = map[string]string{
	"CycA.pm": "package CycA;\nuse Exporter 'import';\nour @EXPORT = qw(fa);\nuse CycB;\nsub fa ($) { 1 }\n1;\n",
	"CycB.pm": "package CycB;\nuse CycA;\nsub g { fa(1, 2) }\n1;\n",
}

// TestLoaderCycleInCompileOrder: A uses B uses A, answered as perl 5.42.0's compile order answers it: B imports
// nothing from A, which is still compiling, and nothing is unread; the file using A imports fa. Where A declares its
// own import before the use of B, B's import of A is unread.
func TestLoaderCycleInCompileOrder(t *testing.T) {
	dir := modules(t, cycle)
	s := newSession(INC{Include: []string{dir}}, declarations.DeclarationFile)
	res := s.load([]byte("use CycA;\n"))
	wantProto(t, res, "fa", "($)")
	b := s.read["CycB"]
	if b == nil || b.facts == nil || b.scope == nil {
		t.Fatalf("CycB was not read: %+v", b)
	}
	if len(b.scope.decls) != 0 || len(b.scope.unread) != 0 {
		t.Errorf("CycB's use of CycA: %+v, unread %+v; want nothing imported and nothing unread", b.scope.decls, b.scope.unread)
	}
	own := modules(t, map[string]string{
		"CycA.pm": "package CycA;\nsub import { }\nuse CycB;\n1;\n",
		"CycB.pm": cycle["CycB.pm"],
	})
	s = newSession(INC{Include: []string{own}}, declarations.DeclarationFile)
	s.load([]byte("use CycA;\n"))
	if u := s.read["CycB"].scope.unread; len(u) != 1 || !strings.Contains(u[0].Reason, "still compiling") {
		t.Errorf("CycB's use of a CycA with its own import: unread %+v, want one saying it is still compiling", u)
	}
}

// TestLoaderSelfUseTerminates: a module using itself terminates, imports nothing into itself (measured on 5.42.0, S.pm
// `package S; use Exporter 'import'; our @EXPORT = qw(fs); use S; BEGIN { print defined(&S::fs) ? ... }` prints "S: fs
// not defined", and main's `use S` defines fs), and the file using it imports its exports.
func TestLoaderSelfUseTerminates(t *testing.T) {
	dir := modules(t, map[string]string{"Self.pm": "package Self;\nuse Exporter 'import';\nour @EXPORT = qw(fs);\nuse Self;\nsub fs ($) { 1 }\n1;\n"})
	s := newSession(INC{Include: []string{dir}}, declarations.DeclarationFile)
	res := s.load([]byte("use Self;\n"))
	wantProto(t, res, "fs", "($)")
	sc := s.read["Self"].scope
	if slices.ContainsFunc(sc.decls, func(d Decl) bool { return d.Module == "Self" }) || len(otherUnread(sc.unread)) != 0 {
		t.Errorf("Self's use of itself: %+v, unread %+v; want nothing from Self", sc.decls, sc.unread)
	}
	s = newSession(INC{Include: []string{dir}}, declarations.DeclarationFile)
	if s.stale(s.module("Self")) {
		t.Error("Self is to be read again at each load, for having asked of itself")
	}
}

// TestLoaderRecordsPositionAndPackage: each declaration carries the byte its statement ends at, its `;` (or its last
// token before a `}`), and the package in force there.
func TestLoaderRecordsPositionAndPackage(t *testing.T) {
	src := "package P;\nuse List::Util qw(first);\n{ package Q; use List::Util qw(sum); }\nfirst();\npackage R { use List::Util qw(max) }\nuse List::Util qw(min);\n"
	res := Load([]byte(src))
	for name, want := range map[string]struct {
		end string
		pkg string
	}{
		"first": {"use List::Util qw(first);", "P"},
		"sum":   {"use List::Util qw(sum);", "Q"},
		"max":   {"use List::Util qw(max)", "R"},
		"min":   {"use List::Util qw(min);", "P"},
	} {
		d := only(t, res, name)
		end := strings.Index(src, want.end) + len(want.end)
		if d.Pos != end || d.Package != want.pkg {
			t.Errorf("%s: at %d in %s, want %d in %s", name, d.Pos, d.Package, end, want.pkg)
		}
	}
}

// TestLoaderUnreadImportIsUnknown: an import whose exports were not read (its module not found, refused by the
// chart, opaque, dynamic, or C with no prototype for the name) is recorded unread with a reason, and never declares a
// name with no prototype. Opaque's computed @EXPORT, a call at its top level, is also an unknown write, whose definition
// gap stands beside the computed export list (amendment §3.3).
func TestLoaderUnreadImportIsUnknown(t *testing.T) {
	dir := modules(t, map[string]string{
		"Refused.pm": "package Refused;\nour @EXPORT = qw(r);\nsub r { 1 \n1;\n",
		"Opaque.pm":  "package Opaque;\nuse Exporter 'import';\nour @EXPORT = compute();\nsub o { 1 }\n1;\n",
		"Dynamic.pm": "package Dynamic;\nsub import { no strict 'refs'; *{caller() . '::d'} = sub { 1 } }\n1;\n",
		"XS.pm":      "package XS;\nuse Exporter 'import';\nour @EXPORT = qw(x);\nrequire XSLoader;\nXSLoader::load();\n1;\n",
	})
	res := Load([]byte("use Nope::Nope qw(n);\nuse Refused;\nuse Opaque qw(o);\nuse Dynamic;\nuse XS;\n"), dir)
	for _, c := range []struct{ module, name, reason string }{
		{"Nope::Nope", "", "not found"},
		{"Refused", "", "refuses"},
		{"Opaque", "", "computed"},
		{"Dynamic", "", "may define"},
		{"XS", "x", "loads C"},
	} {
		u := slices.DeleteFunc(unread(res, c.module), func(u Unread) bool {
			return strings.Contains(u.Reason, "may define a sub that is not read: line 3: ")
		})
		if len(u) != 1 || u[0].Name != c.name || !strings.Contains(u[0].Reason, c.reason) {
			t.Errorf("%s: unread %+v, want one for %q saying %q", c.module, u, c.name, c.reason)
		}
	}
	for _, d := range res.Decls {
		if d.PrototypeKnown && d.Prototype == "" {
			t.Errorf("%s from %s: declared with no prototype, want unknown", d.Name, d.Module)
		}
	}
	if !slices.ContainsFunc(res.Refused, func(r Refusal) bool { return r.Module == "Refused" }) {
		t.Errorf("refused %+v, want Refused listed with its reason", res.Refused)
	}
}

// TestLoaderReadsModuleOncePerParse: a module used twice, and one two modules use, is read once.
func TestLoaderReadsModuleOncePerParse(t *testing.T) {
	dir := modules(t, map[string]string{
		"Mod.pm":   fromSource,
		"Other.pm": "package Other;\nuse Mod;\n1;\n",
	})
	res := Load([]byte("use Mod;\nuse Other;\nuse Mod qw(two);\n"), dir)
	if n := strings.Count(strings.Join(res.Loaded, " ")+" ", "Mod "); n != 1 {
		t.Errorf("loaded %v: Mod read %d times, want once", res.Loaded, n)
	}
	wantProto(t, res, "two", "")
}

// TestLoaderEmptyExportsIsReadNotUnread: a module read that exports nothing is read, imports nothing and leaves
// nothing unread; a module not found is unread. Neither is taken for the other.
func TestLoaderEmptyExportsIsReadNotUnread(t *testing.T) {
	dir := modules(t, map[string]string{"Empty.pm": "package Empty;\nsub helper { 1 }\n1;\n"})
	res := Load([]byte("use Empty;\n"), dir)
	if !slices.Contains(res.Loaded, "Empty") || len(res.Unread) != 0 || len(res.Decls) != 0 {
		t.Errorf("Empty: loaded %v, unread %+v, decls %+v; want read, nothing unread or declared", res.Loaded, res.Unread, res.Decls)
	}
	res = Load([]byte("use Missing;\n"), dir)
	if slices.Contains(res.Loaded, "Missing") || len(unread(res, "Missing")) != 1 {
		t.Errorf("Missing: loaded %v, unread %+v; want it unread and not read", res.Loaded, res.Unread)
	}
}

// TestLoaderEmptyImportListImportsNothing: `use Foo ()` loads the module and imports nothing, from source or a .tpm.
func TestLoaderEmptyImportListImportsNothing(t *testing.T) {
	dir := modules(t, map[string]string{"Mod.pm": fromSource})
	for _, src := range []string{"use Mod ();\n", "use List::Util ();\n", "use POSIX ();\n"} {
		res := Load([]byte(src), dir)
		if len(res.Loaded) == 0 || len(res.Decls) != 0 || len(res.Unread) != 0 {
			t.Errorf("%q: loaded %v, decls %+v, unread %+v; want loaded and nothing imported", src, res.Loaded, res.Decls, res.Unread)
		}
	}
}

// TestLoaderUnexportedNameNotImported: a name a module does not export is not imported, and why is recorded, never a
// declaration made up for it: from source, where the sub exists unexported, and from a .tpm.
func TestLoaderUnexportedNameNotImported(t *testing.T) {
	dir := modules(t, map[string]string{"Mod.pm": fromSource})
	for _, c := range []struct{ src, module, name string }{
		{"use Mod qw(hidden);\n", "Mod", "hidden"},
		{"use Mod qw(nosuch);\n", "Mod", "nosuch"},
		{"use List::Util qw(nosuch);\n", "List::Util", "nosuch"},
	} {
		res := Load([]byte(c.src), dir)
		if len(res.Decls) != 0 {
			t.Errorf("%q: declares %+v, want nothing", c.src, res.Decls)
		}
		if u := unread(res, c.module); len(u) != 1 || u[0].Name != c.name || !strings.Contains(u[0].Reason, "does not export") {
			t.Errorf("%q: unread %+v, want %s's saying it is not exported", c.src, u, c.name)
		}
	}
}

// TestLoaderOversizeModuleUnread: a module over maxSourceBytes (16 MB) is not read, in part or whole: its import
// is unread and it is listed refused, each with the reason.
func TestLoaderOversizeModuleUnread(t *testing.T) {
	dir := t.TempDir()
	oversize(t, filepath.Join(dir, "Big.pm"))
	res := Load([]byte("use Big;\n"), dir)
	if u := unread(res, "Big"); len(u) != 1 || !strings.Contains(u[0].Reason, "larger than") {
		t.Errorf("unread %+v, want Big's saying it is larger than the cap", u)
	}
	if slices.Contains(res.Loaded, "Big") || !slices.ContainsFunc(res.Refused, func(r Refusal) bool {
		return r.Module == "Big" && strings.Contains(r.Reason, "larger than")
	}) {
		t.Errorf("loaded %v, refused %+v; want Big refused, not read", res.Loaded, res.Refused)
	}
}

// TestLoaderNoStateAcrossParses: nothing outlives a Load, so a module changed between two gives the second its new
// facts.
func TestLoaderNoStateAcrossParses(t *testing.T) {
	dir := modules(t, map[string]string{"Mod.pm": "package Mod;\nour @EXPORT = qw(f);\nsub f ($) { 1 }\n1;\n"})
	wantProto(t, Load([]byte("use Mod;\n"), dir), "f", "($)")
	if err := os.WriteFile(filepath.Join(dir, "Mod.pm"), []byte("package Mod;\nour @EXPORT = qw(f);\nsub f (&@) { 1 }\n1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	wantProto(t, Load([]byte("use Mod;\n"), dir), "f", "(&@)")
}

// TestLoaderLibraryTPMRefusals: a library .tpm's infix operators reach scope through tpm.LibraryLevels, so a library
// naming CORE.tpm's class name or stating nonassoc in a chaining level is refused through the loader with that
// reason (perigrin: "CORE.tpm only (Recommended)"), its operators kept out of scope and its subs still imported; a
// library whose :equiv names a list operator (print) is refused loudly rather than placed; a library
// naming XS::Parse::Infix's ADD brings its operator in at its use.
func TestLoaderLibraryTPMRefusals(t *testing.T) {
	restore := declarations.OverlayDeclarations(fstest.MapFS{
		"declarations/Lib/Class.tpm":    {Data: []byte("package Lib::Class;\nsub ⊕ :infix(BITAND) (Num $x, Num $y) Num;\nsub f :export ($x) Num;\n")},
		"declarations/Lib/Nonassoc.tpm": {Data: []byte("package Lib::Nonassoc;\nsub ⊕ :infix :equiv(<) :assoc(nonassoc) (Num $x, Num $y) Boolean;\n")},
		"declarations/Lib/Equiv.tpm":    {Data: []byte("package Lib::Equiv;\nsub ⊕ :infix :equiv(print) (Num $x, Num $y) Num;\n")},
		"declarations/Lib/Add.tpm":      {Data: []byte("package Lib::Add;\nsub ⊕ :infix(ADD) (Num $x, Num $y) Num;\n")},
	})
	defer restore()
	for module, want := range map[string]string{
		"Lib::Class":    ":infix(BITAND) names CORE.tpm's class",
		"Lib::Nonassoc": ":assoc(nonassoc) in a chained level",
		"Lib::Equiv":    ":equiv(print) names no declared operator",
	} {
		res := Load([]byte("use " + module + ";\n"))
		if len(res.Operators) != 0 || !slices.ContainsFunc(res.Refused, func(r Refusal) bool {
			return r.Module == module && strings.Contains(r.Reason, want)
		}) {
			t.Errorf("%s: operators %+v, refused %+v; want it refused saying %q", module, res.Operators, res.Refused, want)
		}
		if module == "Lib::Class" {
			wantProto(t, res, "f", "($)")
		}
	}
	res := Load([]byte("use Lib::Add;\n"))
	if len(res.Operators) != 1 || res.Operators[0].Name != "⊕" || res.Operators[0].Pos != len("use Lib::Add;") || len(res.Refused) != 0 {
		t.Errorf("Lib::Add: operators %+v, refused %+v; want ⊕ at the use's end", res.Operators, res.Refused)
	}
}

// TestLoaderUncertainReadingLeavesModuleOpaque: a fact read from a node in only some readings of a module's forest
// leaves the module opaque, its import unread, rather than taking one reading's word. `Helper::install *alias = sub
// {...}` reads as install called on a glob assignment and as a product assigned to: the chart cannot see whether
// Helper::install is a sub, so both stand. Measured on perl 5.42.0, with Helper.pm declaring install, `perl -I. -c`
// accepts each module below.
func TestLoaderUncertainReadingLeavesModuleOpaque(t *testing.T) {
	exports := "use Exporter 'import';\nour @EXPORT = qw(a);\nsub a ($) { 1 }\n"
	dir := modules(t, map[string]string{
		"Helper.pm":  "package Helper;\nsub install { }\n1;\n",
		"AmbGlob.pm": "package AmbGlob;\nuse Helper;\n" + exports + "Helper::install *alias = sub { 1 };\n1;\n",
		"AmbISA.pm":  "package AmbISA;\nuse Helper;\n" + exports + "Helper::install @ISA = (q(Exporter));\n1;\n",
	})
	for module, what := range map[string]string{"AmbGlob": "a glob assignment at line 6", "AmbISA": "@ISA at line 6"} {
		res := Load([]byte("use "+module+";\n"), dir)
		if u := unread(res, module); len(u) != 1 || u[0].Name != "" || !strings.Contains(u[0].Reason, "reads "+what+" more than one way") {
			t.Errorf("%s: unread %+v, want the whole import, saying it reads %s more than one way", module, u, what)
		}
		if len(res.Decls) != 0 {
			t.Errorf("%s: declares %+v, want nothing from an opaque module", module, res.Decls)
		}
	}
}

// TestLibraryLevelRefusesUnknownLabel: an operator or anchor absent from tpm.LibraryLevels's order has no level, so
// libraryLevel refuses it rather than numbering it len(levels)+1, tighter than every level.
func TestLibraryLevelRefusesUnknownLabel(t *testing.T) {
	var levels []tpm.Level
	for _, a := range grammar.PlugopAnchors() {
		levels = append(levels, tpm.Level{Ops: []string{a}})
	}
	if _, err := libraryLevel(append(levels, tpm.Level{Ops: []string{"plus"}}), tpm.Operator{Name: "plus"}); err != nil {
		t.Fatalf("a placed operator: %v", err)
	}
	if l, err := libraryLevel(levels, tpm.Operator{Name: "plus"}); err == nil {
		t.Errorf("an unplaced operator: got level %d, want a refusal", l.Level)
	}
	if l, err := libraryLevel([]tpm.Level{{Ops: []string{"plus"}}}, tpm.Operator{Name: "plus"}); err == nil {
		t.Errorf("unplaced anchors: got %v, want a refusal", l.Anchors)
	}
}

// TestLoaderReadsLibopsFixture: the chart's loader reads the libops fixture, testdata/libops's My::Ops, with
// nothing refused or unread, and brings in every operator it declares, each with its class and relations as written
// and the PLUGIN_* terminal its class or level gives: `high`'s :looser(->) orders against CORE.tpm's `->`, and `⊕`,
// between + and *, takes MUL's bucket (the parity limit).
func TestLoaderReadsLibopsFixture(t *testing.T) {
	t.Cleanup(declarations.OverlayDeclarations(os.DirFS("../testdata/libops")))
	res := Load([]byte("use My::Ops;\n"))
	if len(res.Refused) > 0 || len(res.Unread) > 0 {
		t.Fatalf("refused %v, unread %v", res.Refused, res.Unread)
	}
	type want struct {
		class, tighter, looser, terminal string
	}
	wants := map[string]want{
		"lowop":  {"LOW", "", "or", "PLUGIN_LOW_OP"},
		"orlow":  {"LOGICAL_OR_LOW", "", "", "PLUGIN_LOGICAL_OR_LOW_OP"},
		"andlow": {"LOGICAL_AND_LOW", "", "", "PLUGIN_LOGICAL_AND_LOW_OP"},
		"assign": {"ASSIGN", "", "", "PLUGIN_ASSIGN_OP"},
		"oror":   {"LOGICAL_OR", "", "", "PLUGIN_LOGICAL_OR_OP"},
		"andand": {"LOGICAL_AND", "", "", "PLUGIN_LOGICAL_AND_OP"},
		"same":   {"EQUALITY", "", "", "PLUGIN_REL_OP"},
		"plus":   {"ADD", "", "", "PLUGIN_ADD_OP"},
		"mul":    {"MUL", "", "", "PLUGIN_MUL_OP"},
		"pow":    {"POW", "", "", "PLUGIN_POW_OP"},
		"high":   {"HIGH", "++", "->", "PLUGIN_HIGH_OP"},
		"⊕":      {"", "+", "*", "PLUGIN_MUL_OP"},
		"print":  {"ADD", "", "", "PLUGIN_ADD_OP"},
		"CORE":   {"ADD", "", "", "PLUGIN_ADD_OP"},
	}
	got := map[string]Operator{}
	for _, op := range res.Operators {
		if _, dup := got[op.Name]; dup {
			t.Errorf("%s brought in twice", op.Name)
		}
		got[op.Name] = op
	}
	for name, w := range wants {
		op, ok := got[name]
		if !ok {
			t.Errorf("the loader brings in no %s; operators %v", name, slices.Collect(maps.Keys(got)))
			continue
		}
		if op.Module != "My::Ops" || op.Fixity != "infix" || op.Class != w.class ||
			strings.Join(op.Tighter, " ") != w.tighter || strings.Join(op.Looser, " ") != w.looser || len(op.Equiv) > 0 {
			t.Errorf("%s: module %s, %s class %q tighter %v looser %v equiv %v; want infix class %q tighter %q looser %q",
				name, op.Module, op.Fixity, op.Class, op.Tighter, op.Looser, op.Equiv, w.class, w.tighter, w.looser)
		}
		if term := grammar.LibraryTerminal(op.Level); term != w.terminal {
			t.Errorf("%s at level %d: %s, want %s", name, op.Level.Level, term, w.terminal)
		}
	}
	if len(got) != len(wants) {
		t.Errorf("%d operators brought in, want the fixture's %d", len(got), len(wants))
	}
}

// TestLoaderGapDiagnosticAtUse: a name a module may export through a write the loader does not read is undetectable,
// so it is never declared: the use is a loader gap naming the write, at the use (amendment §3.3), and the module's
// "does not export" diagnostic gives way to it (§3.4). perl 5.42.0, M.pm with `our @EXPORT_OK = qw(a)` and `eval
// q{push @EXPORT_OK, "b"}` at its top level, `sub b ($) {1}`: `perl -I. -MO=Deparse,-p -e 'use M qw(b); $y = b 1,
// 2;'` reads `&b(1)`, b exported.
func TestLoaderGapDiagnosticAtUse(t *testing.T) {
	for name, body := range map[string]string{
		"top level": "eval q{push @EXPORT_OK, 'b'};\n",
		"BEGIN":     "BEGIN { eval q{push @EXPORT_OK, 'b'} }\n",
	} {
		dir := modules(t, map[string]string{"M.pm": "package M;\nuse Exporter 'import';\nour @EXPORT_OK = qw(a);\nsub a { 1 }\nsub b ($) { 1 }\n" + body + "1;\n"})
		src := "use M qw(b);\n"
		res := Load([]byte(src), dir)
		if len(decls(res, "b")) != 0 {
			t.Errorf("%s: b declared %+v, want it undetectable and absent", name, decls(res, "b"))
		}
		var gap bool
		for _, u := range res.Unread {
			if strings.Contains(u.Reason, "does not export") {
				t.Errorf("%s: %+v, want no 'does not export' diagnostic", name, u)
			}
			gap = gap || u.Module == "M" && u.Pos == len(src)-1 && strings.Contains(u.Reason, "a string eval")
		}
		if !gap {
			t.Errorf("%s: unread %+v, want a gap at the use naming the string eval", name, res.Unread)
		}
	}
}

// TestLoaderUseParentLoadsBase: `use parent LIST` and `use base LIST` load each base as `require` does, importing
// nothing; `-norequire` loads none. perl 5.42.0, PB.pm defining `pb ($)`: `perl -I. -MO=Deparse,-p -e 'use parent
// "PB"; $y = PB::pb 1, 2;'` reads `(($y = &PB::pb(1)), '???')`, and after `use parent -norequire, "PB"` PB::pb is
// undefined.
func TestLoaderUseParentLoadsBase(t *testing.T) {
	dir := modules(t, map[string]string{"PB.pm": "package PB;\nsub pb ($) { 1 }\n1;\n"})
	for src, want := range map[string]bool{"use parent 'PB';\n": true, "use base 'PB';\n": true, "use parent -norequire, 'PB';\n": false} {
		res := Load([]byte(src), dir)
		if got := len(definedAs(res, "PB::pb")) == 1; got != want || len(res.Decls) != 0 {
			t.Errorf("%q: PB::pb defined %v, decls %+v; want %v and nothing imported", src, got, res.Decls, want)
		}
	}
}

// TestLoaderClassDefinesMethodsAndAccessors: a class's named methods and its fields' :reader and :writer accessors are
// subs of the class from where they compile. perl 5.42.0, C.pm `class C { field $x :reader; field $y :writer; field
// $z :reader(get_z); method m { 1 } }`: after `use C`, `defined &C::m`, `&C::x`, `&C::set_y` and `&C::get_z` hold, and
// `&C::y` and `&C::z` do not.
func TestLoaderClassDefinesMethodsAndAccessors(t *testing.T) {
	dir := modules(t, map[string]string{"C.pm": "use v5.38;\nuse experimental 'class';\nclass C {\n  field $x :reader;\n  field $y :writer;\n  field $z :reader(get_z);\n  method m { 1 }\n}\n1;\n"})
	res := LoadINC([]byte("use C;\n"), INC{Default: []string{dir}, Known: true, Version: "5.042000"})
	for name, want := range map[string]bool{"C::m": true, "C::x": true, "C::set_y": true, "C::get_z": true, "C::y": false, "C::z": false} {
		if got := len(definedAs(res, name)) == 1; got != want {
			t.Errorf("%s defined %v, want %v; defined %+v, unread %+v", name, got, want, res.Defined, res.Unread)
		}
	}
	if len(res.Unread) != 0 {
		t.Errorf("unread %+v, want none: a class declaration writes nothing the loader does not read", res.Unread)
	}
}

// TestLoaderAttributeArgumentIsNoPrototype: a module's sub has the prototype its :prototype gives it, not the argument
// of the attribute after it: perl 5.42.0 accepts `use M; t { 1 } 2;` with this M.pm.
func TestLoaderAttributeArgumentIsNoPrototype(t *testing.T) {
	dir := modules(t, map[string]string{"M.pm": "package M; use Exporter 'import'; our @EXPORT = ('t'); sub MODIFY_CODE_ATTRIBUTES {()} sub t :prototype(&@) :Foo($) { 1 } 1;\n"})
	res := LoadINC([]byte("use M;\n"), INC{Default: []string{dir}, Known: true, Version: "5.042000"})
	if len(res.Decls) != 1 || res.Decls[0].Prototype != "&@" && res.Decls[0].Prototype != "(&@)" {
		t.Errorf("declares %+v, want t with the prototype (&@)", res.Decls)
	}
}

// TestLoaderAutouse: `use autouse MODULE => LIST` declares each name from the end of the use, with the prototype its item
// ends in, MODULE neither loaded nor looked for; a list autouse.pm refuses is the file's error, with perl 5.42.0's reason,
// and one the loader cannot compute a gap.
func TestLoaderAutouse(t *testing.T) {
	for _, tc := range []struct{ src, pkg, name, proto string }{
		{"use autouse Nope => 'f($)';", "main", "f", "($)"},
		{"use autouse 'Nope', qw(e f(&@));", "main", "f", "(&@)"},
		{"use autouse Nope => 'f()';", "main", "f", "()"},
		{"use autouse Nope => 'f';", "main", "f", ""},
		{"package Foo; use autouse Nope => 'f($)';", "Foo", "f", "($)"},
		{"use autouse 'N::M' => 'N::M::f($)';", "main", "N::M::f", "($)"},
		{"use autouse 'N::M' => q<N'M'f($)>;", "main", "N::M::f", "($)"},
	} {
		res := Load([]byte(tc.src + "\n"))
		if d := only(t, res, tc.name); d.Prototype != tc.proto || !d.PrototypeKnown || d.Package != tc.pkg || d.Pos != len(tc.src) || len(res.Unread) != 0 {
			t.Errorf("%s: %+v, unread %+v; want %s in %s", tc.src, d, res.Unread, tc.proto, tc.pkg)
		}
	}
	for src, want := range map[string]string{
		"use autouse;":                    "usage: use autouse MODULE [,SUBS...]",
		"use autouse Nope => 'Other::f';": "autouse into different package attempted",
		"use autouse Nope => '';":         "Modification of a read-only value attempted",
		"use autouse Nope => 'f($)($)';":  "syntax error in autouse's prototype ($)($)",
	} {
		if res := Load([]byte(src + "\n")); res.Error == nil || res.Error.Message != want {
			t.Errorf("%s: error %+v, want %q", src, res.Error, want)
		}
	}
	for _, src := range []string{"use autouse ();", "use autouse 'Nope';", "no autouse Nope => 'f';"} {
		if res := Load([]byte(src + "\n")); len(res.Decls) != 0 || res.Error != nil {
			t.Errorf("%s: decls %+v, error %+v; want neither", src, res.Decls, res.Error)
		}
	}
	for _, src := range []string{"use autouse Nope => @x, 'g';", `use autouse Nope => "f($)", 'g';`, `use autouse Nope => +"f$x", 'g';`} {
		if res := Load([]byte(src + "\n")); len(res.Decls) != 0 || len(unread(res, "autouse")) == 0 {
			t.Errorf("%s: decls %+v, unread %+v; want a gap", src, res.Decls, res.Unread)
		}
	}
}

// TestLoaderAutouseLoaded: a module known loaded is imported from where its import is Exporter's, and refused where it
// has its own; one known not loaded gives the item's prototype, whatever the file declares in its package or requires at
// run time; one that something unread may have loaded gives a sub where both ways give one prototype, and otherwise a gap; and one whose import the loader
// cannot tell is a gap. perl 5.42.0 agrees on each row with a prototype or an error; U3's inherited import and U4's
// glob, gaps here, it refuses.
func TestLoaderAutouseLoaded(t *testing.T) {
	const export, f = "our @EXPORT_OK = qw(f);\n", "sub f ($) {1}\n1;\n"
	unique := func(m string) string { return "autoused module " + m + " has unique import() method" }
	dir := modules(t, map[string]string{
		"E1.pm": "package E1;\nuse Exporter 'import';\n" + export + f,
		"E2.pm": "package E2;\nrequire Exporter;\nour @ISA = ('Exporter');\n" + export + f,
		"E3.pm": "package E3;\nrequire Exporter;\n*import = \\&Exporter::import;\n" + export + f,
		"R1.pm": "package R1;\nrequire E1;\n1;\n",
		"U1.pm": "package U1;\nsub import { }\n" + f,
		"U2.pm": "package U2;\nuse Exporter ();\nsub import { goto &Exporter::import }\n" + export + f,
		"U3.pm": "package U3;\nrequire U1;\nour @ISA = ('U1');\n" + f,
		"U4.pm": "package U4;\nBEGIN { *import = sub {1} }\n" + f,
		"N1.pm": "package N1;\nuse Exporter 'import';\n{ package N1::I; sub import {} }\n" + export + f,
		"N2.pm": "package N2;\nuse Exporter 'import';\nsub import;\n" + export + f,
		"N3.pm": "package N3;\nsub import {2}\nrequire Exporter;\n*import = \\&Exporter::import;\n" + export + f,
		"N4.pm": "package N4;\nsub import {2}\nrequire Exporter;\nmy $n = 'import';\n*$n = \\&Exporter::import;\n" + export + f,
		"N5.pm": "package N5;\nuse Exporter 'import';\nsub f {1}\n{ package N5::I; sub f () {1} }\n" + export + "1;\n",
		"N6.pm": "package N6;\nuse Exporter 'import';\nsub N6::import {3}\n" + export + f,
		"N7.pm": "package N7;\nuse Exporter 'import';\n*f = $main::y;\n" + export + "1;\n",
		"U5.pm": "package U5;\nsub import {}\n*g = sub {2};\n" + f,
		"X.pm":  "package X;\neval 'use E1';\n1;\n",
		"A1.pm": "package A1;\nuse autouse E1 => 'f(;$$)';\n1;\n",
		"A2.pm": "package A2;\nuse U2 ();\nuse autouse U2 => 'f(;$$)';\n1;\n",
	})
	for _, tc := range []struct{ src, proto, err string }{
		{"use E1 (); use autouse E1 => 'f(;$$)';", "($)", ""},
		{"use E2 (); use autouse E2 => 'f(;$$)';", "($)", ""},
		{"use R1; use autouse E1 => 'f(;$$)';", "($)", ""},
		{"BEGIN { require E1 } use autouse E1 => 'f(;$$)';", "($)", ""},
		{"BEGIN { require 'E1.pm' } use autouse E1 => 'f(;$$)';", "($)", ""},
		{"require E1; use autouse E1 => 'f(;$$)';", "(;$$)", ""},
		{"package M { sub f ($) {1} } use autouse M => 'f(;$$)';", "(;$$)", ""},
		{"use autouse E1 => 'f(;$$)'; use E1 ();", "(;$$)", ""},
		{"use U1 (); use autouse U1 => 'f';", "", unique("U1")},
		{"use U2 (); use autouse U2 => 'f';", "", unique("U2")},
		{"use U3 (); use autouse U3 => 'f';", "", ""},
		{"use U4 (); use autouse U4 => 'f';", "", ""},
		{"use U5 (); use autouse U5 => 'f';", "", unique("U5")},
		{"use N1 (); use autouse N1 => 'f(;$$)';", "($)", ""},
		{"use N2 (); use autouse N2 => 'f(;$$)';", "($)", ""},
		{"use N3 (); use autouse N3 => 'f(;$$)';", "($)", ""},
		{"use N4 (); use autouse N4 => 'f(;$$)';", "($)", ""},
		{"use N6 (); use autouse N6 => 'f(;$$)';", "", unique("N6")},
		{"use X; use autouse N5 => 'f()';", "?", ""}, // on 5.42.0, `f 1` compiles after it where X loads N5
		{"use X; use autouse E1 => 'f(;$$)';", "?", ""},
		{"use X; use autouse E1 => 'f($)';", "($)", ""},
		{"use X; use autouse N7 => 'f';", "?", ""}, // f's prototype is that of the sub in $main::y
		{"BEGIN { $INC{'E1.pm'} = 1 } use autouse E1 => 'f(;$$)';", "?", ""},
		{"use X; use A1;", "", ""},
		{"use A2;", "", ""},
		{"use E1 (); use autouse $main::m, 'E1', 'f';", "", ""},
		{"BEGIN { require './E1.pm' } use autouse E1 => 'f(;$$)';", "?", ""},
		{"use X; use autouse 'E1';", "", ""},
		{"use Data::Dumper; use autouse 'Carp' => 'f(;$$)';", "?", ""}, // known by its .tpm: perl's Data::Dumper loads Carp
	} {
		res := LoadINC([]byte(tc.src+"\n"), INC{Include: []string{dir}, Cwd: dir})
		ds := decls(res, "f")
		switch {
		case tc.err != "":
			if res.Error == nil || res.Error.Message != tc.err {
				t.Errorf("%s: error %+v, want %q", tc.src, res.Error, tc.err)
			}
		case res.Error != nil:
			t.Errorf("%s: error %+v", tc.src, res.Error)
		case tc.proto == "?":
			if len(ds) != 0 || !slices.ContainsFunc(res.Unread, func(u Unread) bool { return u.Name == "f" }) {
				t.Errorf("%s: f %+v, unread %+v; want f not declared, a gap", tc.src, ds, res.Unread)
			}
		case tc.proto != "":
			if len(ds) != 1 || !ds[0].PrototypeKnown || ds[0].Prototype != tc.proto ||
				slices.ContainsFunc(res.Unread, func(u Unread) bool { return u.Name == "f" }) {
				t.Errorf("%s: f %+v, unread %+v; want %s", tc.src, ds, res.Unread, tc.proto)
			}
		case slices.ContainsFunc(ds, func(d Decl) bool { return d.PrototypeKnown }) || len(res.Unread) == 0:
			t.Errorf("%s: f %+v, unread %+v; want a gap", tc.src, ds, res.Unread)
		}
		if ds := append(definedAs(res, "A1::f"), definedAs(res, "A2::f")...); len(ds) != 0 {
			t.Errorf("%s: %+v, want it not defined", tc.src, ds)
		}
	}
}

// TestLoaderUseSubs: `use subs LIST` declares each name a sub with no prototype in the package in force, from the end
// of the use, as perl 5.42.0's subs.pm 1.04 assigns `*{"${callpack}::$sym"} = \&{"${callpack}::$sym"}`: `perl
// -MO=Deparse -e 'use subs qw(foo); foo 1, 2;'` prints `foo(1, 2);`. A name a sub declared before it keeps its
// prototype: `sub foo($); use subs qw(foo); foo 1, 2;` deparses as `&foo(1), '???';`.
func TestLoaderUseSubs(t *testing.T) {
	src := "use subs qw(foo);\nfoo 1, 2;\n"
	res := Load([]byte(src))
	d := only(t, res, "foo")
	if end := len("use subs qw(foo);"); d.Pos != end || d.Package != "main" || d.Module != "subs" || !d.PrototypeKnown || d.Prototype != "" {
		t.Errorf("foo: %+v, want it declared by subs with no prototype in main from byte %d", d, end)
	}
	if len(res.Unread) != 0 || res.Error != nil {
		t.Errorf("unread %+v, error %v, want neither", res.Unread, res.Error)
	}
	wantProto(t, Load([]byte("sub foo($);\nuse subs qw(foo);\n")), "foo", "($)")
	wantProto(t, Load([]byte("package P;\nsub P::foo($$);\npackage main;\nuse subs qw(foo);\n")), "foo", "")
}

// TestLoaderUseSubsNotBeforeUse: a call before the use is not of the sub it declares, which perl 5.42.0 has not yet
// declared there: `perl -c -e 'foo 1, 2; use subs qw(foo);'` is "Number found where operator expected".
func TestLoaderUseSubsNotBeforeUse(t *testing.T) {
	src := "foo 1, 2; use subs qw(foo);"
	if d := only(t, Load([]byte(src)), "foo"); d.Pos != len(src) {
		t.Errorf("foo: declared from byte %d, want %d, after the call at byte 0", d.Pos, len(src))
	}
}

// TestLoaderUseSubsNoPerlNeeded: use subs is read natively, with no subs.pm on @INC and no perl resolved: it is no
// Can't locate and no loader gap. `no subs` declares nothing, since subs.pm 1.04 on perl 5.42.0 has no unimport, and
// neither does a use with no list or an empty one.
func TestLoaderUseSubsNoPerlNeeded(t *testing.T) {
	for _, src := range []string{"use subs qw(foo);\n", "no subs qw(foo);\n", "use subs;\n", "use subs ();\n"} {
		res := Load([]byte(src), t.TempDir())
		if len(res.Unread) != 0 || res.Error != nil || len(res.Refused) != 0 {
			t.Errorf("%q: unread %+v, refused %+v, error %v, want none", src, res.Unread, res.Refused, res.Error)
		}
		if want := strings.HasPrefix(src, "use subs qw"); len(decls(res, "foo")) == 1 != want {
			t.Errorf("%q: declarations %+v, want foo declared %v", src, res.Decls, want)
		}
	}
}

// TestLoaderUseSubsComputedListIsGap: a list the loader cannot compute is a loader gap at the use, and declares
// nothing, though perl 5.42.0 declares what it holds (`perl -c -e 'my @n; BEGIN { @n = ("foo") } use subs @n; foo 1,
// 2;'` is OK).
func TestLoaderUseSubsComputedListIsGap(t *testing.T) {
	src := "my @n;\nBEGIN { @n = ('foo') }\nuse subs @n;\nfoo 1, 2;\n"
	res := Load([]byte(src))
	if len(res.Decls) != 0 {
		t.Errorf("declarations %+v, want none", res.Decls)
	}
	end := strings.Index(src, "use subs @n;") + len("use subs @n;")
	if us := unread(res, "subs"); len(us) != 1 || us[0].Pos != end || !strings.Contains(us[0].Reason, "computed") {
		t.Errorf("unread %+v, want one gap for subs at byte %d saying its list is computed", us, end)
	}
}

// TestLoaderUseSubsQualifiedName: a qualified name is prefixed by the package in force all the same, as subs.pm
// 1.04's `"${callpack}::$sym"` is on perl 5.42.0: `package P; use subs qw(Foo::bar); package P::Foo; bar 1, 2;`
// compiles, and with `package Foo` in its place it is "Number found where operator expected".
func TestLoaderUseSubsQualifiedName(t *testing.T) {
	res := Load([]byte("package P;\nuse subs qw(Foo::bar);\n"))
	if d := only(t, res, "P::Foo::bar"); d.Package != "P" || !d.PrototypeKnown || d.Prototype != "" {
		t.Errorf("P::Foo::bar: %+v, want declared with no prototype from package P", d)
	}
	if len(decls(res, "Foo::bar")) != 0 {
		t.Errorf("declarations %+v, want no Foo::bar", res.Decls)
	}
	// ' is a package separator to the symbolic reference subs.pm makes, in its own scope, so even under `no feature
	// "apostrophe_as_package_separator"` on 5.42.0, `use subs "Foo'bar"; package Foo; bar 1, 2;` compiles.
	for _, src := range []string{"use subs \"Foo'bar\";\n", "no feature 'apostrophe_as_package_separator';\nuse subs \"Foo'bar\";\n"} {
		res := Load([]byte(src))
		if d := only(t, res, "main::Foo::bar"); d.Package != "main" || !d.PrototypeKnown || d.Prototype != "" {
			t.Errorf("%q: main::Foo::bar %+v, want declared with no prototype from package main", src, d)
		}
	}
}

// TestLoaderDecidedPathEqualsDefaultParse: on every branched corpus file the loader reads, forest.Parse with its
// default options, under the loader's scope, parses the path the loader decided in compile order: where Parse accepts
// the file, its tokens are the loader's path's. The check is held to compare a file whose decided path leaves the plain
// lex (T1's fcntl_accmode.t reads O_RDONLY & O_ACCMODE as a bitwise-and on perl 5.42.0), so a linear Parse fails it.
func TestLoaderDecidedPathEqualsDefaultParse(t *testing.T) {
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	compared, moved := 0, 0
	for corpus, paths := range censusCorpora(t) {
		for _, path := range paths {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			name := corpus + "/" + filepath.Base(path)
			res := Build(src).LoadINC(INC{Include: []string{filepath.Dir(path)}, Cwd: censusRoot[corpus]})
			if res.Error != nil || res.File.Pos != nil || res.File.Stream == nil {
				continue // apart, as TestLoaderDecidedPathEqualsParse counts it
			}
			f, _ := forest.Parse(tab, src, res.Scope())
			if f == nil {
				continue
			}
			got := pathTokens(res.File.Stream)
			var spans [][2]int
			for _, sp := range f.Spans {
				spans = append(spans, [2]int{int(sp.Start), int(sp.End)})
			}
			var want [][2]int
			for _, tk := range got {
				want = append(want, [2]int{tk[0], tk[1]})
			}
			if !slices.Equal(spans, want) {
				t.Errorf("%s: the default Parse's tokens differ from the loader's decided path", name)
				continue
			}
			// a token's bytes are not its reading: `&` is a sub's sigil or a bitwise-and at the same bytes, so at each
			// token whose kind the decided path changes from the plain lex's, Parse's leaf there must be a terminal the
			// decided path's token admits, as the fix-up maps it under the loader's scope
			scope := res.Scope()
			p, _ := forest.Decide(tab, src, false, func(int, lex.Path, func() *forest.Forest) forest.Scope { return scope }, nil)
			plain := pathTokens(Build(src).Stream)
			for _, nd := range f.Nodes[1:] {
				k := int(nd.From)
				if nd.Sym < 0 || !tab.Symbols[nd.Sym].Terminal || nd.To != nd.From+1 || k >= len(plain) || plain[k] == got[k] {
					continue
				}
				if set := p.Stream.Tokens[k].TerminalSet; !slices.Contains(tab.TerminalSets[set], int(nd.Sym)) {
					t.Errorf("%s: Parse reads token %d (byte %d) as %s, which the decided path does not admit", name, k, got[k][0], tab.Symbols[nd.Sym].Name)
				}
			}
			compared++
			if !slices.Equal(got, pathTokens(Build(src).Stream)) {
				moved++
			}
		}
	}
	t.Logf("%d branched files Parse accepts compared, %d of them off the plain lex", compared, moved)
	if compared == 0 || moved == 0 {
		t.Fatalf("compared %d files, %d off the plain lex: the check cannot tell a linear Parse", compared, moved)
	}
}

// TestLoaderAttributeCutOff: a file that ends inside an attribute's arguments, as an editor's unsaved text may, loads.
func TestLoaderAttributeCutOff(t *testing.T) {
	for _, src := range []string{"sub f :foo(", "our $x :foo(a", "use feature 'class'; class D 1.2 :isa("} {
		if res := Load([]byte(src)); res.Error != nil {
			t.Errorf("%q: %+v", src, res.Error)
		}
	}
}

// TestLoaderImportOverDefinition: a module's import puts its sub over one of that name the module's body defined in the
// caller's package, and what runs later in one BEGIN block over what ran before it. A name exported and not defined in
// the module is a stub with no prototype. Each row's reading compiles on perl 5.42.0 and the other does not: `f 1` where
// f has no `()`, `f / 2` where it has.
func TestLoaderImportOverDefinition(t *testing.T) {
	const export = "use Exporter 'import';\nour @EXPORT = qw(f);\n"
	dir := modules(t, map[string]string{
		"Z1.pm": "package Z1;\nsub ::f ($) {1}\n1;\n",
		"Z2.pm": "package Z2;\n" + export + "sub ::f ($) {1}\nsub f () {1}\n1;\n",
		"Z3.pm": "package Z3;\n" + export + "sub Z4::f ($) {1}\nsub f () {1}\n1;\n",
		"Z4.pm": "package Z4;\nuse Z3;\n" + export + "1;\n",
		"Z5.pm": "package Z5;\n" + export + "BEGIN { eval { *::f = sub () {1} } }\n1;\n",
		"Z6.pm": "package Z6;\n" + export + "BEGIN { eval { *::f = sub ($) {1} } }\n1;\n",
	})
	for src, want := range map[string]string{
		"use Z2;":                          "()",
		"use Z2 ();":                       "($)",
		"use Z4;":                          "()",
		"use Z5;":                          "",
		"use Z5 ();":                       "()",
		"use Z6;":                          "",
		"BEGIN { require Z5; Z5->import }": "",
		"BEGIN { eval { require Z5 }; Z5->import }": "",
		"BEGIN { require Z1; *f = sub () {1} }":     "()",
		"BEGIN { *f = sub () {1}; require Z1 }":     "($)",
	} {
		res := LoadINC([]byte(src+"\n"), INC{Include: []string{dir}, Cwd: dir})
		ds := decls(res, "f")
		if len(ds) == 0 || res.Error != nil {
			t.Errorf("%s: f %+v, error %+v", src, ds, res.Error)
		} else if d := ds[len(ds)-1]; !d.PrototypeKnown || d.Prototype != want {
			t.Errorf("%s: f %+v, want prototype %q last", src, ds, want)
		}
	}
}

// TestMissing: an import unread for want of another module names that one, and one that is not found itself its own.
func TestMissing(t *testing.T) {
	dir := modules(t, map[string]string{"Needs.pm": "package Needs;\nuse Nope::Base;\n1;\n"})
	for src, want := range map[string]string{
		"use Nope::X;\n": "Nope::X: Nope::X, which is not found",
		"use Needs;\n":   "Nope::Base: Needs, which needs the missing Nope::Base",
		"use Moose;\n":   "Moose: Moose, which is not found",
	} {
		res := Load([]byte(src), dir)
		if !slices.ContainsFunc(res.Unread, func(u Unread) bool { return u.Missing()+": "+u.Cause() == want }) {
			t.Errorf("%q: unread %+v, want one for %q", src, res.Unread, want)
		}
	}
}

// TestHasModule: a module is there where a directory holds it, in either layout. One that is only declared is there where
// nobody knows all of @INC.
func TestHasModule(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"Some/Mod.pm", "Other-Mod/Mod.pm"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte("not perl ("), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for name, want := range map[string][2]bool{"Some::Mod": {true, true}, "Other::Mod": {true, true}, "Some": {false, false}, "Moose": {true, false}} {
		for i, known := range []bool{false, true} {
			if got := LoadINC(nil, INC{Include: []string{dir}, Known: known}).HasModule(name); got != want[i] {
				t.Errorf("%s, @INC known %v: %v, want %v", name, known, got, want[i])
			}
		}
	}
	for src, want := range map[string][2]bool{ // Some::Mod, and Some
		"":                               {false, false},
		"use lib 'DIR';":                 {true, false},
		"BEGIN { push @INC, 'DIR' }":     {true, false},
		"use lib 'DIR'; no lib 'DIR';":   {false, false},
		"use lib 'DIR'; use Not::There;": {true, false}, // which may change @INC, but the file does not
		"use lib 'DIR', $ENV{HERE};":     {true, false},
	} {
		r := LoadINC([]byte(strings.ReplaceAll(src, "DIR", dir)), INC{})
		if got := [2]bool{r.HasModule("Some::Mod"), r.HasModule("Some")}; got != want {
			t.Errorf("%s: %v, want %v", src, got, want)
		}
	}
}
