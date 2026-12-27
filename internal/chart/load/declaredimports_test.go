// ABOUTME: Tests what a `use` imports by the export marks of a module's .tpm, or by its source's export lists.
// ABOUTME: The fixtures are testdata/declarations/My/*.tpm, read in place of the shipped files.

package load

import (
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"tamarou.com/pvm/internal/declarations"
	"tamarou.com/pvm/internal/types"
)

// useLibraryFixture makes the declarations under testdata the ones the loader reads, for the rest of the test.
func useLibraryFixture(t *testing.T) {
	t.Helper()
	t.Cleanup(declarations.OverlayDeclarations(os.DirFS("testdata")))
}

// declareModule makes text module's .tpm for the rest of the test.
func declareModule(t *testing.T, module, text string) {
	t.Helper()
	path := "declarations/" + strings.ReplaceAll(module, "::", "/") + ".tpm"
	t.Cleanup(declarations.OverlayDeclarations(fstest.MapFS{path: {Data: []byte(text)}}))
}

// resolveLibrary is what the loader reads of module's .tpm.
func resolveLibrary(t *testing.T, module string) *Facts {
	t.Helper()
	facts, reason, ok := ModuleFacts(module, INC{})
	if !ok || !facts.Declared || len(facts.Errors) > 0 {
		t.Fatalf("%s: read %v (%s), %+v", module, ok, reason, facts)
	}
	return facts
}

// namesOf is the name of each sub and variable res imports into the file, sorted, each once.
func namesOf(res *Result) []string {
	var names []string
	for _, d := range res.Decls {
		if !d.Lexical {
			names = append(names, d.Name)
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// importedFrom is the names src's `use` imports, sorted, the fixture declarations in place.
func importedFrom(t *testing.T, src string) []string {
	t.Helper()
	useLibraryFixture(t)
	res := Load([]byte(src))
	if res.Error != nil || len(res.Refused) > 0 {
		t.Fatalf("%q: error %v, refused %v", src, res.Error, res.Refused)
	}
	return namesOf(res)
}

// wantImports wants each src to import exactly the names given for it.
func wantImports(t *testing.T, cases map[string][]string) {
	t.Helper()
	for src, want := range cases {
		if got := importedFrom(t, src); !slices.Equal(got, want) {
			t.Errorf("%q imports %v, want %v", src, got, want)
		}
	}
}

// TestSubExportAttribute: RFC 0001 "Every exported name". `:export` is
// what a bare `use` brings in, `:export_ok` what must be asked for.
func TestSubExportAttribute(t *testing.T) {
	wantImports(t, map[string][]string{
		"use My::Exports;\n":         {"both", "f"},
		"use My::Exports qw(g);\n":   {"g"},
		"use My::Exports qw(f g);\n": {"f", "g"},
	})
}

// TestSubExportTag: an attribute's argument is a tag. `:export_ok(flock)`
// puts LOCK_EX in `:flock`, which a bare `use` leaves alone, and
// `:export(a, b)` puts `both` in each of its tags.
func TestSubExportTag(t *testing.T) {
	wantImports(t, map[string][]string{
		"use My::Exports ':flock';\n":    {"LOCK_EX"},
		"use My::Exports qw(LOCK_EX);\n": {"LOCK_EX"},
		"use My::Exports ':a';\n":        {"both"},
		"use My::Exports ':b';\n":        {"both"},
	})
	if got := importedFrom(t, "use My::Exports;\n"); slices.Contains(got, "LOCK_EX") {
		t.Errorf("a bare use imports %v; LOCK_EX is :export_ok", got)
	}
}

// TestSubExportUnknownTagImportsNothing: a tag no declared name carries
// names nothing.
func TestSubExportUnknownTagImportsNothing(t *testing.T) {
	wantImports(t, map[string][]string{"use My::Exports ':nosuch';\n": nil})
}

// TestSubWithoutExportNotImported: a declaration states every name its
// module exports, so `h`, which carries no mark, is imported neither by a
// bare `use` nor by name, as Exporter refuses an unexported name.
func TestSubWithoutExportNotImported(t *testing.T) {
	wantImports(t, map[string][]string{"use My::Exports qw(h);\n": nil})
	if got := importedFrom(t, "use My::Exports;\n"); slices.Contains(got, "h") {
		t.Errorf("a bare use imports %v; h carries no export mark", got)
	}
}

// TestShippedDeclarationsKeepTheirImports: marking exports with :export
// and :export_ok imports what each shipped .tpm's export lists did, but
// for Carp's verbose -- see TestCarpVerboseImportsNothing.
func TestShippedDeclarationsKeepTheirImports(t *testing.T) {
	wantImports(t, map[string][]string{
		"use Carp;\n":                        {"carp", "confess", "croak"},
		"use Carp qw(croak);\n":              {"croak"},
		"use Carp qw(cluck);\n":              {"cluck"},
		"use Carp qw(longmess shortmess);\n": {"longmess", "shortmess"},
		// Measured on perl 5.42.0: `use Carp qw(verbose)` installs nothing
		// in the caller; Carp's @EXPORT_FAIL takes verbose as a flag. The
		// export list put it in @EXPORT_OK, which imported "verbose".
		"use Carp qw(verbose);\n": nil,
		"use Moose;\n": {"after", "around", "augment", "before", "blessed", "confess",
			"extends", "has", "inner", "meta", "override", "super", "with"},
		// Measured on 5.42.0: Moose::Exporter's own import validates a named
		// list against Sub::Exporter's generated names and dies ("meta" is
		// not among them, since it is installed separately), so this is
		// really a dying program; declaring import with no scalar key
		// (TestMooseTraitsInstallsSugar) states the same "any list installs
		// the 13" answer a bare use gets, which is the safe side of that die.
		"use Moose qw(meta);\n": {"after", "around", "augment", "before", "blessed", "confess",
			"extends", "has", "inner", "meta", "override", "super", "with"},
		"use Moose::Role;\n": {"after", "around", "augment", "before", "blessed", "confess",
			"excludes", "extends", "has", "inner", "meta", "override", "requires", "super", "with"},
		"use Mojolicious::Lite;\n": {"any", "app", "del", "get", "group", "helper", "hook", "new",
			"options", "patch", "plugin", "post", "put", "query", "under", "websocket"},
		// Measured on 5.42.0: Mojolicious::Lite's own import monkey-patches
		// the full DSL before it reads its argument list at all, then hands
		// that list to Mojo::Base, which treats "get" as a base class to
		// require and dies ("Can't locate get.pm"). The DSL is installed
		// before that die, so the declared import's "any list installs the
		// 16" answer (TestMojoliciousLiteFlagInstallsDSL) is right either way.
		"use Mojolicious::Lite qw(get);\n": {"any", "app", "del", "get", "group", "helper", "hook",
			"new", "options", "patch", "plugin", "post", "put", "query", "under", "websocket"},
		"use Future::AsyncAwait;\n":   nil,
		"use My::Lib;\n":              {"alias_all", "emit", "fields", "join_all", "need", "pick", "size", "when_"},
		"use My::Lib qw(join_all);\n": {"join_all"},
		"use My::Lib qw(hidden);\n":   nil,
		"use My::Lib qw(plus);\n":     nil,
	})
}

// TestCarpVerboseImportsNothing: measured on perl 5.42.0, `use Carp
// qw(verbose)` defines no verbose in the caller, so Carp.tpm marks none.
func TestCarpVerboseImportsNothing(t *testing.T) {
	wantImports(t, map[string][]string{"use Carp qw(verbose);\n": nil})
}

// TestDeclaredImportMarkedExportKeepsNameSemantics: perigrin's
// refinement, 2026-10-20 -- only a module's own `import` that carries no
// :export or :export_ok mark turns a use-list into import's arguments.
// My::MarkedImport marks its import :export_ok, as Exporter's does, so
// `use My::MarkedImport 'import';` installs the name import, not plan
// arguments, and `use My::MarkedImport 'helper';` installs helper alone.
func TestDeclaredImportMarkedExportKeepsNameSemantics(t *testing.T) {
	wantImports(t, map[string][]string{
		"use My::MarkedImport 'import';\n": {"import"},
		"use My::MarkedImport 'helper';\n": {"helper"},
		"use My::MarkedImport;\n":          nil,
	})
}

// TestEmptyUseListImportsNothing: measured on perl 5.42.0, `use Test::More
// qw();` installs no names at all, the same as `use Test::More ();`. A
// module whose own `import` is declared (Test::More, Locale::Maketext::Simple)
// must read `qw()` as the explicit empty list, not fall through to its
// :export defaults, as `use Cwd qw();` already does for the generic path.
func TestEmptyUseListImportsNothing(t *testing.T) {
	wantImports(t, map[string][]string{
		"use Test::More ();\n":   nil,
		"use Test::More qw();\n": nil,
	})
}

// TestMooseTraitsInstallsSugar: a use-list of Moose::Exporter's '-'
// options alone installs what a bare use does (perigrin's ruling,
// 2026-10-20: "the parameters are the signature to import()") --
// measured on 5.42.0, `use Moose -traits => [];` still installs all 13
// sugar names, as a bare `use Moose;` does (audit E, finding 19). A
// list naming sugar installs only those names and meta, which
// Moose.tpm cannot yet state (TestMooseNamedListInstallsNamesAndMeta,
// issue 01a15f6b).
func TestMooseTraitsInstallsSugar(t *testing.T) {
	wantImports(t, map[string][]string{
		"use Moose -traits => [];\n": {"after", "around", "augment", "before", "blessed", "confess",
			"extends", "has", "inner", "meta", "override", "super", "with"},
	})
}

// TestMooseNamedListInstallsNamesAndMeta: a named list installs those
// names and meta alone, not the over-installed 13 (TestMooseTraitsInstallsSugar's
// "any list installs the 13" answer the plain declared import gives
// instead) -- measured on 5.42.0, `use Moose qw(has);` installs has,
// resolved the Exporter way against the 12 sugar names, and meta, which
// Moose::Exporter installs independently of that list. Needs the
// signature's named parameters and :always (perigrin's ruling,
// 2026-10-21), which are backed out until the export syntax is
// redesigned (01a15f6b); until then Moose over-installs on a named
// list, the known regression TestMooseNamedListNoFalseArity
// (internal/infer) also skips for.
func TestMooseNamedListInstallsNamesAndMeta(t *testing.T) {
	t.Skip("backed out with :always (01a15f6c) until the export syntax is redesigned (01a15f6b)")
	wantImports(t, map[string][]string{
		"use Moose qw(has);\n":                {"has", "meta"},
		"use Moose -traits => [], qw(has);\n": {"has", "meta"},
	})
}

// TestMooseMetaNameRenamesMeta: `-meta_name` renames the installed meta
// -- measured on 5.42.0, `use Moose -meta_name => 'm';` installs the 12
// sugar names and m instead of meta. Needs the signature's named
// parameters and :always, backed out until the export syntax is
// redesigned (01a15f6b); see TestMooseNamedListInstallsNamesAndMeta.
//
// Until then it skips, but first fails if the rename already works, so
// the skip cannot outlive the reason for it.
func TestMooseMetaNameRenamesMeta(t *testing.T) {
	src := "use Moose -meta_name => 'm';\n"
	want := []string{"after", "around", "augment", "before", "blessed", "confess",
		"extends", "has", "inner", "m", "override", "super", "with"}
	if slices.Equal(importedFrom(t, src), want) {
		t.Fatal("-meta_name renames meta now: drop this skip")
	}
	t.Skip("backed out with :always (01a15f6c) until the export syntax is redesigned (01a15f6b)")
	wantImports(t, map[string][]string{src: want})
}

// TestMojoliciousLiteFlagInstallsDSL: Mojolicious::Lite's own import
// monkey-patches its 16 DSL names before it ever looks at its arguments,
// then hands them to Mojo::Base -- measured on 5.42.0, `use
// Mojolicious::Lite -signatures;`, the module's own SYNOPSIS form,
// still installs the full DSL (audit E, finding 20).
func TestMojoliciousLiteFlagInstallsDSL(t *testing.T) {
	wantImports(t, map[string][]string{
		"use Mojolicious::Lite -signatures;\n": {"any", "app", "del", "get", "group", "helper", "hook",
			"new", "options", "patch", "plugin", "post", "put", "query", "under", "websocket"},
	})
}

// TestModuleSourceExportListStillRead: the refusal of export lists is for
// a .tpm alone; a module's own source is read for them as ever.
func TestModuleSourceExportListStillRead(t *testing.T) {
	dir := modules(t, map[string]string{
		"Plain.pm": "package Plain;\nuse Exporter 'import';\nour @EXPORT = qw(f);\nour @EXPORT_OK = qw(g);\nsub f { }\nsub g { }\n1;\n"})
	if got := namesOf(Load([]byte("use Plain;\nuse Plain qw(g);\n"), dir)); !slices.Equal(got, []string{"f", "g"}) {
		t.Errorf("imports %v from a module's own export list, want f and g", got)
	}
}

// TestModuleSourceExportListAmpersand: a module's own list may spell a
// sub `&f`. Measured on perl 5.42.0 with `@EXPORT = qw(&f)`, `@EXPORT_OK
// = qw(&g &h)` and `%EXPORT_TAGS = (t => [qw(&h)])`: a bare use defines
// f, `qw(g)` and `qw(&g)` define g, and `':t'` defines h.
func TestModuleSourceExportListAmpersand(t *testing.T) {
	dir := modules(t, map[string]string{"Amp.pm": "package Amp;\nuse Exporter 'import';\nour @EXPORT = qw(&f);\n" +
		"our @EXPORT_OK = qw(&g &h);\nour %EXPORT_TAGS = (t => [qw(&h)]);\nsub f { 1 }\nsub g { 2 }\nsub h { 3 }\n1;\n"})
	for use, want := range map[string]string{
		"use Amp;\n": "f", "use Amp qw(g);\n": "g", "use Amp qw(&g);\n": "g", "use Amp ':t';\n": "h",
	} {
		if got := namesOf(Load([]byte(use), dir)); !slices.Equal(got, []string{want}) {
			t.Errorf("%q imports %v, want [%s]", use, got, want)
		}
	}
}

// TestTypedOurExport: RFC 0001 "Typed variables". A bare `use` imports
// `%Config :export`, and the module's facts hold its type.
func TestTypedOurExport(t *testing.T) {
	wantImports(t, map[string][]string{"use My::Vars;\n": {"%Config"}})
	got := resolveLibrary(t, "My::Vars").Variables["%Config"]
	if got.Type != types.Hash || got.Element != types.Str|types.Undef {
		t.Errorf("%%Config is %v of %v, want Hash[Str|Undef]", got.Type, got.Element)
	}
}

// TestTypedOurExportOk: `$CRLF :export_ok` is imported only by name.
func TestTypedOurExportOk(t *testing.T) {
	wantImports(t, map[string][]string{"use My::Vars qw($CRLF);\n": {"$CRLF"}})
	if got := importedFrom(t, "use My::Vars;\n"); slices.Contains(got, "$CRLF") {
		t.Errorf("a bare use imports %v; $CRLF is :export_ok", got)
	}
}

// TestTypedOurWithoutExportNotImported: `$plain` carries no mark, so its
// type is recorded and nothing imports it.
func TestTypedOurWithoutExportNotImported(t *testing.T) {
	wantImports(t, map[string][]string{"use My::Vars qw($plain);\n": nil})
	if got := importedFrom(t, "use My::Vars;\n"); slices.Contains(got, "$plain") {
		t.Errorf("a bare use imports %v; $plain carries no export mark", got)
	}
	if got := resolveLibrary(t, "My::Vars").Variables["$plain"]; got.Type != types.Str {
		t.Errorf("$plain is %v, want Str", got.Type)
	}
}

// TestTypedOurEmptyImportListImportsNothing: `use M ()` loads and imports
// nothing, an `:export` variable included.
func TestTypedOurEmptyImportListImportsNothing(t *testing.T) {
	wantImports(t, map[string][]string{"use My::Vars ();\n": nil})
}

// TestLibraryTpmImportsCarryTypes: a file that `use`s a library sees each
// sub it exports with the prototype and the typed signatures its .tpm
// states or derives.
func TestLibraryTpmImportsCarryTypes(t *testing.T) {
	useLibraryFixture(t)
	facts := resolveLibrary(t, "My::Lib")
	res := Load([]byte("use My::Lib;\n"))
	for name, proto := range map[string]string{
		"join_all": "($@)", "alias_all": `(\$\@\&@)`, "need": "($)", "pick": "($)",
		"when_": "()", "emit": "", "size": "",
	} {
		wantProto(t, res, name, proto)
		if got, want := only(t, res, name).Signatures, facts.Signatures[name]; len(want) == 0 || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: signatures %+v, want %+v", name, got, want)
		}
	}
}

// TestLibraryTpmEmptyImportBringsNothing: `use M ()` calls no import, so it
// brings no sub.
func TestLibraryTpmEmptyImportBringsNothing(t *testing.T) {
	wantImports(t, map[string][]string{"use My::Lib ();\n": nil})
}

// plusFrom is the ends of the statements of src that bring My::Lib's `plus :infix(ADD)` into scope, a no's left out;
// any other operator in scope is an error.
func plusFrom(t *testing.T, src string) []int {
	t.Helper()
	useLibraryFixture(t)
	res := Load([]byte(src))
	var from []int
	for _, op := range res.Operators {
		if op.Off {
			continue
		}
		if op.Name != "plus" || op.Class != "ADD" || op.Module != "My::Lib" {
			t.Errorf("%q: brings %+v, want My::Lib's plus alone", src, op)
		}
		from = append(from, op.Pos)
	}
	return from
}

// TestLibraryOperatorsInScope: each `use` brings a library's infix operators
// into scope once, from its statement's end, whatever names it asks for. `use M ()`, `no` and
// `require` bring none, nor does a module that cannot be loaded; a BEGIN
// block's import brings them from the block's end.
func TestLibraryOperatorsInScope(t *testing.T) {
	for src, want := range map[string][]string{
		"use My::Lib; 1 plus 2;":                                     {"use My::Lib;"},
		"1;\nuse My::Lib;\n1 plus 2;":                                {"1;\nuse My::Lib;"},
		"use My::Lib;\nuse My::Lib;\n":                               {"use My::Lib;", "use My::Lib;\nuse My::Lib;"},
		"use My::Lib qw(join_all);\n1;":                              {"use My::Lib qw(join_all);"},
		"use My::Lib ('need');\n1 plus 2 * 3;":                       {"use My::Lib ('need');"},
		"try { use My::Lib; };\n1 plus 2;":                           {"try { use My::Lib;"},
		"# a comment\nuse My::Lib;\n1 plus 2;\nplus 1;":              {"# a comment\nuse My::Lib;"},
		"#line 100\nuse My::Lib;\n1 plus 2;":                         {"#line 100\nuse My::Lib;"},
		"  use   My::Lib  ;1 plus 2;":                                {"  use   My::Lib  ;"},
		"1;\nBEGIN { require My::Lib; My::Lib->import; }\n1 plus 2;": {"1;\nBEGIN { require My::Lib; My::Lib->import; }"},
		"use My::Lib ();\n1;":                                        nil,
		"no My::Lib;\nrequire My::Lib;\n":                            nil,
		"require My::Lib;\n1;":                                       nil,
		"use No::Such::Module;\n1;":                                  nil,
		"BEGIN { require My::Lib; }\n1;":                             nil,
	} {
		var ends []int
		for _, prefix := range want {
			ends = append(ends, len(prefix))
		}
		if got := plusFrom(t, src); !slices.Equal(got, ends) {
			t.Errorf("%q: plus from %v, want %v", src, got, ends)
		}
	}
}

// TestLibraryPrefixAndPostfixOperatorsBringNone: a prefix or postfix
// declaration is no infix operator.
func TestLibraryPrefixAndPostfixOperatorsBringNone(t *testing.T) {
	declareModule(t, "Unary", "package Unary;\nsub ! :prefix (Scalar $x) Boolean;\nsub ++ :postfix (Scalar $x) Scalar;\n")
	if got := Load([]byte("use Unary;\n1;")).Operators; len(got) > 0 {
		t.Errorf("use Unary brings %+v, want no infix operator", got)
	}
}

// TestLibraryOperatorErrors: a library whose relations form a cycle with
// CORE.tpm's, or whose bare `:infix` places its operator nowhere, is refused
// naming the operators, and brings none; so is a library whose operators
// derive no order with those of a library already in scope.
func TestLibraryOperatorErrors(t *testing.T) {
	load := func(line string) (string, []Operator) {
		declareModule(t, "Lib", "package Lib;\n"+line+"\n")
		res := Load([]byte("use Lib;\n1 ⊕ 2;"))
		if len(res.Refused) != 1 || res.Refused[0].Module != "Lib" {
			t.Fatalf("%s: refused %+v, want Lib once", line, res.Refused)
		}
		return res.Refused[0].Reason, res.Operators
	}
	reason, ops := load("sub ⊕ :infix :tighter(*) :looser(+) (Num $x, Num $y) Num;")
	_, list, ok := strings.Cut(reason, "precedence relations form a cycle among ")
	if !ok {
		t.Fatalf("cycle: %q", reason)
	}
	named := strings.Split(list, ", ")
	for _, op := range []string{"⊕", "+", "*"} {
		if !slices.Contains(named, op) {
			t.Errorf("cycle: %q does not name %s", reason, op)
		}
	}
	if slices.Contains(named, "or") || slices.Contains(named, "**") {
		t.Errorf("cycle: %q names operators outside it", reason)
	}
	if len(ops) > 0 {
		t.Errorf("cycle: brings %+v", ops)
	}

	reason, ops = load("sub ⊕ :infix (Num $x, Num $y) Num;")
	if want := "operator ⊕ is related to no other operator"; !strings.Contains(reason, want) || len(ops) > 0 {
		t.Errorf("bare :infix: refused %q, brings %+v; want %q and none", reason, ops, want)
	}

	// Two libraries each in order alone, and not together: the second
	// one's import is the error, and brings no operator.
	line := " :infix :tighter(+) :looser(*) (Num $x, Num $y) Num;\n"
	declareModule(t, "A", "package A;\nsub ⊕"+line)
	t.Cleanup(declarations.OverlayDeclarations(fstest.MapFS{
		"declarations/A.tpm": {Data: []byte("package A;\nsub ⊕" + line)},
		"declarations/B.tpm": {Data: []byte("package B;\nsub ⊗" + line)},
	}))
	res := Load([]byte("use A;\nuse B;\n1 ⊕ 2;\n1 ⊗ 3;"))
	if len(res.Refused) != 1 || res.Refused[0].Module != "B" || !strings.Contains(res.Refused[0].Reason, "precedence relations leave ⊕, ⊗ unordered") {
		t.Errorf("A and B: refused %+v, want B, its operator unordered with A's", res.Refused)
	}
	if len(res.Operators) != 1 || res.Operators[0].Name != "⊕" {
		t.Errorf("A and B: brings %+v, want ⊕ alone", res.Operators)
	}
}

// TestParenLiteralListIsNames: RFC 0001. `use M ('x')` is a one-name list,
// not the explicit empty list `()`. Measured on 5.42.0: `use Test::More
// ('no_plan')` installs the same set `use Test::More;` does -- not the
// nothing `use Test::More ();` installs.
func TestParenLiteralListIsNames(t *testing.T) {
	bare := importedFrom(t, "use Test::More;\n")
	if len(bare) == 0 {
		t.Fatalf("use Test::More: imports nothing")
	}
	wantImports(t, map[string][]string{
		"use Test::More ('no_plan');\n": bare,
		"use Test::More ();\n":          nil,
		"use My::Lib ('need');\n":       {"need"},
	})
}

// TestUseVersionListIsOneStatement: `use MODULE VERSION LIST` is one
// statement: VERSION is a bare number or v-string between the module name
// and the list. Measured on 5.42.0: `use POSIX 1.0 qw(floor); floor(1,2)`
// dies "Usage: POSIX::floor(x)", as with v1.0 and 1.2.3; `use Test::More
// 1.0 (); ok();` dies "Undefined subroutine &main::ok", as with v0.1; and
// `use POSIX v1.0;` installs floor, as a bare use does.
func TestUseVersionListIsOneStatement(t *testing.T) {
	bare := importedFrom(t, "use POSIX;\n")
	wantImports(t, map[string][]string{
		"use POSIX 1.0 qw(floor);\n":   {"floor"},
		"use POSIX v1.0 qw(floor);\n":  {"floor"},
		"use POSIX 1.2.3 qw(floor);\n": {"floor"},
		"use Test::More 1.0 ();\n":     nil,
		"use Test::More v0.1 ();\n":    nil,
		"use POSIX 1.0;\n":             bare,
		"use POSIX v1.0;\n":            bare,
	})
}

// TestNamedListInstallsWhatPerlDoes: `use M ('x')` installs across
// Test::More and Mojolicious::Lite exactly what a bare `use` does, measured
// on 5.42.0: each module's own `import` reads only its own flags or keys and
// otherwise ignores a use-list's content.
func TestNamedListInstallsWhatPerlDoes(t *testing.T) {
	for src, bareUse := range map[string]string{
		"use Test::More ('no_plan');\n":            "use Test::More;\n",
		"use Mojolicious::Lite ('-signatures');\n": "use Mojolicious::Lite;\n",
	} {
		if got, want := importedFrom(t, src), importedFrom(t, bareUse); len(got) == 0 || !slices.Equal(got, want) {
			t.Errorf("%q: imports %v, want the bare set %v", src, got, want)
		}
	}
	// Getopt::Long's own import always adds GetOptions once its list is
	// non-empty (measured; the three order variables it also carries
	// over are a known, accepted over-claim, 01a15baf): a named list
	// still resolves GetOptions and the literal name together.
	got := importedFrom(t, "use Getopt::Long ('GetOptionsFromArray');\n")
	for _, want := range []string{"GetOptions", "GetOptionsFromArray"} {
		if !slices.Contains(got, want) {
			t.Errorf("use Getopt::Long ('GetOptionsFromArray'): imports %v, want %s", got, want)
		}
	}
}

// TestLoadedModuleSubsKeepTheirSignatures: loading a module makes its subs
// callable by their qualified names, whatever it imports, and the loader
// holds the signatures its .tpm declares for them; a name the .tpm does not declare, and a
// module with no .tpm, have none.
func TestLoadedModuleSubsKeepTheirSignatures(t *testing.T) {
	if facts := resolveLibrary(t, "Carp"); len(facts.Signatures["confess"]) == 0 || len(facts.Signatures["nosuch"]) > 0 {
		t.Errorf("Carp: confess %+v, nosuch %+v; want confess's alone", facts.Signatures["confess"], facts.Signatures["nosuch"])
	}
	if facts := resolveLibrary(t, "Scalar::Util"); len(facts.Signatures["blessed"]) == 0 {
		t.Error("Scalar::Util: blessed has no signature")
	}
	dir := modules(t, map[string]string{"No/Tpm.pm": "package No::Tpm; sub f { 1 } 1;\n"})
	facts, reason, ok := ModuleFacts("No::Tpm", INC{Include: []string{dir}})
	if !ok || facts.Declared || len(facts.Signatures) > 0 {
		t.Errorf("No::Tpm: read %v (%s), %+v; want no declaration and no signature", ok, reason, facts)
	}
}

// TestScalarUtilBareUseImportsNothing: Scalar::Util's @EXPORT is empty, so
// a bare `use Scalar::Util` imports nothing; asked for by name, blessed
// carries Scalar/Util.tpm's signature. Measured on 5.42.0: `perl -e 'use
// Scalar::Util; print defined(&main::blessed) ? 1 : 0'` prints 0.
func TestScalarUtilBareUseImportsNothing(t *testing.T) {
	wantImports(t, map[string][]string{"use Scalar::Util;\n": nil})
	if d := only(t, Load([]byte("use Scalar::Util qw(blessed);\n")), "blessed"); len(d.Signatures) == 0 {
		t.Error("use Scalar::Util qw(blessed) did not import blessed's declaration")
	}
}

// TestDeclarationStandsInForSource: a module whose own `import` builds its
// exports defines subs no reading of its source can recover. Its
// declaration file states them, and is read in place of that source whether
// or not the module is installed: here a Moose/Role.pm with its own `import`
// sits on the search path and the declaration still answers. Measured on
// 5.42.0 with Moose 2.4000 and Mojolicious 9.49: every sub has no
// prototype except Mojolicious::Lite's `group`, which is `&`.
func TestDeclarationStandsInForSource(t *testing.T) {
	dir := modules(t, map[string]string{
		"Moose/Role.pm": "package Moose::Role;\nsub import { my $to = caller; *{\"${to}::requires\"} = sub { 1 } }\n1;\n"})
	for module, protos := range map[string]map[string]string{
		"Moose::Role":       {"requires": "", "with": ""},
		"Moose":             {"with": "", "has": ""},
		"Mojolicious::Lite": {"get": "", "group": "(&)"},
	} {
		res := Load([]byte("use "+module+";\n"), dir)
		for name, proto := range protos {
			wantProto(t, res, name, proto)
		}
	}
}

// TestDeclarationErrorRefusesModule: a module whose declaration file is in error is refused, by the file that uses it and
// by one that requires a file that does. A declaration that only warns is read, and its facts carry the warning.
func TestDeclarationErrorRefusesModule(t *testing.T) {
	t.Cleanup(declarations.OverlayDeclarations(fstest.MapFS{
		"declarations/Bad.tpm": {Data: []byte("package Bad;\nsub f (Str);\n")},
		"declarations/Mix.tpm": {Data: []byte("package Mix;\nsub f (Int $x) Str;\nmulti sub f (Str $x) Int;\n")},
	}))
	for use, refused := range map[string]int{"use Bad;\n": 1, "use Mix;\n": 0} {
		dir := modules(t, map[string]string{"h.pl": use + "1;\n"})
		for _, src := range []string{use, "BEGIN { require './h.pl'; }\n"} {
			if res := LoadINC([]byte(src), inDir(dir)); len(res.Refused) != refused || refused > 0 && res.Refused[0].Module != "Bad" {
				t.Errorf("%q, h.pl being %q: refused %+v, want %d", src, use, res.Refused, refused)
			}
		}
	}
	if warns := resolveLibrary(t, "Mix").Warnings; !slices.Equal(warns, []string{"sub f: declared both as sub and as multi sub; read as a multi"}) {
		t.Errorf("Mix: warnings %q", warns)
	}
}
