// ABOUTME: Tests that a library's .tpm is read in CORE.tpm's language, RFC 0001 "One language for every .tpm".
// ABOUTME: The fixture testdata/declarations/My/Lib.tpm is read through the resolver, as an embedded declaration is.
package parse

import (
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"tamarou.com/pvm/internal/types"
)

// useLibraryFixture makes the declarations under testdata the ones the
// resolver reads, for the rest of the test.
func useLibraryFixture(t *testing.T) {
	t.Helper()
	t.Cleanup(OverlayDeclarations(os.DirFS("testdata")))
}

// resolveLibrary reads module's declaration through the resolver, the path
// a `use` takes.
func resolveLibrary(t *testing.T, module string) moduleFacts {
	t.Helper()
	r := &resolver{load: func(string) ([]byte, bool) { return nil, false }, seen: map[string]bool{}}
	facts, ok := r.resolve(module)
	if !ok {
		t.Fatalf("%s not resolved", module)
	}
	return facts
}

// TestLibraryTpmSpeaksCoreLanguage: RFC 0001 "One language for every
// `.tpm`". The fixture states every construct CORE.tpm states, and reading
// it through the resolver yields each one, as reading it the way CORE.tpm
// is read does.
func TestLibraryTpmSpeaksCoreLanguage(t *testing.T) {
	useLibraryFixture(t)
	facts := resolveLibrary(t, "My::Lib")
	if len(facts.errs) > 0 {
		t.Fatalf("errors: %v", facts.errs)
	}
	for name, n := range map[string]int{
		"join_all": 1, "alias_all": 1, "need": 1, "pick": 2, "when_": 2, "emit": 1, "size": 1, "fields": 1, "hidden": 1,
	} {
		if got := len(facts.signatures[name]); got != n {
			t.Errorf("%s: %d signatures, want %d", name, got, n)
		}
	}
	if s := facts.signatures["emit"]; len(s) == 0 || s[0].Invocant == nil {
		t.Errorf("emit: no invocant")
	}
	if s := facts.signatures["size"]; len(s) == 0 || !s[0].Unary {
		t.Errorf("size: not :unary")
	}
	if len(facts.operators) != 1 || facts.operators[0].name != "plus" {
		t.Errorf("operators: %+v", facts.operators)
	}
	if _, ok := facts.syntax["await"]; !ok {
		t.Errorf("await: no declared syntax")
	}
	if want := []string{"join_all", "alias_all", "need", "pick", "when_", "emit", "size", "fields"}; !slices.Equal(facts.defaults, want) {
		t.Errorf("@EXPORT: got %v, want %v", facts.defaults, want)
	}

	// The same file read as CORE.tpm is read says the same.
	src, err := os.ReadFile("testdata/declarations/My/Lib.tpm")
	if err != nil {
		t.Fatal(err)
	}
	protos, sigs, err := coreProtos(src)
	if err != nil {
		t.Fatalf("read as CORE.tpm: %v", err)
	}
	if !reflect.DeepEqual(sigs, facts.signatures) {
		t.Errorf("signatures differ from CORE.tpm's reading:\n got %+v\nwant %+v", facts.signatures, sigs)
	}
	for name, proto := range protos {
		if got := facts.protos[name]; got != "("+proto+")" {
			t.Errorf("%s: prototype %q, CORE.tpm's reading gives (%s)", name, got, proto)
		}
	}
}

// TestLibraryTpmOperatorsAndUnary: RFC 0001 "One language for every
// `.tpm`" and "Operator declarations": a library declares an operator in
// CORE.tpm's spelling, `:infix(CLASS)` with XS::Parse::Infix's class, and
// it is read with its fixity, class and signature; its `:unary` sub is
// read with its signature, and derives no prototype, as CORE.tpm's do.
func TestLibraryTpmOperatorsAndUnary(t *testing.T) {
	useLibraryFixture(t)
	facts := resolveLibrary(t, "My::Lib")
	num := func(n string) types.Param { return types.Param{Name: n, Sigil: '$', Type: types.Num, Required: true} }
	want := []operatorDecl{{name: "plus", fixity: "infix", class: "ADD",
		sig: types.Signature{Params: []types.Param{num("x"), num("y")}, Returns: types.Num}}}
	if !reflect.DeepEqual(facts.operators, want) {
		t.Errorf("operators:\n got %+v\nwant %+v", facts.operators, want)
	}
	if _, ok := facts.signatures["plus"]; ok {
		t.Errorf("plus recorded as a sub")
	}
	size := []types.Signature{{Params: []types.Param{{Name: "x", Sigil: '$', Type: types.Scalar, Default: "$_"}}, Returns: types.Int, Unary: true}}
	if got := facts.signatures["size"]; !reflect.DeepEqual(got, size) {
		t.Errorf("size:\n got %+v\nwant %+v", got, size)
	}
	if proto := facts.protos["size"]; proto != "" {
		t.Errorf("size: derived prototype %q", proto)
	}
}

// TestLibraryTpmListop: RFC 0001 "One language for every `.tpm`" and
// "Builtins with no prototype": a library's `:listop` sub is read with its
// typed signature and derives no prototype, as CORE.tpm's split does. Its
// `(Str $sep = ' ', Str $line = $_)` would otherwise derive `;$_`.
func TestLibraryTpmListop(t *testing.T) {
	useLibraryFixture(t)
	facts := resolveLibrary(t, "My::Lib")
	if got := facts.signatures["fields"]; len(got) != 1 || len(got[0].Params) != 2 || !got[0].ListOp {
		t.Errorf("fields: %+v", got)
	}
	if proto := facts.protos["fields"]; proto != "" {
		t.Errorf("fields: derived prototype %q", proto)
	}
}

// TestLibraryUnknownClassRefused: RFC 0001 "Fixity and precedence". Only
// XS::Parse::Infix's classes are spellable in `:infix(CLASS)`; the levels
// it classes no operator at are named by their operators. A library .tpm
// naming a class XS::Parse::Infix does not have is in error, naming its
// module, and records no operator.
func TestLibraryUnknownClassRefused(t *testing.T) {
	for _, class := range []string{"NOSUCH", "ADDITION"} {
		src := "package Coined;\nsub op :infix(" + class + ") (Int $x, Int $y) Int;\n"
		t.Cleanup(OverlayDeclarations(fstest.MapFS{"declarations/Coined.tpm": {Data: []byte(src)}}))
		root := ParseWithLoader([]byte("use Coined;\n"), func(string) ([]byte, bool) { return nil, false })
		want := "Coined: sub op: unknown operator class \"" + class + "\""
		if errs := DeclarationErrors(root); len(errs) != 1 || errs[0].Error() != want {
			t.Errorf("%s: got %v, want %q", class, errs, want)
		}
		if facts := resolveLibrary(t, "Coined"); len(facts.operators) > 0 {
			t.Errorf("%s: recorded %+v", class, facts.operators)
		}
	}
}

// TestLibraryOperatorMayUseAnyLevel: RFC 0001 "Fixity and precedence".
// XS::Parse::Infix is an influence, not a limitation: a library's infix
// operator may join any operator's level by `:equiv`, including the levels
// XS::Parse::Infix classes no operator at, and binds as that operator does.
func TestLibraryOperatorMayUseAnyLevel(t *testing.T) {
	for _, level := range []string{"&", "|", "^", "<<", ">>", "..", "...", "+"} {
		src := "package Anywhere;\nsub ⊕ :infix :equiv(" + level + ") (Int $x, Int $y) Int;\n"
		t.Cleanup(OverlayDeclarations(fstest.MapFS{"declarations/Anywhere.tpm": {Data: []byte(src)}}))
		if errs := DeclarationErrors(ParseWithLoader([]byte("use Anywhere;\n"), noModules)); len(errs) > 0 {
			t.Errorf("%s: %v", level, errs)
			continue
		}
		facts := resolveLibrary(t, "Anywhere")
		if len(facts.operators) != 1 || facts.operators[0].name != "⊕" {
			t.Errorf("%s: operators %+v", level, facts.operators)
			continue
		}
		powers, err := libraryInfix(facts.operators)
		if err != nil {
			t.Errorf("%s: %v", level, err)
			continue
		}
		if got, want := powers["⊕"], infix[level]; got != want {
			t.Errorf("%s: ⊕ binds %+v, want %+v", level, got, want)
		}
	}
}

// grouping writes n with each binary operator's operands parenthesised,
// and anything else as its source.
func grouping(n *Node, src []byte) string {
	if n.Kind == Binary && len(n.Children) == 2 {
		return "(" + grouping(n.Children[0], src) + " " + n.Text + " " + grouping(n.Children[1], src) + ")"
	}
	return n.SourceText(src)
}

// lastStatementGrouping parses src and returns its last statement's
// expression, grouped.
func lastStatementGrouping(t *testing.T, src string) string {
	t.Helper()
	root := ParseWithLoader([]byte(src), noModules)
	if errs := DeclarationErrors(root); len(errs) > 0 {
		t.Errorf("%q: %v", src, errs)
	}
	stmt := root.Children[len(root.Children)-1]
	if len(stmt.Children) == 0 {
		return stmt.Kind.String() + " " + stmt.SourceText([]byte(src))
	}
	return grouping(stmt.Children[0], []byte(src))
}

// TestLibraryOperatorParses: RFC 0001 "Precedence is a relation between
// operators". A library's own infix operator joins the parser's order
// where its relations put it, so with the library in scope `⊕ :tighter(+)
// :looser(*)` parses between `+` and `*`, grouping leftward as its
// :assoc says; and one spelled with XS::Parse::Infix's class,
// `plus :infix(ADD)`, groups as `+` does.
func TestLibraryOperatorParses(t *testing.T) {
	useLibraryFixture(t)
	src := "package Between;\nsub ⊕ :infix :tighter(+) :looser(*) :assoc(left) (Num $x, Num $y) Num;\n"
	t.Cleanup(OverlayDeclarations(fstest.MapFS{"declarations/Between.tpm": {Data: []byte(src)}}))
	for src, want := range map[string]string{
		"use Between;\n1 + 2 ⊕ 3 * 4;":          "(1 + (2 ⊕ (3 * 4)))",
		"use Between;\n1 * 2 ⊕ 3 + 4;":          "(((1 * 2) ⊕ 3) + 4)",
		"use Between;\n1 ⊕ 2 ⊕ 3;":              "((1 ⊕ 2) ⊕ 3)",
		"use utf8; use Between;\n$a ⊕ $b ** 2;": "($a ⊕ ($b ** 2))",
		"use My::Lib;\n1 * 2 plus 3 + 4;":       "(((1 * 2) plus 3) + 4)",
		"use My::Lib;\n1 plus 2 * 3;":           "(1 plus (2 * 3))",
	} {
		if got := lastStatementGrouping(t, src); got != want {
			t.Errorf("%q: got %s, want %s", src, got, want)
		}
	}
}

// hasBinary reports whether op is a binary operator anywhere under n.
func hasBinary(n *Node, op string) bool {
	if n.Kind == Binary && n.Text == op {
		return true
	}
	return slices.ContainsFunc(n.Children, func(c *Node) bool { return hasBinary(c, op) })
}

// TestLibraryOperatorErrors: a library's operator is an operator only
// where the library is in scope, from its import on, and `use M ()`
// imports none. A library whose relations form a cycle with CORE.tpm's,
// or whose bare `:infix` places its operator nowhere, is in error naming
// the operators, and its operator is none; so is a library whose
// operators derive no order with those of a library already in scope.
func TestLibraryOperatorErrors(t *testing.T) {
	library := func(line string) {
		t.Cleanup(OverlayDeclarations(fstest.MapFS{"declarations/Lib.tpm": {Data: []byte("package Lib;\n" + line + "\n")}}))
	}
	library("sub ⊕ :infix :tighter(+) :looser(*) :assoc(left) (Num $x, Num $y) Num;")
	for _, src := range []string{"1 ⊕ 2;", "use Lib ();\n1 ⊕ 2;", "1 ⊕ 2;\nuse Lib;"} {
		if root := ParseWithLoader([]byte(src), noModules); hasBinary(root, "⊕") {
			t.Errorf("%q: ⊕ parsed as an operator", src)
		}
	}
	if root := ParseWithLoader([]byte("use Lib;\n1 ⊕ 2;"), noModules); !hasBinary(root, "⊕") {
		t.Errorf("use Lib: ⊕ is no operator")
	}

	library("sub ⊕ :infix :tighter(*) :looser(+) (Num $x, Num $y) Num;")
	root := ParseWithLoader([]byte("use Lib;\n1 ⊕ 2;"), noModules)
	errs := DeclarationErrors(root)
	if len(errs) != 1 || !strings.HasPrefix(errs[0].Error(), "Lib: precedence relations form a cycle among ") {
		t.Fatalf("cycle: got %v", errs)
	}
	named := strings.Split(strings.TrimPrefix(errs[0].Error(), "Lib: precedence relations form a cycle among "), ", ")
	for _, op := range []string{"⊕", "+", "*"} {
		if !slices.Contains(named, op) {
			t.Errorf("cycle: %q does not name %s", errs[0], op)
		}
	}
	if slices.Contains(named, "or") || slices.Contains(named, "**") {
		t.Errorf("cycle: %q names operators outside it", errs[0])
	}
	if hasBinary(root, "⊕") {
		t.Errorf("cycle: ⊕ parsed as an operator")
	}

	library("sub ⊕ :infix (Num $x, Num $y) Num;")
	root = ParseWithLoader([]byte("use Lib;\n1 ⊕ 2;"), noModules)
	want := "Lib: sub ⊕: :infix places it at no level; state :tighter, :looser or :equiv"
	if errs := DeclarationErrors(root); len(errs) != 1 || errs[0].Error() != want {
		t.Errorf("bare :infix: got %v, want %q", errs, want)
	}
	if hasBinary(root, "⊕") {
		t.Errorf("bare :infix: ⊕ parsed as an operator")
	}

	// Two libraries each in order alone, and not together: the second
	// one's import is the error, and brings no operator.
	line := " :infix :tighter(+) :looser(*) (Num $x, Num $y) Num;\n"
	t.Cleanup(OverlayDeclarations(fstest.MapFS{
		"declarations/A.tpm": {Data: []byte("package A;\nsub ⊕" + line)},
		"declarations/B.tpm": {Data: []byte("package B;\nsub ⊗" + line)},
	}))
	root = ParseWithLoader([]byte("use A;\nuse B;\n1 ⊕ 2;\n1 ⊗ 3;"), noModules)
	want = "B: precedence relations leave ⊕, ⊗ unordered"
	if errs := DeclarationErrors(root); len(errs) != 1 || errs[0].Error() != want {
		t.Errorf("A and B: got %v, want %q", errs, want)
	}
	if !hasBinary(root, "⊕") || hasBinary(root, "⊗") {
		t.Errorf("A and B: want ⊕ an operator and ⊗ none")
	}
}

// TestTpmUnaryTakesOneOperand: `:unary` marks a named unary (RFC 0001,
// "Builtins with no prototype"), which takes at most one operand, so a
// signature stating two is an error and records nothing; an invocant is
// an operand too. One operand, or a list form as chomp's, is a unary's.
func TestTpmUnaryTakesOneOperand(t *testing.T) {
	tpmRefuses(t, map[string]string{
		"sub f :unary (Scalar $x, Scalar $y) Int;\n":   "sub f: :unary takes at most one operand, the signature has 2",
		"sub f :unary (FileHandle $fh: Str $x) Int;\n": "sub f: :unary takes at most one operand, the signature has 2",
	})
	for _, src := range []string{
		"sub f :unary (Scalar $x = $_) Int;\n",
		"sub f :unary (List[Str] \\(@args = ($_))) Int;\n",
	} {
		typedSignature(t, src)
	}
}

// TestTpmAmbiguousOperatorCandidatesIsError: RFC 0001 "Multi
// declarations" holds for an operator's candidates as for a sub's (RFC
// 0001, "Operators that fork" makes them multis): candidates with no
// single most specific one are ambiguous, the declaration is an error
// naming the operator, and none of its candidates is recorded.
func TestTpmAmbiguousOperatorCandidatesIsError(t *testing.T) {
	src := "multi sub plus :infix(ADD) (Int $a, Num $b) Num;\nmulti sub plus :infix(ADD) (Num $a, Int $b) Num;\n"
	facts := readDeclaration([]byte(src), nil)
	want := "sub plus: candidates (Int $a, Num $b) and (Num $a, Int $b) are ambiguous for (Int, Int)"
	if len(facts.errs) != 1 || facts.errs[0].Error() != want {
		t.Errorf("got errors %v, want %q", facts.errs, want)
	}
	if len(facts.operators) > 0 {
		t.Errorf("recorded %+v", facts.operators)
	}
	// A prefix and an infix operator of one symbol are two operators.
	both := readDeclaration([]byte("sub - :prefix (Num $x) Num;\nsub - :infix(ADD) (Num $x, Num $y) Num;\n"), nil)
	if len(both.errs) > 0 || len(both.operators) != 2 {
		t.Errorf("prefix and infix -: errors %v, operators %+v", both.errs, both.operators)
	}
}

// TestLibraryTpmAliasedAndContainerParams: RFC 0001 "The scalar
// container" and "A typed signature and a prototype say the same thing",
// in a library's .tpm. Its aliased parameters derive `\$`, `\@` and `\&`
// and its `\(@args)` list form is an aliased list; its `= die` parameter
// is required and derives no `;` before it; and its `List[Str] @parts`
// keeps its container type.
func TestLibraryTpmAliasedAndContainerParams(t *testing.T) {
	useLibraryFixture(t)
	facts := resolveLibrary(t, "My::Lib")
	for name, want := range map[string]string{
		"alias_all": `(\$\@\&@)`,
		"need":      "($)",
		"join_all":  "($@)",
	} {
		if got := facts.protos[name]; got != want {
			t.Errorf("%s: prototype %q, want %q", name, got, want)
		}
	}
	alias := []types.Signature{{Params: []types.Param{
		{Name: "x", Sigil: '$', Type: types.Scalar, Alias: true, Required: true},
		{Name: "a", Sigil: '@', Type: types.Array, Alias: true, Required: true},
		{Name: "c", Sigil: '&', Type: types.Code, Alias: true, Required: true},
		{Name: "args", Sigil: '@', Type: types.List, Element: types.Str, AliasEach: true},
	}, Returns: types.Int}}
	if got := facts.signatures["alias_all"]; !reflect.DeepEqual(got, alias) {
		t.Errorf("alias_all:\n got %+v\nwant %+v", got, alias)
	}
	need := []types.Signature{{Params: []types.Param{{Name: "name", Sigil: '$', Type: types.Str, Required: true}}, Returns: types.Str}}
	if got := facts.signatures["need"]; !reflect.DeepEqual(got, need) {
		t.Errorf("need:\n got %+v\nwant %+v", got, need)
	}
	join := []types.Signature{{Params: []types.Param{
		{Name: "sep", Sigil: '$', Type: types.Str, Required: true},
		{Name: "parts", Sigil: '@', Type: types.List, Element: types.Str},
	}, Returns: types.Str}}
	if got := facts.signatures["join_all"]; !reflect.DeepEqual(got, join) {
		t.Errorf("join_all:\n got %+v\nwant %+v", got, join)
	}
}

// noModules is a loader that finds no module source: the fixture is read
// from its declaration alone.
func noModules(string) ([]byte, bool) { return nil, false }

// TestLibraryTpmImportsCarryTypes: a file that `use`s a library sees each
// sub its @EXPORT names with the prototype and the typed signatures its
// .tpm states or derives, and a call site parses by that prototype:
// `need`'s derived `$` makes `need $a, $b` need($a), $b. A unary prototype
// makes the call a named unary, which canon writes bare as the source did:
// perl 5.44.0 Deparse,-p reads `sub one($){1} one $x, 2` as
// (one($x), '???').
func TestLibraryTpmImportsCarryTypes(t *testing.T) {
	useLibraryFixture(t)
	facts := resolveLibrary(t, "My::Lib")
	src := []byte("use My::Lib; my ($a, $b); my @r = (need $a, $b);\n")
	root := ParseWithLoader(src, noModules)
	imports := Imports(root)
	for name, proto := range map[string]string{
		"join_all": "($@)", "alias_all": `(\$\@\&@)`, "need": "($)", "pick": "($)",
		"when_": "()", "emit": "", "size": "",
	} {
		imp, ok := imports[name]
		if !ok || !imp.PrototypeKnown || imp.Prototype != proto {
			t.Errorf("%s: got %+v, want prototype %q", name, imp, proto)
			continue
		}
		if want := facts.signatures[name]; len(want) == 0 || !reflect.DeepEqual(imp.Signatures, want) {
			t.Errorf("%s: signatures %+v, want %+v", name, imp.Signatures, want)
		}
	}
	if got, want := Canon(root, src), "use My::Lib; my ($a, $b);my @r = (need $a, $b);"; got != want {
		t.Errorf("canon: got %q, want %q", got, want)
	}
}

// TestLibraryTpmEmptyImportBringsNothing: RFC 0001 "Declared syntax":
// `use M ()` calls no import and brings none, so `use My::Lib ()` imports
// no sub and no keyword. With a bare `use`, `await $f + 1, 2` is the
// declared term expression, await($f + 1), 2.
func TestLibraryTpmEmptyImportBringsNothing(t *testing.T) {
	useLibraryFixture(t)
	body := " my ($f, $r); $r = (await $f + 1, 2);\n"
	src := []byte("use My::Lib ();" + body)
	root := ParseWithLoader(src, noModules)
	for _, name := range []string{"join_all", "need", "pick", "emit", "size", "hidden"} {
		if imp, ok := Imports(root)[name]; ok {
			t.Errorf("%s imported: %+v", name, imp)
		}
	}
	bare := []byte("use My::Lib;" + body)
	withSyntax, without := Canon(ParseWithLoader(bare, noModules), bare), Canon(root, src)
	if want := "use My::Lib; my ($f, $r);$r = (await($f + 1), 2);"; withSyntax != want {
		t.Errorf("bare use: got %q, want %q", withSyntax, want)
	}
	if without == "use My::Lib (); my ($f, $r);$r = (await($f + 1), 2);" {
		t.Errorf("use My::Lib (): await parsed as the declared keyword: %q", without)
	}
}

// TestLibraryTpmUnexportedSubNotImported: a sub the fixture declares but
// its @EXPORT does not name is not visible after a bare `use`, as an
// @EXPORT_OK name is not; it is known by its qualified name.
func TestLibraryTpmUnexportedSubNotImported(t *testing.T) {
	useLibraryFixture(t)
	root := ParseWithLoader([]byte("use My::Lib;\n"), noModules)
	if imp, ok := Imports(root)["hidden"]; ok {
		t.Errorf("hidden imported: %+v", imp)
	}
	if _, ok := Imports(root)["need"]; !ok {
		t.Errorf("need not imported")
	}
}

// TestLibraryTpmDeclarationErrors: a library .tpm obeys CORE.tpm's rules,
// and each fault is an error naming the module: an unknown type name, a
// bare-typed slurpy, a parameter after a List, a container type with a
// flattening sigil, and ambiguous multi candidates. The fixture's own
// declarations are not in error.
func TestLibraryTpmDeclarationErrors(t *testing.T) {
	useLibraryFixture(t)
	if errs := DeclarationErrors(ParseWithLoader([]byte("use My::Lib;\n"), noModules)); len(errs) > 0 {
		t.Errorf("My::Lib: %v", errs)
	}
	for line, want := range map[string]string{
		"sub f (Strng $x);":        `sub f: unknown type name "Strng"`,
		"sub f (Str @a);":          "sub f: slurpy @a has a bare element type Str; write a container type, List[Str] @a",
		"sub f (List @a, Str $x);": `sub f: List parameter @a is not last; a single array followed by more parameters is Array \@a`,
		"sub f (Array @a);":        `sub f: container type Array with flattening sigil @a; a parameter that takes the caller's container is Array \@a`,
		"multi sub f (Int $a, Num $b);\nmulti sub f (Num $a, Int $b);": "sub f: candidates (Int $a, Num $b) and (Num $a, Int $b) are ambiguous for (Int, Int)",
	} {
		t.Cleanup(OverlayDeclarations(fstest.MapFS{"declarations/My/Bad.tpm": {Data: []byte("package My::Bad;\n" + line + "\n")}}))
		errs := DeclarationErrors(ParseWithLoader([]byte("use My::Bad;\n"), noModules))
		if want = "My::Bad: " + want; len(errs) != 1 || errs[0].Error() != want {
			t.Errorf("%q: got %v, want %q", line, errs, want)
		}
	}
}

// TestLibraryTpmDefaultsCallBuiltinsParenless: a library `.tpm`'s defaults
// read builtins in the shapes CORE.tpm derives, as perl reads them: `lc $x,
// ...` is `lc($x), ...` and `exists $ENV{HOME} ? ...` puts the `?` outside
// exists. Only CORE.tpm's own read goes without the shapes it builds.
func TestLibraryTpmDefaultsCallBuiltinsParenless(t *testing.T) {
	for src, want := range map[string][]string{
		"sub f (Str $s = lc $x, Int $n = 1) Str;\n":                             {"lc $x", "1"},
		"sub f (Int $l = length $x, Int $n = 1) Int;\n":                         {"length $x", "1"},
		"sub f (Str $d = exists $ENV{HOME} ? $ENV{HOME} : $ENV{LOGDIR}) Str;\n": {"exists $ENV{HOME} ? $ENV{HOME} : $ENV{LOGDIR}"},
	} {
		facts := readLibraryDeclaration([]byte(src), nil)
		if len(facts.errs) > 0 {
			t.Errorf("%s: %v", src, facts.errs)
			continue
		}
		sigs := facts.signatures["f"]
		if len(sigs) != 1 || len(sigs[0].Params) != len(want) {
			t.Errorf("%s: signatures %+v", src, sigs)
			continue
		}
		for i, def := range want {
			if got := sigs[0].Params[i].Default; got != def {
				t.Errorf("%s: parameter %d defaults to %q, want %q", src, i, got, def)
			}
		}
	}
}

// TestLibraryTpmAliasedDefaultCallsBuiltin: a builtin's name is the builtin
// inside a library `.tpm` too, even where the file declares a sub of that
// name, so a `\$` default calling it is not refused as a declared sub's
// result. Outside a `.tpm` the same holds: "A builtin of the same name is
// the builtin, not the sub" (refuseRefScalarSlot).
func TestLibraryTpmAliasedDefaultCallsBuiltin(t *testing.T) {
	src := "sub lc (Str $s) Str;\nsub f (Scalar \\$x = lc($y)) Int;\n"
	if facts := readLibraryDeclaration([]byte(src), nil); len(facts.errs) > 0 {
		t.Errorf("%s: %v", src, facts.errs)
	}
}

// TestLibraryNonassocInChainingLevelRefused: only CORE.tpm states `nonassoc`
// in a level that chains (perigrin, "CORE.tpm only (Recommended)"). A
// library's operator stating it in `<`'s chained level or `==`'s chain_na
// level is refused with a reason naming it, and is not recorded; RD keys
// non-chaining by spelling (cmpClasses), so it would read it as left. Stated
// elsewhere, or not stated, the library's operator is read.
func TestLibraryNonassocInChainingLevelRefused(t *testing.T) {
	for anchor, assoc := range map[string]string{"<": "chained", "==": "chain_na"} {
		src := "package Lib;\nsub ⊕ :infix :equiv(" + anchor + ") :assoc(nonassoc) (Num $x, Num $y) Boolean;\n"
		facts := readLibraryDeclaration([]byte(src), nil)
		want := "sub ⊕: :assoc(nonassoc) in a " + assoc + " level; only CORE.tpm states nonassoc in a level that chains"
		if len(facts.errs) != 1 || facts.errs[0].Error() != want {
			t.Errorf(":equiv(%s): errors %v, want %q", anchor, facts.errs, want)
		}
		if len(facts.operators) != 0 {
			t.Errorf(":equiv(%s): operators %+v recorded", anchor, facts.operators)
		}
	}
	for _, line := range []string{
		"sub ⊕ :infix :equiv(<) (Num $x, Num $y) Boolean;",
		"sub ⊕ :infix :equiv(..) :assoc(nonassoc) (Num $x, Num $y) List;",
	} {
		if facts := readLibraryDeclaration([]byte("package Lib;\n"+line+"\n"), nil); len(facts.errs) > 0 || len(facts.operators) != 1 {
			t.Errorf("%s: errors %v, operators %+v; want it read", line, facts.errs, facts.operators)
		}
	}
}

// TestLibraryCoreClassNameRefused: BITAND, BITOR, SHIFT, RANGE and COMMA are
// CORE.tpm's names for perly's classes (perigrin, "CORE.tpm only
// (Recommended)"). A library naming one in `:infix(CLASS)` is refused with a
// reason naming the class, and the operator is not recorded; CORE.tpm, which
// names all five, still reads clean.
func TestLibraryCoreClassNameRefused(t *testing.T) {
	for _, class := range []string{"BITAND", "BITOR", "SHIFT", "RANGE", "COMMA"} {
		src := "package Lib;\nsub ⊕ :infix(" + class + ") (Num $x, Num $y) Num;\n"
		facts := readLibraryDeclaration([]byte(src), nil)
		want := "sub ⊕: :infix(" + class + ") names CORE.tpm's class; a library names only XS::Parse::Infix's"
		if len(facts.errs) != 1 || facts.errs[0].Error() != want {
			t.Errorf("%s: errors %v, want %q", class, facts.errs, want)
		}
		if len(facts.operators) != 0 {
			t.Errorf("%s: operators %+v recorded", class, facts.operators)
		}
	}
	if facts := readLibraryDeclaration([]byte("package Lib;\nsub ⊕ :infix(ADD) (Num $x, Num $y) Num;\n"), nil); len(facts.errs) > 0 || len(facts.operators) != 1 {
		t.Errorf(":infix(ADD): errors %v, operators %+v; want it read", facts.errs, facts.operators)
	}
	src, err := os.ReadFile("../declarations/CORE.tpm")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := coreDeclarations(src); err != nil {
		t.Errorf("CORE.tpm: %v", err)
	}
}

func typedSignature(t *testing.T, src string) types.Signature {
	t.Helper()
	facts := readDeclaration([]byte(src), nil)
	if len(facts.errs) > 0 || len(facts.signatures["f"]) != 1 {
		t.Fatalf("%q: errors %v, signatures %+v", src, facts.errs, facts.signatures)
	}
	return facts.signatures["f"][0]
}

func tpmRefuses(t *testing.T, cases map[string]string) {
	t.Helper()
	for src, want := range cases {
		facts := readDeclaration([]byte(src), nil)
		if len(facts.errs) != 1 || facts.errs[0].Error() != want {
			t.Errorf("%q: got errors %v, want %q", src, facts.errs, want)
		}
		if sig, ok := facts.signatures["f"]; ok {
			t.Errorf("%q: recorded %+v", src, sig)
		}
		if root, _ := parseSource([]byte(src), nil, true); root.SourceText([]byte(src)) != src {
			t.Errorf("%q: round trip lost bytes", src)
		}
	}
}
