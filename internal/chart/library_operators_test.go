// ABOUTME: Tests library-declared infix operators read as perl's PLUGIN_* terminals where a use brings them into scope.
// ABOUTME: The fixture testdata/libops/declarations/My/Ops.tpm declares one in each of perl's eleven buckets and one between two.

package chart

import (
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/parse"
)

// libopsScope is src's Scope with the libops fixture modules declared and nothing else loadable, as the ratchet's
// chartScope converts the chart's loader's: each import and library operator from its position, and each no of a
// module switching its operators off from its own.
func libopsScope(t *testing.T, src string) forest.Scope {
	t.Helper()
	t.Cleanup(parse.OverlayDeclarations(os.DirFS("testdata/libops")))
	res := load.Load([]byte(src))
	var scope forest.Scope
	for _, d := range res.Decls {
		scope.Imports = append(scope.Imports, forest.Import{Name: d.Name, Prototype: d.Prototype,
			PrototypeKnown: d.PrototypeKnown, Lexical: d.Lexical, Pos: d.Pos, Package: d.Package})
	}
	for _, op := range res.Operators {
		scope.LibraryOperators = append(scope.LibraryOperators, forest.LibraryOperator{Name: op.Name, Level: op.Level,
			Pos: op.Pos, Off: op.Off})
	}
	return scope
}

// rdScope is RD's scope over root, src's tree, in the chart's types, as cmd/ratchet's rdScope converts it: the imports
// file-wide, each at position 0 keyed by name as parse.Imports keys it, and each library operator from the end of the
// statement starting at its From (forest.StatementEnd), placed by RD's binding powers against grammar.PlugopAnchors'.
func rdScope(t *testing.T, src []byte, root *parse.Node) forest.Scope {
	t.Helper()
	var scope forest.Scope
	imports := parse.Imports(root)
	for _, name := range slices.Sorted(maps.Keys(imports)) {
		im := imports[name]
		scope.Imports = append(scope.Imports, forest.Import{Name: name, Prototype: im.Prototype,
			PrototypeKnown: im.PrototypeKnown, Local: im.Local})
	}
	ops := parse.LibraryOperators(root)
	if len(ops) == 0 {
		return scope
	}
	tab, err := committed()
	if err != nil {
		t.Fatal(err)
	}
	anchors := map[string]int{}
	for _, a := range grammar.PlugopAnchors() {
		if info, ok := parse.InfixInfo(a); ok {
			anchors[a] = info.BP
		}
	}
	for _, op := range ops {
		scope.LibraryOperators = append(scope.LibraryOperators, forest.LibraryOperator{Name: op.Name,
			Pos: forest.StatementEnd(tab, src, op.From), Level: grammar.LibraryLevel{Class: op.Class, Level: op.Info.BP, Anchors: anchors}})
	}
	return scope
}

// grouping is src's one derivation under its scope with every binary operator's operands parenthesized, "refused"
// where forest.Parse refuses it, or "ambiguous" where more than one derivation is left.
func grouping(t *testing.T, src string) string {
	t.Helper()
	tab, err := committed()
	if err != nil {
		t.Fatal(err)
	}
	f, _ := forest.Parse(tab, []byte(src), libopsScope(t, src))
	if f == nil {
		return "refused"
	}
	trees, _ := f.Derivations(f.Root, 2)
	if len(trees) != 1 {
		return "ambiguous"
	}
	s, _ := lex.Lex([]byte(src), tab.Tokens)
	var render func(tr *forest.Tree) string
	render = func(tr *forest.Tree) string {
		if len(tr.Kids) == 0 {
			if tr.To == tr.From || !tab.Symbols[tr.Sym].Terminal {
				return "" // the slipper's ;, or an empty rule
			}
			r := s.Raw[s.Tokens[tr.From].Index]
			return src[r.Start:r.End]
		}
		var parts []string
		for _, k := range tr.Kids {
			if p := render(k); p != "" {
				parts = append(parts, p)
			}
		}
		k := tr.Kids
		if len(k) == 3 && len(k[1].Kids) == 0 && tab.Symbols[k[1].Sym].Terminal && len(k[0].Kids) > 0 && len(k[2].Kids) > 0 {
			return "(" + strings.Join(parts, " ") + ")"
		}
		return strings.Join(parts, " ")
	}
	return render(trees[0])
}

// TestLibraryOperatorsAsPerl: with My::Ops in scope each of its operators groups at the bucket toke.c's
// tokentype_for_plugop gives its level, against the core operators either side; before its use, or with no use, it is
// refused, as perl -c refuses a word or an unknown character where an operator is expected.
func TestLibraryOperatorsAsPerl(t *testing.T) {
	const use = "use My::Ops; "
	for src, want := range map[string]string{
		"1 lowop 2 or 3;":        "((1 lowop 2) or 3)", // perly.y's termbinop: a term each side
		"$x lowop $y = 3;":       "($x lowop ($y = 3))",
		"1 orlow 2 and 3;":       "(1 orlow (2 and 3))",
		"1 or 2 orlow 3;":        "((1 or 2) orlow 3)",
		"1 or 2 andlow 3;":       "(1 or (2 andlow 3))",
		"$x andlow $y = 3;":      "($x andlow ($y = 3))",
		"1 and $x assign 2;":     "(1 and ($x assign 2))",
		"$x assign $y || 1;":     "($x assign ($y || 1))",
		"$x assign $y assign 1;": "($x assign ($y assign 1))",
		"$x = 1 oror 2;":         "($x = (1 oror 2))",
		"1 oror 2 && 3;":         "(1 oror (2 && 3))",
		"1 || 2 andand 3;":       "(1 || (2 andand 3))",
		"1 andand 2 | 3;":        "(1 andand (2 | 3))",
		"1 == 2 same 3;":         "(1 == (2 same 3))",
		"1 same 2 + 3;":          "(1 same (2 + 3))",
		"1 plus 2 * 3;":          "(1 plus (2 * 3))",
		"1 * 2 plus 3;":          "((1 * 2) plus 3)",
		"1 plus 2 + 3;":          "((1 plus 2) + 3)",
		"1 + 2 mul 3;":           "(1 + (2 mul 3))",
		"1 mul 2 ** 3;":          "(1 mul (2 ** 3))",
		"1 * 2 pow 3;":           "(1 * (2 pow 3))",
		"1 pow 2 pow 3;":         "(1 pow (2 pow 3))",
		"1 ** 2 high 3;":         "(1 ** (2 high 3))",
		"1 plus 2 plus 3;":       "((1 plus 2) plus 3)",
		"1 ⊕ 2 ⊕ 3;":             "((1 ⊕ 2) ⊕ 3)",
		"1 * 2 plus 3 + 4;":      "(((1 * 2) plus 3) + 4)",
		"1 * 2 ⊕ 3 + 4;":         "(((1 * 2) ⊕ 3) + 4)",
		"$a ⊕ $b ** 2;":          "($a ⊕ ($b ** 2))",
		"1 CORE 2;":              "(1 CORE 2)", // a word a class names (PRIVATEREF), still a plugin's: yyl_keylookup
		// The parity limit: recursive descent places ⊕ between + and *, so it groups (1 ⊕ (2 * 3)) there; perl has no
		// bucket between, and tokentype_for_plugop's <= puts it at PLUGIN_MUL_OP, so it groups ((1 ⊕ 2) * 3) here.
		"1 ⊕ 2 * 3;":     "((1 ⊕ 2) * 3)",
		"1 + 2 ⊕ 3 * 4;": "(1 + ((2 ⊕ 3) * 4))",
		// The parity limit at LOW: recursive descent groups ($a lowop ($b or $c)).
		"$a lowop $b or $c;": "(($a lowop $b) or $c)",
		// The parity limit at =='s level (EQUALITY, ORDERING, :equiv(==)): recursive descent groups (($a < $b) same $c).
		"$a < $b same $c;": "($a < ($b same $c))",
	} {
		if got := grouping(t, use+src); !strings.Contains(got, want) {
			t.Errorf("%q: got %s, want %s", use+src, got, want)
		}
	}
	for _, src := range []string{
		"1 plus 2;", "1 ⊕ 2;", "1 plus 2; use My::Ops;", "use My::Ops; 1 nosuch 2;",
		"use My::Ops; 1 plus;", "use My::Ops; plus 2;",
		"use My::Ops; 1 lowop 2 lowop 3;", // %nonassoc
		// BEGIN runs the import at the use's ;, so the operator is not in scope inside its own use.
		"use My::Ops (1 plus 2);", "use My::Ops 1 plus 2;", "BEGIN { require My::Ops; My::Ops->import; 1 plus 2 }",
		// Recursive descent accepts these at =='s level; PLUGIN_REL_OP and PLUGIN_HIGH_OP are %nonassoc in perly.y.
		"use My::Ops; $a same $b < $c;", "use My::Ops; 1 same 2 same 3;", "use My::Ops; 1 high 2 high 3;",
	} {
		if got := grouping(t, src); got != "refused" {
			t.Errorf("%q: got %s, want refused", src, got)
		}
	}
}

// TestLibraryOperatorsLimits pins what the chart accepts and perl -c refuses under an XS module registering My::Ops's
// operators, each a stated shortcut: its verdict changes only with the shortcut.
func TestLibraryOperatorsLimits(t *testing.T) {
	for src, want := range map[string]string{
		// shortcut in perly.go: a library operator's word reads as one only where an operator is expected, where
		// toke.c asks the plugin about every word.
		"use My::Ops; my $x = plus;": "(my $x = plus)",
		"use My::Ops; foo(plus);":    "foo ( plus )",
		"use My::Ops; print plus;":   "print plus",
		// shortcut in perly.go: a library operator spelled as a keyword reads as the keyword.
		"use My::Ops; print 1 plus 2;": "print (1 plus 2)",
	} {
		if got := grouping(t, src); got == "refused" || !strings.Contains(got, want) {
			t.Errorf("%q: got %s, want %s", src, got, want)
		}
	}
}

// TestLibraryOperatorsLeaveCoreOperators: a core operator's token admits no PLUGIN_* terminal, whether or not a library
// operator is in scope, and its grouping is perl's under My::Ops.
func TestLibraryOperatorsLeaveCoreOperators(t *testing.T) {
	tab, err := committed()
	if err != nil {
		t.Fatal(err)
	}
	const core = "$x = 1 + 2 * 3 ** 4 x 5 . 6 eq 7 == 8 < 9 lt 10 && 11 || 12 // 13 and 14 or 15 xor 16 | 17 & 18 << 19 =~ 20 .. 21 cmp 22 <=> 23;"
	for _, src := range []string{core, "use My::Ops; " + core, "$x x= 2;", "use My::Ops; $x x= 2;"} {
		s, _ := lex.Lex([]byte(src), tab.Tokens)
		for _, tok := range s.Tokens {
			for _, id := range tab.TerminalSets[tok.TerminalSet] {
				if name := tab.Symbols[id].Name; strings.HasPrefix(name, "PLUGIN_") {
					r := s.Raw[tok.Index]
					t.Errorf("%q: %q admits %s", src, src[r.Start:r.End], name)
				}
			}
		}
	}
	if got, want := grouping(t, "use My::Ops; 1 + 2 * 3;"), "(1 + (2 * 3))"; !strings.Contains(got, want) {
		t.Errorf("1 + 2 * 3 under My::Ops: got %s, want %s", got, want)
	}
}

// TestLibraryOperatorsWithoutDeclaration: a use of a module that cannot be loaded, or that declares no infix operator,
// brings in no PLUGIN_* reading and does not panic; a sub of the operator's name is a call, which perl -c refuses there.
func TestLibraryOperatorsWithoutDeclaration(t *testing.T) {
	for _, src := range []string{
		"use No::Such::Module; 1 plus 2;", "use My::Plain; 1 plus 2;", "sub plus {} 1 plus 2;", "use My::Ops (); 1 plus 2;",
		"use My::Ops ();\n1 ⊕ 2;",
	} {
		if got := grouping(t, src); got != "refused" {
			t.Errorf("%q: got %s, want refused", src, got)
		}
	}
	if got := grouping(t, "use My::Plain; plus 1, 2;"); got == "refused" {
		t.Error("use My::Plain; plus 1, 2; is refused: My::Plain's plus is a call")
	}
}

// TestLibraryOperatorScopeEnds: a library operator is a %^H hint, lexical from the end of its use to the end of the
// scope enclosing it (K12: "} isn't the only scope end"), and a no naming its module switches it off from its own
// position ("`no` is a positional off"), until a later use brings it back. Each refused row is refused by perl 5.42.0
// as `trim 1` is after `{ use builtin qw(trim); }`, `sub f { ... }` or `if (1) { ... }` ("Number found where operator
// expected"), and as a word where an operator is expected is.
func TestLibraryOperatorScopeEnds(t *testing.T) {
	for _, src := range []string{
		"{ use My::Ops; } 1 plus 2;",
		"sub f { use My::Ops; } 1 plus 2;",
		"if (1) { use My::Ops; } 1 plus 2;",
		"use My::Ops; { no My::Ops; 1 plus 2; }",
		"use My::Ops; no My::Ops; 1 plus 2;",
	} {
		if got := grouping(t, src); got != "refused" {
			t.Errorf("%q: got %s, want refused", src, got)
		}
	}
	for src, want := range map[string]string{
		"{ use My::Ops; 1 plus 2; }":                      "(1 plus 2)",
		"{ use My::Ops; { 1 plus 2; } }":                  "(1 plus 2)",
		"{ use My::Ops; { 1 } 1 plus 2; }":                "(1 plus 2)",
		"use My::Ops; { 1 plus 2; }":                      "(1 plus 2)",
		"use My::Ops; no My::Ops; use My::Ops; 1 plus 2;": "(1 plus 2)",
	} {
		if got := grouping(t, src); !strings.Contains(got, want) {
			t.Errorf("%q: got %s, want %s", src, got, want)
		}
	}
}

// TestLibraryOperatorStringEvalScope: a string eval's use is compiled at run time, in the eval's own scope, so what it
// brings in ends with the eval and never reaches the code after it, as on perl 5.42.0 `eval q{use builtin qw(trim);};
// trim 1;` is "Number found where operator expected". The operator is accepted after a use outside the eval. It guards
// the loader's not reading a string eval's use: the eval's end is no scope end scopeEnds knows, which holds only while
// that use stays unread.
func TestLibraryOperatorStringEvalScope(t *testing.T) {
	for _, src := range []string{`eval q{use My::Ops;}; 1 plus 2;`, `eval "use My::Ops; 1"; 1 plus 2;`} {
		if got := grouping(t, src); got != "refused" {
			t.Errorf("%q: got %s, want refused", src, got)
		}
	}
	if got, want := grouping(t, `eval q{1}; use My::Ops; 1 plus 2;`), "(1 plus 2)"; !strings.Contains(got, want) {
		t.Errorf("after the eval: got %s, want %s", got, want)
	}
}

// TestLibraryOperatorNoEndsAtBlock: a no is itself a %^H change, so it ends with the block it is in, and the operator
// its block switched off is back after the }, as on perl 5.42.0 `use feature "say"; { no feature "say"; } say 1;`
// is accepted and `say 1` inside the block is not.
func TestLibraryOperatorNoEndsAtBlock(t *testing.T) {
	if got, want := grouping(t, "use My::Ops; { no My::Ops; } 1 plus 2;"), "(1 plus 2)"; !strings.Contains(got, want) {
		t.Errorf("got %s, want %s", got, want)
	}
	if got := grouping(t, "use My::Ops; { no My::Ops; 1 plus 2; } 1 plus 2;"); got != "refused" {
		t.Errorf("inside the no's block: got %s, want refused", got)
	}
}

// TestLibraryOperatorNoOtherModuleKeepsOperator: a no names a module, and only that module's unimport runs, so a no of
// a module declaring no plus, My::Plain, leaves My::Ops's plus in scope; the no of My::Ops itself is the control.
func TestLibraryOperatorNoOtherModuleKeepsOperator(t *testing.T) {
	if got, want := grouping(t, "use My::Ops; no My::Plain; 1 plus 2;"), "(1 plus 2)"; !strings.Contains(got, want) {
		t.Errorf("got %s, want %s", got, want)
	}
	if got := grouping(t, "use My::Ops; no My::Ops; 1 plus 2;"); got != "refused" {
		t.Errorf("the control: got %s, want refused", got)
	}
}

// TestLibraryOperatorPackageBlockEnds: a package NAME { } block is a block, so the operator its use brings in ends at
// its }, as on perl 5.42.0 `package P { use builtin qw(trim); } trim 1;` is refused.
func TestLibraryOperatorPackageBlockEnds(t *testing.T) {
	if got := grouping(t, "package P { use My::Ops; } 1 plus 2;"); got != "refused" {
		t.Errorf("got %s, want refused", got)
	}
	if got, want := grouping(t, "package P { use My::Ops; 1 plus 2; }"), "(1 plus 2)"; !strings.Contains(got, want) {
		t.Errorf("inside the block: got %s, want %s", got, want)
	}
}

// TestLibraryOperatorPackageStatementNotScopeEnd: a package NAME; statement changes the package, not the lexical
// scope, and %^H is no package's, as on perl 5.42.0 `use builtin qw(trim); package Q; trim 1;` is accepted.
func TestLibraryOperatorPackageStatementNotScopeEnd(t *testing.T) {
	if got, want := grouping(t, "use My::Ops; package Q; 1 plus 2;"), "(1 plus 2)"; !strings.Contains(got, want) {
		t.Errorf("got %s, want %s", got, want)
	}
}
