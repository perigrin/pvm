// ABOUTME: Tests for operator declarations in .tpm files: `sub + :infix(ADD) (Num $x, Num $y) Num;`.
// ABOUTME: Each declares its symbol, fixity, precedence class and typed signature.
package parse

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/lexer"
	"tamarou.com/pvm/internal/types"
)

// TestTpmOperatorDeclarationParses: RFC 0001 "Operator declarations". An
// operator is declared under its symbol with `:infix(CLASS)`, `:prefix` or
// `:postfix`, and its typed signature. A word operator is declared the same
// way. An unknown class is an error that names it.
func TestTpmOperatorDeclarationParses(t *testing.T) {
	src := "sub + :infix(ADD) (Num $x, Num $y) Num;\n" +
		"sub ! :prefix (Scalar $x) Boolean;\n" +
		"sub eq :infix(EQUALITY) (Str $x, Str $y) Boolean;\n"
	facts := readDeclaration([]byte(src), nil)
	if len(facts.errs) > 0 {
		t.Fatalf("errors: %v", facts.errs)
	}
	num := func(n string) types.Param { return types.Param{Name: n, Sigil: '$', Type: types.Num, Required: true} }
	str := func(n string) types.Param { return types.Param{Name: n, Sigil: '$', Type: types.Str, Required: true} }
	want := []operatorDecl{
		{name: "+", fixity: "infix", class: "ADD", sig: types.Signature{Params: []types.Param{num("x"), num("y")}, Returns: types.Num}},
		{name: "!", fixity: "prefix", sig: types.Signature{Params: []types.Param{{Name: "x", Sigil: '$', Type: types.Scalar, Required: true}}, Returns: types.Boolean}},
		{name: "eq", fixity: "infix", class: "EQUALITY", sig: types.Signature{Params: []types.Param{str("x"), str("y")}, Returns: types.Boolean}},
	}
	if !reflect.DeepEqual(facts.operators, want) {
		t.Errorf("operators:\n got %+v\nwant %+v", facts.operators, want)
	}
	// An operator is not a sub: it has no prototype, and no signature
	// under its name beside the subs'.
	for _, name := range []string{"+", "!", "eq"} {
		if p, ok := facts.protos[name]; ok {
			t.Errorf("%s recorded as a sub with prototype %q", name, p)
		}
		if s, ok := facts.signatures[name]; ok {
			t.Errorf("%s recorded as a sub signature %+v", name, s)
		}
	}

	// A keyword that is also an operator keeps both: `not` is a named
	// unary with a prototype and the prefix operator.
	both := readDeclaration([]byte("sub not (Scalar $x) Boolean;\nsub not :prefix (Scalar $x) Boolean;\n"), nil)
	if len(both.errs) > 0 || len(both.signatures["not"]) != 1 || len(both.operators) != 1 {
		t.Errorf("not: errors %v, sub signatures %+v, operators %+v", both.errs, both.signatures["not"], both.operators)
	}

	operatorRefuses(t, map[string]string{
		"sub + :infix(PLUS) (Num $x, Num $y) Num;\n": `sub +: unknown operator class "PLUS"`,
	})
}

// operatorRefuses reads each source as a `.tpm` and wants exactly the one
// error given for it, no operator recorded, and every byte still in the tree.
func operatorRefuses(t *testing.T, cases map[string]string) {
	t.Helper()
	for src, want := range cases {
		facts := readDeclaration([]byte(src), nil)
		if len(facts.errs) != 1 || facts.errs[0].Error() != want {
			t.Errorf("%q: got errors %v, want %q", src, facts.errs, want)
		}
		if len(facts.operators) > 0 {
			t.Errorf("%q: recorded %+v", src, facts.operators)
		}
		if root, _ := parseSource([]byte(src), nil, true); root.SourceText([]byte(src)) != src {
			t.Errorf("%q: round trip lost bytes", src)
		}
	}
}

// TestTpmOperatorFixityErrors: fixity is spelled one way. An infix operator
// may name its class, a prefix one names none, and a declaration has one
// fixity.
func TestTpmOperatorFixityErrors(t *testing.T) {
	operatorRefuses(t, map[string]string{
		"sub ! :prefix(ADD) (Scalar $x) Boolean;\n":         "sub !: :prefix takes no class",
		"sub + :infix(ADD) :prefix (Num $x, Num $y) Num;\n": "sub +: two fixities, :infix(ADD) and :prefix",
	})
}

// TestTpmOperatorArityMatchesFixity: an infix operator takes two operands
// and a prefix one takes one, so its signature has that many parameters.
func TestTpmOperatorArityMatchesFixity(t *testing.T) {
	operatorRefuses(t, map[string]string{
		"sub + :infix(ADD) (Num $x) Num;\n":       "sub +: :infix takes two operands, the signature has 1",
		"sub - :prefix (Num $x, Num $y) Num;\n":   "sub -: :prefix takes one operand, the signature has 2",
		"sub ++ :postfix (Num $x, Num $y) Num;\n": "sub ++: :postfix takes one operand, the signature has 2",
	})
}

// TestTpmOperatorAttributeAfterSignatureRefused: declaration order holds for
// operators as for subs (RFC 0001, "Declaration order: Perl's"): the
// attributes come before the signature.
func TestTpmOperatorAttributeAfterSignatureRefused(t *testing.T) {
	operatorRefuses(t, map[string]string{
		"sub + (Num $x, Num $y) :infix(ADD) Num;\n": "sub +: subroutine attributes must come before the signature",
	})
}

// TestOperatorSymbolOnlyInTpm: a symbol names an operator only in a `.tpm`.
// In perl, measured on 5.42.0, `sub + { 1 }` is "Illegal declaration of
// anonymous subroutine", and ordinary source declares nothing by it.
func TestOperatorSymbolOnlyInTpm(t *testing.T) {
	for _, src := range []string{"sub + { 1 }\n", "sub + :infix(ADD) (Num $x, Num $y) Num;\n"} {
		facts := readModule(Parse([]byte(src)))
		if len(facts.protos) > 0 || len(facts.operators) > 0 {
			t.Errorf("%q: ordinary source declared subs %v, operators %v", src, facts.protos, facts.operators)
		}
	}
}

// TestCoreOperatorClassCheckCatchesMismatch: a class is a relation, so one
// its operator's other relations contradict is a declaration error. `*`
// declared ADD while tighter than `+` would be tighter than its own level,
// and declared MUL it is not.
func TestCoreOperatorClassCheckCatchesMismatch(t *testing.T) {
	precedenceRefuses(t, map[string]string{
		"sub + :infix(ADD) :assoc(left) (Num $x, Num $y) Num;\n" +
			"sub * :infix(ADD) :tighter(+) :assoc(left) (Num $x, Num $y) Num;\n": "precedence relations form a cycle among +, *",
	})
	ok := "sub + :infix(ADD) :assoc(left) (Num $x, Num $y) Num;\n" +
		"sub * :infix(MUL) :tighter(+) :assoc(left) (Num $x, Num $y) Num;\n"
	if _, err := precedenceOrder(corePrecedenceDecls([]byte(ok), nil)); err != nil {
		t.Errorf("MUL: got %v, want none", err)
	}
}

// xpiClasses are XS::Parse::Infix's classes (XSParseInfix.h, XPI_CLS_*),
// spelled as RFC 0001 "Fixity and precedence" spells them.
var xpiClasses = []string{"LOW", "LOGICAL_OR_LOW", "LOGICAL_AND_LOW", "ASSIGN", "LOGICAL_OR", "LOGICAL_AND",
	"EQUALITY", "ORDERING", "RELATION", "ISA", "ADD", "MUL", "MATCHRE", "POW", "HIGH"}

// TestCoreClassesAreXPIs: `:infix(CLASS)` names XS::Parse::Infix's classes
// (RFC 0001, "Fixity and precedence") and, for the levels it classes no
// operator at, coreClasses, the ones a library may not name, so every class
// CORE.tpm names is one of them and a class added beside XS::Parse::Infix's
// is refused in a library or fails here.
func TestCoreClassesAreXPIs(t *testing.T) {
	want := slices.Sorted(slices.Values(slices.Concat(xpiClasses, slices.Collect(maps.Keys(coreClasses)))))
	if got := slices.Sorted(maps.Keys(classAnchors)); !reflect.DeepEqual(got, want) {
		t.Errorf("classAnchors are %v, want XS::Parse::Infix's and coreClasses, %v", got, want)
	}
	for _, op := range coreOperators(t) {
		if op.class != "" && !slices.Contains(want, op.class) {
			t.Errorf("sub %s: class %s is neither XS::Parse::Infix's nor in coreClasses", op.name, op.class)
		}
	}
}

// coreOperators reads CORE.tpm's operator declarations, failing the test on
// any error in the file.
func coreOperators(t *testing.T) []operatorDecl {
	t.Helper()
	src, ok := declaration("CORE")
	if !ok {
		t.Fatal("declarations/CORE.tpm is not embedded")
	}
	facts := readDeclaration(src, nil)
	if len(facts.errs) > 0 {
		t.Fatalf("CORE.tpm: %v", facts.errs)
	}
	return facts.operators
}

// TestCoreOperatorTypesMatchMeasured: CORE.tpm types perl's operators with
// the operand and result types below, measured on 5.42.0. `cmp` gives -1, 0
// or 1, and so does `<=>`, or undef when an operand is NaN; the predicates
// give perl's booleans; `&&`, `||`, `//`, `and`, `or` and `=` give an
// operand, and `^^`, `~~` and `^^=` perl's boolean; the string bitwise
// operators give a string, as the plain ones do of two strings; a compound assignment gives its left operand,
// holding what its operator gives; `,` and `=>` append in list context and
// give their right operand in scalar context. An operator that forks has a row for each candidate, its list
// candidate's keyed "(list)": the one whose return type answers list
// context (RFC 0001, "Context selects by return type"). A bit operator's candidate for two strings is keyed "(strings)":
// `"12" | "3"` is "32", where `12 | "3"` is 15.
//
// Arithmetic on Nums can leave Num, which excludes Inf and NaN, and its
// result says so: measured, `1e308*10` is Inf and `(-1)**0.5` is NaN
// (TestCoreArithmeticReturnsWhatPerlReturns).
//
// The rows are golden values, held here rather than read from anywhere
// else, so the declarations answer to them alone.
func TestCoreOperatorTypesMatchMeasured(t *testing.T) {
	type row struct {
		operands []types.Type
		result   types.Type
	}
	bin := func(l, r, res types.Type) row { return row{[]types.Type{l, r}, res} }
	un := func(o, res types.Type) row { return row{[]types.Type{o}, res} }
	N, S, I, B, A := types.Num, types.Str, types.Int, types.Boolean, types.Any
	want := map[string]row{
		"infix +": bin(N, N, N|types.Inf), "infix -": bin(N, N, N|types.Inf), "infix *": bin(N, N, N|types.Inf),
		"infix /": bin(N, N, N|types.Inf), "infix %": bin(N, N, N), "infix **": bin(N, N, N|types.NaN|types.Inf),

		"infix .": bin(S, S, S),

		"infix x (list)": bin(types.List, I, types.List), "infix x": bin(S, I, S),

		"infix ==": bin(N, N, B), "infix !=": bin(N, N, B), "infix <": bin(N, N, B),
		"infix >": bin(N, N, B), "infix <=": bin(N, N, B), "infix >=": bin(N, N, B),
		"infix <=>": bin(N, N, I|types.Undef),

		"infix eq": bin(S, S, B), "infix ne": bin(S, S, B), "infix lt": bin(S, S, B),
		"infix gt": bin(S, S, B), "infix le": bin(S, S, B), "infix ge": bin(S, S, B),
		"infix cmp": bin(S, S, I),

		"infix &&": bin(A, A, A), "infix ||": bin(A, A, A), "infix //": bin(A, A, A),
		"infix and": bin(A, A, A), "infix or": bin(A, A, A), "infix xor": bin(A, A, B),

		"infix &": bin(I, I, I), "infix |": bin(I, I, I), "infix ^": bin(I, I, I),
		"infix & (strings)": bin(S, S, S), "infix | (strings)": bin(S, S, S), "infix ^ (strings)": bin(S, S, S),
		"infix <<": bin(I, I, I), "infix >>": bin(I, I, I),

		"infix isa": bin(types.Scalar, S, B),

		"infix =~ (list)": bin(S, types.Regex, types.List), "infix =~": bin(S, types.Regex, B|S),
		"infix !~": bin(S, types.Regex, B),

		"infix =": bin(A, A, A),

		"infix .. (list)": bin(S, S, types.List), "infix ..": bin(A, A, S),
		"infix ... (list)": bin(S, S, types.List), "infix ...": bin(A, A, S),

		"prefix -": un(N, N), "prefix +": un(N, N), "prefix !": un(A, B),
		"prefix not": un(A, B), "prefix ~": un(I, I), "prefix ~ (strings)": un(S, S), `prefix \`: un(A, types.Ref),
		`prefix \ (list)`: un(types.List, types.List),

		// The file tests, measured on 5.42.0 over /etc/passwd, /etc, an empty file and a missing one: undef for a
		// missing file; -s the size, an IV, 0 when empty; -M, -A and -C the age in days, an NV; the rest booleans.
		// The operand is a name or a handle.
		"prefix -r": un(S|types.Glob, B|types.Undef), "prefix -w": un(S|types.Glob, B|types.Undef), "prefix -x": un(S|types.Glob, B|types.Undef), "prefix -o": un(S|types.Glob, B|types.Undef),
		"prefix -R": un(S|types.Glob, B|types.Undef), "prefix -W": un(S|types.Glob, B|types.Undef), "prefix -X": un(S|types.Glob, B|types.Undef), "prefix -O": un(S|types.Glob, B|types.Undef),
		"prefix -e": un(S|types.Glob, B|types.Undef), "prefix -z": un(S|types.Glob, B|types.Undef), "prefix -s": un(S|types.Glob, I|types.Undef), "prefix -f": un(S|types.Glob, B|types.Undef),
		"prefix -d": un(S|types.Glob, B|types.Undef), "prefix -l": un(S|types.Glob, B|types.Undef), "prefix -p": un(S|types.Glob, B|types.Undef), "prefix -S": un(S|types.Glob, B|types.Undef),
		"prefix -b": un(S|types.Glob, B|types.Undef), "prefix -c": un(S|types.Glob, B|types.Undef), "prefix -t": un(S|types.Glob, B|types.Undef), "prefix -u": un(S|types.Glob, B|types.Undef),
		"prefix -g": un(S|types.Glob, B|types.Undef), "prefix -k": un(S|types.Glob, B|types.Undef), "prefix -T": un(S|types.Glob, B|types.Undef), "prefix -B": un(S|types.Glob, B|types.Undef),
		"prefix -M": un(S|types.Glob, N|types.Undef), "prefix -A": un(S|types.Glob, N|types.Undef), "prefix -C": un(S|types.Glob, N|types.Undef),

		"prefix ++": un(types.Scalar, S), "prefix --": un(types.Scalar, N|types.NaN|types.Inf),
		"postfix ++": un(types.Scalar, B|S|types.DualVar|types.Ref), "postfix --": un(types.Scalar, types.Scalar),

		"infix ^^": bin(A, A, B), "infix ~~": bin(A, A, B),
		"infix &.": bin(S, S, S), "infix |.": bin(S, S, S), "infix ^.": bin(S, S, S), "prefix ~.": un(S, S),

		"infix +=": bin(types.Scalar, N, N|types.Inf), "infix -=": bin(types.Scalar, N, N|types.Inf),
		"infix *=": bin(types.Scalar, N, N|types.Inf), "infix /=": bin(types.Scalar, N, N|types.Inf),
		"infix **=": bin(types.Scalar, N, N|types.NaN|types.Inf), "infix %=": bin(types.Scalar, N, N),
		"infix .=": bin(types.Scalar, S, S), "infix x=": bin(types.Scalar, I, S),
		"infix &=": bin(types.Scalar, I, I), "infix |=": bin(types.Scalar, I, I), "infix ^=": bin(types.Scalar, I, I),
		"infix &= (strings)": bin(types.Scalar, S, S), "infix |= (strings)": bin(types.Scalar, S, S), "infix ^= (strings)": bin(types.Scalar, S, S),
		"infix <<=": bin(types.Scalar, I, I), "infix >>=": bin(types.Scalar, I, I),
		"infix &.=": bin(types.Scalar, S, S), "infix |.=": bin(types.Scalar, S, S), "infix ^.=": bin(types.Scalar, S, S),
		"infix &&=": bin(types.Scalar, types.Scalar, types.Scalar), "infix ||=": bin(types.Scalar, types.Scalar, types.Scalar),
		"infix //=": bin(types.Scalar, types.Scalar, types.Scalar), "infix ^^=": bin(types.Scalar, types.Scalar, B),

		"infix , (list)": bin(types.List, types.List, types.List), "infix ,": bin(types.Scalar, types.Scalar, types.Scalar),
		"infix => (list)": bin(types.List, types.List, types.List), "infix =>": bin(types.Scalar, types.Scalar, types.Scalar),

		// Not a measurement: this restates perigrin's ruling on ->'s line (RFC 0001, the 2026-12-11 amendment;
		// "Add a row restating it (Recommended)"). Its right side is a subscript, a call or a method's name,
		// which perl coerces to no type, so there is nothing to measure.
		"infix ->": bin(types.Ref|S, types.CodeRef|S, types.List),
	}
	got := map[string]row{}
	for _, op := range coreOperators(t) {
		r := row{result: op.sig.Returns}
		for _, p := range op.sig.Params {
			r.operands = append(r.operands, p.Type)
		}
		key := op.fixity + " " + op.name
		if op.multi && op.sig.Returns&(types.Array|types.Hash) != 0 {
			key += " (list)"
		}
		if op.multi && op.sig.Returns == S && op.sig.Params[len(op.sig.Params)-1].Type == S {
			key += " (strings)"
		}
		if _, dup := got[key]; dup {
			t.Errorf("%s: declared twice", key)
		}
		got[key] = r
	}
	for key, w := range want {
		g, ok := got[key]
		if !ok {
			t.Errorf("%s: not declared in CORE.tpm", key)
			continue
		}
		if !reflect.DeepEqual(g, w) {
			t.Errorf("%s: CORE.tpm declares %v -> %v, measured %v -> %v", key, g.operands, g.result, w.operands, w.result)
		}
	}
	for key := range got {
		if _, ok := want[key]; !ok {
			t.Errorf("%s: declared in CORE.tpm with no measured row", key)
		}
	}
}

// TestCoreArithmeticReturnsWhatPerlReturns: a numeric operator or builtin's
// operands are Num, which excludes Inf and NaN, but its result is what perl
// returns for them (perigrin, 2026-10-07; the paper's [Plus] rule types the
// operands through Num and the result only as a number). Measured on 5.42.0
// with finite operands, Inf and -Inf alike being the lattice's unsigned Inf.
// `+`, `-`, `*` and `/` overflow but never give NaN: `1e308 + 1e308`,
// `-1e308 - 1e308`, `-1e308 * 10` and `1e308 / 1e-308` are Inf or -Inf, and
// x/0 dies "Illegal division by zero". `**` gives both: `10 ** 400` and
// `0 ** -1` are Inf, `(-10) ** 401` -Inf, `(-1) ** 0.5` and `(-8) ** (1/3)`
// NaN. `%` is finite, `1e308 % 7` being 3 and `7.5 % -1e308` -1e308, and a
// modulus truncating to 0 dies "Illegal modulus zero". Prefix `-` of 1e308 is
// -1e308, and prefix `+` is its operand. exp(1000) is Inf. hex("f" x 256)
// and oct("7" x 400) are Inf, with an overflow warning, and returned. The
// rest stay finite: abs(-1e308), int(-1e308), sqrt(1e308), log(5e-324),
// sin(1e308), cos(-1e308), atan2(1e308, 1e-308), atan2(0, 0), rand(1e308)
// and rand(-1e308); sqrt(-1), log(0) and log(-1) die, which is no value.
func TestCoreArithmeticReturnsWhatPerlReturns(t *testing.T) {
	returns := func(sigs []types.Signature) []types.Type {
		var out []types.Type
		for _, s := range sigs {
			out = append(out, s.Returns)
		}
		return out
	}
	N, I := types.Num, types.Int
	operators := map[string]types.Type{
		"+": N | types.Inf, "-": N | types.Inf, "*": N | types.Inf, "/": N | types.Inf,
		"**": N | types.NaN | types.Inf, "%": N,
	}
	for op, want := range operators {
		sigs := CoreOperator(op, "infix")
		if len(sigs) != 1 || sigs[0].Returns != want {
			t.Errorf("infix %s: CORE.tpm declares results %v, measured %v", op, returns(sigs), want)
		}
	}
	for _, op := range []string{"-", "+"} {
		if sigs := CoreOperator(op, "prefix"); len(sigs) != 1 || sigs[0].Returns != N {
			t.Errorf("prefix %s: CORE.tpm declares results %v, measured Num", op, returns(sigs))
		}
	}
	builtins := map[string]types.Type{
		"exp": N | types.Inf, "hex": I | types.Inf, "oct": I | types.Inf,
		"abs": N, "int": I, "sqrt": N, "log": N, "sin": N, "cos": N, "atan2": N, "rand": N,
	}
	for name, want := range builtins {
		sigs := CoreBuiltin(name)
		if len(sigs) != 1 || sigs[0].Returns != want {
			t.Errorf("%s: CORE.tpm declares results %v, measured %v", name, returns(sigs), want)
		}
	}
}

// TestCoreOperatorClassesMatchPrecedence: each infix operator CORE.tpm
// declares with a class binds, in the parser, as the operator its class
// stands for: `/`, declared MUL, as `*`.
func TestCoreOperatorClassesMatchPrecedence(t *testing.T) {
	coreShapes()
	n := 0
	for _, op := range coreOperators(t) {
		anchor := classAnchors[op.class]
		if op.fixity != "infix" || anchor == "" {
			continue
		}
		n++
		if infix[op.name] != infix[anchor] {
			t.Errorf("sub %s: class %s, and it binds as %+v where %s binds as %+v", op.name, op.class, infix[op.name], anchor, infix[anchor])
		}
	}
	if n == 0 {
		t.Error("CORE.tpm declares no classed infix operator")
	}
}

// coreCandidates are CORE.tpm's declarations of the operator sym with the
// given fixity, in the order the file states them.
func coreCandidates(t *testing.T, fixity, sym string) []operatorDecl {
	t.Helper()
	var out []operatorDecl
	for _, op := range coreOperators(t) {
		if op.fixity == fixity && op.name == sym {
			out = append(out, op)
		}
	}
	return out
}

// TestCoreRangeIsContextMulti: RFC 0001 "Operators that fork". `..` is a
// range in list context and a flip-flop in scalar context, so CORE.tpm
// declares it as a multi whose return types fork on context, and `...`
// likewise. Measured on
// 5.42.0: `my @l = ("a".."c")` is `a b c` and `(1.7..3.2)` is `1 2 3`; in
// scalar context `/x/ .. /y/` over `a x b c y d` gives "", "1", "2", "3",
// "4E0", "", each a string. `...` gives the same in both.
func TestCoreRangeIsContextMulti(t *testing.T) {
	param := func(n string, ty types.Type) types.Param {
		return types.Param{Name: n, Sigil: '$', Type: ty, Required: true}
	}
	for _, sym := range []string{"..", "..."} {
		want := []operatorDecl{
			{name: sym, fixity: "infix", class: "RANGE", multi: true, sig: types.Signature{
				Params: []types.Param{param("x", types.Str), param("y", types.Str)}, Returns: types.List}},
			{name: sym, fixity: "infix", class: "RANGE", multi: true, sig: types.Signature{
				Params: []types.Param{param("x", types.Any), param("y", types.Any)}, Returns: types.Str}},
		}
		// Their level is RANGE, anchored at `..`, whose first candidate
		// states the level's relation and associativity.
		if sym == ".." {
			want[0].tighter, want[0].assoc = []string{"="}, "nonassoc"
		}
		if got := coreCandidates(t, "infix", sym); !reflect.DeepEqual(got, want) {
			t.Errorf("%s:\n got %+v\nwant %+v", sym, got, want)
		}
	}
}

// TestCoreRepeatIsShapeMulti: RFC 0001 "Operators that fork". `x` repeats
// a list only when its left operand is parenthesised and the call is in
// list context, so CORE.tpm declares two MUL candidates, `(LIST) x N` for
// list context and `EXPR x N` for any. Measured on 5.42.0: `my @l = (1,2)
// x 2` is `1 2 1 2`; `my $x = (1,2) x 2`, `my @l = @a x 2` and `"ab" x 2`
// are strings, `22`, `22` and `abab`. The List operand is one operand, a
// parenthesised list its comma flattens, so `x`'s `@` parameter may come
// first (TestCommaIsTheFinalListException).
func TestCoreRepeatIsShapeMulti(t *testing.T) {
	want := []operatorDecl{
		{name: "x", fixity: "infix", class: "MUL", multi: true, sig: types.Signature{
			Params: []types.Param{
				{Name: "l", Sigil: '@', Type: types.List},
				{Name: "n", Sigil: '$', Type: types.Int, Required: true},
			},
			Returns: types.List}},
		{name: "x", fixity: "infix", class: "MUL", multi: true, sig: types.Signature{
			Params: []types.Param{
				{Name: "s", Sigil: '$', Type: types.Str, Required: true},
				{Name: "n", Sigil: '$', Type: types.Int, Required: true},
			},
			Returns: types.Str}},
	}
	if got := coreCandidates(t, "infix", "x"); !reflect.DeepEqual(got, want) {
		t.Errorf("x:\n got %+v\nwant %+v", got, want)
	}
}

// TestCommaIsTheFinalListException: a List parameter takes every remaining
// argument, so nothing may follow it -- except in the operators whose comma
// does the flattening (perigrin, 2026-10-08): `,`, `=>` its quoting form,
// and `x`, whose left operand is a list its comma flattens. Measured on
// 5.42.0, `(@a, 3)` with `@a = (1, 2)` is 3 elements and `(1, (2, 3))` 3,
// so no operand of `,` is distinguishable from its flattening. Any other
// operator, and any sub, with a non-final List parameter is refused.
func TestCommaIsTheFinalListException(t *testing.T) {
	for _, src := range []string{
		"sub , :infix (List @l, List @r) List;\n",
		"sub => :infix (List @l, List @r) List;\n",
		"sub x :infix(MUL) (List @l, Int $n) List;\n",
	} {
		if facts := readDeclaration([]byte(src), nil); len(facts.errs) > 0 || len(facts.operators) != 1 {
			t.Errorf("%q: errors %v, operators %+v", src, facts.errs, facts.operators)
		}
	}
	operatorRefuses(t, map[string]string{
		"sub + :infix(ADD) (List @l, Int $n) List;\n": `sub +: List parameter @l is not last; a single array followed by more parameters is Array \@l`,
		"sub f (List @l, Int $n) List;\n":             `sub f: List parameter @l is not last; a single array followed by more parameters is Array \@l`,
	})
}

// TestCoreMatchIsContextMulti: `=~` forks on context. Measured on 5.42.0,
// in list context `("ab" =~ qr/(a)(b)/)` is the captures `a b`, a match
// with none is `(1)` or `()`, and `s///g` is its count. In scalar context
// a match is perl's boolean, `s///g` and `tr///` a count (3), and `s///r`
// and `tr///r` the new string ("baa"): a Boolean or a Str.
func TestCoreMatchIsContextMulti(t *testing.T) {
	params := []types.Param{
		{Name: "x", Sigil: '$', Type: types.Str, Required: true},
		{Name: "y", Sigil: '$', Type: types.Regex, Required: true},
	}
	want := []operatorDecl{
		{name: "=~", fixity: "infix", class: "MATCHRE", multi: true, tighter: []string{"*"}, assoc: "left", sig: types.Signature{
			Params: params, Returns: types.List}},
		{name: "=~", fixity: "infix", class: "MATCHRE", multi: true, sig: types.Signature{
			Params: params, Returns: types.Boolean | types.Str}},
	}
	if got := coreCandidates(t, "infix", "=~"); !reflect.DeepEqual(got, want) {
		t.Errorf("=~:\n got %+v\nwant %+v", got, want)
	}
}

// TestCoreRefgenIsShapeMulti: `\` forks on a parenthesis as `x` does.
// Measured on 5.42.0, `my @r = \(1,2,3)` and `my @r = \(@a)` are three
// SCALAR references, while `my @r = \@a` is one ARRAY reference, and
// `my $r = \(1,2,3)` is a reference to the 3.
func TestCoreRefgenIsShapeMulti(t *testing.T) {
	want := []operatorDecl{
		{name: `\`, fixity: "prefix", multi: true, equiv: []string{"!"}, sig: types.Signature{
			Params:  []types.Param{{Name: "l", Sigil: '@', Type: types.List}},
			Returns: types.List}},
		{name: `\`, fixity: "prefix", multi: true, sig: types.Signature{
			Params:  []types.Param{{Name: "x", Sigil: '$', Type: types.Any, Required: true}},
			Returns: types.Ref}},
	}
	if got := coreCandidates(t, "prefix", `\`); !reflect.DeepEqual(got, want) {
		t.Errorf(`\:`+"\n got %+v\nwant %+v", got, want)
	}
}

// TestCoreDeclaresIncDec: `++` and `--` are each prefix and postfix, in one
// level perlop's table makes `nonassoc` and puts above `**`, on an aliased
// scalar: perl refuses `++1`, "Can't modify constant item in preincrement".
// Measured on 5.42.0, the operand is any scalar: undef, a number, a string,
// a reference. Prefix `++` gives the new value: a number, or a string's
// magic increment ("aa" is "ab", "Az" "Ba", "zz" "aaa", "a9" "b0"), Str
// covering both. Prefix `--` has no string magic: "aa" is -1, and "inf"
// Inf and "nan" NaN. Postfix gives the old value, but postfix `++` gives 0
// for undef where postfix `--` gives undef.
func TestCoreDeclaresIncDec(t *testing.T) {
	operand := []types.Param{{Name: "x", Sigil: '$', Type: types.Scalar, Required: true, Alias: true}}
	want := map[[2]string][]operatorDecl{
		{"prefix", "++"}: {{name: "++", fixity: "prefix", tighter: []string{"**"}, assoc: "nonassoc",
			sig: types.Signature{Params: operand, Returns: types.Str}}},
		{"prefix", "--"}: {{name: "--", fixity: "prefix", equiv: []string{"++"},
			sig: types.Signature{Params: operand, Returns: types.Num | types.NaN | types.Inf}}},
		{"postfix", "++"}: {{name: "++", fixity: "postfix", equiv: []string{"++"},
			sig: types.Signature{Params: operand, Returns: types.Boolean | types.Str | types.DualVar | types.Ref}}},
		{"postfix", "--"}: {{name: "--", fixity: "postfix", equiv: []string{"++"},
			sig: types.Signature{Params: operand, Returns: types.Scalar}}},
	}
	for key, w := range want {
		if got := coreCandidates(t, key[0], key[1]); !reflect.DeepEqual(got, w) {
			t.Errorf("%s %s:\n got %+v\nwant %+v", key[0], key[1], got, w)
		}
	}
	for _, op := range undeclaredOperators {
		if op.name == "++" || op.name == "--" {
			t.Errorf("undeclaredOperators still places %s %s", op.fixity, op.name)
		}
	}
}

// TestCoreDeclaresArrow: CORE.tpm declares `->` (RFC 0001, the 2026-12-11
// amendment), so the stopgap no longer places it. Measured on 5.42.0, `->`
// is left associative, tighter than `++` (`++$x->[0]` increments the
// element) and looser than the terms. Its class is CORE.tpm's ARROW, and
// its types are perigrin's ruling, not a measurement: a reference or a
// string (a class-method call's invocant) on the left, a code reference or a
// method's name on the right, and a List.
func TestCoreDeclaresArrow(t *testing.T) {
	want := []operatorDecl{{name: "->", fixity: "infix", class: "ARROW", tighter: []string{"++"}, assoc: "left",
		sig: types.Signature{Params: []types.Param{
			{Name: "x", Sigil: '$', Type: types.Ref | types.Str, Required: true},
			{Name: "y", Sigil: '$', Type: types.CodeRef | types.Str, Required: true}},
			Returns: types.List}}}
	if got := coreCandidates(t, "infix", "->"); !reflect.DeepEqual(got, want) {
		t.Errorf("->:\n got %+v\nwant %+v", got, want)
	}
	if !coreClasses["ARROW"] || classAnchors["ARROW"] != "->" {
		t.Errorf("ARROW: coreClasses %v, anchor %q; want a CORE-only class anchored at ->", coreClasses["ARROW"], classAnchors["ARROW"])
	}
	for _, op := range undeclaredOperators {
		if op.name == "->" {
			t.Errorf("undeclaredOperators still places %s %s", op.fixity, op.name)
		}
	}
}

// TestCoreDeclaresRemainingInfix: perlop's operators past the plain ones.
// Measured on 5.42.0: `^^` is 5.40's logical xor, in `||`'s level, and
// gives perl's boolean (builtin::is_bool) for any operands. The string
// bitwise operators, under `use feature 'bitwise'`, take their operands as
// strings and give a string -- `3 &. 5` is "1" -- in their numeric forms'
// levels, and `~.` is `~`'s. Smartmatch `~~` is in `==`'s level, does not chain, and gives
// perl's boolean; it warns nothing on 5.42 without `use v5.42`, whose bundle
// turns the smartmatch feature off and makes `1 ~~ 1` a syntax error. Each
// compound assignment is in `=`'s level, its left operand an aliased scalar
// -- `1 += 2` is "Can't modify constant item in addition (+)", `@a x= 3`
// "Can't modify private array in repeat (x)" -- and its result is that
// scalar, `\($x += 1)` aliasing $x, holding what its operator gives. The
// logical ones take their right operand in scalar context: `$x ||= (4, 5)`
// is 5.
func TestCoreDeclaresRemainingInfix(t *testing.T) {
	param := func(n string, ty types.Type) types.Param {
		return types.Param{Name: n, Sigil: '$', Type: ty, Required: true}
	}
	pair := func(l, r types.Type) []types.Param { return []types.Param{param("x", l), param("y", r)} }
	want := map[[2]string][]operatorDecl{
		{"infix", "^^"}: {{name: "^^", fixity: "infix", class: "LOGICAL_OR",
			sig: types.Signature{Params: pair(types.Any, types.Any), Returns: types.Boolean}}},
		{"infix", "&."}: {{name: "&.", fixity: "infix", class: "BITAND",
			sig: types.Signature{Params: pair(types.Str, types.Str), Returns: types.Str}}},
		{"infix", "|."}: {{name: "|.", fixity: "infix", class: "BITOR",
			sig: types.Signature{Params: pair(types.Str, types.Str), Returns: types.Str}}},
		{"infix", "^."}: {{name: "^.", fixity: "infix", class: "BITOR",
			sig: types.Signature{Params: pair(types.Str, types.Str), Returns: types.Str}}},
		{"prefix", "~."}: {{name: "~.", fixity: "prefix", equiv: []string{"!"},
			sig: types.Signature{Params: []types.Param{param("x", types.Str)}, Returns: types.Str}}},
		{"infix", "~~"}: {{name: "~~", fixity: "infix", class: "EQUALITY", assoc: "nonassoc",
			sig: types.Signature{Params: pair(types.Any, types.Any), Returns: types.Boolean}}},
	}
	aliased := types.Param{Name: "x", Sigil: '$', Type: types.Scalar, Required: true, Alias: true}
	for _, c := range []struct {
		ops           []string
		right, result types.Type
	}{
		{[]string{"+=", "-=", "*=", "/="}, types.Num, types.Num | types.Inf},
		{[]string{"**="}, types.Num, types.Num | types.NaN | types.Inf},
		{[]string{"%="}, types.Num, types.Num},
		{[]string{".=", "&.=", "|.=", "^.="}, types.Str, types.Str},
		{[]string{"x="}, types.Int, types.Str},
		{[]string{"&=", "|=", "^=", "<<=", ">>="}, types.Int, types.Int},
		{[]string{"&&=", "||=", "//="}, types.Scalar, types.Scalar},
		{[]string{"^^="}, types.Scalar, types.Boolean},
	} {
		for _, op := range c.ops {
			want[[2]string{"infix", op}] = []operatorDecl{{name: op, fixity: "infix", class: "ASSIGN",
				sig: types.Signature{Params: []types.Param{aliased, param("y", c.right)}, Returns: c.result}}}
		}
	}
	for _, op := range []string{"&=", "|=", "^="} { // of two strings, the string: `$x = "12"; $x |= "3"` is "32"
		num := want[[2]string{"infix", op}][0]
		num.multi = true
		str := num
		str.sig = types.Signature{Params: []types.Param{aliased, param("y", types.Str)}, Returns: types.Str}
		want[[2]string{"infix", op}] = []operatorDecl{num, str}
	}
	for key, w := range want {
		if got := coreCandidates(t, key[0], key[1]); !reflect.DeepEqual(got, w) {
			t.Errorf("%s %s:\n got %+v\nwant %+v", key[0], key[1], got, w)
		}
	}
	for _, op := range undeclaredOperators {
		if _, ok := want[[2]string{op.fixity, op.name}]; ok {
			t.Errorf("undeclaredOperators still places %s %s", op.fixity, op.name)
		}
	}
}

// TestCoreDeclaresComma: `,` is perlop's `left , =>` row, between `=` and
// a rightward list operator, and forks on context (perigrin, 2026-10-08).
// Measured on 5.42.0: in list context it appends, `(@a, 3)` with `@a =
// (1, 2)` being 3 elements and `(1, (2, 3))` 3; in scalar context it
// evaluates its left and gives its right, `my $x = (4, 5)` being 5 with a
// "Useless use of a constant" warning. `=>` is the same operator, `(4 =>
// 5)` being 5 too, but reads its left operand as a word
// (TestFatCommaAutoquotes).
func TestCoreDeclaresComma(t *testing.T) {
	param := func(n string, sigil byte, ty types.Type, required bool) types.Param {
		return types.Param{Name: n, Sigil: sigil, Type: ty, Required: required}
	}
	// A bare word on `=>`'s left becomes a Str, which List admits; any
	// other left operand is a list, `(@a => 3)` being 3 elements.
	listLHS := types.Param{Name: "lhs", Sigil: '@', Type: types.List, Bareword: true}
	scalarLHS := types.Param{Name: "lhs", Sigil: '$', Type: types.Scalar, Required: true, Bareword: true}
	want := map[string][]operatorDecl{
		",": {
			{name: ",", fixity: "infix", class: "COMMA", multi: true, looser: []string{"="}, assoc: "left", sig: types.Signature{
				Params: []types.Param{param("l", '@', types.List, false), param("r", '@', types.List, false)}, Returns: types.List}},
			{name: ",", fixity: "infix", class: "COMMA", multi: true, sig: types.Signature{
				Params: []types.Param{param("l", '$', types.Scalar, true), param("r", '$', types.Scalar, true)}, Returns: types.Scalar}},
		},
		"=>": {
			{name: "=>", fixity: "infix", class: "COMMA", multi: true, sig: types.Signature{
				Params: []types.Param{listLHS, param("rhs", '@', types.List, false)}, Returns: types.List}},
			{name: "=>", fixity: "infix", class: "COMMA", multi: true, sig: types.Signature{
				Params: []types.Param{scalarLHS, param("rhs", '$', types.Scalar, true)}, Returns: types.Scalar}},
		},
	}
	for sym, w := range want {
		if got := coreCandidates(t, "infix", sym); !reflect.DeepEqual(got, w) {
			t.Errorf("%s:\n got %+v\nwant %+v", sym, got, w)
		}
	}
}

// TestFatCommaAutoquotes: `=>` reads the bareword to its left as a word,
// because CORE.tpm's `=>` takes `List @lhs :bareword` -- a parser hint that
// the operand is a word and not an expression, its type saying what the
// word becomes. Measured on 5.42.0 under strict, with `sub foo { "CALLED"
// }`: `(foo => 1)` gives "foo" where `(foo, 1)` gives "CALLED", `(time =>
// 1)` "time", `(s => 1)` "s", and `(nosuch => 1)` "nosuch" where `(nosuch,
// 1)` is "Bareword not allowed while strict subs". The lexer quotes
// through the operators it is given, and a parse gives it CORE.tpm's.
func TestFatCommaAutoquotes(t *testing.T) {
	for _, sym := range []string{"=>", ","} {
		for _, op := range coreCandidates(t, "infix", sym) {
			if got := op.sig.Params[0].Bareword; got != (sym == "=>") {
				t.Errorf("%s's left operand :bareword is %v", sym, got)
			}
		}
	}
	if got := coreBarewordOperators(); !slices.Equal(got, []string{"=>"}) {
		t.Errorf("CORE.tpm's :bareword operators are %v, want [=>]", got)
	}

	// The lexer reads `s` as a word before an operator it is told reads
	// one, and as a substitution before any other; `-e` likewise as a
	// word or as a file test.
	tokenAt := func(src string, ops []string, at string) string {
		i := strings.Index(src, at)
		for _, tok := range lexer.TokenizeBarewords([]byte(src), ops) {
			if tok.Start == i {
				return fmt.Sprintf("%v %q", tok.Kind, src[tok.Start:tok.End])
			}
		}
		return "none"
	}
	for _, c := range []struct {
		src, at string
		ops     []string
		want    string
	}{
		{"my %h = (s => 1);", "s", []string{"=>"}, `Word "s"`},
		{"my %h = (s => 1);", "s", nil, `UnknownRest "s => 1);"`},
		{"my %h = (-e => 1);", "-e", []string{"=>"}, `Operator "-"`},
		{"my %h = (-e => 1);", "-e", nil, `Operator "-e"`},
	} {
		if got := tokenAt(c.src, c.ops, c.at); got != c.want {
			t.Errorf("%q with :bareword operators %v: %s is %s, want %s", c.src, c.ops, c.at, got, c.want)
		}
	}

	// A parse reads with CORE.tpm's: the word before `=>` is quoted, a
	// declared sub's name and a builtin's alike, and the one before `,` is
	// a call.
	root := Parse([]byte("sub foo { 'CALLED' } my @a = (foo => 1, time => 2, s => 3, nosuch => 4, foo, 5);"))
	var words []string
	var walk func(n *Node)
	walk = func(n *Node) {
		if n.Kind == Call && n.Fat {
			words = append(words, n.Text)
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(root)
	if want := []string{"foo", "time", "s", "nosuch"}; !slices.Equal(words, want) {
		t.Errorf("quoted words %v, want %v", words, want)
	}
}

// TestLexerBarewordOperatorsAreCores: the operators the lexer reads a word
// before when no CORE.tpm has been read -- CORE.tpm's own read, and a
// caller of lexer.Tokenize -- are CORE.tpm's `:bareword` ones.
func TestLexerBarewordOperatorsAreCores(t *testing.T) {
	if !slices.Equal(lexer.BarewordOperators, coreBarewordOperators()) {
		t.Errorf("lexer.BarewordOperators is %v, CORE.tpm's %v", lexer.BarewordOperators, coreBarewordOperators())
	}
}

// TestCOREReadsWithoutTypedErrors: RD's reader reads the shipped CORE.tpm with no typed error, so no attribute it
// states is dropped, and derives a precedence order from it, the order derivePowers panics without.
func TestCOREReadsWithoutTypedErrors(t *testing.T) {
	src, ok := declaration("CORE")
	if !ok {
		t.Fatal("declarations/CORE.tpm is not embedded")
	}
	p := newParser(src, nil, true)
	p.buildingCore = true
	facts := readDeclarationWith(p)
	if len(facts.errs) > 0 {
		t.Fatalf("CORE.tpm: %v", facts.errs)
	}
	decls := precedenceDeclsOf(facts, deriveShapes(protoTable(facts), facts.signatures))
	if _, err := deriveBindingPowers(slices.Concat(decls, undeclaredOperators)); err != nil {
		t.Errorf("CORE.tpm derives no order: %v", err)
	}
}
