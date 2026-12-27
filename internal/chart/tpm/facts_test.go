// ABOUTME: Holds the chart's .tpm fact reader to the facts a handful of CORE.tpm lines state, and its level order to RD's.
// ABOUTME: Also multi candidates, package scoping, refusals, and CORE.tpm's 27 file tests as :prefix at named-unary level.

package tpm

import (
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/declarations"
	"tamarou.com/pvm/internal/parse"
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

// rdUndeclared are the operators RD's order places that CORE.tpm declares no line for (parse's undeclaredOperators):
// `?:`, `->`, and the postfix call and subscripts. The grammar anchors them (decision §5.3), so the order CORE.tpm
// derives has no level for them, and RD's levels holding them are passed over.
var rdUndeclared = []string{"?", "->", "(", "[", "{"}

// coreOrder is the level order the shipped CORE.tpm's operators and named operators' relations derive, with the shape
// levels the grammar anchors.
func coreOrder(t *testing.T) []Level {
	t.Helper()
	src, err := os.ReadFile(shippedDir + "/CORE.tpm")
	if err != nil {
		t.Fatal(err)
	}
	core := readFacts(t, string(src)).Packages["CORE"]
	levels, err := Levels(slices.Concat(core.Operators, core.Relations, ShapeLevels(core)))
	if err != nil {
		t.Fatal(err)
	}
	return levels
}

// TestTPMLevelOrderMatchesRD: the order CORE.tpm's relations derive groups and orders its operators as RD's
// precedenceOrder does, read through the binding powers RD derives from it (parse.InfixInfo: each level ten above the
// next looser one). Operators in one level share a power, a tighter level has a higher one, the associativity of each
// level holding one is RD's, and between two levels holding an infix or postfix operator, and below the loosest, there
// are as many levels as RD has that hold none of RD's infix or postfix operators: the prefix, named-unary,
// list-operator and term levels, which no power names.
func TestTPMLevelOrderMatchesRD(t *testing.T) {
	levels := coreOrder(t)
	if len(levels) < 20 {
		t.Fatalf("%d levels from CORE.tpm, want perly.y's levels less the grammar's own: %v", len(levels), levels)
	}
	assoc := map[string]parse.Assoc{"": parse.AssocLeft, "left": parse.AssocLeft, "chained": parse.AssocLeft,
		"chain_na": parse.AssocLeft, "right": parse.AssocRight, "nonassoc": parse.AssocNone}
	// slot is each level's RD power over ten, 0 for a level no infix or postfix operator of RD's is in.
	slot := make([]int, len(levels))
	occupied := map[int]bool{}
	for i, l := range levels {
		for _, op := range l.Ops {
			name, postfix := strings.CutPrefix(op, "postfix ")
			if !postfix && strings.Contains(op, " ") {
				continue // a prefix operator, which RD's infix powers do not hold
			}
			info, ok := parse.InfixInfo(name)
			if !ok {
				continue // a named operator or a shape level
			}
			if slot[i] != 0 && slot[i] != info.BP/10 {
				t.Errorf("level %v holds RD's powers %d and %d", l.Ops, slot[i]*10, info.BP)
			}
			slot[i], occupied[info.BP/10] = info.BP/10, true
			if info.Assoc != assoc[l.Assoc] {
				t.Errorf("%s: associativity %q, RD's %d", op, l.Assoc, info.Assoc)
			}
		}
	}
	for _, op := range rdUndeclared {
		info, ok := parse.InfixInfo(op)
		if !ok {
			t.Fatalf("RD places no %s; rdUndeclared names an operator RD's order no longer has", op)
		}
		occupied[info.BP/10] = true
	}
	// empty counts RD's levels from lo to hi, exclusive, that hold no infix or postfix operator.
	empty := func(lo, hi int) int {
		n := 0
		for s := lo + 1; s < hi; s++ {
			if !occupied[s] {
				n++
			}
		}
		return n
	}
	prev := -1
	for i := range levels {
		if slot[i] == 0 {
			continue
		}
		if prev >= 0 {
			switch {
			case slot[i] >= slot[prev]:
				t.Errorf("%v is looser than %v here, and at RD's power %d against %d", levels[i].Ops, levels[prev].Ops, slot[i]*10, slot[prev]*10)
			case empty(slot[i], slot[prev]) != i-prev-1:
				t.Errorf("%d levels between %v and %v, RD has %d: %v", i-prev-1, levels[prev].Ops, levels[i].Ops, empty(slot[i], slot[prev]), levels[prev+1:i])
			}
		}
		prev = i
	}
	if below := len(levels) - 1 - prev; below != empty(0, slot[prev]) {
		t.Errorf("%d levels below %v, RD has %d", below, levels[prev].Ops, empty(0, slot[prev]))
	}
}

// TestTPMLevelOrderRejectsCycle: relations that order three levels in a circle are refused with those three
// operators named, and not a level looser than the cycle; no order is picked.
func TestTPMLevelOrderRejectsCycle(t *testing.T) {
	f := readFacts(t, `sub + :infix :tighter(*) (Num $x, Num $y) Num;
sub * :infix :tighter(-) (Num $x, Num $y) Num;
sub - :infix :tighter(+) (Num $x, Num $y) Num;
sub or :infix :looser(+) (Any $x, Any $y) Any;
`)
	levels, err := Levels(f.Packages["main"].Operators)
	if err == nil {
		t.Fatalf("a cycle ordered as %v", levels)
	}
	if want := "precedence relations form a cycle among +, *, -"; err.Error() != want {
		t.Errorf("error %q, want %q: the cycle's operators, and not or, which is looser than it", err, want)
	}
}

// TestTPMFactsEquivUnknownOperatorRefused: an :equiv, or a class's anchor, naming an operator no file declares is an
// error naming it, not a level of its own.
func TestTPMFactsEquivUnknownOperatorRefused(t *testing.T) {
	for line, unknown := range map[string]string{
		`sub ~~ :infix :equiv(cmp) (Any $x, Any $y) Boolean;`: "cmp",
		`sub ~~ :infix(ORDERING) (Any $x, Any $y) Boolean;`:   "<=>", // ORDERING is :equiv(<=>)
	} {
		f := readFacts(t, "sub + :infix :assoc(left) (Num $x, Num $y) Num;\n"+line+"\n")
		levels, err := Levels(f.Packages["main"].Operators)
		if want := "sub ~~: :equiv(" + unknown + ") names no declared operator"; err == nil || err.Error() != want {
			t.Errorf("%s: levels %v, error %v; want %q", line, levels, err, want)
		}
	}
}

// TestTPMFactsErrorDropsItsFact: a statement in error states nothing its error is about. A signature whose ( touches an
// attribute's name, `sub f :x(Int $y) Int;`, records no signature, prototype or export for f, as readDeclaration
// records none; a sub after it is read.
func TestTPMFactsErrorDropsItsFact(t *testing.T) {
	f, err := ReadFacts([]byte("sub f :export :x(Int $y) Int;\nsub g (Int $y) Int;\n"))
	if err != nil {
		t.Fatalf("refused: %v", err)
	}
	if len(f.Errors) == 0 {
		t.Fatal("no error for the touching (")
	}
	p := f.Packages["main"]
	_, sig := p.Signatures["f"]
	_, proto := p.Protos["f"]
	if sig || proto || slices.Contains(p.Exports, "f") {
		t.Errorf("f in error still states facts: signature %v, prototype %v, exports %v", sig, proto, p.Exports)
	}
	if _, ok := p.Signatures["g"]; !ok {
		t.Errorf("g, after the error, has no signature: %v", p.Signatures)
	}
}

// coreOps is every operator the shipped CORE.tpm declares, one entry per candidate line.
func coreOps(t *testing.T) []Operator {
	t.Helper()
	src, err := os.ReadFile(shippedDir + "/CORE.tpm")
	if err != nil {
		t.Fatal(err)
	}
	return readFacts(t, string(src)).Packages["CORE"].Operators
}

// coreInfix is each infix operator the shipped CORE.tpm declares, by spelling, one entry per candidate line.
func coreInfix(t *testing.T) map[string][]Operator {
	t.Helper()
	out := map[string][]Operator{}
	for _, op := range coreOps(t) {
		if op.Fixity == "infix" {
			out[op.Name] = append(out[op.Name], op)
		}
	}
	return out
}

// levelOf is the level of coreOrder holding the infix operator op.
func levelOf(t *testing.T, levels []Level, op string) Level {
	t.Helper()
	for _, l := range levels {
		if slices.Contains(l.Ops, op) {
			return l
		}
	}
	t.Fatalf("no level holds %s", op)
	return Level{}
}

// TestCOREDeclaresNonChaining: `~~`, `<=>` and `cmp` are perly.y's NCEQOP and do not chain, measured on perl 5.42.0:
// `$a <=> $b <=> $c`, `$a == $b <=> $c` and `$a cmp $b == $c` are syntax errors. The chart's reader reads each as
// :assoc(nonassoc) in `==`'s level, which stays chain_na (perlop's "chain/na").
func TestCOREDeclaresNonChaining(t *testing.T) {
	ops, levels := coreInfix(t), coreOrder(t)
	for _, name := range []string{"~~", "<=>", "cmp"} {
		if len(ops[name]) == 0 {
			t.Fatalf("CORE.tpm declares no infix %s", name)
		}
		for _, op := range ops[name] {
			if op.Assoc != "nonassoc" {
				t.Errorf("%s: :assoc(%s), want nonassoc", name, op.Assoc)
			}
		}
		if l := levelOf(t, levels, name); l.Assoc != "chain_na" || !slices.Contains(l.Ops, "==") {
			t.Errorf("%s's level %v is %q, want ==' level, chain_na", name, l.Ops, l.Assoc)
		}
	}
}

// TestCOREIsaDoesNotChain: `isa` is perly.y's NCRELOP (`%left CHRELOP NCRELOP`) and does not chain, measured on perl
// 5.42.0: `$::x isa A isa B`, `$::a isa A < $::b`, `$::a < $::b isa C` and the `lt` pair are syntax errors, and
// `$::a < $::b < $::c` compiles. The chart's reader reads it as :assoc(nonassoc) in `<`'s level, which stays chained
// (M1a isa amendment §2.1).
func TestCOREIsaDoesNotChain(t *testing.T) {
	ops := coreInfix(t)["isa"]
	if len(ops) != 1 || ops[0].Assoc != "nonassoc" {
		t.Errorf("isa reads as %+v, want one line stating :assoc(nonassoc)", ops)
	}
	if l := levelOf(t, coreOrder(t), "isa"); l.Assoc != "chained" || !slices.Contains(l.Ops, "<") || !slices.Contains(l.Ops, "lt") {
		t.Errorf("isa's level %v is %q, want <'s level, chained", l.Ops, l.Assoc)
	}
}

// TestTPMLevelsNonassocInChainingLevelEitherOrder: a level that chains, chained or chain_na, holds an operator stating
// nonassoc, declared before or after the level's stater, and keeps its own associativity (M1a isa amendment §2.2,
// residual R5).
func TestTPMLevelsNonassocInChainingLevelEitherOrder(t *testing.T) {
	for _, assoc := range []string{"chained", "chain_na"} {
		stater := Operator{Name: "<", Fixity: "infix", Assoc: assoc}
		partner := Operator{Name: "isa", Fixity: "infix", Equiv: []string{"<"}, Assoc: "nonassoc"}
		for _, ops := range [][]Operator{{stater, partner}, {partner, stater}} {
			levels, err := Levels(ops)
			if err != nil {
				t.Errorf("%s, %s first: %v", assoc, ops[0].Name, err)
				continue
			}
			if len(levels) != 1 || len(levels[0].Ops) != 2 || levels[0].Assoc != assoc {
				t.Errorf("%s, %s first: levels %+v, want one level of both, %s", assoc, ops[0].Name, levels, assoc)
			}
		}
	}
}

// TestTPMLevelsOtherAssocPairsRefused: the exception is not over-widened. left with nonassoc, either way round, and
// chained with right in one level are errors naming both operators (M1a isa amendment §2.2, §4).
func TestTPMLevelsOtherAssocPairsRefused(t *testing.T) {
	plus := Operator{Name: "+", Fixity: "infix", Assoc: "left"}
	minus := Operator{Name: "-", Fixity: "infix", Equiv: []string{"+"}, Assoc: "nonassoc"}
	lt := Operator{Name: "<", Fixity: "infix", Assoc: "chained"}
	rt := Operator{Name: "lt", Fixity: "infix", Equiv: []string{"<"}, Assoc: "right"}
	for want, ops := range map[string][]Operator{
		"+ states :assoc(left) and - :assoc(nonassoc), in one level":  {plus, minus},
		"- states :assoc(nonassoc) and + :assoc(left), in one level":  {minus, plus},
		"< states :assoc(chained) and lt :assoc(right), in one level": {lt, rt},
	} {
		if levels, err := Levels(ops); err == nil || err.Error() != want {
			t.Errorf("levels %+v, error %v; want %q", levels, err, want)
		}
	}
}

// TestTPMLibraryNonassocInChainingLevelRefused: only CORE.tpm states nonassoc in a level that chains (perigrin,
// "CORE.tpm only (Recommended)"). LibraryLevels refuses a library's operator stating it in `<`'s chained level or `==`'s
// chain_na level with a reason naming it; stated elsewhere, or not stated, the library's operator takes its level.
func TestTPMLibraryNonassocInChainingLevelRefused(t *testing.T) {
	src, err := os.ReadFile(shippedDir + "/CORE.tpm")
	if err != nil {
		t.Fatal(err)
	}
	c := readFacts(t, string(src)).Packages["CORE"]
	core := slices.Concat(c.Operators, c.Relations, ShapeLevels(c))
	library := func(line string) []Operator {
		return readFacts(t, "package Lib;\n"+line+"\n").Packages["Lib"].Operators
	}
	for anchor, assoc := range map[string]string{"<": "chained", "==": "chain_na"} {
		lib := library("sub ⊕ :infix :equiv(" + anchor + ") :assoc(nonassoc) (Num $x, Num $y) Boolean;")
		want := "sub ⊕: :assoc(nonassoc) in a " + assoc + " level; only CORE.tpm states nonassoc in a level that chains"
		if levels, err := LibraryLevels(core, lib); err == nil || err.Error() != want {
			t.Errorf(":equiv(%s): %d levels, error %v; want %q", anchor, len(levels), err, want)
		}
	}
	for _, line := range []string{
		"sub ⊕ :infix :equiv(<) (Num $x, Num $y) Boolean;",
		"sub ⊕ :infix :equiv(..) :assoc(nonassoc) (Num $x, Num $y) List;",
	} {
		if _, err := LibraryLevels(core, library(line)); err != nil {
			t.Errorf("%s: %v, want its level", line, err)
		}
	}
}

// TestTPMLibraryCoreClassNameRefused: BITAND, BITOR, SHIFT, RANGE and COMMA are CORE.tpm's names for perly's classes
// (perigrin, "CORE.tpm only (Recommended)"). LibraryLevels refuses a library operator naming one with a reason naming the
// class, as RD's library reader does; a library naming XS::Parse::Infix's ADD takes its level, and CORE.tpm, which names
// all five, reads clean.
func TestTPMLibraryCoreClassNameRefused(t *testing.T) {
	src, err := os.ReadFile(shippedDir + "/CORE.tpm")
	if err != nil {
		t.Fatal(err)
	}
	c := readFacts(t, string(src)).Packages["CORE"]
	core := slices.Concat(c.Operators, c.Relations, ShapeLevels(c))
	library := func(class string) []Operator {
		return readFacts(t, "package Lib;\nsub ⊕ :infix("+class+") (Num $x, Num $y) Num;\n").Packages["Lib"].Operators
	}
	for _, class := range []string{"BITAND", "BITOR", "SHIFT", "RANGE", "COMMA"} {
		want := "sub ⊕: :infix(" + class + ") names CORE.tpm's class; a library names only XS::Parse::Infix's"
		if levels, err := LibraryLevels(core, library(class)); err == nil || err.Error() != want {
			t.Errorf("%s: %d levels, error %v; want %q", class, len(levels), err, want)
		}
	}
	if _, err := LibraryLevels(core, library("ADD")); err != nil {
		t.Errorf(":infix(ADD): %v, want its level", err)
	}
	if _, err := LibraryLevels(core, nil); err != nil {
		t.Errorf("CORE.tpm: %v", err)
	}
}

// TestTPMCoreClassesAreClassAnchorsLessXPIs: coreClasses, the classes LibraryLevels refuses in a library, are exactly
// classAnchors less XS::Parse::Infix's (XSParseInfix.h, XPI_CLS_*), and every class CORE.tpm names is one or the other.
// A class added for CORE.tpm beside XS::Parse::Infix's is refused in a library or fails here.
func TestTPMCoreClassesAreClassAnchorsLessXPIs(t *testing.T) {
	xpi := []string{"LOW", "LOGICAL_OR_LOW", "LOGICAL_AND_LOW", "ASSIGN", "LOGICAL_OR", "LOGICAL_AND",
		"EQUALITY", "ORDERING", "RELATION", "ISA", "ADD", "MUL", "MATCHRE", "POW", "HIGH"}
	var want []string
	for class := range classAnchors {
		if !slices.Contains(xpi, class) {
			want = append(want, class)
		}
	}
	slices.Sort(want)
	if got := slices.Sorted(maps.Keys(coreClasses)); !reflect.DeepEqual(got, want) {
		t.Errorf("coreClasses are %v, want classAnchors less XS::Parse::Infix's, %v", got, want)
	}
	src, err := os.ReadFile(shippedDir + "/CORE.tpm")
	if err != nil {
		t.Fatal(err)
	}
	for _, op := range readFacts(t, string(src)).Packages["CORE"].Operators {
		if op.Class != "" && !slices.Contains(xpi, op.Class) && !coreClasses[op.Class] {
			t.Errorf("sub %s: class %s is neither XS::Parse::Infix's nor in coreClasses", op.Name, op.Class)
		}
	}
}

// TestCOREEqualityStillChains: the non-chaining facts are not over-applied. `==`, `eq`, `<` and `lt` state no
// nonassoc and their levels chain, measured on perl 5.42.0: `$a == $b == $c` and `$a < $b < $c` parse.
func TestCOREEqualityStillChains(t *testing.T) {
	ops, levels := coreInfix(t), coreOrder(t)
	for name, want := range map[string]string{"==": "chain_na", "eq": "chain_na", "<": "chained", "lt": "chained"} {
		for _, op := range ops[name] {
			if op.Assoc == "nonassoc" {
				t.Errorf("%s states :assoc(nonassoc)", name)
			}
		}
		if l := levelOf(t, levels, name); l.Assoc != want {
			t.Errorf("%s's level %v is %q, want %s", name, l.Ops, l.Assoc, want)
		}
	}
}

// TestCORESpaceshipClassOrdering: `<=>` keeps class ORDERING with :equiv(==), not EQUALITY (G5).
func TestCORESpaceshipClassOrdering(t *testing.T) {
	ops := coreInfix(t)["<=>"]
	if len(ops) != 1 || ops[0].Class != "ORDERING" || !slices.Contains(ops[0].Equiv, "==") {
		t.Errorf("<=> reads as %+v, want one line of class ORDERING with :equiv(==)", ops)
	}
}

// TestCOREDeclaresBareInfixClasses: the infix operators XS::Parse::Infix classes none of carry a class on every
// candidate line, as perigrin ruled ("Add the facts to CORE.tpm (Recommended)").
func TestCOREDeclaresBareInfixClasses(t *testing.T) {
	ops := coreInfix(t)
	for _, name := range []string{"&", "|", "^", "<<", ">>", "..", "..."} {
		if len(ops[name]) == 0 {
			t.Errorf("CORE.tpm declares no infix %s", name)
		}
		for _, op := range ops[name] {
			if op.Class == "" {
				t.Errorf("a line of %s carries no class", name)
			}
		}
	}
}

// TestCOREEachOperatorOneClass: every infix spelling in CORE.tpm has exactly one class across its candidate lines, so a
// generator deriving a terminal from it finds one.
func TestCOREEachOperatorOneClass(t *testing.T) {
	ops := coreInfix(t)
	if len(ops) < 40 {
		t.Fatalf("%d infix spellings in CORE.tpm, want perl's", len(ops))
	}
	for name, cands := range ops {
		classes := map[string]bool{}
		for _, op := range cands {
			classes[op.Class] = true
		}
		if len(classes) != 1 || classes[""] {
			t.Errorf("%s has classes %q, want exactly one", name, slices.Sorted(maps.Keys(classes)))
		}
	}
}

// perlFileTests are perl 5.42.0's 27 file-test letters: a letter is one iff `my $v = -L $f;` compiles to an ft* op.
const perlFileTests = "rwxoRWXOezsfdlpSbctugkTBMAC"

// coreFileTests is each operator of any fixity CORE.tpm declares spelled `-` and one ASCII letter, by spelling.
func coreFileTests(t *testing.T) map[string][]Operator {
	t.Helper()
	out := map[string][]Operator{}
	for _, op := range coreOps(t) {
		if len(op.Name) == 2 && op.Name[0] == '-' && strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ", rune(op.Name[1])) {
			out[op.Name] = append(out[op.Name], op)
		}
	}
	return out
}

// levelIndex is the index in levels of the level holding the operator labelled op.
func levelIndex(t *testing.T, levels []Level, op string) int {
	t.Helper()
	i := slices.IndexFunc(levels, func(l Level) bool { return slices.Contains(l.Ops, op) })
	if i < 0 {
		t.Fatalf("no level holds %s", op)
	}
	return i
}

// TestCOREDeclaresFileTestsPrefix: each of the 27 file tests is one :prefix line of one operand, in the named-unary
// level, between `<<` and `<`: toke.c lexes `-e` as FTST and returns it as UNIOP, and on perl 5.42.0 Deparse groups
// `-e $x << 1` as `-e ($x << 1)` and `-e $x < 1` as `(-e $x) < 1`.
func TestCOREDeclaresFileTestsPrefix(t *testing.T) {
	ops, levels := coreFileTests(t), coreOrder(t)
	shift, rel := levelIndex(t, levels, "<<"), levelIndex(t, levels, "<")
	n := 0
	for name, cands := range ops {
		if len(cands) != 1 || cands[0].Fixity != "prefix" || len(cands[0].Sig.Params) != 1 {
			t.Errorf("%s reads as %+v, want one :prefix line of one operand", name, cands)
			continue
		}
		i := levelIndex(t, levels, "prefix "+name)
		if !slices.ContainsFunc(levels[i].Ops, func(op string) bool { return strings.HasPrefix(op, "unary") }) || i != shift+1 || i != rel-1 {
			t.Errorf("%s is in level %d, %v; want the named-unary level, %d, between << (%d) and < (%d)", name, i, levels[i].Ops, shift+1, shift, rel)
		}
		n++
	}
	if n != 27 {
		t.Errorf("%d file tests are :prefix at named-unary precedence, want 27", n)
	}
}

// TestCOREFileTestLettersExact: the letters CORE.tpm declares `-X` for are exactly perl 5.42.0's 27, no 28th and none
// missing.
func TestCOREFileTestLettersExact(t *testing.T) {
	var got []string
	for name := range coreFileTests(t) {
		got = append(got, name[1:])
	}
	want := strings.Split(perlFileTests, "")
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("CORE.tpm's file-test letters %q, want perl 5.42.0's %q", got, want)
	}
}

// TestCOREFileTestsDoNotShadowMinus: `-` keeps its own lines beside the file tests: binary minus in `+`'s level, of
// class ADD, and unary minus in `!`'s, and neither level holds a file test.
func TestCOREFileTestsDoNotShadowMinus(t *testing.T) {
	levels := coreOrder(t)
	var infix, prefix []Operator
	for _, op := range coreOps(t) {
		if op.Name != "-" {
			continue
		}
		switch op.Fixity {
		case "infix":
			infix = append(infix, op)
		case "prefix":
			prefix = append(prefix, op)
		}
	}
	if len(infix) != 1 || infix[0].Class != "ADD" || len(infix[0].Sig.Params) != 2 {
		t.Errorf("infix - reads as %+v, want one line of class ADD and two operands", infix)
	}
	if len(prefix) != 1 || !slices.Equal(prefix[0].Equiv, []string{"!"}) || len(prefix[0].Sig.Params) != 1 {
		t.Errorf("prefix - reads as %+v, want one line :equiv(!) of one operand", prefix)
	}
	for op, mate := range map[string]string{"-": "+", "prefix -": "prefix !"} {
		l := levels[levelIndex(t, levels, op)]
		if !slices.Contains(l.Ops, mate) {
			t.Errorf("%s's level %v does not hold %s", op, l.Ops, mate)
		}
		for name := range coreFileTests(t) {
			if slices.Contains(l.Ops, "prefix "+name) {
				t.Errorf("%s's level %v holds the file test %s", op, l.Ops, name)
			}
		}
	}
}

// TestCORENonFileTestDashWordUnclassed: a `-word` no file test spells, `-foo`, `-bar`, a file-test letter with a word
// byte after it (`-ee`) or a letter outside the 27 (`-a`, `-n`), has no operator in CORE.tpm, and `sub -foo :prefix
// ...` declares none: the typed lexer reads a file test's name alone as one.
func TestCORENonFileTestDashWordUnclassed(t *testing.T) {
	declared := map[string]bool{}
	for _, op := range coreOps(t) {
		declared[op.Name] = true
	}
	for _, name := range []string{"-foo", "-bar", "-ee", "-e1", "-a", "-n", "-h", "-L"} {
		if declared[name] {
			t.Errorf("CORE.tpm declares an operator %s", name)
		}
		f, err := ReadFacts([]byte("package CORE;\nsub " + name + " :prefix :equiv(defined) (Any $x) Any;\n"))
		if err != nil {
			continue // refused whole: no fact
		}
		for _, p := range f.Packages {
			for _, op := range p.Operators {
				t.Errorf("sub %s declares the operator %+v", name, op)
			}
		}
	}
	// The paired green: a file test's name alone declares its operator.
	f := readFacts(t, "package CORE;\nsub -e :prefix :equiv(defined) (Any $x) Any;\n")
	if ops := f.Packages["CORE"].Operators; len(ops) != 1 || ops[0].Name != "-e" || ops[0].Fixity != "prefix" {
		t.Errorf("sub -e declares %+v, want the prefix operator -e", ops)
	}
}

// nonassocSets are, for each level of src's CORE order that chains, its first operator and the operators in it that
// state nonassoc, sorted: `< {isa}`.
func nonassocSets(t *testing.T, src string) []string {
	t.Helper()
	core := readFacts(t, src).Packages["CORE"]
	levels, err := GrammarLevels(core)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range levels {
		if !chaining[l.Assoc] {
			continue
		}
		var na []string
		for _, op := range l.Ops {
			if op.Assoc == "nonassoc" {
				na = append(na, op.Name)
			}
		}
		slices.Sort(na)
		out = append(out, l.Ops[0].Name+" {"+strings.Join(na, ", ")+"}")
	}
	return out
}

// TestCOREChainingLevelNonassocSets: each level that chains states nonassoc on exactly perl 5.42.0's non-chaining
// operators, `<`'s on isa (NCRELOP) and `=='s on <=>, cmp and ~~ (NCEQOP) (R8; A4's residual N1). A copy of CORE.tpm
// with ne stating nonassoc, false on 5.42.0 (`$::a ne $::b ne $::c` compiles), fails it naming ne.
func TestCOREChainingLevelNonassocSets(t *testing.T) {
	src, err := os.ReadFile(shippedDir + "/CORE.tpm")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"< {isa}", "== {<=>, cmp, ~~}"}
	if got := nonassocSets(t, string(src)); !slices.Equal(got, want) {
		t.Errorf("chaining levels' nonassoc sets %q, want %q", got, want)
	}
	const ne = "sub ne :infix(EQUALITY) ("
	if !strings.Contains(string(src), ne) {
		t.Fatalf("CORE.tpm has no line starting %q", ne)
	}
	mutated := strings.Replace(string(src), ne, "sub ne :infix(EQUALITY) :assoc(nonassoc) (", 1)
	if got := nonassocSets(t, mutated); slices.Equal(got, want) || !strings.Contains(strings.Join(got, " "), "ne") {
		t.Errorf("with ne stating nonassoc the sets are %q: the pin does not name ne", got)
	}
}

// levelHolding is the level of levels that holds every label in names, or fails.
func levelHolding(t *testing.T, levels []Level, names ...string) Level {
	t.Helper()
	for _, l := range levels {
		if !slices.ContainsFunc(names, func(n string) bool { return !slices.Contains(l.Ops, n) }) {
			return l
		}
	}
	t.Fatalf("no level holds all of %q", names)
	return Level{}
}

// TestTPMEquivAnyNamedUnaryResolves: `:equiv(N)` resolves to the named-unary level, the file tests' and `-e`'s, for every
// sub CORE.tpm declares, typed or by prototype alone (lock), that is a named unary by RD's shapes (subShape), but goto,
// which states its own `:equiv(=)`, as RD resolves any named unary (A5's residual N1).
func TestTPMEquivAnyNamedUnaryResolves(t *testing.T) {
	src, err := os.ReadFile(shippedDir + "/CORE.tpm")
	if err != nil {
		t.Fatal(err)
	}
	core := readFacts(t, string(src)).Packages["CORE"]
	var names []string
	for _, b := range GrammarBuiltins(core) {
		if subShape(core, b.Name) == parse.ShapeUnary && b.Name != "goto" {
			names = append(names, b.Name)
		}
	}
	for _, want := range []string{"defined", "ref", "lc", "lock", "pos", "tied", "undef", "untie"} {
		if !slices.Contains(names, want) {
			t.Fatalf("CORE.tpm's named unaries %v lack %s", names, want)
		}
	}
	for _, n := range names {
		probe := Operator{Name: "-Q", Fixity: "prefix", Equiv: []string{n}}
		levels, err := Levels(slices.Concat(core.Operators, core.Relations, ShapeLevels(core), []Operator{probe}))
		if err != nil {
			t.Errorf(":equiv(%s): %v", n, err)
			continue
		}
		levelHolding(t, levels, "prefix -Q", "prefix -e", "unary "+n)
	}
}

// TestTPMNamedUnaryLevelNotKeyedOnOneName: in a copy of CORE.tpm with defined's line removed and the file tests stating
// `:equiv(ref)`, the named-unary level still exists between `<` and `<<`, holding the file tests: no one spelling names it.
func TestTPMNamedUnaryLevelNotKeyedOnOneName(t *testing.T) {
	src, err := os.ReadFile(shippedDir + "/CORE.tpm")
	if err != nil {
		t.Fatal(err)
	}
	const line = "sub defined :unary :strong (Maybe[Scalar] $thing = $_) Boolean;\n"
	if !strings.Contains(string(src), line) {
		t.Fatalf("CORE.tpm has no line %q", line)
	}
	edited := strings.ReplaceAll(strings.Replace(string(src), line, "", 1), ":equiv(defined)", ":equiv(ref)")
	core := readFacts(t, edited).Packages["CORE"]
	levels, err := Levels(slices.Concat(core.Operators, core.Relations, ShapeLevels(core)))
	if err != nil {
		t.Fatal(err)
	}
	l := levelHolding(t, levels, "prefix -e", "unary ref")
	i := slices.IndexFunc(levels, func(x Level) bool { return slices.Equal(x.Ops, l.Ops) })
	if i == 0 || i == len(levels)-1 || !slices.Contains(levels[i-1].Ops, "<<") || !slices.Contains(levels[i+1].Ops, "<") {
		t.Errorf("the named-unary level %v is not between << and <", l.Ops)
	}
}

// TestGrammarBuiltinsShapesAreRDs: each sub's shape as GrammarBuiltins hands it to the chart grammar's generator is
// the one RD reads from the same CORE.tpm (parse.CoreShapes), for every sub either reads.
func TestGrammarBuiltinsShapesAreRDs(t *testing.T) {
	src, err := os.ReadFile(shippedDir + "/CORE.tpm")
	if err != nil {
		t.Fatal(err)
	}
	c := readFacts(t, string(src)).Packages["CORE"]
	rd := parse.CoreShapes()
	got := map[string]string{}
	for _, b := range GrammarBuiltins(c) {
		got[b.Name] = b.Shape
	}
	for _, n := range slices.Sorted(maps.Keys(rd)) {
		if got[n] != rd[n].String() {
			t.Errorf("%s: GrammarBuiltins says %q, RD %s", n, got[n], rd[n])
		}
	}
	for _, n := range slices.Sorted(maps.Keys(got)) {
		if _, ok := rd[n]; !ok {
			t.Errorf("%s: GrammarBuiltins has it (%s), RD has no shape", n, got[n])
		}
	}
}

// TestTpmHintTags: a declared import's `:hint(...)` attributes are the hint tags its import sets on the caller's
// compiling scope, the same tags the loader reads from a module's source (§5.2a), each written as a use line's module
// and list: `:hint('PRAGMA WORDS')` an import (on), `:hint('no PRAGMA WORDS')` an unimport (off), `:hint('FLAG =>
// ...')` a call the use list's FLAG selects; words alone may be separated by commas, `:hint(warnings)`, and a word in
// quotes is the word. A .tpm governs where present, so these are the module's whole hint set. A hint pragma the
// loader does not tag (utf8) is read, for the loader to make a gap of; a :hint on any sub but import, a module that is
// no hint pragma, no pragma at all, or a qw list is an error that drops that tag. `:hint(none)`, alone, sets none.
func TestTpmHintTags(t *testing.T) {
	f := readFacts(t, `package Hinty;
sub import :hint('feature signatures say') :hint("no strict 'refs'") :hint(warnings) :hint('-async => feature try') :hint(utf8) :hint("'-a' => feature say") (Str $class: List @args) Void;
sub other;
`)
	want := []Hint{
		{Pragma: "feature", On: true, Args: []string{"signatures", "say"}},
		{Pragma: "strict", Args: []string{"refs"}},
		{Pragma: "warnings", On: true},
		{Flag: "-async", Pragma: "feature", On: true, Args: []string{"try"}},
		{Pragma: "utf8", On: true},
		{Flag: "-a", Pragma: "feature", On: true, Args: []string{"say"}},
	}
	if got := f.Packages["Hinty"].Hints; !reflect.DeepEqual(got, want) {
		t.Errorf("hints %+v, want %+v", got, want)
	}
	if len(f.Packages["Hinty"].Signatures["import"]) != 1 {
		t.Errorf("import's signature not read beside its hints: %+v", f.Packages["Hinty"].Signatures)
	}
	bad, err := ReadFacts([]byte(`package Bad;
sub import :hint(Carp) :hint('') :hint('-x =>') :hint("feature qw(say state)") (Str $class: List @args) Void;
sub f :hint(feature, say);
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(bad.Packages["Bad"].Hints) != 0 || len(bad.Errors) != 5 {
		t.Errorf("hints %+v, errors %v; want none read and five errors", bad.Packages["Bad"].Hints, bad.Errors)
	}
	none := readFacts(t, "package None;\nsub import :hint(none) (Str $class: List @args) Void;\n").Packages["None"]
	if !none.SetsNoHint || len(none.Hints) != 0 || f.Packages["Hinty"].SetsNoHint {
		t.Errorf("SetsNoHint %v, hints %+v; want it set by :hint(none) alone", none.SetsNoHint, none.Hints)
	}
	both, err := ReadFacts([]byte("package Both;\nsub import :hint(none) :hint(strict);\nsub f :hint(none);\n"))
	if err != nil {
		t.Fatal(err)
	}
	if both.Packages["Both"].SetsNoHint || len(both.Errors) != 2 {
		t.Errorf("errors %v; want one for :hint(none) beside another :hint, and one for it on a sub that is no import", both.Errors)
	}
}

// TestTPMFactsMaybeIsFailureUndef: a return written `Maybe[T]` is T or an Undef the sub gives only when it fails, and
// the package records it in FailureUndef; `T|Undef` gives the same type, an Undef of normal use. A parameter's Maybe
// is no failure: it marks the sub Uncounted instead. RD's readDeclaration reads both as the one type, so the
// signatures agree with it.
func TestTPMFactsMaybeIsFailureUndef(t *testing.T) {
	src := "package P;\nsub f () Maybe[Int];\nsub g () Int|Undef;\nsub h (Maybe[Int] $x) Int;\n" +
		"multi sub m (Int $t) Maybe[Str];\nmulti sub m (Int $t, Int $u) List[Int];\n"
	f, err := ReadFacts([]byte(src))
	if err != nil || len(f.Errors) > 0 {
		t.Fatal(err, f.Errors)
	}
	p := f.Packages["P"]
	if want := map[string]bool{"f": true, "m": true}; !maps.Equal(p.FailureUndef, want) {
		t.Errorf("FailureUndef %v, want %v", p.FailureUndef, want)
	}
	if want := map[string]bool{"h": true}; !maps.Equal(p.Uncounted, want) {
		t.Errorf("Uncounted %v, want %v", p.Uncounted, want)
	}
	if p.Signatures["f"][0].Returns != p.Signatures["g"][0].Returns {
		t.Errorf("Maybe[Int] is %v, Int|Undef %v; want one type", p.Signatures["f"][0].Returns, p.Signatures["g"][0].Returns)
	}
	rd, errs := parse.DeclaredSignatures([]byte(src))
	if len(errs) > 0 || !reflect.DeepEqual(rd, p.Signatures) {
		t.Errorf("RD reads %v %v, the chart %v", rd, errs, p.Signatures)
	}
}

// TestCOREFailureUndef: CORE.tpm writes a builtin's return Maybe[T] where perl 5.42.0 gives undef only when the call
// fails (probes in the commit that marked them): fileno of a closed handle, open of a missing file, send on an
// unopened socket. prototype's undef is normal use, `prototype(sub {})`, and is not marked.
func TestCOREFailureUndef(t *testing.T) {
	core, err := CORE()
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"fileno": true, "open": true, "read": true, "print": true, "send": true,
		"gmtime": true, "prototype": false, "length": false, "each": false} {
		if core.FailureUndef[name] != want {
			t.Errorf("FailureUndef[%s] = %v, want %v", name, core.FailureUndef[name], want)
		}
	}
}

// TestCOREUncounted: CORE.tpm writes the slot of defined, exists and delete Maybe[Scalar], where perl 5.42.0 -c
// refuses an array or a hash rather than take its count: "Can't use 'defined(@array)'", and for exists and delete
// "not a HASH or ARRAY element". ref and not take the count silently, `perl -wce 'my @a; ref(@a); not(@a)'`.
func TestCOREUncounted(t *testing.T) {
	core, err := CORE()
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"defined": true, "exists": true, "delete": true, "ref": false, "not": false,
		"int": false} {
		if core.Uncounted[name] != want {
			t.Errorf("Uncounted[%s] = %v, want %v", name, core.Uncounted[name], want)
		}
	}
}

// TestCOREElements: CORE.tpm marks `:elements(...)` the builtins that hand on elements or keys, or map them, and no
// other; the mark changes no signature, and says one of four things.
func TestCOREElements(t *testing.T) {
	core, err := CORE()
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]string{"keys": "keys", "values": "container", "splice": "container", "reverse": "list", "sort": "list",
		"grep": "list", "map": "result"}; !maps.Equal(core.Elements, want) {
		t.Errorf("Elements %v, want %v", core.Elements, want)
	}
	marked, errs := parse.DeclaredSignatures([]byte("package P;\nsub f :elements(list) (List @l) List;\n"))
	plain, plainErrs := parse.DeclaredSignatures([]byte("package P;\nsub f (List @l) List;\n"))
	if len(errs)+len(plainErrs) > 0 || len(plain) == 0 || !reflect.DeepEqual(marked, plain) {
		t.Errorf("RD reads %v %v with the mark and %v %v without", marked, errs, plain, plainErrs)
	}
	bad, err := ReadFacts([]byte("package P;\nsub f :elements(lists) (List @l) List;\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(bad.Errors) != 1 || len(bad.Packages["P"].Elements) != 0 {
		t.Errorf(":elements(lists): errors %v, elements %v; want one error and none read", bad.Errors, bad.Packages["P"].Elements)
	}
}

// TestGuards: a .tpm marks `:guard(...)` the subs whose true return proves something of their argument; the mark changes
// no signature, and says one of three things.
func TestGuards(t *testing.T) {
	for module, want := range map[string]map[string]string{
		"Scalar::Util": {"blessed": "object", "reftype": "ref"},
		"builtin":      {"blessed": "object", "reftype": "ref", "is_bool": "bool"},
		"Moose":        {"blessed": "object"},
		"Moose::Role":  {"blessed": "object"},
	} {
		src, ok := declarations.DeclarationFile(module)
		if !ok {
			t.Fatalf("no .tpm of %s", module)
		}
		f, err := ReadFacts(src)
		if err != nil || len(f.Errors) > 0 {
			t.Fatal(err, f.Errors)
		}
		if got := f.Packages[module].Guards; !maps.Equal(got, want) {
			t.Errorf("%s: Guards %v, want %v", module, got, want)
		}
	}
	marked, errs := parse.DeclaredSignatures([]byte("package P;\nsub f :guard(ref) (Any $v) Int;\n"))
	plain, plainErrs := parse.DeclaredSignatures([]byte("package P;\nsub f (Any $v) Int;\n"))
	if len(errs)+len(plainErrs) > 0 || len(plain) == 0 || !reflect.DeepEqual(marked, plain) {
		t.Errorf("RD reads %v %v with the mark and %v %v without", marked, errs, plain, plainErrs)
	}
	bad, err := ReadFacts([]byte("package P;\nsub f :guard(refs) (Any $v) Int;\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(bad.Errors) != 1 || len(bad.Packages["P"].Guards) != 0 {
		t.Errorf(":guard(refs): errors %v, guards %v; want one error and none read", bad.Errors, bad.Packages["P"].Guards)
	}
}

// TestCOREWrites: CORE.tpm marks `:writes(...)` the handle constructors of op.c's S_is_handle_constructor and the
// builtins that fill a buffer, and delete, each by the slots it writes; the mark changes no signature, and names parameters only.
func TestCOREWrites(t *testing.T) {
	core, err := CORE()
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string][]int{"open": {0}, "sysopen": {0}, "opendir": {0}, "socket": {0}, "accept": {0}, "select": {0},
		"pipe": {0, 1}, "socketpair": {0, 1}, "read": {1}, "sysread": {1}, "recv": {1}, "ioctl": {2}, "fcntl": {2}, "delete": {0},
	}; !reflect.DeepEqual(core.Writes, want) {
		t.Errorf("Writes %v, want %v", core.Writes, want)
	}
	marked, errs := parse.DeclaredSignatures([]byte("package P;\nsub f :writes(x) (Scalar $x) Int;\n"))
	plain, plainErrs := parse.DeclaredSignatures([]byte("package P;\nsub f (Scalar $x) Int;\n"))
	if len(errs)+len(plainErrs) > 0 || len(plain) == 0 || !reflect.DeepEqual(marked, plain) {
		t.Errorf("RD reads %v %v with the mark and %v %v without", marked, errs, plain, plainErrs)
	}
	bad, err := ReadFacts([]byte("package P;\nsub f :writes(z) (Scalar $x) Int;\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(bad.Errors) != 1 || len(bad.Packages["P"].Writes) != 0 {
		t.Errorf(":writes(z): errors %v, writes %v; want one error and none read", bad.Errors, bad.Packages["P"].Writes)
	}
}

// TestCOREExtraArgs: CORE.tpm marks `:extra_args` the builtins perl 5.42.0 compiles with more arguments than their
// signature takes, which nothing else in their declaration says; internal/infer's TestBuiltinArityIsPerls holds the
// marks to perl. The mark changes nothing else: RD reads the same signature with it as without.
func TestCOREExtraArgs(t *testing.T) {
	core, err := CORE()
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]bool{"eval": true, "evalbytes": true, "goto": true, "not": true, "prototype": true, "scalar": true}; !maps.Equal(core.ExtraArgs, want) {
		t.Errorf("ExtraArgs %v, want %v", core.ExtraArgs, want)
	}
	marked, errs := parse.DeclaredSignatures([]byte("package P;\nsub f :extra_args (Int $x) Int;\n"))
	plain, plainErrs := parse.DeclaredSignatures([]byte("package P;\nsub f (Int $x) Int;\n"))
	if len(errs)+len(plainErrs) > 0 || len(plain) == 0 || !reflect.DeepEqual(marked, plain) {
		t.Errorf("RD reads %v %v with the mark and %v %v without", marked, errs, plain, plainErrs)
	}
}
