// ABOUTME: Tests AnalyzeNode, inference over the chart's consumer API: readings, trivia, parentheses, damage, CORE.tpm.
// ABOUTME: Also what it may import, that every grammar rule has a rule, and the ported rules against the old tests' expectations.

package infer_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"hash/fnv"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/chart/tpm"
	"tamarou.com/pvm/internal/infer"
	ptypes "tamarou.com/pvm/internal/types"
)

// committedGrammar is the committed grammar, perly.y's, that the embedded tables are built from.
var committedGrammar = sync.OnceValues(func() (*grammar.Grammar, error) {
	g, _, err := grammar.Committed()
	return g, err
})

// nodeSPPF parses src with the chart, under the loader's scope as a consumer does, and is its SPPF; it fails the test
// where the chart refuses src.
func nodeSPPF(t testing.TB, src string) *cst.SPPF {
	t.Helper()
	s, ref, err := cst.Parse([]byte(src), load.Load([]byte(src)).Scope())
	if err != nil {
		t.Fatal(err)
	}
	if s == nil {
		t.Fatalf("%q refused: %+v", src, ref)
	}
	return s
}

// nodeInfer runs AnalyzeNode over root, the parse of src.
func nodeInfer[N cst.Node[N]](t testing.TB, root N, src string, opts infer.Options) *infer.NodeAnalysis {
	t.Helper()
	res, err := infer.AnalyzeNode(root, []byte(src), opts)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// analyzeNode parses src and runs AnalyzeNode over its SPPF.
func analyzeNode(t testing.TB, src string) (*infer.NodeAnalysis, cst.SPPFNode) {
	t.Helper()
	root := nodeSPPF(t, src).Root()
	return nodeInfer(t, root, src, infer.Options{}), root
}

// preorder is every node under root, each once, root first, through every reading.
func preorder[N cst.Node[N]](root N) []N {
	seen := map[cst.ID]bool{}
	var out []N
	var walk func(n N)
	walk = func(n N) {
		if seen[n.ID()] {
			return
		}
		seen[n.ID()] = true
		out = append(out, n)
		for r := range n.Readings() {
			for i := range n.Children(r) {
				walk(n.Child(r, i))
			}
		}
	}
	walk(root)
	return out
}

// nodeText is the first node, in pre-order and so outermost first, whose bytes are text.
func nodeText[N cst.Node[N]](t testing.TB, root N, src, text string) N {
	t.Helper()
	for _, n := range preorder(root) {
		if sp := n.Span(); src[sp.Start:sp.End] == text {
			return n
		}
	}
	t.Fatalf("%q: no node is %q", src, text)
	var none N
	return none
}

// typeText is the type of the first node whose bytes are text.
func typeText(t testing.TB, res *infer.NodeAnalysis, root cst.SPPFNode, src, text string) ptypes.Type {
	t.Helper()
	return res.Types[nodeText(t, root, src, text).ID()]
}

// typeAt is the type of the innermost node with readings that starts at off, as the old tests' at reads one.
func typeAt(res *infer.NodeAnalysis, root cst.SPPFNode, off int) (ptypes.Type, bool) {
	var found cst.SPPFNode
	ok := false
	for _, n := range preorder(root) {
		if n.Span().Start == off && n.Readings() > 0 {
			if _, typed := res.Types[n.ID()]; typed {
				found, ok = n, true
			}
		}
	}
	if !ok {
		return ptypes.Unknown, false
	}
	return res.Types[found.ID()], true
}

// marked is an SPPF read with the node of symbol term over at marked Damaged, as error recovery marks one.
type marked struct {
	n  cst.SPPFNode
	at cst.Span
}

func (m marked) Symbol() string    { return m.n.Symbol() }
func (m marked) Span() cst.Span    { return m.n.Span() }
func (m marked) ID() cst.ID        { return m.n.ID() }
func (m marked) Readings() int     { return m.n.Readings() }
func (m marked) Rule(r int) string { return m.n.Rule(r) }
func (m marked) Children(r int) int {
	return m.n.Children(r)
}
func (m marked) Child(r, i int) marked { return marked{m.n.Child(r, i), m.at} }
func (m marked) Marks() cst.Marks {
	if m.n.Symbol() == "term" && m.n.Span() == m.at {
		return m.n.Marks() | cst.Damaged
	}
	return m.n.Marks()
}

// built is a node of a parse a test builds by hand, for what the walk does at a node with two readings. A parse still
// leaves one at `print($fh -1)`, but only through a reading perl 5.42.0 does not take (`-MO=Deparse,-p` gives
// `print($fh (-1))`), a known limit of the chart, and a test resting on it would break when that is fixed. A node two
// readings share is one *built.
type built struct {
	sym   string
	span  cst.Span
	rules []string
	kids  [][]*built
}

func (b *built) Symbol() string { return b.sym }
func (b *built) Span() cst.Span { return b.span }
func (b *built) ID() cst.ID {
	h := fnv.New32a()
	h.Write([]byte(b.sym))
	return cst.ID{Sym: int32(h.Sum32() >> 1), Start: int32(b.span.Start), End: int32(b.span.End)}
}
func (b *built) Marks() cst.Marks      { return 0 }
func (b *built) Readings() int         { return len(b.rules) }
func (b *built) Rule(r int) string     { return b.rules[r] }
func (b *built) Children(r int) int    { return len(b.kids[r]) }
func (b *built) Child(r, i int) *built { return b.kids[r][i] }
func leaf(sym string, start, end int) *built {
	return &built{sym: sym, span: cst.Span{Start: start, End: end}}
}

// node is a node of one reading, by rule, over its children's bytes.
func node(rule string, kids ...*built) *built {
	lhs, _, _ := strings.Cut(rule, " ::=")
	return &built{sym: lhs, span: cst.Span{Start: kids[0].span.Start, End: kids[len(kids)-1].span.End},
		rules: []string{rule}, kids: [][]*built{kids}}
}

// printFhMinusOne is `print $fh -1` followed by `, ` and tail where tail is not nil, at byte 0, with the two readings
// perl's grammar allows it: the list `$fh - 1`, which perl 5.42.0 does not take, and the handle $fh with the list `-1`.
// tail is one node both readings hold.
func printFhMinusOne(tail *built) *built {
	lstop, one := leaf("LSTOP", 0, 5), node("term ::= THING", leaf("THING", 11, 12))
	scalar := node("scalar ::= PERLY_DOLLAR", leaf("PERLY_DOLLAR", 6, 9))
	minus := node("listexpr ::= term", node("term ::= termbinop",
		node("termbinop ::= term ADDOP term", node("term ::= scalar", scalar), leaf("ADDOP", 10, 11), one)))
	negate := node("listexpr ::= term", node("term ::= termunop",
		node("termunop ::= PERLY_MINUS term", leaf("PERLY_MINUS", 10, 11), one)))
	if tail != nil {
		comma := leaf("PERLY_COMMA", 12, 13)
		minus = node("listexpr ::= listexpr PERLY_COMMA term", minus, comma, tail)
		negate = node("listexpr ::= listexpr PERLY_COMMA term", negate, comma, tail)
	}
	list := node("listop ::= LSTOP optlistexpr", lstop, node("optlistexpr ::= listexpr", minus))
	handle := node("listop ::= LSTOP indirob listexpr", lstop, node("indirob ::= scalar", scalar), negate)
	list.rules = append(list.rules, handle.rules...)
	list.kids = append(list.kids, handle.kids...)
	return list
}

// TestNodeInferTypesEachReading: at a node with two readings, each is typed. `print $fh -1`, built with the list
// `$fh - 1` and the handle $fh with `-1` as its readings, has its subtraction typed in the first and its negation in
// the second.
func TestNodeInferTypesEachReading(t *testing.T) {
	src := "print $fh -1"
	call := printFhMinusOne(nil)
	res := nodeInfer(t, call, src, infer.Options{})
	if got := res.Readings[call.ID()]; len(got) != 2 || slices.Contains(got, ptypes.Unknown) {
		t.Errorf("%q: the readings' types are %v, want one known type per reading", src, got)
	}
	if got := res.Types[nodeText(t, call, src, "$fh -1").ID()]; got != ptypes.Num|ptypes.Inf {
		t.Errorf("%q: the first reading's `$fh -1` is %v, want %v", src, got, ptypes.Num|ptypes.Inf)
	}
	if got := res.Types[nodeText(t, call, src, "-1").ID()]; got != ptypes.Int {
		t.Errorf("%q: the second reading's `-1` is %v, want Int", src, got)
	}
}

// TestNodeInferDropsTriviaKeepsParens: whitespace, comments and POD change no type, no typed node spans trivia at its
// ends, and a term in parentheses carries the fact where the same term without them does not.
func TestNodeInferDropsTriviaKeepsParens(t *testing.T) {
	plain := "my $x=(1+2);my $y=$x+3;"
	spaced := "# lead\nmy $x = ( 1 + 2 ) ; # tail\n\n=pod\n\nignored $z + 1\n\n=cut\n\nmy $y = $x # mid\n  + 3;\n"
	typed := func(src string) []string {
		res, root := analyzeNode(t, src)
		var out []string
		for _, n := range preorder(root) {
			typ, ok := res.Types[n.ID()]
			if !ok {
				continue
			}
			text := src[n.Span().Start:n.Span().End]
			if text != strings.TrimSpace(text) || strings.HasPrefix(text, "#") {
				t.Errorf("%q: %s %q is typed and starts or ends in trivia", src, n.Symbol(), text)
			}
			out = append(out, n.Symbol()+" "+typ.String())
		}
		return out
	}
	if a, b := typed(plain), typed(spaced); !slices.Equal(a, b) {
		t.Errorf("trivia changed the types:\n%q: %v\n%q: %v", plain, a, spaced, b)
	}
	res, root := analyzeNode(t, spaced)
	if !res.Parens[nodeText(t, root, spaced, "( 1 + 2 )").ID()] {
		t.Errorf("%q: `( 1 + 2 )` carries no parentheses", spaced)
	}
	if res.Parens[nodeText(t, root, spaced, "1 + 2").ID()] {
		t.Errorf("%q: `1 + 2` carries parentheses", spaced)
	}
}

// TestNodeInferDamagedIsAny: a damaged node is typed Any, and nothing inside it is typed: it is opaque.
func TestNodeInferDamagedIsAny(t *testing.T) {
	src := "my $y = \"abc\" + 1;\n"
	root := nodeSPPF(t, src).Root()
	at := nodeText(t, root, src, "\"abc\" + 1").Span()
	m := marked{root, at}
	res := nodeInfer(t, m, src, infer.Options{})
	inside := 0
	for _, n := range preorder(m) {
		sp := n.Span()
		if sp == at && n.Marks()&cst.Damaged != 0 {
			if got := res.Types[n.ID()]; got != ptypes.Any {
				t.Errorf("%q: the damaged %s is %v, want Any", src, n.Symbol(), got)
			}
			continue
		}
		if sp.Start >= at.Start && sp.End <= at.End && sp != at {
			inside++
			if typ, ok := res.Types[n.ID()]; ok {
				t.Errorf("%q: %s %q inside the damage is typed %v", src, n.Symbol(), src[sp.Start:sp.End], typ)
			}
		}
	}
	if inside == 0 {
		t.Fatalf("%q: the damaged term holds no node", src)
	}
}

// TestNodeInferNoDiagnosticsInsideDamage: a diagnostic the walk makes inside a region is not made once the region is
// damaged. The control, undamaged, reports `"abc"` where `+` expects a number, as perl 5.42.0 -w warns `Argument
// "abc" isn't numeric`.
func TestNodeInferNoDiagnosticsInsideDamage(t *testing.T) {
	src := "my $y = \"abc\" + 1;\n"
	root := nodeSPPF(t, src).Root()
	at := nodeText(t, root, src, "\"abc\" + 1").Span()
	within := func(ds []infer.Diagnostic) int {
		k := 0
		for _, d := range ds {
			if int(d.StartByte) >= at.Start && int(d.EndByte) <= at.End {
				k++
			}
		}
		return k
	}
	if k := within(nodeInfer(t, root, src, infer.Options{}).Diagnostics); k == 0 {
		t.Fatalf("%q: the control reports nothing inside %v", src, at)
	}
	if ds := nodeInfer(t, marked{root, at}, src, infer.Options{}).Diagnostics; within(ds) != 0 {
		t.Errorf("%q: diagnostics inside the damage: %v", src, ds)
	}
}

// TestNodeInferCoreTablesFromTpm: operators and builtins are typed from CORE.tpm as tpm.CORE reads it, and no file of
// the walk keeps a table of builtins, of operators or of the subs a module's .tpm declares of its own.
func TestNodeInferCoreTablesFromTpm(t *testing.T) {
	core, err := tpm.CORE()
	if err != nil {
		t.Fatal(err)
	}
	declared := func(op, fixity string) ptypes.Type {
		out := ptypes.Unknown
		for _, o := range core.Operators {
			if o.Name == op && o.Fixity == fixity {
				out = ptypes.Join(out, o.Sig.Returns)
			}
		}
		return out
	}
	for _, c := range []struct{ src, text, op string }{
		{"1 + 2;", "1 + 2", "+"},
		{"1 . 2;", "1 . 2", "."},
		{"1 == 2;", "1 == 2", "=="},
		{"1 lt 2;", "1 lt 2", "lt"},
		{"1 << 2;", "1 << 2", "<<"},
	} {
		res, root := analyzeNode(t, c.src)
		if got, want := typeText(t, res, root, c.src, c.text), declared(c.op, "infix"); got != want || want == ptypes.Unknown {
			t.Errorf("%q: %v, want CORE.tpm's %s, %v", c.src, got, c.op, want)
		}
	}
	res, root := analyzeNode(t, "!1;")
	if got, want := typeText(t, res, root, "!1;", "!1"), declared("!", "prefix"); got != want {
		t.Errorf("!1: %v, want CORE.tpm's !, %v", got, want)
	}
	for _, c := range []struct{ src, text, name string }{
		{"length 'ab';", "length 'ab'", "length"},
		{"time;", "time", "time"},
		{"my @a; push @a, 1;", "push @a, 1", "push"},
	} {
		want := ptypes.Unknown
		for _, s := range core.Signatures[c.name] {
			want = ptypes.Join(want, s.Returns)
		}
		res, root := analyzeNode(t, c.src)
		if got := typeText(t, res, root, c.src, c.text); got == ptypes.Unknown || !ptypes.IsSubtype(got, want) {
			t.Errorf("%q: %v, want a choice among CORE.tpm's %s returns, %v", c.src, got, c.name, want)
		}
	}

	// These conditions list builtins still. shortcut: CORE.tpm has no mark for what they ask; when it has, a condition
	// that goes must go from here too.
	left := []string{"[defined exists]", "[eval sort]", "[pop shift]"}
	for _, table := range coreNameTables(t, core, inferFiles(t)) {
		if i := slices.IndexFunc(left, func(names string) bool { return strings.HasSuffix(table, ": "+names) }); i >= 0 {
			left = slices.Delete(left, i, i+1)
			continue
		}
		t.Error(table)
	}
	modules := moduleNames(t)
	for _, name := range []string{"stderr", "stdin", "stdout"} {
		delete(modules.Signatures, name) // mainHandles names perl's handles, not the subs a module has of those names
	}
	for _, name := range []string{"bootstrap", "bootstrap_inherit"} {
		delete(modules.Signatures, name) // xsLoaders asks who loads C code, which a .tpm does not say
	}
	for _, table := range coreNameTables(t, modules, inferFiles(t)) {
		t.Error(table)
	}
	if len(left) > 0 {
		t.Errorf("no condition lists %v: take it from the list here", left)
	}
	bad := filepath.Join(t.TempDir(), "bad.go")
	src := "package p\n\nvar a = []string{\"push\", \"shift\"}\n\nfunc f(s string) int {\n\tswitch s {\n\tcase \"push\", \"shift\":\n\t\treturn 1\n" +
		"\tcase \"push\":\n\t}\n\tif s == \"\" || (s == \"push\" || s == \"shift\") || s == \"x y\" {\n\t}\n\treturn 0\n}\n"
	if err := os.WriteFile(bad, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := coreNameTables(t, core, []string{bad}); len(got) != 3 {
		t.Errorf("a literal, a case arm and a condition of two builtins and a case arm of one: found %v, want the first three", got)
	}
	src = "package p\n\nvar g = map[string]int{\"blessed\": 1, \"reftype\": 2}\n"
	if err := os.WriteFile(bad, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := coreNameTables(t, modules, []string{bad}); len(got) != 1 {
		t.Errorf("a table of two of Scalar::Util's subs: found %v, want it", got)
	}
}

// moduleNames is a package that declares each sub any shipped .tpm but CORE.tpm does, for coreNameTables.
func moduleNames(t *testing.T) *tpm.Package {
	t.Helper()
	all := &tpm.Package{Signatures: map[string][]ptypes.Signature{}}
	err := filepath.WalkDir("../parse/declarations", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".tpm" || d.Name() == "CORE.tpm" {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		f, err := tpm.ReadFacts(src)
		if err != nil {
			return err
		}
		for _, p := range f.Packages {
			for name := range p.Protos {
				all.Signatures[name] = nil
			}
			for name := range p.Signatures {
				all.Signatures[name] = nil
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// coreNameTables is each table of names kept beside CORE.tpm, core, in files, Go sources of any package: a composite
// literal that holds two or more names of its builtins or operators, and a case arm or a condition, `name ==
// "pop" || name == "shift"`, that lists two or more of its builtins. A case arm of operators is not one: `case "||", "//":` is what the code does with them.
func coreNameTables(t *testing.T, core *tpm.Package, files []string) []string {
	t.Helper()
	names, builtins := map[string]bool{}, map[string]bool{}
	for name := range core.Signatures {
		names[name], builtins[name] = true, true
	}
	for _, o := range core.Operators {
		names[o.Name] = true
	}
	for _, sigil := range []string{"$", "@", "%", "&", "*"} {
		delete(names, sigil) // a sigil names a variable's kind, not the operator spelled the same
	}
	var out []string
	fs := token.NewFileSet()
	for _, file := range files {
		f, err := parser.ParseFile(fs, file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			var list []ast.Expr
			listed := names
			switch n := n.(type) {
			case *ast.CompositeLit:
				list = []ast.Expr{n}
			case *ast.CaseClause:
				list, listed = n.List, builtins
			case *ast.BinaryExpr:
				if n.Op != token.LOR {
					return true
				}
				listed = builtins
				ast.Inspect(n, func(n ast.Node) bool {
					if eq, ok := n.(*ast.BinaryExpr); ok && eq.Op == token.EQL {
						list = append(list, eq.Y)
					}
					return true
				})
			}
			var hits []string
			for _, e := range list {
				ast.Inspect(e, func(n ast.Node) bool {
					if s, ok := n.(*ast.BasicLit); ok && s.Kind == token.STRING {
						if v, err := strconv.Unquote(s.Value); err == nil && listed[v] {
							hits = append(hits, v)
						}
					}
					return true
				})
			}
			if len(hits) >= 2 {
				out = append(out, fmt.Sprintf("%s: a table of a .tpm's names beside the .tpm: %v", fs.Position(n.Pos()), hits))
				return false // what is inside is part of it
			}
			return true
		})
	}
	return out
}

// inferFiles is every non-test file of package infer.
func inferFiles(t testing.TB) []string {
	t.Helper()
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	out := slices.DeleteFunc(paths, func(p string) bool { return strings.HasSuffix(p, "_test.go") })
	if !slices.Contains(out, "node.go") {
		t.Fatalf("node.go is not in %v", out)
	}
	return out
}

// TestNodeInferImportsNoLowerOrRD: no file of infer imports RD's parser. The walk over RD's lowered tree is gone, and
// its package with it.
func TestNodeInferImportsNoLowerOrRD(t *testing.T) {
	fs := token.NewFileSet()
	for _, p := range inferFiles(t) {
		f, err := parser.ParseFile(fs, p, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			if path, _ := strconv.Unquote(imp.Path.Value); path == "tamarou.com/pvm/internal/parse" {
				t.Errorf("%s imports %s", p, path)
			}
		}
	}
}

// TestNodeInferImportsOnlyAPI: the walk imports no chart internal: it reads the parse through cst.Node alone.
func TestNodeInferImportsOnlyAPI(t *testing.T) {
	fs := token.NewFileSet()
	for _, p := range inferFiles(t) {
		f, err := parser.ParseFile(fs, p, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			for _, internal := range []string{"forest", "lex", "recognize"} {
				prefix := "tamarou.com/pvm/internal/chart/" + internal
				if path == prefix || strings.HasPrefix(path, prefix+"/") {
					t.Errorf("%s imports %s", p, path)
				}
			}
		}
	}
}

// TestNodeInferCoversEveryGrammarRule: every rule of the committed grammar has a rule in the walk or is listed with
// why not, and no listed rule is one the grammar lacks.
func TestNodeInferCoversEveryGrammarRule(t *testing.T) {
	g, err := committedGrammar()
	if err != nil {
		t.Fatal(err)
	}
	rules := map[string]bool{}
	for _, name := range grammar.RuleKeys(g) {
		text, _, _ := strings.Cut(name, " #")
		text = strings.TrimSpace(text)
		rules[text] = true
		_, unported := infer.NodeUnported[text]
		switch {
		case infer.NodeRuleKinds[text] && unported:
			t.Errorf("%s: both typed and listed", text)
		case !infer.NodeRuleKinds[text] && !unported:
			t.Errorf("%s: neither typed nor listed with a reason", text)
		case unported && infer.NodeUnported[text] == "":
			t.Errorf("%s: listed with no reason", text)
		}
	}
	for text := range infer.NodeRuleKinds {
		if !rules[text] {
			t.Errorf("%s: typed, but no rule of the committed grammar", text)
		}
	}
	for text := range infer.NodeUnported {
		if !rules[text] {
			t.Errorf("%s: listed, but no rule of the committed grammar", text)
		}
	}
}

// TestNodeInferSharedSubtreeDiagnosedOnce: `"abc" + 1` is one node both readings of the built print hold, and what
// it reports is reported once.
func TestNodeInferSharedSubtreeDiagnosedOnce(t *testing.T) {
	src := "print $fh -1, \"abc\" + 1"
	shared := node("term ::= termbinop", node("termbinop ::= term ADDOP term",
		node("term ::= THING", leaf("THING", 14, 19)), leaf("ADDOP", 20, 21), node("term ::= THING", leaf("THING", 22, 23))))
	call := printFhMinusOne(shared)
	res := nodeInfer(t, call, src, infer.Options{})
	for r := range 2 {
		holds := false
		for i := range call.Children(r) {
			for _, n := range preorder(call.Child(r, i)) {
				holds = holds || n == shared
			}
		}
		if !holds {
			t.Fatalf("%q: reading %d does not hold `\"abc\" + 1`", src, r)
		}
	}
	at := strings.Index(src, "\"abc\"")
	k := 0
	for _, d := range res.Diagnostics {
		if int(d.StartByte) == at {
			k++
		}
	}
	if k != 1 {
		t.Errorf("%q: %d diagnostics at `\"abc\"`, want 1: %v", src, k, res.Diagnostics)
	}
}

// TestNodeInferParensDecideListAssignment: parentheses on the left make an assignment a list assignment, as perl
// 5.42.0 reads it: `my ($x) = @a` is @a's first element and `my $y = @a` its count.
func TestNodeInferParensDecideListAssignment(t *testing.T) {
	src := "my @a = (\"p\", \"q\");\nmy ($x) = @a;\nmy $y = @a;\n"
	res, _ := analyzeNode(t, src)
	for name, want := range map[string]ptypes.Type{"$x": ptypes.Str, "$y": ptypes.Int} {
		sym, ok := res.Symbols.Lookup(name)
		if !ok {
			t.Fatalf("%q: %s is not declared", src, name)
		}
		if sym.Type != want {
			t.Errorf("%q: %s is %v, want %v", src, name, sym.Type, want)
		}
	}
}

// TestNodeInferLeftDecidesListAssignment: a slice or a list on the left takes the elements of the right, and a scalar or
// one element its count. perl 5.42.0 gives $e a HASH reference in the first four and 2 in the others; a type that does
// not say which is not wrong.
func TestNodeInferLeftDecidesListAssignment(t *testing.T) {
	for src, want := range map[string]ptypes.Type{
		`my $e; ($e) = @n;`:                          ptypes.HashRef,
		`my ($e, $f) :shared = @n;`:                  ptypes.HashRef,
		`my %h; @h{1, 2} = @n; my $e = $h{1};`:       ptypes.HashRef,
		`my @a; @a[0, 1] = @n; my $e = $a[0];`:       ptypes.HashRef,
		`my $e = @n;`:                                ptypes.Int,
		`my $e; $e ||= @n;`:                          ptypes.Int,
		`my ($e) ||= @n;`:                            ptypes.Int,
		`my $e; ($e) .= @n;`:                         ptypes.Int,
		`my ($d, $e) ||= @n;`:                        ptypes.Int,
		`my %h; $h{a} = @n; my $e = $h{a};`:          ptypes.Int,
		`my $r = []; $r->[0] = @n; my $e = $r->[0];`: ptypes.Int,
		`my @a; $#a = @n; my $e = $#a;`:              ptypes.Int,
	} {
		res, _ := analyzeNode(t, `my @n = ({}, {}); `+src)
		if sym, ok := res.Symbols.Lookup("$e"); !ok || !ptypes.IsSubtype(want, sym.Type) {
			t.Errorf("%q: $e is %v (declared %v), want a type that holds %v", src, sym.Type, ok, want)
		}
	}
}

// TestNodeInferSortRoutineIsNotSorted: the sub that orders a sort, named, held in a scalar or a block, is no element of
// what it sorts; with a comma after it, its name is one. perl 5.42.0 gives (1, 3) for the first four and (1, 3, "byname") for
// the last.
func TestNodeInferSortRoutineIsNotSorted(t *testing.T) {
	const decl = `sub byname { $a cmp $b } my $by = "byname"; my @n = (3, 1); my @s = `
	for call, want := range map[string]ptypes.Type{
		`sort @n`:               ptypes.Int,
		`sort byname @n`:        ptypes.Int,
		`sort $by @n`:           ptypes.Int,
		`sort { $a cmp $b } @n`: ptypes.Int,
		`sort "byname", @n`:     ptypes.Int | ptypes.Str,
	} {
		res, _ := analyzeNode(t, decl+call+`; my $e = $s[2];`)
		if sym, ok := res.Symbols.Lookup("$e"); !ok || sym.Type != want {
			t.Errorf("%s: an element is %v (declared %v), want %v", call, sym.Type, ok, want)
		}
	}
}

// TestNodeInferEscapedKeyIsTheSameKey: a quote or a backslash written with an escape is the same key, so close takes the
// handle, as in perl 5.42.0.
func TestNodeInferEscapedKeyIsTheSameKey(t *testing.T) {
	wantSilent(t, `my %h = ("a'b" => {}); $h{'a\'b'} = \*STDOUT; close $h{"a'b"};`)
	wantSilent(t, `my %h = ('a\b' => {}); $h{'a\\b'} = \*STDOUT; close $h{'a\b'};`)
}

// TestNodeInferBlockEndsItsVariable: a variable a block declares is not the one of its name after the block. perl 5.42.0
// prints "o" for $e.
func TestNodeInferBlockEndsItsVariable(t *testing.T) {
	res, _ := analyzeNode(t, `my $v = "o"; if (1) { my $v = 2; my $in = 1 } my $e = $v;`)
	if sym, _ := res.Symbols.Lookup("$e"); sym.Type != ptypes.Str {
		t.Errorf("$e is %v, want Str", sym.Type)
	}
	if _, ok := res.Symbols.Lookup("$in"); ok {
		t.Error("$in is found after its block")
	}
}

// TestNodeInferPortExpressions holds the expression and operator rules: literals, binary and unary operators, builtin
// calls, a conditional and references.
func TestNodeInferPortExpressions(t *testing.T) {
	for _, c := range []struct {
		src, text string
		want      ptypes.Type
	}{
		{"42;", "42", ptypes.Int},
		{"3.14;", "3.14", ptypes.Num},
		{"1e10;", "1e10", ptypes.Num},
		{"0xFF;", "0xFF", ptypes.Int},
		{"1 + 2;", "1 + 2", ptypes.Num | ptypes.Inf},
		{"1 == 2;", "1 == 2", ptypes.Boolean},
		{"1 < 2;", "1 < 2", ptypes.Boolean},
		{"1 . 2;", "1 . 2", ptypes.Str},
		{"1 and 2;", "1 and 2", ptypes.Int},
		{"!1;", "!1", ptypes.Boolean},
		{"my $x = 2; -$x;", "-$x", ptypes.Int},
		{"my @arr; push(@arr, 1);", "push(@arr, 1)", ptypes.Int},
		{"scalar(42);", "scalar(42)", ptypes.Int},
		{"my @a; push @a, 1;", "push @a, 1", ptypes.Int},
		{"my $x = 1; my $y = 2; $x ? $y : 0;", "$x ? $y : 0", ptypes.Int},
		{"$#arr;", "$#arr", ptypes.Int},
		{"[1, 2];", "[1, 2]", ptypes.ArrayRef},
		{"my @a; \\@a;", "\\@a", ptypes.ArrayRef},
	} {
		res, root := analyzeNode(t, c.src)
		if got := typeText(t, res, root, c.src, c.text); got != c.want {
			t.Errorf("%q: %q is %v, want %v", c.src, c.text, got, c.want)
		}
	}
}

// TestNodeInferPortVariables holds the variable and declaration rules: a declared variable has its sigil's type, and a
// read or the symbol table what was assigned.
func TestNodeInferPortVariables(t *testing.T) {
	src := "my $x = 1; $x;"
	res, root := analyzeNode(t, src)
	if got, ok := typeAt(res, root, 3); !ok || got != ptypes.Scalar {
		t.Errorf("%q: the declared $x is %v, want Scalar", src, got)
	}
	if got, ok := typeAt(res, root, 11); !ok || got != ptypes.Int {
		t.Errorf("%q: the read $x is %v, want Int", src, got)
	}
	for _, c := range []struct {
		src, text string
		want      ptypes.Type
	}{
		{"my @arr; @arr;", "@arr", ptypes.Array},
		{"my %h; %h;", "%h", ptypes.Hash},
		{"my $x = 42; $x;", "$x", ptypes.Scalar},
	} {
		res, root := analyzeNode(t, c.src)
		if got := typeText(t, res, root, c.src, c.text); got != c.want {
			t.Errorf("%q: %q is %v, want %v", c.src, c.text, got, c.want)
		}
	}
	src = "my $x = 42; $x;"
	res, root = analyzeNode(t, src)
	if got, _ := typeAt(res, root, 12); got != ptypes.Int {
		t.Errorf("%q: the read $x is %v, want Int", src, got)
	}
	for _, c := range []struct {
		src, name string
		want      ptypes.Type
	}{
		{"my $x = 42;", "$x", ptypes.Int},
		{"my $n = 3.14;", "$n", ptypes.Num},
		{"my $x = 42; $x = 3.14;", "$x", ptypes.Num},
		{"my $x = 'hello';\n$x;\n", "$x", ptypes.Str},
		{"my @arr = (1, 2, 3);\n@arr;\n", "@arr", ptypes.Array},
		{"my @a = (1, 2);\nmy $e = $a[0];\n", "$e", ptypes.Int},
		{"my %h = (n => 1, s => 'x');\nmy $e = $h{s};\n", "$e", ptypes.Str},
	} {
		res, _ := analyzeNode(t, c.src)
		sym, ok := res.Symbols.Lookup(c.name)
		if !ok || sym.Type != c.want {
			t.Errorf("%q: %s is %v (declared %v), want %v", c.src, c.name, sym.Type, ok, c.want)
		}
	}
	res, _ = analyzeNode(t, "$x = 42;\n$x;\n")
	if _, ok := res.Symbols.Lookup("$x"); ok {
		t.Errorf("an undeclared $x is in the symbol table")
	}
}

// coercions is the coercion mismatches AnalyzeNode reports on src.
func coercions(t *testing.T, src string) []infer.Diagnostic {
	t.Helper()
	res, _ := analyzeNode(t, src)
	var out []infer.Diagnostic
	for _, d := range res.Diagnostics {
		if d.Code == infer.CodeCoercionMismatch {
			out = append(out, d)
		}
	}
	return out
}

// TestNodeInferPortScopes: a bare block and a foreach scope what they declare. perl 5.42.0 -w is silent on the first
// list, and warns "Use of uninitialized value" on the second.
func TestNodeInferPortScopes(t *testing.T) {
	for _, src := range []string{
		"my $x = 5;\n{ my $x = undef; }\nprint $x + 1, \"\\n\";\n",
		"my $i = 5;\nmy $n = 3;\nfor my $i ($n) { $i = undef; }\nprint $i + 1, \"\\n\";\n",
		"my $i = 5;\nmy @l = (1, 2);\nfor my $i (@l) { $i = undef; }\nprint $i + 1, \"\\n\";\n",
		// perl 5.42.0 -w prints 6 silently: a foreach localises even a variable it does not declare.
		"my $i = 5;\nmy @l = (undef);\nfor $i (@l) { }\nprint $i + 1;\n",
	} {
		if ds := coercions(t, src); len(ds) != 0 {
			t.Errorf("%q: %v, want none", src, ds)
		}
	}
	for _, src := range []string{
		"{ my $x = undef; print $x + 1, \"\\n\"; }\n",
		"my $n = 3;\nfor my $i ($n) { $i = undef; print $i + 1, \"\\n\"; }\n",
		"my $i = 5;\nmy @l = (undef);\nfor $i (@l) { print $i + 1; }\n",
		// A C-style for localises nothing: perl 5.42.0 -w warns on both.
		"my $i = 5;\nfor ($i = undef; 0; ) { }\nprint $i + 1;\n",
		"my $i = 5;\nfor (my $j = 0; $j < 1; $j++) { $i = undef; }\nprint $i + 1;\n",
	} {
		if ds := coercions(t, src); len(ds) == 0 {
			t.Errorf("%q: nothing reported, want a coercion mismatch", src)
		}
	}
}

// TestNodeInferPortFlow holds the types a defined, ref, unless defined or while defined guard gives, and a branch's join to what perl 5.42.0 -w reports:
// silent on the first two, "Use of uninitialized value" on the controls.
func TestNodeInferPortFlow(t *testing.T) {
	src := "my $x = undef;\nif (defined($x)) {\n    my $y = $x;\n} else {\n    my $z = $x;\n}\n"
	res, root := analyzeNode(t, src)
	offs := []int{}
	for i := 0; i < len(src)-1; i++ {
		if src[i:i+2] == "$x" {
			offs = append(offs, i)
		}
	}
	if got, _ := typeAt(res, root, offs[2]); got != ptypes.None {
		t.Errorf("%q: the if body's $x is %v, want None", src, got)
	}
	if got, _ := typeAt(res, root, offs[3]); got != ptypes.Undef {
		t.Errorf("%q: the else body's $x is %v, want Undef", src, got)
	}
	for _, c := range []struct {
		src  string
		want ptypes.Type
	}{
		{"my $x = get();\nif (ref($x)) {\n    my $y = $x;\n}\n", ptypes.Ref},
		{"my $x = get();\nunless (defined($x)) {\n    my $y = $x;\n}\n", ptypes.Undef},
		{"my $x = get();\nwhile (defined($x)) {\n    my $y = $x;\n}\n", ptypes.Scalar &^ ptypes.Undef},
	} {
		res, root := analyzeNode(t, c.src)
		if got, _ := typeAt(res, root, strings.LastIndex(c.src, "$x")); got != c.want {
			t.Errorf("%q: the body's $x is %v, want %v", c.src, got, c.want)
		}
	}
	for _, src := range []string{
		"my $a = undef;\nif (@ARGV) { $a = 5 } else { $a = 6 }\nprint $a + 1;\n",
		"my $a = undef;\nreturn unless defined $a;\nprint $a + 1;\n",
	} {
		if ds := coercions(t, src); len(ds) != 0 {
			t.Errorf("%q: %v, want none", src, ds)
		}
	}
	for _, src := range []string{
		"my $a = undef;\nif (@ARGV) { $a = 5 }\nprint $a + 1;\n",
		"my $a = undef;\n$a = 5 if @ARGV;\nprint $a + 1;\n",
	} {
		if ds := coercions(t, src); len(ds) == 0 {
			t.Errorf("%q: nothing reported, want a coercion mismatch", src)
		}
	}
}

// TestNodeInferDiagnosticsHaveSpans: every diagnostic's span is a node's, in the source.
func TestNodeInferDiagnosticsHaveSpans(t *testing.T) {
	src := "my $u = undef;\nmy $v = $u + \"x\";\n"
	res, root := analyzeNode(t, src)
	if len(res.Diagnostics) == 0 {
		t.Fatalf("%q: nothing reported", src)
	}
	spans := map[cst.Span]bool{}
	for _, n := range preorder(root) {
		spans[n.Span()] = true
	}
	for _, d := range res.Diagnostics {
		if !spans[cst.Span{Start: int(d.StartByte), End: int(d.EndByte)}] {
			t.Errorf("%q: %v spans no node", src, d)
		}
	}
}

// TestNodeInferTextReadsOneToken holds the walk's one read of the source to a single token: a terminal, or a
// node whose every reading is one terminal. A wider node reads as nothing, so no rule can learn structure from
// the bytes rather than the parse.
func TestNodeInferTextReadsOneToken(t *testing.T) {
	const src = "my $x = 1 + 2;\n"
	root := nodeSPPF(t, src).Root()
	var token, wide bool
	for _, n := range preorder(root) {
		sp := n.Span()
		got := infer.NodeText([]byte(src), n)
		oneToken := n.Readings() > 0
		for r := range n.Readings() {
			oneToken = oneToken && n.Children(r) == 1 && n.Child(r, 0).Readings() == 0
		}
		switch {
		case n.Readings() == 0 || oneToken:
			token = token || got == "+"
			if got != src[sp.Start:sp.End] {
				t.Errorf("%s %v: read %q, want %q", n.Symbol(), sp, got, src[sp.Start:sp.End])
			}
		case sp.End-sp.Start > 1:
			wide = true
			if got != "" {
				t.Errorf("%s %v (%s): read %q, want nothing", n.Symbol(), sp, n.Rule(0), got)
			}
		}
	}
	if !token || !wide {
		t.Fatalf("%q: saw the + token %v and a wider node %v, want both", src, token, wide)
	}
}
