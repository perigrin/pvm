// ABOUTME: Tests which export marks a .tpm may state: unknown, contradicting, nested and listed ones are errors.
// ABOUTME: What a `use` imports by the marks is chart/load's to test.

package tpm

import (
	"slices"
	"strings"
	"testing"
)

// TestAlwaysMarkRefused: `:always` is backed out of the declaration
// language (perigrin's ruling, 2026-10-21: the export syntax it served
// is to be redesigned, issue 01a15f6b) -- a .tpm carrying it is an
// unknown-attribute error, the same as any other misspelled mark.
func TestAlwaysMarkRefused(t *testing.T) {
	want := "sub f: unknown attribute :always"
	var got []string
	for _, err := range readDeclaration([]byte("package My::Always;\nsub f :always;\n")).errs {
		got = append(got, err.Error())
	}
	if !slices.Equal(got, []string{want}) {
		t.Errorf("errors %q, want %q", got, want)
	}
}

// TestDeclarationReadsNamedParameters: a .tpm's signature reads perl
// 5.44's named parameters, `:$name` (perlsub "named parameters"),
// optional with `=`, after the positional parameters and before a
// slurpy. No shipped .tpm declares one yet (RFC 0001, "the signature
// names the keys"; issue 01a15f6b).
func TestDeclarationReadsNamedParameters(t *testing.T) {
	src := []byte("package My::Named;\nsub f (Str $pos, ArrayRef :$x = [], List @rest) Void;\n")
	facts := readDeclaration(src)
	if len(facts.errs) > 0 || len(facts.signatures["f"]) != 1 {
		t.Fatalf("errors %v, signatures %v", facts.errs, facts.signatures)
	}
	params := facts.signatures["f"][0].Params
	if len(params) != 3 {
		t.Fatalf("params %v, want 3", params)
	}
	if params[0].Named {
		t.Errorf("positional %s read as named", params[0].Variable())
	}
	if !params[1].Named || params[1].Name != "x" {
		t.Errorf("param %v, want named x", params[1])
	}
	if params[2].Named {
		t.Errorf("slurpy %s read as named", params[2].Variable())
	}
}

// TestDeclarationExportListRefused: ruling 2 (2026-10-16): a .tpm marks its exports with :export and :export_ok, and
// states no @EXPORT, @EXPORT_OK or %EXPORT_TAGS: an untyped our, an assignment, a call, a `use vars` or a block is no
// declaration, so the file is refused whole and exports nothing. A typed our of a list's name is refused by that name
// (TestErrorCorpus's export-lists.tpm). A parameter named like one is local and exports nothing.
func TestDeclarationExportListRefused(t *testing.T) {
	for src, refused := range map[string]bool{
		"our @EXPORT = qw(g);\n":                  true,
		"our @EXPORT_OK = qw(g);\n":               true,
		"our %EXPORT_TAGS = (all => [qw(f)]);\n":  true,
		"our (@EXPORT) = qw(f);\n":                true,
		"our (@EXPORT, @EXPORT_OK) = (qw(f));\n":  true,
		"push @EXPORT, 'f';\n":                    true,
		"@My::Odd::EXPORT = qw(f);\n":             true,
		"BEGIN { our @EXPORT = qw(f) }\n":         true,
		"$EXPORT_TAGS{all} = [qw(f)];\n":          true,
		"$EXPORT[0] = 'f';\n":                     true,
		"$EXPORT{f} = 1;\n":                       true,
		"*EXPORT = ['f'];\n":                      true,
		"*EXPORT_OK = ['f'];\n":                   true,
		"*Other = ['f'];\n":                       true,
		"use vars qw(@EXPORT_OK);\n":              true,
		"use vars '@EXPORT';\n":                   true,
		"use vars \"@EXPORT_OK\";\n":              true,
		"use vars q(@EXPORT);\n":                  true,
		"use vars qq(@EXPORT_OK);\n":              true,
		"use vars '$CRLF';\n":                     true,
		"our $EXPORT :export;\n":                  true,
		"our %EXPORT :export;\n":                  true,
		"our $x :exported;\n":                     true,
		"sub g (Array \\@EXPORT) Int;\n":          false,
		"sub g (@EXPORT) Int;\n":                  false,
		"sub g (Hash \\%EXPORT_TAGS) Int;\n":      false,
		"multi sub g (Array \\@EXPORT_OK) Int;\n": false,
	} {
		facts := readDeclaration([]byte("package My::Odd;\nsub f :export () Int;\n" + src))
		switch {
		case !refused && len(facts.errs) > 0:
			t.Errorf("%q: errors %v, want none", src, facts.errs)
		case refused && (len(facts.errs) != 1 || !strings.Contains(facts.errs[0].Error(), "line 3 ") || !strings.Contains(facts.errs[0].Error(), "is no declaration; a .tpm holds sub, multi sub, package and our")):
			t.Errorf("%q: errors %v, want line 3 no declaration", src, facts.errs)
		case refused && len(facts.exports)+len(facts.defaults)+len(facts.tags) > 0:
			t.Errorf("%q: exports %v, defaults %v, tags %v of a refused file", src, facts.exports, facts.defaults, facts.tags)
		}
	}
}

// TestDeclarationUnknownAttributeRefused: a .tpm marks its exports, so a
// misspelled mark is an error, not a name silently left unexported. A sub
// takes perl's own lvalue, method and prototype and the declaration
// language's; an our, :export and :export_ok, and an untyped our is no
// declaration whatever its mark.
func TestDeclarationUnknownAttributeRefused(t *testing.T) {
	for src, want := range map[string]string{
		"sub bad :exported () Int;\n":                "sub bad: unknown attribute :exported",
		"multi sub bad :export_okay () Int;\n":       "sub bad: unknown attribute :export_okay",
		"our Int $x :exported;\n":                    "our $x: unknown attribute :exported; a typed our takes :export or :export_ok",
		"sub fine :lvalue :method :export () Int;\n": "",
	} {
		var got []string
		for _, err := range readDeclaration([]byte("package My::Odd;\n" + src)).errs {
			got = append(got, err.Error())
		}
		if want == "" && len(got) > 0 || want != "" && !slices.Equal(got, []string{want}) {
			t.Errorf("%q: errors %q, want %q", src, got, want)
		}
	}
}

// TestMultiCandidatesMarkedDifferentlyRefused: perl exports a name, not a
// candidate, so a multi's candidates marking it differently contradict
// each other: :export against :export_ok, different tags, or a mark on
// only some candidates.
func TestMultiCandidatesMarkedDifferentlyRefused(t *testing.T) {
	const differ = "multi sub f: candidates mark f differently"
	for src, want := range map[string]string{
		"multi sub f :export (Int $i) Str;\nmulti sub f :export_ok (Str $s) Int;\n":               differ,
		"multi sub f :export_ok(a) (Int $i) Str;\nmulti sub f :export_ok(b) (Str $s) Int;\n":      differ,
		"multi sub f :export (Int $i) Str;\nmulti sub f (Str $s) Int;\n":                          differ,
		"multi sub f (Int $i) Str;\nmulti sub f :export (Str $s) Int;\n":                          differ,
		"multi sub f :export_ok(a,b) (Int $i) Str;\nmulti sub f :export_ok(b, a) (Str $s) Int;\n": "",
	} {
		var got []string
		for _, err := range readDeclaration([]byte("package My::Multi;\n" + src)).errs {
			got = append(got, err.Error())
		}
		if want == "" && len(got) > 0 || want != "" && !slices.Equal(got, []string{want}) {
			t.Errorf("%q: errors %q, want %q", src, got, want)
		}
	}
}

// TestRedeclarationDisagreementRefused: a plain sub or a typed `our`
// redeclared with a different export mark, or a typed `our` redeclared
// with a different type, is ambiguous the same way a multi's candidates
// marked differently are -- the fact comes from one statement, the other
// fact from a different one -- so it is refused rather than letting the
// last statement's type pair silently with the first's mark.
func TestRedeclarationDisagreementRefused(t *testing.T) {
	for src, refused := range map[string]bool{
		"sub f :export (Int $i) Int;\nsub f (Str $s) Str;\n":         true,
		"sub f (Int $i) Int;\nsub f :export (Str $s) Str;\n":         true,
		"sub f :export (Int $i) Int;\nsub f :export (Str $s) Str;\n": false,
		"our Int $x :export;\nour Str $x;\n":                         true,
		"our Int $x;\nour Str $x :export;\n":                         true,
		"our Int $x :export;\nour Str $x :export;\n":                 true,
		"our Int $x :export;\nour Int $x :export;\n":                 false,
	} {
		errs := readDeclaration([]byte("package My::Redecl;\n" + src)).errs
		if got := len(errs) > 0; got != refused {
			t.Errorf("%q: errors %v, want refused=%v", src, errs, refused)
		}
	}
}

// TestExportMarkInsideBlockRefused: a named sub or package `our` is perl's
// wherever a block or a phaser holds it -- `BEGIN { sub f :export; }`
// declares f at compile time the same as a top-level `sub f :export;`
// would. A .tpm declares at top level alone, so any block is refused, a
// package's own body among them.
func TestExportMarkInsideBlockRefused(t *testing.T) {
	for src, want := range map[string]bool{
		"sub f :export;\n":                                   false,
		"sub f :export () Int;\n":                            false,
		"{ sub f :export; }\n":                               true,
		"BEGIN { sub f :export; }\n":                         true,
		"{ our $g :export; }\n":                              true,
		"BEGIN { sub f () Int; }\nsub f :export () Int;\n":   true,
		"package My::Nested2 { sub f :export () Int; }\n":    true,
		"if (1) { sub f :export () Int; }\n":                 true,
		"if (1) { 1 } else { sub f :export () Int; }\n":      true,
		"if (1) { 1 } elsif (2) { sub f :export () Int; }\n": true,
		"do { sub f :export () Int; }\n":                     true,
		"my $x = do { sub f :export () Int; };\n":            true,
	} {
		errs := readDeclaration([]byte("package My::Nested;\n" + src)).errs
		if refused := len(errs) > 0; refused != want {
			t.Errorf("%q: errors %v, want refused=%v", src, errs, want)
		}
	}
}
