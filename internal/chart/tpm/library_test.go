// ABOUTME: Tests that a library's .tpm is read in CORE.tpm's language, RFC 0001 "One language for every .tpm".
// ABOUTME: The fixture is chart/load's testdata/declarations/My/Lib.tpm; what a `use` of it imports is tested there.

package tpm

import (
	"os"
	"reflect"
	"slices"
	"testing"

	"tamarou.com/pvm/internal/declarations"
	"tamarou.com/pvm/internal/types"
)

// libraryTPM is a library's .tpm that states every construct CORE.tpm states.
const libraryTPM = "../load/testdata/declarations/My/Lib.tpm"

// libraryFixture is libraryTPM's facts.
func libraryFixture(t *testing.T) declared {
	t.Helper()
	src, err := os.ReadFile(libraryTPM)
	if err != nil {
		t.Fatal(err)
	}
	return readDeclaration(src)
}

// TestLibraryTpmSpeaksCoreLanguage: RFC 0001 "One language for every
// `.tpm`". The fixture states every construct CORE.tpm states, and reading
// it yields each one, as reading it the way CORE.tpm is read does.
func TestLibraryTpmSpeaksCoreLanguage(t *testing.T) {
	facts := libraryFixture(t)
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
	if len(facts.operators) != 1 || facts.operators[0].Name != "plus" {
		t.Errorf("operators: %+v", facts.operators)
	}
	if _, ok := facts.syntax["await"]; !ok {
		t.Errorf("await: no declared syntax")
	}
	if want := []string{"join_all", "alias_all", "need", "pick", "when_", "emit", "size", "fields"}; !slices.Equal(facts.defaults, want) {
		t.Errorf("@EXPORT: got %v, want %v", facts.defaults, want)
	}

	// The same file read as CORE.tpm is read says the same.
	src, err := os.ReadFile(libraryTPM)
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
	facts := libraryFixture(t)
	num := func(n string) types.Param { return types.Param{Name: n, Sigil: '$', Type: types.Num, Required: true} }
	want := []Operator{{Name: "plus", Fixity: "infix", Class: "ADD",
		Sig: types.Signature{Params: []types.Param{num("x"), num("y")}, Returns: types.Num}}}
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
	facts := libraryFixture(t)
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
		facts := readDeclaration([]byte("package Coined;\nsub op :infix(" + class + ") (Int $x, Int $y) Int;\n"))
		want := "sub op: unknown operator class \"" + class + "\""
		if len(facts.errs) != 1 || facts.errs[0].Error() != want {
			t.Errorf("%s: got %v, want %q", class, facts.errs, want)
		}
		if len(facts.operators) > 0 {
			t.Errorf("%s: recorded %+v", class, facts.operators)
		}
	}
}

// TestLibraryOperatorMayUseAnyLevel: RFC 0001 "Fixity and precedence".
// XS::Parse::Infix is an influence, not a limitation: a library's infix
// operator may join any operator's level by `:equiv`, including the levels
// XS::Parse::Infix classes no operator at, and binds as that operator does.
func TestLibraryOperatorMayUseAnyLevel(t *testing.T) {
	src, _ := declarations.DeclarationFile("CORE")
	core := readFacts(t, string(src)).Packages["CORE"]
	for _, level := range []string{"&", "|", "^", "<<", ">>", "..", "...", "+"} {
		facts := readDeclaration([]byte("package Anywhere;\nsub ⊕ :infix :equiv(" + level + ") (Int $x, Int $y) Int;\n"))
		if len(facts.errs) > 0 || len(facts.operators) != 1 || facts.operators[0].Name != "⊕" {
			t.Errorf("%s: errors %v, operators %+v", level, facts.errs, facts.operators)
			continue
		}
		levels, err := LibraryLevels(slices.Concat(core.Operators, core.Relations, ShapeLevels(core)), facts.operators)
		if err != nil {
			t.Errorf("%s: %v", level, err)
			continue
		}
		if got := levelOf(t, levels, "⊕"); !slices.Contains(got.Ops, level) {
			t.Errorf("%s: ⊕ is in the level of %v", level, got.Ops)
		}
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
	facts := readDeclaration([]byte(src))
	want := "sub plus: candidates (Int $a, Num $b) and (Num $a, Int $b) are ambiguous for (Int, Int)"
	if len(facts.errs) != 1 || facts.errs[0].Error() != want {
		t.Errorf("got errors %v, want %q", facts.errs, want)
	}
	if len(facts.operators) > 0 {
		t.Errorf("recorded %+v", facts.operators)
	}
	// A prefix and an infix operator of one symbol are two operators.
	both := readDeclaration([]byte("sub - :prefix (Num $x) Num;\nsub - :infix(ADD) (Num $x, Num $y) Num;\n"))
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
	facts := libraryFixture(t)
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

// TestLibraryTpmDeclarationErrors: a library .tpm obeys CORE.tpm's rules,
// and each fault is an error naming the module: an unknown type name, a
// bare-typed slurpy, a parameter after a List, a container type with a
// flattening sigil, and ambiguous multi candidates. The fixture's own
// declarations are not in error.
func TestLibraryTpmDeclarationErrors(t *testing.T) {
	if errs := libraryFixture(t).errs; len(errs) > 0 {
		t.Errorf("My::Lib: %v", errs)
	}
	for line, want := range map[string]string{
		"sub f (Strng $x) Any;":        `sub f: unknown type name "Strng"`,
		"sub f (Str @a) Any;":          "sub f: slurpy @a has a bare element type Str; write a container type, List[Str] @a",
		"sub f (List @a, Str $x) Any;": `sub f: List parameter @a is not last; a single array followed by more parameters is Array \@a`,
		"sub f (Array @a) Any;":        `sub f: container type Array with flattening sigil @a; a parameter that takes the caller's container is Array \@a`,
		"multi sub f (Int $a, Num $b) Any;\nmulti sub f (Num $a, Int $b) Any;": "sub f: candidates (Int $a, Num $b) and (Num $a, Int $b) are ambiguous for (Int, Int)",
	} {
		errs := readDeclaration([]byte("package My::Bad;\n" + line + "\n")).errs
		if len(errs) != 1 || errs[0].Error() != want {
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
		facts := readDeclaration([]byte(src))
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
// name, and a `\$` slot refuses its result as it does a declared sub's.
// Measured on 5.42.0: `sub sref (\$) {} my $y; sref(lc($y));` dies "Type of
// arg 1 to main::sref must be scalar (not lc)".
func TestLibraryTpmAliasedDefaultCallsBuiltin(t *testing.T) {
	src := "sub lc (Str $s) Str;\nsub f (Scalar \\$x = lc($y)) Int;\n"
	want := `sub f: aliased \$x defaults to lc($y), which a \$ slot refuses; it takes a scalar lvalue`
	if facts := readDeclaration([]byte(src)); len(facts.errs) != 1 || facts.errs[0].Error() != want {
		t.Errorf("%s: %v, want %q", src, facts.errs, want)
	}
}

// TestTpmAliasedScalarConstantDefaultRefused: `Scalar \$x = 1` derives
// `;\$` with a default perl would refuse in that slot -- `sref(1)` is "must
// be scalar (not constant item)" -- so the declaration is in error. A
// scalar lvalue default, `Scalar \$x = $_`, is not.
func TestTpmAliasedScalarConstantDefaultRefused(t *testing.T) {
	tpmRefuses(t, map[string]string{
		"sub f (Scalar \\$x = 1) Any;\n":     `sub f: aliased \$x defaults to 1, which a \$ slot refuses; it takes a scalar lvalue`,
		"sub f (Scalar \\$x = 'a') Any;\n":   `sub f: aliased \$x defaults to 'a', which a \$ slot refuses; it takes a scalar lvalue`,
		"sub f (Scalar \\$x = @ARGV) Any;\n": `sub f: aliased \$x defaults to @ARGV, which a \$ slot refuses; it takes a scalar lvalue`,
	})
	if facts := readDeclaration([]byte("sub f (Scalar \\$x = $_) Any;\n")); len(facts.errs) > 0 {
		t.Errorf("an lvalue default: %v", facts.errs)
	}
}
