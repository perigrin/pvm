// ABOUTME: Tests of the code of the walk over lower's kinds that say nothing of a Perl program: Holes, guard helpers, time.
// ABOUTME: The walk psc check uses, AnalyzeNode, has its own tests; these go when the walk they test does.

package infer_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/lower"
	"tamarou.com/pvm/internal/parse"
	"tamarou.com/pvm/internal/types"
)

// loweredDiags are the diagnostics of the walk over lower's kinds on src.
func loweredDiags(src string) []infer.Diagnostic {
	return infer.AnalyzeParsed(parse.Parse([]byte(src)), nil, infer.Options{}).Diagnostics
}

func TestAnalyzeReturnsResults(t *testing.T) {
	r := infer.AnalyzeParsed(parse.Parse([]byte("42;")), nil, infer.Options{})
	assert.NotNil(t, r.Annotations, "annotations map must not be nil")
	assert.NotNil(t, r.Diagnostics, "diagnostics slice must not be nil")
}

// TestUseStatementTriggersAnalysis verifies that when a ProjectIndex is provided,
// a "use Foo;" statement causes the corresponding Foo.pm to be analysed and its
// symbols to be registered in the index so that LookupSymbol succeeds afterward.
func TestUseStatementTriggersAnalysis(t *testing.T) {
	dir := t.TempDir()
	err := os.MkdirAll(filepath.Join(dir, "lib"), 0755)
	require.NoError(t, err)
	err = os.WriteFile(
		filepath.Join(dir, "lib", "Foo.pm"),
		[]byte("package Foo;\nsub bar { return 42; }\n"),
		0644,
	)
	require.NoError(t, err)

	idx := infer.NewProjectIndex(filepath.Join(dir, "lib"))
	src := []byte("use Foo;\n")
	infer.AnalyzeParsed(parse.Parse(src), idx, infer.Options{})

	sym, ok := idx.LookupSymbol("Foo", "bar")
	assert.True(t, ok, "use Foo should trigger analysis of Foo.pm")
	assert.Equal(t, types.Int, sym.ReturnType, "bar should have return type Int")
}

func TestFindSubDeclNode(t *testing.T) {
	subs := fileSubsOf("my $x = 1;\nsub is_ref { ref($_[0]) }\nmy $y = 2;\n")
	require.Len(t, subs, 1, "should find the one sub in the source")
	assert.NotNil(t, subs["is_ref"], "should find the sub declaration by its name")
}

func TestFindSubDeclNodeNotFound(t *testing.T) {
	subs := fileSubsOf("my $x = 1;\n")
	assert.Empty(t, subs, "should find no sub when none is declared")
}

func TestResolveSubParamSignature(t *testing.T) {
	sub := fileSubsOf("use v5.36;\nsub is_defined ($val) { defined($val) }\n")["is_defined"]
	require.NotNil(t, sub)
	assert.Equal(t, "$val", infer.SubParam(sub), "should resolve signature parameter")
}

func TestResolveSubParamMultiArgRejected(t *testing.T) {
	sub := fileSubsOf("use v5.36;\nsub check ($x, $y) { defined($x) }\n")["check"]
	require.NotNil(t, sub)
	assert.Equal(t, "", infer.SubParam(sub), "multi-arg sub should not be recognized as guard")
}

func TestResolveSubParamArrayElement(t *testing.T) {
	sub := fileSubsOf("sub is_ref { ref($_[0]) }\n")["is_ref"]
	require.NotNil(t, sub)
	assert.Equal(t, "$_[0]", infer.SubParam(sub), "should resolve parameter")
}

func TestResolveSubParamShift(t *testing.T) {
	sub := fileSubsOf("sub is_ref { my $val = shift; ref($val) }\n")["is_ref"]
	require.NotNil(t, sub)
	assert.Equal(t, "$val", infer.SubParam(sub), "should resolve shift parameter")
}

func TestExtractSubReturnExprExplicit(t *testing.T) {
	sub := fileSubsOf("sub is_ref { return ref($_[0]) }\n")["is_ref"]
	require.NotNil(t, sub)

	var expr lower.Node = infer.SubReturnExpr(sub.Body)
	call, ok := expr.(*lower.Call)
	require.True(t, ok, "should find return expression")
	assert.Equal(t, "ref", call.Name)
}

func TestExtractSubReturnExprImplicit(t *testing.T) {
	sub := fileSubsOf("sub is_ref { ref($_[0]) }\n")["is_ref"]
	require.NotNil(t, sub)

	var expr lower.Node = infer.SubReturnExpr(sub.Body)
	call, ok := expr.(*lower.Call)
	require.True(t, ok, "should find implicit return expression")
	assert.Equal(t, "ref", call.Name)
}

func TestExtractSubReturnExprMultipleReturns(t *testing.T) {
	sub := fileSubsOf("sub check { if ($x) { return 1 } return 0 }\n")["check"]
	require.NotNil(t, sub)

	assert.Nil(t, infer.SubReturnExpr(sub.Body), "multiple returns should be rejected")
}

// fileSubsOf lowers src and returns its file-level named subs by name.
func fileSubsOf(src string) map[string]*lower.AnonSub {
	return infer.FileSubs(lower.Lower(parse.Parse([]byte(src))))
}

func TestUserDefinedGuardFuncComplexArgNoCrash(t *testing.T) {
	loweredDiags("sub is_ref { ref($_[0]) }\nmy @arr;\nif (is_ref($arr[0])) {\n    my $y = 1;\n}\n") // Just verify no panic.
}

func TestExtractArgVarNameScalar(t *testing.T) {
	call := firstCall(t, "push($x, 1);\n")
	require.Len(t, call.Args, 2)
	assert.Equal(t, "$x", infer.ArgVarName(call.Args[0]))
	// The second arg is "1", a number: it names no variable.
	assert.Equal(t, "", infer.ArgVarName(call.Args[1]))
}

func TestExtractArgVarNameHash(t *testing.T) {
	call := firstCall(t, "keys(%h);\n")
	require.Len(t, call.Args, 1)
	assert.Equal(t, "%h", infer.ArgVarName(call.Args[0]))
}

func TestExtractArgVarNameNil(t *testing.T) {
	assert.Equal(t, "", infer.ArgVarName(nil))
}

// firstCall lowers src and returns the call its first statement is.
func firstCall(t *testing.T, src string) *lower.Call {
	t.Helper()
	f := lower.Lower(parse.Parse([]byte(src)))
	require.NotEmpty(t, f.Stmts)
	es, ok := f.Stmts[0].(*lower.ExprStmt)
	require.True(t, ok, "first statement should be an expression")
	call, ok := es.X.(*lower.Call)
	require.True(t, ok, "first statement should be a call:\n%s", lower.Tree(f))
	return call
}

// TestResolveSubParamsSignature verifies that multi-param signatures are identified.
func TestResolveSubParamsSignature(t *testing.T) {
	sub := fileSubsOf("use v5.36;\nsub add($x, $y) { $x + $y }\n")["add"]
	require.NotNil(t, sub, "should find the sub add")

	assert.Equal(t, []string{"$x", "$y"}, infer.SubParams(sub),
		"should identify both params from signature sub add($x, $y)")
}

// TestResolveSubParamsShiftChain verifies that sequential shift assignments
// are identified as parameters.
func TestResolveSubParamsShiftChain(t *testing.T) {
	sub := fileSubsOf("sub method { my $self = shift; my $name = shift; $self + $name }\n")["method"]
	require.NotNil(t, sub, "should find the sub method")

	assert.Equal(t, []string{"$self", "$name"}, infer.SubParams(sub),
		"should identify both params from shift chain")
}

// TestResolveSubParamsAtUnderscoreUnpacking verifies that my ($x, $y) = @_;
// is recognized as parameter identification.
func TestResolveSubParamsAtUnderscoreUnpacking(t *testing.T) {
	sub := fileSubsOf("sub foo { my ($x, $y) = @_; $x + $y }\n")["foo"]
	require.NotNil(t, sub, "should find the sub foo")

	assert.Equal(t, []string{"$x", "$y"}, infer.SubParams(sub),
		"should identify both params from @_ unpacking")
}

// holes returns every Hole under n, n included.
func holes(n lower.Node) []lower.Node {
	var out []lower.Node
	if reflect.TypeOf(n) == reflect.TypeOf(&lower.Hole{}) {
		out = append(out, n)
	}
	for _, c := range lower.Children(n) {
		out = append(out, holes(c)...)
	}
	return out
}

// A Hole is typed Any and never inspected (§4.14.2, Hole row): it is
// annotated Any, no diagnostic points inside it, and analysing it does not
// panic. Each input is one perl rejects.
func TestHoleIsTypedAnyAndNeverInspected(t *testing.T) {
	for _, src := range []string{
		`my $x = (;`,
		`"abc`,
	} {
		root := parse.Parse([]byte(src))
		f := lower.Lower(root)
		pos := lower.NewPositions(root, f)
		hs := holes(f)
		if len(hs) == 0 {
			t.Fatalf("%q lowered with no Hole:\n%s", src, lower.Tree(f))
		}

		ann, diags, _ := infer.Analyze(f, pos, nil, infer.Options{})

		for _, h := range hs {
			id := h.Meta().ID
			if got, ok := ann[id]; !ok || got != types.Any {
				t.Errorf("%q: Hole %v annotated %v (present %v), want Any", src, id, got, ok)
			}
			start, end, _ := pos.Span(id)
			for _, d := range diags {
				if int(d.StartByte) >= start && int(d.StartByte) < end {
					t.Errorf("%q: diagnostic %q points inside the Hole at [%d,%d)", src, d.Message, start, end)
				}
			}
		}
	}
}

// A file with nothing to report gets an empty diagnostics slice, not nil: a
// caller that serialises it writes [], not null.
func TestLoweredDiagnosticsAreNeverNil(t *testing.T) {
	src := []byte("42;")
	root := parse.Parse(src)
	f := lower.Lower(root)
	_, diags, _ := infer.Analyze(f, lower.NewPositions(root, f), nil, infer.Options{})
	if diags == nil {
		t.Error("diagnostics are nil, want an empty slice")
	}
}

// A use of a module the project index resolves analyses that module while
// the using file is analysed, so its symbols are there for a cross-file
// lookup. The module's file is rewritten afterwards without its sub: a
// lookup that finds the sub found what the use cached, not what a later
// read would.
func TestLoweredUseAnalysesTheModule(t *testing.T) {
	dir := t.TempDir()
	pm := filepath.Join(dir, "lib", "Foo.pm")
	if err := os.MkdirAll(filepath.Dir(pm), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pm, []byte("package Foo;\nsub bar { return 42; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	idx := infer.NewProjectIndex(filepath.Join(dir, "lib"))

	src := []byte("use Foo;\n")
	root := parse.Parse(src)
	f := lower.Lower(root)
	infer.Analyze(f, lower.NewPositions(root, f), idx, infer.Options{})

	if err := os.WriteFile(pm, []byte("package Foo;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := idx.LookupSymbol("Foo", "bar"); !ok {
		t.Error("use Foo did not analyse lib/Foo.pm")
	}
}

// declOf returns the declaration under n that declares the variable
// sigil+name, or nil.
func declOf(n lower.Node, sigil, name string) *lower.Decl {
	if d, ok := n.(*lower.Decl); ok {
		for _, v := range d.Vars {
			if v, ok := v.(*lower.Var); ok && v.Sigil == sigil && v.Name == name {
				return d
			}
		}
	}
	for _, c := range lower.Children(n) {
		if d := declOf(c, sigil, name); d != nil {
			return d
		}
	}
	return nil
}

// A conditional perl rejects is analysed without a panic, and nothing is
// said about its Holes, while what is intact is still typed: the block of
// `if (;)` declares $y, and its initialiser makes it an Int.
func TestLoweredFlowOverBrokenInput(t *testing.T) {
	for _, src := range []string{
		`if (;) { my $y = 1; }`,
		`my $x; if ($x) {`,
	} {
		root := parse.Parse([]byte(src))
		f := lower.Lower(root)
		pos := lower.NewPositions(root, f)
		hs := holes(f)
		if len(hs) == 0 {
			t.Fatalf("%q lowered with no Hole:\n%s", src, lower.Tree(f))
		}

		ann, diags, _ := infer.Analyze(f, pos, nil, infer.Options{})

		for _, h := range hs {
			start, end, _ := pos.Span(h.Meta().ID)
			for _, d := range diags {
				if int(d.StartByte) >= start && int(d.StartByte) < end {
					t.Errorf("%q: diagnostic %q points inside the Hole at [%d,%d)", src, d.Message, start, end)
				}
			}
		}
		if d := declOf(f, "$", "y"); d != nil {
			if got := ann[d.ID]; got != types.Int {
				t.Errorf("%q: my $y = 1 annotated %v, want Int", src, got)
			}
		}
	}
}

// A subscript perl rejects is analysed without a panic, and its Hole draws
// no index diagnostic, while the variable it subscripts is still typed: the
// base of `$a[` is @a, and the base of `$h{` is %h.
func TestLoweredSubscriptOverBrokenInput(t *testing.T) {
	for _, c := range []struct {
		src, agg string
		like     lower.Node
	}{
		{`my @a = (1); my $e = $a[;`, "@a", &lower.Index{}},
		{`my %h; my $v = $h{;`, "%h", &lower.Key{}},
	} {
		root := parse.Parse([]byte(c.src))
		f := lower.Lower(root)
		pos := lower.NewPositions(root, f)
		if len(holes(f)) == 0 {
			t.Fatalf("%q lowered with no Hole:\n%s", c.src, lower.Tree(f))
		}

		ann, diags, st := infer.Analyze(f, pos, nil, infer.Options{})

		for _, d := range diags {
			t.Errorf("%q: diagnostic %q, want none", c.src, d.Message)
		}
		sub := firstOfKind(f, c.like)
		if sub == nil {
			t.Fatalf("%q: no %T in:\n%s", c.src, c.like, lower.Tree(f))
		}
		base := lower.Children(sub)[0]
		sym, _ := st.Lookup(c.agg)
		if got, ok := ann[base.Meta().ID]; !ok || got != sym.Type {
			t.Errorf("%q: the subscript's base annotated %v (present %v), want %s's type %v", c.src, got, ok, c.agg, sym.Type)
		}
	}
}

// An operator with an operand perl rejects is analysed without a panic, and
// nothing is said about the Hole that stands for the operand, by default or
// under Strict, while the operator is still typed from what is intact.
func TestLoweredOperatorsOverBrokenInput(t *testing.T) {
	for _, c := range []struct {
		src  string
		like lower.Node
		want types.Type
	}{
		{`my $x = 1 +;`, &lower.Binary{}, types.Num | types.Inf},
		{`my $s = "a" x;`, &lower.Repeat{}, types.Str},
	} {
		root := parse.Parse([]byte(c.src))
		f := lower.Lower(root)
		pos := lower.NewPositions(root, f)
		if len(holes(f)) == 0 {
			t.Fatalf("%q lowered with no Hole:\n%s", c.src, lower.Tree(f))
		}
		op := firstOfKind(f, c.like)
		if op == nil {
			t.Fatalf("%q: no %T in:\n%s", c.src, c.like, lower.Tree(f))
		}

		for _, opts := range []infer.Options{{}, {Strict: true}} {
			ann, diags, _ := infer.Analyze(f, pos, nil, opts)
			for _, d := range diags {
				t.Errorf("%q (Strict %v): diagnostic %q, want none", c.src, opts.Strict, d.Message)
			}
			if got := ann[op.Meta().ID]; got != c.want {
				t.Errorf("%q (Strict %v): %T annotated %v, want %v", c.src, opts.Strict, c.like, got, c.want)
			}
		}
	}
}

// A call with an argument perl rejects is analysed without a panic, and
// draws no arity or argument diagnostic, by default or under Strict: the
// Hole that stands for the argument counts as one, and is typed Any.
func TestLoweredCallsOverBrokenInput(t *testing.T) {
	for _, src := range []string{
		`length(;`,
		`Foo->new(;`,
		`bless(;`,
	} {
		root := parse.Parse([]byte(src))
		f := lower.Lower(root)
		if len(holes(f)) == 0 {
			t.Fatalf("%q lowered with no Hole:\n%s", src, lower.Tree(f))
		}
		for _, opts := range []infer.Options{{}, {Strict: true}} {
			_, diags, _ := infer.Analyze(f, lower.NewPositions(root, f), nil, opts)
			for _, d := range diags {
				if d.Code == infer.CodeArityMismatch || d.Code == infer.CodeTypeMismatch {
					t.Errorf("%q (Strict %v): diagnostic %q, want none", src, opts.Strict, d.Message)
				}
			}
		}
	}
}

// A map or eval block perl rejects lowers to a Hole, which is typed Any and
// never inspected: the analysis does not panic, the Hole is annotated Any,
// and the array map fills records Any as its element type rather than a
// type guessed from the broken body.
func TestLoweredSpecialFormsOverBrokenInput(t *testing.T) {
	for _, tc := range []struct {
		src, name string
		elem      types.Type
	}{
		{`my @b = map {;`, "@b", types.Any},
		{`my $r = eval {;`, "$r", types.Unknown},
	} {
		root := parse.Parse([]byte(tc.src))
		f := lower.Lower(root)
		hs := holes(f)
		if len(hs) == 0 {
			t.Fatalf("%q lowered with no Hole:\n%s", tc.src, lower.Tree(f))
		}
		ann, diags, st := infer.Analyze(f, lower.NewPositions(root, f), nil, infer.Options{})
		for _, h := range hs {
			if got := ann[h.Meta().ID]; got != types.Any {
				t.Errorf("%q: Hole annotated %v, want Any", tc.src, got)
			}
		}
		for _, d := range diags {
			t.Errorf("%q: diagnostic %q, want none", tc.src, d.Message)
		}
		sym, ok := st.Lookup(tc.name)
		if !ok {
			t.Fatalf("%q: %s is not in the symbol table", tc.src, tc.name)
		}
		if sym.ElemType != tc.elem {
			t.Errorf("%q: %s element type %v, want %v", tc.src, tc.name, sym.ElemType, tc.elem)
		}
	}
}

// TestSetFlowSkipsUnchanged (V5): restoring or joining a variable to the
// value it already holds touches nothing, so the restore every arm of an
// elsif chain makes of every variable the chain names records only the
// few its arms changed.
func TestSetFlowSkipsUnchanged(t *testing.T) {
	st := infer.NewSymbolTable()
	st.Define(infer.Symbol{Name: "$x", Type: types.Int, Kind: infer.SymVariable})
	if n := infer.SetFlowTouches(st, "$x", types.Int); n != 0 {
		t.Errorf("setting $x to the Int it holds touched %d name(s), want 0", n)
	}
	if n := infer.SetFlowTouches(st, "$x", types.Str); n != 1 {
		t.Errorf("setting $x from Int to Str touched %d name(s), want 1", n)
	}
}

// sortCandidate is the CORE.tpm sort candidate the call site selects for
// the first sort of src, and whether it selected one.
func sortCandidate(t *testing.T, src string) (types.Signature, bool) {
	t.Helper()
	sel := infer.SortSelection(src)
	if sel.Outcome != types.Selected {
		return types.Signature{}, false
	}
	return parse.CoreBuiltin("sort")[sel.Candidate], true
}

// TestInferSortCommaSelectsPlain: with a comma after it the routine's name
// is data, sorted among the rest, so the call writes no invocant and the
// plain candidate is selected. Measured on 5.42.0, with `sub byname { $a
// cmp $b }` and @x = qw(c a b), `sort "byname", @x` is (a, b, byname, c).
func TestInferSortCommaSelectsPlain(t *testing.T) {
	for _, call := range []string{`sort "byname", @x`, `sort @x`} {
		src := `my @x = qw(c a b); my @s = ` + call + `;`
		c, ok := sortCandidate(t, src)
		require.True(t, ok, "%q", src)
		assert.Nil(t, c.Invocant, "%q", src)
		require.Len(t, c.Params, 1, "%q", src)
	}
}

// TestInferSortInvocantNotPlain: a comparison routine in the leading slot,
// named or held in a scalar, is the invocant the call writes, not data,
// so the invocant candidate is selected, and a block selects the block
// candidate. Measured on 5.42.0, with @x = qw(c a b), `sort byname @x` and
// `sort $by @x` with $by = "byname" are (a, b, c).
func TestInferSortInvocantNotPlain(t *testing.T) {
	for _, src := range []string{
		`sub byname { $a cmp $b } my @x = qw(c a b); my @s = sort byname @x;`,
		`my $by = "byname"; my @x = qw(c a b); my @s = sort $by @x;`,
	} {
		c, ok := sortCandidate(t, src)
		require.True(t, ok, "%q", src)
		assert.NotNil(t, c.Invocant, "%q", src)
	}
	c, ok := sortCandidate(t, `my @x = qw(c a b); my @s = sort { $a cmp $b } @x;`)
	require.True(t, ok)
	assert.Nil(t, c.Invocant)
	require.Len(t, c.Params, 2)
	assert.Equal(t, types.Code, c.Params[0].Type)
}
