// ABOUTME: Tests a .tpm's typed `our`: its type recorded, its :export or :export_ok marking it.
// ABOUTME: A mark or type the language does not have is an error; what a `use` imports is chart/load's to test.

package tpm

import (
	"strings"
	"testing"
)

// wantDeclarationError wants src, read as a declaration file, to be in
// error with a message holding want, and to record and export no variable.
func wantDeclarationError(t *testing.T, src, want string) {
	t.Helper()
	facts := readDeclaration([]byte(src))
	if len(facts.errs) == 0 || !strings.Contains(facts.errs[0].Error(), want) {
		t.Errorf("%q: errors %v, want one holding %q", src, facts.errs, want)
	}
	if len(facts.variables) > 0 {
		t.Errorf("%q records %v; a declaration in error records nothing", src, facts.variables)
	}
	if len(facts.exports) > 0 {
		t.Errorf("%q exports %v; a declaration in error exports nothing", src, facts.exports)
	}
}

// TestTypedOurUnknownAttributeRejected: a typed `our` takes `:export` or
// `:export_ok`, and a misspelling is an error rather than an unexported
// variable.
func TestTypedOurUnknownAttributeRejected(t *testing.T) {
	wantDeclarationError(t, "our Str $x :exported;\n", ":exported")
}

// TestLexicalExportMarkRejected: only `our` declares a package variable
// Exporter can install -- a `my` or `state` lexical, or a `local`'ed
// global, is never in the symbol table Exporter installs from -- so
// `:export` on any of them is refused, whatever perl
// itself does with the attribute. Measured on 5.42.0, perl's own verdict
// differs by declarator: `my $x :export;` and `state $x :export;` (the
// latter needs `use feature 'state'`) both pass `perl -c` ("syntax OK")
// and die only when run ("Invalid SCALAR attribute: export"); `local $x
// :export;` is a compile-time syntax error, since `local` takes no
// attributes at all; only `our $x :export;` is perl's own compile-time
// refusal ("Invalid SCALAR attribute: export" from `BEGIN`).
func TestLexicalExportMarkRejected(t *testing.T) {
	wantDeclarationError(t, "my $x :export;\n", ":export")
	wantDeclarationError(t, "local $x :export;\n", "no rule of the .tpm grammar takes `:` here")
	wantDeclarationError(t, "state $x :export;\n", "")
}

// TestOurMarkTrailingCommaRejected: a comma after a marked `our`'s
// attributes makes the declaration one operand of a bigger list --
// `our Int $x :export, $y;` is `(our Int $x :export), $y` -- which the
// language does not have: a declaration ends its statement.
func TestOurMarkTrailingCommaRejected(t *testing.T) {
	wantDeclarationError(t, "our Int $x :export, $y;\n", "no rule of the .tpm grammar takes `,` here")
}

// TestOurMarkInLongCommaChainRejected: three comma-joined declarations are
// one statement, and none of a .tpm's, wherever the mark stands in it.
func TestOurMarkInLongCommaChainRejected(t *testing.T) {
	wantDeclarationError(t, "our $a :export = 1, our $b = 2, our $c = 3;\n", "is no declaration; a .tpm holds sub, multi sub, package and our")
}

// TestTypedOurUnknownTypeRejected: a type name the lattice does not hold
// is an error, as it is in a signature.
func TestTypedOurUnknownTypeRejected(t *testing.T) {
	wantDeclarationError(t, "our Nope $x :export;\n", `unknown type name "Nope"`)
	wantDeclarationError(t, "our Hash[Nope] %h :export;\n", `unknown type name "Nope"`)
}

// TestTypedOurAggregateWithBareTypeRejected: a hash or array is typed by
// its container, as a slurpy is (RFC 0001, "A slurpy takes no bare element
// type"): `Str %h` leaves the container unsaid.
func TestTypedOurAggregateWithBareTypeRejected(t *testing.T) {
	wantDeclarationError(t, "our Str %h :export;\n", "Hash[Str] %h")
	wantDeclarationError(t, "our Str @a :export;\n", "Array[Str] @a")
}

// TestTypedOurListRejected: a typed or exported `our` declares one
// variable, so a list of them is an error rather than a statement read as
// nothing. Measured on 5.42.0, perl dies on `our Str ($a, $b);` with "No
// such class Str".
func TestTypedOurListRejected(t *testing.T) {
	for _, list := range []string{"our Str ($ta, $tb) :export;\n", "our Str ($ta, $tb);\n"} {
		wantDeclarationError(t, list, "no rule of the .tpm grammar takes `(` here")
	}
	for _, list := range []string{"our ($pa, $pb) :export;\n", "our ($pa, $pb) :export_ok(t);\n"} {
		wantDeclarationError(t, list, "is no declaration; a .tpm holds sub, multi sub, package and our")
	}
}

// TestListFormTypedOurRefused: `our TYPE (VAR) :export;` is a list form too, though it holds one variable, and the
// grammar has none.
func TestListFormTypedOurRefused(t *testing.T) {
	wantDeclarationError(t, "package M;\nour Hash[Str] (%a) :export;\n", "no rule of the .tpm grammar takes `(` here")
}
