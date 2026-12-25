// ABOUTME: Pins what AnalyzeNode does where several readings are left: agreeing readings settle the node, disagreeing
// ABOUTME: ones get the ambiguous warning (G8), an unknown type does neither; the bound on nesting; and the CST built.

package infer_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
	ptypes "tamarou.com/pvm/internal/types"
)

// ambiguous8 is the G8 warnings of res, in order.
func ambiguous8(res *infer.NodeAnalysis) []infer.Diagnostic {
	var out []infer.Diagnostic
	for _, d := range res.Diagnostics {
		if d.Code == infer.CodeAmbiguous {
			out = append(out, d)
		}
	}
	return out
}

// checkSettled checks the reading the node id, at the bytes at, is settled on, -1 for none, and whether it gets a G8.
func checkSettled(t *testing.T, src string, res *infer.NodeAnalysis, id cst.ID, at cst.Span, settled int, reported bool) {
	t.Helper()
	got, ok := res.Settled[id]
	if !ok {
		got = -1
	}
	if got != settled {
		t.Errorf("%q: settled on reading %d, want %d", src, got, settled)
	}
	want := []cst.Span{}
	if reported {
		want = append(want, at)
	}
	sites := []cst.Span{}
	for _, d := range ambiguous8(res) {
		sites = append(sites, cst.Span{Start: int(d.StartByte), End: int(d.EndByte)})
	}
	if !slices.Equal(sites, want) {
		t.Errorf("%q: ambiguity reported at %v, want %v: %v", src, sites, want, res.Diagnostics)
	}
}

// buildCST analyses src under opts and builds the CST from what the analysis settles.
func buildCST(t *testing.T, src string, opts infer.Options) (*infer.NodeAnalysis, cst.SPPFNode, *cst.CST) {
	t.Helper()
	sppf := nodeSPPF(t, src)
	res := nodeInfer(t, sppf.Root(), src, opts)
	tree, err := res.CST(sppf)
	if err != nil {
		t.Fatalf("%q: %v", src, err)
	}
	return res, sppf.Root(), tree
}

// dynINC is a directory holding Dyn, a module whose exports the loader cannot read.
func dynINC(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Dyn.pm"), []byte("package Dyn; use Exporter 'import'; our @EXPORT = names(); 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// twoTerms is the parse of src with the term that reads first given the reading of the term that reads second, and
// that node.
func twoTerms(t *testing.T, src, first, second string) (root, n *built) {
	t.Helper()
	root = copied(nodeSPPF(t, src).Root(), 0)
	n = builtText(t, root, src, "term", first)
	addReading(t, n, builtText(t, root, src, "term", second))
	return root, n
}

// TestG8SurvivorsAgreeNoDiagnostic: two readings left of one type, with one effect and no error, settle the node on the
// first, silently. perigrin, 2026-12-23: "No diagnostic (Recommended)". A strict error only one has makes no difference,
// since those are held.
func TestG8SurvivorsAgreeNoDiagnostic(t *testing.T) {
	src, root, print := printFh(t, "my $fh = 3; ")
	res := nodeInfer(t, root, src, infer.Options{})
	checkKept(t, res, print, src, 0, 1)
	checkSettled(t, src, res, print.ID(), print.span, 0, false)

	src, root, print = printFh(t, "use strict; ")
	at := print.span.Start + len("print ")
	print.kids[0][1] = node("indirob ::= BAREWORD", leaf("BAREWORD", at, at+3))
	res = nodeInfer(t, root, src, infer.Options{})
	checkSettled(t, src, res, print.ID(), print.span, 0, false)
	if len(res.Strict) == 0 {
		t.Errorf("%q: no strict error, so this shows nothing", src)
	}
}

// TestG8UnknownIsSilentAndUnsettled: a type the walk does not know agrees with any for reporting, but settles nothing:
// the node, or a variable, is typed as the join, and the node is unsettled. Two known types beside an unknown one
// still disagree.
func TestG8UnknownIsSilentAndUnsettled(t *testing.T) {
	src := `my $x = "a"; foo(1); [];`
	for _, order := range [][2]string{{`"a"`, "foo(1)"}, {"foo(1)", `"a"`}} {
		root, n := twoTerms(t, src, order[0], order[1])
		res := nodeInfer(t, root, src, infer.Options{})
		checkKept(t, res, n, src, 0, 1)
		checkSettled(t, src, res, n.ID(), n.span, -1, false)
		if got := res.Types[n.ID()]; got != ptypes.Str {
			t.Errorf("%q: typed %v, want Str", src, got)
		}
	}
	root, n := twoTerms(t, src, "foo(1)", `"a"`)
	list := builtText(t, root, src, "term", "[]")
	n.rules, n.kids = append(n.rules, list.rules...), append(n.kids, list.kids...)
	checkSettled(t, src, nodeInfer(t, root, src, infer.Options{}), n.ID(), n.span, -1, true)

	src = `my $x = 1; $x = "a"; $x = foo(1);`
	root, n = twoTerms(t, src, `$x = "a"`, "$x = foo(1)")
	checkSettled(t, src, nodeInfer(t, root, src, infer.Options{}), n.ID(), n.span, -1, false)
}

// TestG8SurvivorsDisagreeDiagnostic: a node whose readings give it two types is unsettled, typed as their join, and
// gets one warning, which says what they differ in; so does one whose readings leave a variable, or give the returns
// of the sub around it, two types.
func TestG8SurvivorsDisagreeDiagnostic(t *testing.T) {
	src := `my $x = "a"; [];`
	root, n := twoTerms(t, src, `"a"`, "[]")
	res := nodeInfer(t, root, src, infer.Options{})
	checkKept(t, res, n, src, 0, 1)
	checkSettled(t, src, res, n.ID(), n.span, -1, true)
	if got, want := res.Types[n.ID()], ptypes.Join(ptypes.Str, ptypes.ArrayRef); got != want {
		t.Errorf("%q: typed %v, want %v", src, got, want)
	}
	want := infer.Diagnostic{StartByte: uint32(n.span.Start), EndByte: uint32(n.span.End), Severity: infer.Warning,
		Code: infer.CodeAmbiguous, Message: "this has 2 readings left, and they differ in type"}
	if len(res.Diagnostics) != 1 || res.Diagnostics[0] != want {
		t.Errorf("%q: %v, want %v", src, res.Diagnostics, want)
	}

	src = `my $x = 1; ($x = "a", 1); ($x = [], 1);`
	root, n = twoTerms(t, src, `($x = "a", 1)`, `($x = [], 1)`)
	res = nodeInfer(t, root, src, infer.Options{})
	checkSettled(t, src, res, n.ID(), n.span, -1, true)
	if d := ambiguous8(res); len(d) != 1 || !strings.HasSuffix(d[0].Message, "differ in what they leave a variable") {
		t.Errorf("%q: %v, want one about the variable", src, d)
	}

	src = `sub f { return "a"; return []; }`
	root, n = twoTerms(t, src, `return "a"`, "return []")
	res = nodeInfer(t, root, src, infer.Options{})
	if d := ambiguous8(res); len(d) != 1 || !strings.HasSuffix(d[0].Message, "differ in what the sub returns") {
		t.Errorf("%q: %v, want one about the return", src, d)
	}
}

// TestG8NamesDecidingDeclaration: where a module's import is all that is unread, and a .tpm of the module would say
// what it brings, the warning names the module and the word; where that would not decide the site, it names nothing.
func TestG8NamesDecidingDeclaration(t *testing.T) {
	dir := dynINC(t)
	if err := os.WriteFile(filepath.Join(dir, "Dyn2.pm"), []byte("package Dyn2; use Exporter 'import'; our @EXPORT = names(); 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ src, module string }{
		{"use Dyn; print bar (undef);", "Dyn"},
		{"use Dyn 'baz', qw(a b); print bar (undef);", "Dyn"},
		{"use Dyn; use Dyn 'baz'; print bar (undef);", "Dyn"},
		{"use Dyn2; print bar (undef);", "Dyn2"},
		{"use Dyn; use Dyn2; print bar (undef);", ""},
		{"use Dyn @x; print bar (undef);", ""},
		{"no Dyn 'baz'; print bar (undef);", ""},
		{"use if 1, 'Dyn', 'baz'; print bar (undef);", ""},
		{"{ package P; use Dyn; } print bar (undef);", ""},
		{"BEGIN { foo() } print bar (undef);", ""},
		{"BEGIN { foo() } use Dyn; print bar (undef);", ""},
		{"use Dyn; print P::bar (undef);", ""},
		{"use Test::More; print bar (undef);", ""},
	} {
		src := c.src
		res := nodeInfer(t, nodeSPPF(t, src).Root(), src, infer.Options{Loaded: load.Load([]byte(src), dir)})
		ds := ambiguous8(res)
		if len(ds) != 1 {
			t.Errorf("%q: %v, want one ambiguity", src, res.Diagnostics)
			continue
		}
		got := ds[0].Suggestion
		if named := strings.Contains(got, " "+c.module+".tpm ") && strings.Contains(got, `"bar"`); c.module != "" && !named || c.module == "" && got != "" {
			t.Errorf("%q: the hint is %q, want it to name %q and bar", src, got, c.module)
		}
	}
}

// TestG8NestedSitesOneDiagnosticEach: a site inside another's readings is walked under each, and nodes nest over one
// stretch of source; each stretch gets one warning.
func TestG8NestedSitesOneDiagnosticEach(t *testing.T) {
	src := "BEGIN { foo() } print bar (print bar (print bar (undef)));"
	res, _ := analyzeLoaded(t, src)
	seen := map[uint32]bool{}
	for _, d := range ambiguous8(res) {
		if seen[d.StartByte] {
			t.Errorf("%q: two warnings at byte %d", src, d.StartByte)
		}
		seen[d.StartByte] = true
	}
	if len(seen) != 3 {
		t.Errorf("%q: warnings at %d sites, want 3: %v", src, len(seen), res.Diagnostics)
	}

	// The term and the list around it are one stretch, and each has two readings that differ, in other things.
	src = `my $x = "a"; [], 1;`
	root, n := twoTerms(t, src, `"a"`, "[]")
	outer := node("term ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE", n)
	outer.kids = [][]*built{{leaf("PERLY_PAREN_OPEN", n.span.Start, n.span.Start), node("expr ::= listexpr", node("listexpr ::= term", n)), leaf("PERLY_PAREN_CLOSE", n.span.End, n.span.End)}}
	outer.sym = "expr"
	addReading(t, outer, &built{sym: "expr", rules: []string{"expr ::= listexpr"}, kids: [][]*built{{builtText(t, root, src, "listexpr", "[], 1")}}})
	res = nodeInfer(t, node("grammar ::= remember stmtseq", leaf("remember", 0, 0), outer), src, infer.Options{})
	if ds := ambiguous8(res); len(ds) != 1 {
		t.Errorf("%q: %v, want one warning", src, ds)
	}
}

// nestedPrints is n prints nested, each of two readings that agree after an unread BEGIN block, around inner.
func nestedPrints(n int, inner string) string {
	return "BEGIN { foo() } " + strings.Repeat("print bar (!", n) + inner + strings.Repeat(")", n) + ";"
}

// cutPrint is the seventh print of src, a nestedPrints, which lies in 64 combinations of readings already.
func cutPrint(root cst.SPPFNode, src string) (cst.SPPFNode, bool) {
	at := 0
	for range 7 {
		k := strings.Index(src[at:], "print")
		if k < 0 {
			return root, false
		}
		at += k + 1
	}
	for _, n := range preorder(root) {
		if n.Span().Start == at-1 && n.Readings() > 1 {
			return n, true
		}
	}
	return root, false
}

// TestG8BranchingBoundCut: nested nodes of two readings are walked once for each combination, up to 64. A node past
// that is not walked: it is typed Any, and a variable assigned in it holds anything of its sigil after it. A reading
// perl does not take counts for none, so 100 prints of a handle are not cut.
func TestG8BranchingBoundCut(t *testing.T) {
	for _, c := range []struct {
		n   int
		cut bool
	}{{1, false}, {6, false}, {7, true}, {40, true}} {
		src := nestedPrints(c.n, "1")
		res, root := analyzeLoaded(t, src)
		if len(res.Diagnostics) > 0 != c.cut {
			t.Errorf("%d deep: %v, want a node cut: %v", c.n, res.Diagnostics, c.cut)
		}
		n, ok := cutPrint(root, src)
		if ok != c.cut {
			t.Errorf("%d deep: a seventh print of two readings: %v, want %v", c.n, ok, c.cut)
		}
		if ok {
			if typ := res.Types[n.ID()]; typ != ptypes.Any {
				t.Errorf("%d deep: the node cut is %v, want Any", c.n, typ)
			}
			if ds := ambiguous8(res); len(ds) != 1 || int(ds[0].StartByte) != n.Span().Start || !strings.Contains(ds[0].Message, "64") {
				t.Errorf("%d deep: %v, want one ambiguity, at the node cut", c.n, ds)
			}
		}
	}
	src := "my $s = 1; " + nestedPrints(7, "($s = 'a')") + " $s;"
	res, _ := analyzeLoaded(t, src)
	if sym, _ := res.Symbols.Lookup("$s"); sym.Type != ptypes.Scalar {
		t.Errorf("%q: $s is %v after the cut, want Scalar", src, sym.Type)
	}
	src = "sub f { " + nestedPrints(7, "return 'a'") + " return 1 } f();"
	res, root := analyzeLoaded(t, src)
	if got := typeText(t, res, root, src, "f()"); got != ptypes.Unknown {
		t.Errorf("%q: f() is %v, though the cut holds a return", src, got)
	}
	src = strings.TrimPrefix(nestedPrints(100, "1"), "BEGIN { foo() } ")
	if res, _ := analyzeLoaded(t, src); len(res.Diagnostics) > 0 {
		t.Errorf("100 deep, nothing unread: %v, want nothing", res.Diagnostics)
	}
}

// TestG8EachReadingItsError: where each reading left has an error of its own, each is reported, with the ambiguity.
func TestG8EachReadingItsError(t *testing.T) {
	src := `my $u = undef; my $x = $u + 1; $u . "a";`
	root, n := twoTerms(t, src, "$u + 1", `$u . "a"`)
	res := nodeInfer(t, root, src, infer.Options{})
	checkKept(t, res, n, src, 0, 1)
	d := ambiguous8(res)
	// The second is reported where it is written too, once.
	if len(res.Diagnostics) != 3 || len(d) != 1 || !strings.Contains(d[0].Message, "in their errors") {
		t.Errorf("%q: %v, want two errors and one ambiguity", src, res.Diagnostics)
	}
}

// TestSettledUnderHandleReading: a node of the CST is opaque where nothing settles it, and has the reading it is settled
// on where something does, also under a handle reading picked over an earlier call.
func TestSettledUnderHandleReading(t *testing.T) {
	for _, c := range []struct {
		src               string
		handle, unsettled bool
	}{
		{"print STDERR (1);", true, false},
		{"BEGIN { foo() } print STDERR (1);", true, false},
		{"BEGIN { foo() } print STDERR (!print FH (1));", true, false},
		{"BEGIN { foo() } print STDERR (!print bar (undef));", true, true},
		{"BEGIN { foo() } print STDERR (undef);", false, true},
		{"BEGIN { foo() } my $x = 1; print STDERR ($x = 2, $x);", true, false},
		{"sub bar { 1 } print bar (1);", false, false},
	} {
		res, root, tree := buildCST(t, c.src, loaded(c.src))
		at := map[cst.ID]cst.CSTNode{}
		handle, unsettled := false, false
		for _, n := range preorder(tree.Root()) {
			at[n.ID()] = n
			handle = handle || n.Symbol() == "indirob" && n.Marks()&cst.Unsettled == 0
			unsettled = unsettled || n.Marks()&cst.Unsettled != 0
		}
		for _, n := range preorder(root) {
			m, reached := at[n.ID()]
			if n.Readings() < 2 || !reached {
				continue
			}
			r, ok := res.Settled[n.ID()]
			rule, opaque := "", m.Marks()&cst.Unsettled != 0
			if ok {
				rule = n.Rule(r)
			}
			if ok == opaque || ok && m.Rule(0) != rule {
				t.Errorf("%q: %s at %v is settled on %q: %v, and unsettled in the CST: %v", c.src, n.Symbol(), n.Span(), rule, ok, opaque)
			}
		}
		if handle != c.handle || unsettled != c.unsettled {
			t.Errorf("%q: a handle: %v, unsettled: %v; want %v, %v", c.src, handle, unsettled, c.handle, c.unsettled)
		}
	}
}

// TestG8BoundCutIsUnsettled: a node the bound cuts keeps every reading, is settled on none, and is opaque in the CST.
func TestG8BoundCutIsUnsettled(t *testing.T) {
	src := nestedPrints(9, "1")
	res, root, tree := buildCST(t, src, loaded(src))
	n, ok := cutPrint(root, src)
	if !ok {
		t.Fatalf("%q: no node is cut", src)
	}
	checkSettled(t, src, res, n.ID(), n.Span(), -1, true)
	if got := res.Kept[n.ID()]; len(got) != n.Readings() {
		t.Errorf("%q: readings %v are kept of the node cut, want all %d", src, got, n.Readings())
	}
	met := false
	for _, m := range preorder(tree.Root()) {
		if m.ID() == n.ID() {
			met = true
			if m.Readings() != 0 || m.Marks()&cst.Unsettled == 0 {
				t.Errorf("%q: the node cut has %d readings in the CST, marks %v", src, m.Readings(), m.Marks())
			}
		}
	}
	if !met {
		t.Errorf("%q: the CST does not reach the node cut, so this shows nothing", src)
	}
}

// TestInferBuildsCST: the CST has one reading at each node, the one the analysis settles it on, and none where it does
// not; the analysis reads it as it does the SPPF, and finds nothing more in it.
func TestInferBuildsCST(t *testing.T) {
	src := "BEGIN { foo() } sub inc { my $n = shift; return $n + 1 } my @l = (1, 2);\n" +
		"print STDERR ($_) for map { inc($_) } @l; print bar (undef);\n"
	res, _, tree := buildCST(t, src, loaded(src))
	settled, opaque := 0, 0
	for _, n := range preorder(tree.Root()) {
		if n.Readings() > 1 {
			t.Errorf("%q: %s at %v has %d readings in the CST", src, n.Symbol(), n.Span(), n.Readings())
		}
		if _, ok := res.Settled[n.ID()]; ok {
			settled++
		}
		if n.Marks()&cst.Unsettled != 0 {
			opaque++
			if res.Types[n.ID()] == ptypes.Unknown {
				t.Errorf("%q: %s at %v is unsettled and has no type", src, n.Symbol(), n.Span())
			}
		}
	}
	if settled == 0 || opaque == 0 {
		t.Errorf("%q: %d nodes settled and %d not, so this shows nothing of one", src, settled, opaque)
	}
	again := nodeInfer(t, tree.Root(), src, loaded(src))
	if len(again.Diagnostics) > 0 || len(again.Kept) > 0 {
		t.Errorf("%q: the analysis of the CST finds %v and nodes of several readings %v", src, again.Diagnostics, again.Kept)
	}
	if got := typeText(t, res, nodeSPPF(t, src).Root(), src, "inc($_)"); got != again.Types[nodeText(t, tree.Root(), src, "inc($_)").ID()] {
		t.Errorf("%q: inc($_) is %v in the SPPF and not in the CST", src, got)
	}

	// The first reading of this print, $fh a handle, has an error the second lacks, so it is settled on the second.
	src, root, print := printFh(t, "my $fh = undef; ")
	slices.Reverse(print.rules)
	slices.Reverse(print.kids)
	res = nodeInfer(t, root, src, infer.Options{})
	if got, ok := res.Settled[print.ID()]; got != 1 || !ok {
		t.Errorf("%q: the print is settled on %d, %v; want 1, as the first reading, of an undef $fh, has it", src, got, ok)
	}
}

// TestG8NameOfTwoReadingsSettles: a word the grammar reads by two rules is one name either way, so the node settles.
func TestG8NameOfTwoReadingsSettles(t *testing.T) {
	src := "Foo"
	n := node("indirob ::= BAREWORD", leaf("BAREWORD", 0, 3))
	addReading(t, n, node("indirob ::= PRIVATEREF", leaf("PRIVATEREF", 0, 3)))
	checkSettled(t, src, nodeInfer(t, n, src, infer.Options{}), n.ID(), n.span, 0, false)
}

// TestG8BothUnknownIsUnsettled: readings that agree only in having no type settle nothing, silently. perl 5.42.0 reads
// inv(Ops(1)), where the first reading is Ops->inv(1). A name has no type to know, so two readings of one settle.
func TestG8BothUnknownIsUnsettled(t *testing.T) {
	src := "sub inv { foo(1) } my $x = inv Ops(1);"
	res, root := analyzeLoaded(t, src)
	names := 0
	for _, n := range preorder(root) {
		switch sp := n.Span(); {
		case n.Readings() < 2:
		case n.Symbol() == "indirob":
			names++
			checkSettled(t, src, res, n.ID(), sp, 0, false)
		case n.Symbol() == "term":
			checkSettled(t, src, res, n.ID(), sp, -1, false)
		}
	}
	if names == 0 {
		t.Errorf("%q: no name of two readings, so this shows nothing of one", src)
	}
}

// TestSettledAsIfUnreadBringsNothing: of readings that agree, the CST has the one that needs nothing from an import the
// loader did not read, as perl 5.42.0 reads each row (`-MO=Concise`) where that import brings nothing.
func TestSettledAsIfUnreadBringsNothing(t *testing.T) {
	const unread = "BEGIN { foo() } "
	for _, c := range []struct {
		src    string
		handle bool // the slot's word is the handle or the object, not a call
	}{
		{unread + "print STDERR (1);", true},
		{unread + "sub FH; print FH (1);", false},
		{unread + "new Foo (1);", true},
		{unread + "sub new { bless {}, shift } new Foo (1);", false},
	} {
		_, _, tree := buildCST(t, c.src, loaded(c.src))
		got := slices.ContainsFunc(preorder(tree.Root()), func(n cst.CSTNode) bool { return n.Symbol() == "indirob" })
		if got != c.handle {
			t.Errorf("%q: the slot is a handle: %v, want %v", c.src, got, c.handle)
		}
	}
}

// TestG8SubDeclaredInCutNode: a sub declared in a node the bound cuts is declared after it, as perl 5.42.0 has it: with
// its prototype `($$)`, `f(1)` is "Not enough arguments for main::f".
func TestG8SubDeclaredInCutNode(t *testing.T) {
	src := nestedPrints(7, "do { sub f($$) { 1 } sub X() { 3 } 1 }") + " my $x = X; f(1);"
	res, root := analyzeLoaded(t, src)
	if !slices.Contains(codes(res.Diagnostics), infer.CodeCallArity) {
		t.Errorf("%q: %v, want the arity error of f(1)", src, res.Diagnostics)
	}
	at, met := strings.LastIndex(src, "X;"), false
	for _, n := range preorder(root) {
		if n.Span() == (cst.Span{Start: at, End: at + 1}) && n.Readings() > 1 {
			met = true
			if k := res.Kept[n.ID()]; len(k) != 1 || ruleOf(n, k[0]) != "term ::= FUNC0SUB" {
				t.Errorf("%q: X keeps readings %v, want its call alone", src, k)
			}
		}
	}
	if !met {
		t.Errorf("%q: X has one reading, so this shows nothing", src)
	}
}
