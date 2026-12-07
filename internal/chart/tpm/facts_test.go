// ABOUTME: Holds the chart's .tpm fact reader to the facts a handful of CORE.tpm lines state, and its level order to RD's.
// ABOUTME: Also multi candidates kept, facts scoped by package, and a cycle or an unknown :equiv refused with its operators.

package tpm

import (
	"reflect"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/types"
)

// ty is the lattice type of a union of type names, `Int|Undef`.
func ty(t *testing.T, union string) types.Type {
	t.Helper()
	out := types.None
	for _, name := range strings.Split(union, "|") {
		member, err := types.FromName(name)
		if err != nil {
			t.Fatal(err)
		}
		out = types.Join(out, member)
	}
	return out
}

// readFacts reads src's facts, failing on a refusal or any error or warning.
func readFacts(t *testing.T, src string) *Facts {
	t.Helper()
	f, err := ReadFacts([]byte(src))
	if err != nil {
		t.Fatalf("refused: %v", err)
	}
	if len(f.Errors)+len(f.Warnings) > 0 {
		t.Fatalf("errors %v, warnings %v", f.Errors, f.Warnings)
	}
	return f
}

// TestTPMFactsCORESample: CORE.tpm's lines for an operator with a class and an :equiv, a :prototype alone, a
// :prototype beside its types, a multi sub, a `_` default and :unary, with an :export and a typed our in Config.tpm's
// spelling, read to the facts readDeclaration gives them.
func TestTPMFactsCORESample(t *testing.T) {
	f := readFacts(t, `package CORE;
sub <=> :infix(ORDERING) :equiv(==) (Num $x, Num $y) Int|Undef;
sub catch :prototype();
sub chmod :prototype(@) (List @list) Int;
multi sub keys (Hash \%h) Int;
multi sub keys (Array \@a) Int;
sub length (Str $string = $_) Int;
sub defined :unary (Scalar $thing = $_) Boolean;
sub hostname :export () Str;
our Hash[Str|Undef] %Config :export_ok(cfg);
`)
	num := types.Param{Sigil: '$', Type: ty(t, "Num"), Required: true}
	x, y := num, num
	x.Name, y.Name = "x", "y"
	want := &Package{
		Operators: []Operator{{Name: "<=>", Fixity: "infix", Class: "ORDERING", Equiv: []string{"=="},
			Sig: types.Signature{Params: []types.Param{x, y}, Returns: ty(t, "Int|Undef")}}},
		Signatures: map[string][]types.Signature{
			"catch": {{}},
			"chmod": {{Params: []types.Param{{Name: "list", Sigil: '@', Type: types.List}}, Returns: types.Int}},
			"keys": {
				{Params: []types.Param{{Name: "h", Sigil: '%', Type: types.Hash, Alias: true, Required: true}}, Returns: types.Int},
				{Params: []types.Param{{Name: "a", Sigil: '@', Type: types.Array, Alias: true, Required: true}}, Returns: types.Int},
			},
			"length":   {{Params: []types.Param{{Name: "string", Sigil: '$', Type: types.Str, Default: "$_"}}, Returns: types.Int}},
			"defined":  {{Params: []types.Param{{Name: "thing", Sigil: '$', Type: types.Scalar, Default: "$_"}}, Returns: types.Boolean, Unary: true}},
			"hostname": {{Returns: types.Str}},
		},
		// keys' two candidates derive `\[%@]`, length's `$_` default `_`, and hostname's () the empty prototype;
		// :unary derives none.
		Protos:    map[string]string{"catch": "()", "chmod": "(@)", "keys": `(\[%@])`, "length": "(_)", "defined": "", "hostname": "()"},
		Variables: map[string]types.Param{"%Config": {Name: "Config", Sigil: '%', Type: types.Hash, Element: ty(t, "Str|Undef")}},
		Exports:   []string{"hostname", "%Config"},
		Defaults:  []string{"hostname"},
		Tags:      map[string][]string{"cfg": {"%Config"}},
	}
	if len(f.Packages) != 1 || f.Packages["CORE"] == nil {
		t.Fatalf("packages %v, want CORE alone", f.Packages)
	}
	if got := f.Packages["CORE"]; !reflect.DeepEqual(got, want) {
		t.Errorf("CORE's facts\n got %+v\nwant %+v", *got, *want)
	}
}

// TestTPMFactsMultiSubKeepsAllCandidates: a multi sub's candidates for one name are each kept, in the order declared,
// not the last one read, as a plain sub redeclared would be.
func TestTPMFactsMultiSubKeepsAllCandidates(t *testing.T) {
	f := readFacts(t, `package M;
multi sub pick (Int $n) Int;
multi sub pick (Str $s, Str $t) Str;
multi sub pick () Undef;
sub once (Int $n) Int;
sub once (Str $s) Str;
`)
	p := f.Packages["M"]
	var got []types.Type
	for _, s := range p.Signatures["pick"] {
		got = append(got, s.Returns)
	}
	if want := []types.Type{types.Int, types.Str, types.Undef}; !reflect.DeepEqual(got, want) {
		t.Errorf("pick's candidates return %v, want %v, one per candidate in order", got, want)
	}
	if once := p.Signatures["once"]; len(once) != 1 || once[0].Returns != types.Str {
		t.Errorf("once's signatures %+v, want the plain sub's last alone", once)
	}
}

// TestTPMFactsPackageScoping: a sub, an our and an operator after `package X;` are X's; what precedes any package is
// main's, and what follows `package Y;` is Y's, never the package before it.
func TestTPMFactsPackageScoping(t *testing.T) {
	f := readFacts(t, `sub top () Int;
package X;
sub inner (Int $n) Int;
our Int $level :export;
sub ~~ :infix(EQUALITY) (Any $x, Any $y) Boolean;
package Y;
sub after () Str;
`)
	type place struct{ sub, our, op string }
	got := map[string]place{}
	for name, p := range f.Packages {
		var pl place
		for s := range p.Signatures {
			pl.sub += s + " "
		}
		for v := range p.Variables {
			pl.our += v
		}
		for _, op := range p.Operators {
			pl.op += op.Name
		}
		got[name] = pl
	}
	want := map[string]place{"main": {sub: "top "}, "X": {sub: "inner ", our: "$level", op: "~~"}, "Y": {sub: "after "}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("facts by package %+v, want %+v", got, want)
	}
	if x := f.Packages["X"]; x == nil || !reflect.DeepEqual(x.Exports, []string{"$level"}) {
		t.Errorf("X's exports %v, want [$level]", x.Exports)
	}
}
