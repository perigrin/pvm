// ABOUTME: Pins what AnalyzeNode does where several readings are left: agreeing readings settle the node, disagreeing
// ABOUTME: ones get the ambiguous note (G8), an unknown type does neither; the bound on nesting; and the CST built.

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

// ambiguous8 is the G8 notes of res, in order.
func ambiguous8(res *infer.NodeAnalysis) []infer.Diagnostic {
	var out []infer.Diagnostic
	for _, d := range res.Diagnostics {
		if d.Code == infer.CodeAmbiguous {
			out = append(out, d)
		}
	}
	return out
}

// settledAt is the reading the node id is settled on, -1 for none.
func settledAt(res *infer.NodeAnalysis, id cst.ID) int {
	if r, ok := res.Settled[id]; ok {
		return r
	}
	return -1
}

// checkSettled checks the reading the node id, at the bytes at, is settled on, -1 for none, and whether it gets a G8.
func checkSettled(t *testing.T, src string, res *infer.NodeAnalysis, id cst.ID, at cst.Span, settled int, reported bool) {
	t.Helper()
	if got := settledAt(res, id); got != settled {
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

// third gives n, of two readings, the first of other as a third.
func third(t *testing.T, n, other *built) {
	t.Helper()
	if n.sym != other.sym || len(n.rules) != 2 {
		t.Fatalf("%s of %d readings and %s: want one symbol, and two readings", n.sym, len(n.rules), other.sym)
	}
	n.rules, n.kids = append(n.rules, other.rules[0]), append(n.kids, other.kids[0])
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
	third(t, n, builtText(t, root, src, "term", "[]"))
	checkSettled(t, src, nodeInfer(t, root, src, infer.Options{}), n.ID(), n.span, -1, true)

	src = `my $x = 1; $x = "a"; $x = foo(1);`
	root, n = twoTerms(t, src, `$x = "a"`, "$x = foo(1)")
	checkSettled(t, src, nodeInfer(t, root, src, infer.Options{}), n.ID(), n.span, -1, false)
}

// TestG8AllFailAgreeNoG8: where every reading left has the same error it is reported once, and no ambiguity.
func TestG8AllFailAgreeNoG8(t *testing.T) {
	src := `my $u = undef; my $x = $u + 1;`
	root, n := twoTerms(t, src, "$u + 1", "$u + 1")
	res := nodeInfer(t, root, src, infer.Options{})
	checkKept(t, res, n, src, 0, 1)
	checkSettled(t, src, res, n.ID(), n.span, 0, false)
	if len(res.Diagnostics) != 1 || res.Diagnostics[0].Severity != infer.Error {
		t.Errorf("%q: %v, want the error of the sum", src, res.Diagnostics)
	}
}

// TestG8NodeTypedAsJoin: a node whose readings give it two types has their join, neither's own.
func TestG8NodeTypedAsJoin(t *testing.T) {
	src := `my $x = "a"; [];`
	for _, order := range [][2]string{{`"a"`, "[]"}, {"[]", `"a"`}} {
		root, n := twoTerms(t, src, order[0], order[1])
		want := ptypes.Join(ptypes.Str, ptypes.ArrayRef)
		if got := nodeInfer(t, root, src, infer.Options{}).Types[n.ID()]; got != want || got == ptypes.Str || got == ptypes.ArrayRef {
			t.Errorf("%q: typed %v, want %v", src, got, want)
		}
	}
}

// TestG8DisagreeOnSymbolTableEffect: readings of one type that leave a name otherwise, or declare another name or
// another prototype, are told apart by a warning. Where only one of them knows what it leaves, the node is unsettled,
// silently; and what perl may have of the two is not relied on after it.
func TestG8DisagreeOnSymbolTableEffect(t *testing.T) {
	const declare, variable = "differ in what they declare", "differ in what they leave a variable"
	for _, c := range []struct{ before, first, second, want string }{
		{"", "!do { sub g($$) { 1 } 1 }", "!do { sub g($) { 1 } 1 }", declare},
		{"", "!do { sub g; 1 }", "!do { 2 }", declare},
		{"", "!do { sub g { 1 } 1 }", "!do { 2 }", declare},
		{"", "!do { use vars '$v'; 1 }", "!do { 2 }", declare},
		{"", "!(my $q)", "!(my $w)", declare},
		{"", "!(my $q)", "!2", declare},
		{"", "!(my $q)", "!(my $q)", ""},
		{"", "!do { my $q; 1 }", "!2", ""},
		{"", "!do { sub g($$) { 1 } 1 }", "!do { sub g($$) { 1 } 2 }", ""},
		{"my %h; ", "!(%h = (a => 1, b => []))", "!(%h = (a => [], b => 1))", variable},
		{"my %h; ", "!(%h = (a => 1))", "!(%h = (a => 1))", ""},
		{"my %h; ", "!(%h = (a => 1))", "!(%h = (a => 1, b => 1))", "unsettled"},
		{"my %h; ", "!(%h = (a => 1, b => 1))", "!(%h = (a => 1))", "unsettled"},
		{"my @a; ", "!(@a = (1))", "!(@a = ([]))", variable},
		{"", "!do { sub g { 1 } 1 }", "!do { sub g { [] } 1 }", declare},
		{"my $x; ", "!($x = Foo->new)", "!($x = Bar->new)", variable},
		{"my $x; ", "!($x = Foo->new)", "!($x = bless {}, $c)", "unsettled"},
		{"my $x; ", "!($x = Foo->new)", "!($x = Foo->new)", ""},
	} {
		src := c.before + c.first + "; " + c.second + ";"
		if c.first == c.second {
			src = c.before + c.first + ";"
		}
		root, n := twoTerms(t, src, c.first, c.second)
		res := nodeInfer(t, root, src, infer.Options{})
		settled := -1
		if c.want == "" {
			settled = 0
		}
		reported := c.want == declare || c.want == variable
		checkSettled(t, src, res, n.ID(), n.span, settled, reported)
		if ds := ambiguous8(res); reported && len(ds) == 1 && !strings.HasSuffix(ds[0].Message, c.want) {
			t.Errorf("%q: %v, want one that ends %q", src, ds, c.want)
		}
	}

	// perl has one of two prototypes, or a sub only one reading declares, so neither rules on the words after it.
	for _, second := range []string{"!do { sub g($) { 1 } 1 }", "!do { 2 }"} {
		src := "!do { sub g($$) { 1 } 1 }; 0; g(1); print g (1); " + second + ";"
		root, _ := twoTerms(t, src, "!do { sub g($$) { 1 } 1 }", second)
		if res := nodeInfer(t, root, src, loaded(src)); slices.Contains(codes(res.Diagnostics), infer.CodeCallArity) {
			t.Errorf("%q: %v, want no error of g's arguments", src, res.Diagnostics)
		} else if handle, call := keptHandle(res, root, src, "g"); !handle || !call {
			t.Errorf("%q: print keeps the handle: %v, the call: %v; want both", src, handle, call)
		} else if print := builtText(t, root, src, "listop", "print g (1)"); settledAt(res, print.ID()) != -1 {
			t.Errorf("%q: print is settled, though perl may have the sub", src)
		}
	}
	src := "!do { sub X() { 3 } 1 }; my $x = X; !do { 2 };"
	root, _ := twoTerms(t, src, "!do { sub X() { 3 } 1 }", "!do { 2 }")
	checkKept(t, nodeInfer(t, root, src, loaded(src)), builtText(t, root, src, "term", "X"), src, 0, 1)
	// Nor is what it gives, or what a variable only one declares holds.
	for _, c := range []struct{ before, first, second, after string }{
		{"", "!do { sub g { undef } 1 }", "!do { sub g { 1 } 1 }", "g() + 1;"},
		{"", "!do { sub g { undef } 1 }", "!do { 2 }", "g() + 1;"},
		{"", "!(my $q = undef)", "!2", "$q + 1;"},
		{"", "!do { 2 }", "!do { use vars '$v'; 1 }", "use strict; $v;"},
	} {
		src := c.before + c.first + "; 0; " + c.after + " " + c.second + ";"
		root, _ := twoTerms(t, src, c.first, c.second)
		res := nodeInfer(t, root, src, loaded(src))
		if len(res.Diagnostics) != 1 || len(ambiguous8(res)) != 1 || len(res.Strict) > 0 {
			t.Errorf("%q: %v and %v, want the ambiguity alone", src, res.Diagnostics, res.Strict)
		}
	}
	// What a reading that is ruled out declares, perl does not have.
	src = "!2; (undef() + 1, my $q);"
	_, n := twoTerms(t, src, "!2", "(undef() + 1, my $q)")
	res := nodeInfer(t, node("grammar ::= remember stmtseq", leaf("remember", 0, 0), n), src, infer.Options{})
	checkKept(t, res, n, src, 0)
	if _, ok := res.Symbols.Lookup("$q"); ok {
		t.Errorf("%q: $q is declared, by the reading ruled out", src)
	}
}

// TestReadingsWalkedApart: what one reading declares or assigns is not there for the next, nor for what is walked
// apart from the node.
func TestReadingsWalkedApart(t *testing.T) {
	const declares, uses = "!do { sub g { undef } 1 }", "!(g() + 1)"
	src := declares + "; " + uses + ";"
	root, n := twoTerms(t, src, declares, uses)
	checkKept(t, nodeInfer(t, root, src, infer.Options{}), n, src, 0, 1)

	// The same with the sub declared by both readings of a node under the first.
	src = "![" + declares + "]; " + uses + ";"
	root, _ = twoTerms(t, src, declares, declares)
	n = builtText(t, root, src, "term", "!["+declares+"]")
	addReading(t, n, builtText(t, root, src, "term", uses))
	checkKept(t, nodeInfer(t, root, src, infer.Options{}), n, src, 0, 1)

	// The mark of a value that may be undef, which keeps lc quiet, is there after them whichever has it.
	const may, none = "!($x = blessed($r))", "!($x = 1)"
	for _, order := range [][2]string{{may, none}, {none, may}} {
		src := "use Scalar::Util 'blessed'; my ($x, $r) = (1, 1); " + order[0] + "; 0; lc($x); " + order[1] + ";"
		root, n := twoTerms(t, src, order[0], order[1])
		res := nodeInfer(t, root, src, loaded(src))
		checkKept(t, res, n, src, 0, 1)
		if len(res.Diagnostics) != len(ambiguous8(res)) {
			t.Errorf("%q: %v, want nothing of lc", src, res.Diagnostics)
		}
	}

	src = "my ($c, $u) = (1, 1); if ($c) { !($u = undef) } else { $u + 1 }"
	root, _ = twoTerms(t, src, "!($u = undef)", "!($u = undef)")
	if res := nodeInfer(t, root, src, infer.Options{}); len(res.Diagnostics) > 0 {
		t.Errorf("%q: %v, want nothing, as the else has no undef $u", src, res.Diagnostics)
	}

	// Nor is what only one reading of a node under the first declares: in the other, new is no sub and $v no global. The
	// chart leaves P open only after a sub new, so that reading is from a source that has one.
	const second, before = "!(new P (1), $v)", "sub new { 1 } "
	src = "use strict; ![!do { 2 }]; " + second + "; !do { use vars '$v'; sub new { 1 } 1 };"
	root, _ = twoTerms(t, src, "!do { 2 }", "!do { use vars '$v'; sub new { 1 } 1 }")
	open := builtText(t, copied(nodeSPPF(t, before+second+";").Root(), 0), before+second+";", "term", second)
	open = copied(open, strings.Index(src, second)-len(before))
	addReading(t, builtText(t, root, src, "term", "![!do { 2 }]"), open)
	res := nodeInfer(t, root, src, loaded(src))
	checkKept(t, res, builtText(t, open, src, "term", "new P (1), $v"), src, 0) // its first reading has the object
	if len(res.Strict) != 1 {
		t.Errorf("%q: strict errors %v, want the one of $v", src, res.Strict)
	}

	// What both declare alike is there after them, as after one: g gives undef, also where they are in
	// one branch, since perl declares it as it compiles, and the block's own $q stays in its scope.
	for _, src := range []string{
		"!do { my $q; sub g { undef } 1 }; g() + 1;",
		"my $c = 1; $c || !do { my $q; sub g { undef } 1 }; g() + 1;",
	} {
		root, _ = twoTerms(t, src, "!do { my $q; sub g { undef } 1 }", "!do { my $q; sub g { undef } 1 }")
		res := nodeInfer(t, root, src, infer.Options{})
		if len(res.Diagnostics) != 1 || res.Diagnostics[0].Severity != infer.Error {
			t.Errorf("%q: %v, want the error of g() + 1", src, res.Diagnostics)
		}
		if !slices.ContainsFunc(res.Symbols.AllSymbols(), func(s infer.Symbol) bool { return s.Name == "$q" }) {
			t.Errorf("%q: the $q of the block is in no scope", src)
		}
	}

	for _, c := range [][2]string{{"my $c = 1; $c && ", "!(my $q = 1)"}, {"my $c = 1; $c ? 2 : ", "!(my $q)"}} {
		src := c[0] + c[1] + "; $q;"
		a, _ := nodeInfer(t, nodeSPPF(t, src).Root(), src, infer.Options{}).Symbols.Lookup("$q")
		root, _ = twoTerms(t, src, c[1], c[1])
		if b, ok := nodeInfer(t, root, src, infer.Options{}).Symbols.Lookup("$q"); !ok || a.Name != b.Name || a.Type != b.Type {
			t.Errorf("%q: $q is %v after two readings that declare it, want %v as after one", src, b, a)
		}
	}
}

// TestG8SurvivorsDisagreeDiagnostic: a node whose readings give it two types is unsettled, and gets one warning, which
// says what they differ in; so does one whose readings leave a variable, or give the returns of the sub around it, two
// types. Of three readings any two may differ.
func TestG8SurvivorsDisagreeDiagnostic(t *testing.T) {
	src := `my $x = "a"; [];`
	root, n := twoTerms(t, src, `"a"`, "[]")
	res := nodeInfer(t, root, src, infer.Options{})
	checkKept(t, res, n, src, 0, 1)
	checkSettled(t, src, res, n.ID(), n.span, -1, true)
	want := infer.Diagnostic{StartByte: uint32(n.span.Start), EndByte: uint32(n.span.End), Severity: infer.Info,
		Code: infer.CodeAmbiguous, Message: "this has 2 readings left, and they differ in type"}
	if len(res.Diagnostics) != 1 || res.Diagnostics[0] != want {
		t.Errorf("%q: %v, want %v", src, res.Diagnostics, want)
	}

	src = `my $x = "a"; foo(1); [];`
	root, n = twoTerms(t, src, `"a"`, "foo(1)")
	third(t, n, builtText(t, root, src, "term", "[]"))
	checkSettled(t, src, nodeInfer(t, root, src, infer.Options{}), n.ID(), n.span, -1, true)

	src = `my $x = 1; ($x = "a", 1); ($x = [], 1);`
	root, n = twoTerms(t, src, `($x = "a", 1)`, `($x = [], 1)`)
	res = nodeInfer(t, root, src, infer.Options{})
	checkSettled(t, src, res, n.ID(), n.span, -1, true)
	if d := ambiguous8(res); len(d) != 1 || !strings.HasSuffix(d[0].Message, "differ in what they leave a variable") {
		t.Errorf("%q: %v, want one about the variable", src, d)
	}

	src = `sub f { return "a"; return foo(1); }`
	root, n = twoTerms(t, src, `return "a"`, "return foo(1)")
	checkSettled(t, src, nodeInfer(t, root, src, infer.Options{}), n.ID(), n.span, -1, false)

	src = `sub f { return foo(1) if $c; return "a"; return []; }`
	root, n = twoTerms(t, src, `return "a"`, "return []")
	checkSettled(t, src, nodeInfer(t, root, src, infer.Options{}), n.ID(), n.span, -1, false)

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
		{"use Dyn v1.2.3 'baz'; print bar (undef);", "Dyn"},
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
	src = `my $x = "a"; [], my $q;`
	root, n := twoTerms(t, src, `"a"`, "[]")
	outer := node("term ::= PERLY_PAREN_OPEN expr PERLY_PAREN_CLOSE", n)
	outer.kids = [][]*built{{leaf("PERLY_PAREN_OPEN", n.span.Start, n.span.Start), node("expr ::= listexpr", node("listexpr ::= term", n)), leaf("PERLY_PAREN_CLOSE", n.span.End, n.span.End)}}
	outer.sym = "expr"
	addReading(t, outer, &built{sym: "expr", rules: []string{"expr ::= listexpr"}, kids: [][]*built{{builtText(t, root, src, "listexpr", "[], my $q")}}})
	res = nodeInfer(t, node("grammar ::= remember stmtseq", leaf("remember", 0, 0), outer), src, infer.Options{})
	if ds := ambiguous8(res); len(ds) != 1 {
		t.Errorf("%q: %v, want one warning", src, ds)
	}
}

// TestG8OnlyOfWhatIsSettled: of readings that agree, one the node is not settled on reports no ambiguity under it. Two
// ambiguities that start at one byte and end at two are two.
func TestG8OnlyOfWhatIsSettled(t *testing.T) {
	src := "!2; ![1]; [];"
	for _, order := range [][2]string{{"!2", "![1]"}, {"![1]", "!2"}} {
		root, _ := twoTerms(t, src, "1", "[]")
		n := builtText(t, root, src, "term", order[0])
		addReading(t, n, builtText(t, root, src, "term", order[1]))
		res := nodeInfer(t, node("grammar ::= remember stmtseq", leaf("remember", 0, 0), n), src, infer.Options{})
		if got, ok := res.Settled[n.ID()]; got != 0 || !ok {
			t.Errorf("%q: settled on %d, %v, want 0", src, got, ok)
		}
		if ds := ambiguous8(res); len(ds) > 0 != (order[1] == "!2") {
			t.Errorf("%q: %v, want one only under the reading settled on, %q", src, ds, order[0])
		}
	}

	src = `my $x = "a" . "b"; []; [1];`
	root, inner := twoTerms(t, src, `"a"`, "[]")
	addReading(t, builtText(t, root, src, "term", `"a" . "b"`), builtText(t, root, src, "term", "[1]"))
	res := nodeInfer(t, root, src, infer.Options{})
	if ds := ambiguous8(res); len(ds) != 2 || ds[0].StartByte != ds[1].StartByte || len(res.Kept[inner.ID()]) != 2 {
		t.Errorf("%q: %v, want two warnings that start together", src, ds)
	}
}

// printsBothWays makes the list print's call reading takes a, b, and the one its handle reading does b, a.
func printsBothWays(t *testing.T, print, a, b *built) {
	t.Helper()
	if len(print.kids) != 2 || len(print.kids[0]) != 2 || len(print.kids[1]) != 3 {
		t.Fatalf("the print's readings are %v, want the call and then the handle", print.rules)
	}
	list := func(a, b *built) *built {
		return node("listexpr ::= listexpr PERLY_COMMA term", node("listexpr ::= term", a), leaf("PERLY_COMMA", a.span.End, a.span.End), b)
	}
	call, handle := node("optlistexpr ::= listexpr", list(a, b)), list(b, a)
	call.span, handle.span = print.kids[0][1].span, print.kids[1][2].span
	print.kids[0][1], print.kids[1][2] = call, handle
}

// TestG8NodeUnderHasTwoTypes: readings of one type that give a node under both two types disagree in type.
func TestG8NodeUnderHasTwoTypes(t *testing.T) {
	src := "BEGIN { foo() } my $x = 1; print bar ($x); !($x = []);"
	root := copied(nodeSPPF(t, src).Root(), 0)
	print := builtText(t, root, src, "listop", "print bar ($x)")
	printsBothWays(t, print, builtText(t, root, src, "term", "!($x = [])"), builtText(t, print, src, "term", "$x"))
	res := nodeInfer(t, root, src, loaded(src))
	checkSettled(t, src, res, print.ID(), print.span, -1, true)
	if ds := ambiguous8(res); len(ds) == 1 && !strings.HasSuffix(ds[0].Message, "differ in type") {
		t.Errorf("%q: %v, want one that ends in type", src, ds)
	}
}

// TestSettledChoicesGoTogether: where a node is settled on its second reading, a node both readings share is settled as
// the second has it. The first has $u undef before `$u + 1`, whose error rules that reading of the shared node out.
func TestSettledChoicesGoTogether(t *testing.T) {
	src := "BEGIN { foo() } my $u = 1; print bar ($u + 1); 1 + 1; !($u = undef);"
	root, inner := twoTerms(t, src, "$u + 1", "1 + 1")
	undef := builtText(t, root, src, "term", "!($u = undef)")
	print := builtText(t, root, src, "listop", "print bar ($u + 1)")
	printsBothWays(t, print, undef, inner)
	res := nodeInfer(t, root, src, loaded(src))
	if got, ok := res.Settled[print.ID()]; got != 1 || !ok {
		t.Fatalf("%q: the print is settled on %d, %v, want 1: %v", src, got, ok, res.Diagnostics)
	}
	if got, ok := res.Settled[inner.ID()]; got != 0 || !ok {
		t.Errorf("%q: `$u + 1` is settled on %d, %v, want 0, as the handle's reading has it", src, got, ok)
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
	// The sixth print is in 32 combinations. Its handle reading, which the sub foo rules out, does not count as a third.
	src = "sub foo; " + nestedPrints(5, "print foo (1)")
	tree, met := copied(nodeSPPF(t, src).Root(), 0), false
	for _, n := range preorder(tree) {
		if src[n.span.Start:n.span.End] == "print foo (1)" && n.Readings() == 2 {
			met = true
			call := 0
			if slices.ContainsFunc(n.kids[0], func(c *built) bool { return c.sym == "indirob" }) {
				call = 1
			}
			n.rules, n.kids = append(n.rules, n.rules[call]), append(n.kids, n.kids[call])
			res = nodeInfer(t, tree, src, loaded(src))
			checkKept(t, res, n, src, call, 2)
			if len(res.Diagnostics) > 0 {
				t.Errorf("%q: %v, want nothing cut", src, res.Diagnostics)
			}
			break
		}
	}
	if !met {
		t.Errorf("%q: the sixth print has not two readings, so this shows nothing", src)
	}
	src = strings.TrimPrefix(nestedPrints(100, "1"), "BEGIN { foo() } ")
	if res, _ := analyzeLoaded(t, src); len(res.Diagnostics) > 0 {
		t.Errorf("100 deep, nothing unread: %v, want nothing", res.Diagnostics)
	}
}

// TestG8AllReadingsFailNoCrash: where each reading left has an error of its own, each is reported, with the ambiguity.
func TestG8AllReadingsFailNoCrash(t *testing.T) {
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
	src := "BEGIN { foo() } sub inv { foo(1) } my $x = inv Ops(1);" // what is unread may declare Ops or name it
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

// TestG8CutForgetsWhatItMayChange: what a node past the bound may declare again is not known after it. perl 5.42.0 runs
// each row.
func TestG8CutForgetsWhatItMayChange(t *testing.T) {
	for _, c := range []struct{ before, inner, after string }{
		{"sub g { undef } ", "do { no warnings; sub g { 1 } 1 }", "g() + 1;"},
		{"sub g { undef } ", "do { no warnings; package main; sub g { 1 } 1 }", "g() + 1;"},
		{"sub g($$) { undef } ", "do { no warnings; package main; undef &g; sub g($) { 1 } 1 }", "&g(1);"},
		{"my sub g; ", "do { sub g { 1 } 1 }", "g() + 1;"},
		{"sub g { 1 } ", "do { my sub g($$) { 1 } 1 }", "g(1);"},
		{"", "do { package P; sub g($$) { 1 } 1 }", "sub g; g(1);"},
		{"sub g; ", "do { package P; sub g($$) { 1 } 1 }", "g(1);"},
		{"my $u = undef; ", "($u = 1)", "$u + 1;"},
		{"my $u = undef; { ", "(my $u = 1)", "$u + 1; }"},
		{"my $u = undef; ", "$u++", "$u + 1;"},
		{"my sub g { undef } ", "do { no warnings; sub g { 1 } 1 }", "g() + 1;"},
		{"my $u = undef; ", "do { sub { $_[0] = 1 }->($u) }", "$u + 1;"},
		{"my %h = (a => undef); ", "($h{a} = 1)", "$h{a} + 1;"},
	} {
		src := c.before + nestedPrints(7, c.inner) + " " + c.after
		res, _ := analyzeLoaded(t, src)
		if len(ambiguous8(res)) != 1 || len(res.Diagnostics) != 1 {
			t.Errorf("%q: %v, want the bound's warning alone", src, res.Diagnostics)
		}
	}
	src := "use strict; " + nestedPrints(7, "(my $q = 1)") + " $q;"
	if res, _ := analyzeLoaded(t, src); slices.ContainsFunc(res.Strict, func(d infer.Diagnostic) bool { return strings.Contains(d.Message, "$q") }) {
		t.Errorf("%q: %v, want $q declared", src, res.Strict)
	}
	src = "use strict; " + nestedPrints(7, "$q") + " $q;"
	if res, _ := analyzeLoaded(t, src); !slices.ContainsFunc(res.Strict, func(d infer.Diagnostic) bool { return int(d.EndByte) == len(src)-1 }) {
		t.Errorf("%q: %v, want the last $q not declared", src, res.Strict)
	}
}

// TestSettledAsIfUnreadBringsNothing: of readings that agree, the CST has the one that needs nothing from an import the
// loader did not read, but for a word the import's list names, as perl 5.42.0 reads each row where that import brings
// what its list names (`-MO=Concise`).
func TestSettledAsIfUnreadBringsNothing(t *testing.T) {
	const unread = "BEGIN { foo() } "
	const obj = "sub new { bless {}, shift } "
	for _, c := range []struct {
		src    string
		handle bool // the slot's word is the handle or the object, not a call
	}{
		{unread + "print STDERR (1);", true},
		{unread + "printf STDERR (1);", true},
		{unread + "print FH (1);", true},
		{unread + "print Foo::FH (1);", true},
		{unread + "sub FH; print FH (1);", false},
		{unread + "new Foo (1);", true},
		{unread + obj + "new Foo (1);", false},
		{unread + obj + "$Foo::x = 1; new Foo (1);", true},
		{unread + obj + "sub Foo; package Foo; sub new; package main; new Foo (1);", false},
		{"use Dyn qw(bar); print bar (1);", false},
		{"use Dyn 'bar'; print bar (1);", false},
		{"use Dyn 'baz', '&bar'; print bar (1);", false},
		{"use Dyn qw(!bar bar); print bar (1);", false},
		{"{ use Dyn qw(bar); } print bar (1);", false},
		{"use constant Y => do { use Dyn qw(bar); 1 }; print bar (1);", false},
		{"BEGIN { require Dyn; Dyn->import('bar') } print bar (1);", false},
		{"use if 1, 'Dyn', 'bar'; print bar (1);", false},
		{"use Dyn qw(Foo); " + obj + "new Foo (1);", false},
		{"package P; use Dyn qw(bar); package main; print P::bar (1);", false},
		{"use parent 'Foo'; " + obj + "new Foo (1);", true},
		{"use Dyn; print bar (1);", true},
		{"use Dyn qw(baz); print bar (1);", true},
		{"use Dyn qw(!bar); print bar (1);", true},
		{"use Dyn qw(bar !bar); print bar (1);", true},
		{"use Dyn qw(bar !/^b/); print bar (1);", true},
		{"use Dyn qw(-bar :bar /bar/ $bar); print bar (1);", true},
		{"no Dyn qw(bar); print bar (1);", true},
		{"{ package P; use Dyn qw(bar); } print bar (1);", true},
		{"BEGIN { require Dyn; Dyn->import('!bar') } print bar (1);", true},
		{"BEGIN { require Dyn; Dyn->unimport('bar') } print bar (1);", true},
		{"use Dyn qw(Foo); $Foo::x = 1; " + obj + "new Foo (1);", false},
		{"use Dyn; Dyn->import('bar'); print bar (1);", true},
	} {
		dir := dynINC(t)
		opts := infer.Options{Loaded: load.Load([]byte(c.src), dir)}
		res, root, tree := buildCST(t, c.src, opts)
		tied, got := false, false
		for _, n := range preorder(root) {
			tied = tied || len(res.Kept[n.ID()]) > 1 && n.Symbol() != "indirob"
		}
		for _, n := range preorder(tree.Root()) {
			got = got || n.Symbol() == "indirob"
			if n.Marks()&cst.Unsettled != 0 {
				t.Errorf("%q: %v is unsettled in the CST", c.src, n.Span())
			}
		}
		if got != c.handle {
			t.Errorf("%q: the slot is a handle: %v, want %v", c.src, got, c.handle)
		}
		if !tied && !strings.Contains(c.src, "sub F") {
			t.Errorf("%q: one reading is left, so this shows nothing", c.src)
		}
		if ds := ambiguous8(res); len(ds) > 0 {
			t.Errorf("%q: %v, want nothing reported", c.src, ds)
		}
	}
	// perl dies at this use, but the list still names the word.
	src := "use Dyn qw(bar); print bar (1);"
	inc := load.INC{Default: []string{t.TempDir()}, Known: true, Version: "5.042000"}
	l := load.LoadINC([]byte(src), inc)
	_, _, tree := buildCST(t, src, infer.Options{Loaded: l})
	if l.Error == nil || slices.ContainsFunc(preorder(tree.Root()), func(n cst.CSTNode) bool { return n.Symbol() == "indirob" }) {
		t.Errorf("%q: error %v, want one, and the call", src, l.Error)
	}
}

// TestImportPerlMayNotRunIsUnsettled: a word only the list of an import perl may run or not names is perl's call or its
// handle, so the node is unsettled, silently. Another word is settled as if the import brings nothing.
func TestImportPerlMayNotRunIsUnsettled(t *testing.T) {
	for _, c := range []struct {
		src  string
		want int // the reading: 0 is the call, 1 the handle, -1 neither
	}{
		{"use if $x, 'Dyn', 'bar'; print bar (1);", -1},
		{"use if $^O eq 'MSWin32', 'Dyn', 'bar'; print bar (1);", -1},
		{"BEGIN { require Dyn; Dyn->import('bar') if $x } print bar (1);", -1},
		{"BEGIN { eval { require Dyn; Dyn->import('bar') } } print bar (1);", -1},
		{"use if 1, 'Dyn', 'bar'; print bar (1);", 0},
		{"use if $] >= 5.010, 'Dyn', 'bar'; print bar (1);", 0},
		{"use if $x, 'Dyn', 'bar'; use Dyn 'bar'; print bar (1);", 0},
		{"use if 0, 'Dyn', 'bar'; print bar (1);", 1},
		{"use if $x, 'Dyn', 'baz'; print bar (1);", 1},
		{"use if $x, 'Dyn', 'bar'; print STDERR (1);", 1},
	} {
		inc := load.INC{Default: []string{dynINC(t)}, Known: true, Version: "5.042000"}
		res, root, _ := buildCST(t, c.src, infer.Options{Loaded: load.LoadINC([]byte(c.src), inc)})
		met := false
		for _, n := range preorder(root) {
			if n.Symbol() != "listop" || n.Readings() != 2 {
				continue
			}
			met = true
			got, ok := res.Settled[n.ID()]
			if !ok {
				got = -1
			}
			if got != c.want {
				t.Errorf("%q: settled on reading %d, want %d", c.src, got, c.want)
			}
		}
		if ds := ambiguous8(res); !met || len(ds) > 0 {
			t.Errorf("%q: a print of two readings: %v; reported %v, want nothing", c.src, met, ds)
		}
	}
}

// TestNewReadsByPackage: with a sub new declared, perl 5.42.0 reads `new Foo (1)` as Foo->new(1) where something before
// it names a package Foo or opens a handle Foo, and as new(Foo(1)) where nothing does. One reading is left, silently.
func TestNewReadsByPackage(t *testing.T) {
	for _, c := range []struct {
		before string
		object bool
	}{
		{"", false},
		{"$Foo::x = 1;", true},
		{"$main::Foo::x = 1;", true},
		{"$::Foo::x = 1;", true},
		{"@Foo::x = 1;", true},
		{"$#Foo::x;", true},
		{"%Foo::;", true},
		{"*Foo::x = [];", true},
		{"$Foo::{x};", true},
		{"$Bar::Foo::x = 1;", false},
		{"$MyFoo::x = 1;", false},
		{"'Foo::x';", false},
		{"'$Foo::x';", false},
		{"q{$Foo::x};", false},
		{"qw(Foo::x);", false},
		{`"Foo::x";`, false},
		{`"\$Foo::x";`, false},
		{`"a $Foo::x";`, true},
		{`"@{Foo::x}";`, true},
		{"m/Foo::x/;", false},
		{"m/$Foo::x/;", true},
		{"# Foo::x\n", false},
		{"Foo::x(1);", true},
		{"\\&Foo::x;", true},
		{"sub Foo::new { 3 }", true},
		{"Foo::Bar->new;", true},
		{"Foo->bar;", false},
		{"$x->Foo::bar;", false},
		{"my %h = (Foo::x => 1);", false},
		{"my %h; $h{Foo::x};", false},
		{"{ package Foo; }", true},
		{"{ package Foo::Bar; }", true},
		{"use vars '$Foo::x';", true},
		{"close(Foo);", true},
		{"print Foo (1);", false},
	} {
		src := "sub new { 2 } " + c.before + " new Foo (1);"
		res, _, tree := buildCST(t, src, loaded(src))
		at, got, met := strings.LastIndex(src, "new"), false, false
		for _, n := range preorder(tree.Root()) {
			if n.Span().Start == at && n.Symbol() == "term" {
				met = met || n.Marks()&cst.Unsettled == 0
			}
			got = got || n.Symbol() == "indirob" && n.Span().Start > at
		}
		if !met || got != c.object || len(ambiguous8(res)) > 0 {
			t.Errorf("%q: settled %v, an object %v, want %v; %v", src, met, got, c.object, ambiguous8(res))
		}
	}
	for src, object := range map[string]bool{
		"sub new { 2 } new STDERR (1);": true, "sub new { 2 } new UNIVERSAL (1);": true, "sub new { 2 } new ENV (1);": false,
		"sub new { 2 } new Foo (1); $Foo::x = 1;": false, "$mainFoo::x = 1; sub new { 2 } new Foo (1);": false,
	} {
		_, _, tree := buildCST(t, src, loaded(src))
		got := slices.ContainsFunc(preorder(tree.Root()), func(n cst.CSTNode) bool { return n.Symbol() == "indirob" })
		if got != object {
			t.Errorf("%q: an object %v, want %v", src, got, object)
		}
	}
}

// TestStartPackages: perl 5.42.0 has these packages and handles before it reads a file, each found by walking %main:: in
// a BEGIN block, so `new X` is X's object and the prototype of a sub new does not hold. It has none of the others.
func TestStartPackages(t *testing.T) {
	// CORE is one too, but the chart has the call alone for `new CORE`, so it is not among them here.
	start := strings.Fields(`CORE::GLOBAL DB DynaLoader Exporter IO IO::File IO::Handle IO::Seekable Internals PerlIO
		PerlIO::Layer Regexp Tie Tie::Hash Tie::Hash::NamedCapture UNIVERSAL builtin constant main mro re utf8 version
		ARGV STDERR STDIN STDOUT`)
	others := strings.Fields("Carp strict warnings Exporter::Heavy PerlIO::scalar ENV INC ARGVOUT")
	check := func(pkg, name string, want bool) {
		src := "package " + pkg + "; sub new ($$;$) {} my $fh = new " + name + ";"
		res, _ := analyzeLoaded(t, src)
		if object := len(res.Diagnostics) == 0; object != want {
			t.Errorf("%q: an object %v, want %v: %v", src, object, want, res.Diagnostics)
		}
	}
	for _, name := range start {
		check("P", name, true)
	}
	for _, name := range others {
		check("P", name, false)
	}
	for _, name := range []string{"stderr", "stdin", "stdout"} { // handles of main's alone
		check("main", name, true)
		check("P", name, false)
	}
}

// TestLoadedFileNeedNotHavePackage: the package a loaded file is named for is known only by a sub defined in it. In
// `new Foo (1)` with a sub `new`, perl 5.42.0 calls it where the file has no package Foo, so without such a sub the node
// is left open, and is no silent object.
func TestLoadedFileNeedNotHavePackage(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{"No": "package Other; 1;", "ViaNo": "package ViaNo; use No; 1;", "Has": "package Has; sub f { 1 } 1;",
		"Globs": `package Other; *{"Else::import"} = sub { }; 1;`} {
		if err := os.WriteFile(filepath.Join(dir, name+".pm"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		use, new, name string
		settled        bool
	}{
		{"use No;", "sub new { 1 }", "No", false},
		{"use No ();", "sub new { 1 }", "No", false},
		{"no No;", "sub new { 1 }", "No", false},
		{"use No;", "sub new { bless {}, shift }", "No", false},
		{"use No; BEGIN { foo() }", "", "No", false},
		{"BEGIN { require ViaNo }", "sub new { bless {}, shift }", "No", false},
		{"use Globs;", "sub new { bless {}, shift }", "Globs", false},
		{"use No;", "", "No", true},
		{"use Has;", "sub new { 1 }", "Has", true},
	} {
		src := c.use + " " + c.new + " my @x = new " + c.name + " (1);"
		settled, object := objectOf(t, src, dir)
		if settled != c.settled || object != c.settled {
			t.Errorf("%q: settled %v, an object %v, want %v", src, settled, object, c.settled)
		}
	}
}

// objectOf is whether every node of the CST of src, with dir as -I, is settled, and whether a word in it is an object
// or a handle.
func objectOf(t *testing.T, src, dir string) (settled, object bool) {
	t.Helper()
	_, _, tree := buildCST(t, src, infer.Options{Loaded: load.Load([]byte(src), dir)})
	settled = true
	for _, n := range preorder(tree.Root()) {
		settled = settled && n.Marks()&cst.Unsettled == 0
		object = object || n.Symbol() == "indirob"
	}
	return settled, object
}

// TestLoadedAfterTheWord: a module loaded after the word in a handle slot has no part in it, as perl 5.42.0 reads each
// row (`-MO=Deparse,-p`). open is where the node is left unsettled, since the loader does not say which use loads Late.
func TestLoadedAfterTheWord(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"Late": "package Late; use Exporter 'import'; our @EXPORT_OK = 'bar'; sub bar { 1 } 1;",
		"Via":  "package Via; use Late; sub g { 1 } 1;",
	} {
		if err := os.WriteFile(filepath.Join(dir, name+".pm"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const obj = "sub new { bless {}, shift } "
	for _, c := range []struct {
		src          string
		object, open bool
	}{
		{obj + "my $x = new Late (1); use Late;", false, false},
		{obj + "my $x = new Late (1); no Late;", false, false},
		{obj + "my $x = new Late (1); use Via;", false, false},
		{obj + "my $x = new Late (1); BEGIN { require Late }", false, false},
		{"use strict; use v5.36; " + obj + "my $x = new Late (1); use Late;", false, false},
		{"use Via; " + obj + "my $x = new Late (1); use Late;", true, false},
		{"use Late; " + obj + "my $x = new Late (1);", true, false},
		{"use List::Util; " + obj + "my $x = new Late (1); use Late;", false, true},
		{obj + "my $x = new Gone (1); use Gone;", false, false},
		{"use Gone::Deep; " + obj + "my $x = new Gone (1);", true, false},
		{"use parent 'Gone::Deep'; " + obj + "my $x = new Gone (1);", true, false},
		{"my $c; use if $c, 'Late'; " + obj + "my $x = new Late (1);", false, true},
		{obj + "my $x = new Late (1); my $c; use if $c, 'Late';", false, false},
		{"print bar (1); use Late 'bar';", true, false},
		{"use Late 'bar'; print bar (1);", false, false},
		{"printf bar (1); BEGIN { require Late; Late->import('bar') }", true, false},
		{"print Late::bar (1); use Late;", true, false},
		{"print Late::bar (1); use Via;", true, false},
		{"use Via; print Late::bar (1);", false, false},
		{"print bar (1); use constant bar => 1;", true, false},
		{"print bar (1); use subs 'bar';", true, false},
		{"print bar (1); sub bar { 1 }", true, false},
	} {
		settled, object := objectOf(t, c.src, dir)
		if settled == c.open || object != c.object {
			t.Errorf("%q: settled %v, a handle or an object %v, want %v, %v", c.src, settled, object, !c.open, c.object)
		}
	}
	// A needless warning would show that the object is still in question.
	src := "sub new { 1 } my @x = new Late (1); use Late;"
	if res := nodeInfer(t, nodeSPPF(t, src).Root(), src, infer.Options{Loaded: load.Load([]byte(src), dir)}); len(res.Diagnostics) > 0 {
		t.Errorf("%q: %v, want nothing", src, res.Diagnostics)
	}
}

// TestUseVersionSettled: a use with a version, or with a word perl calls, has one reading, so it is settled and strict is
// as perl 5.42.0 has it after it.
func TestUseVersionSettled(t *testing.T) {
	for src, strict := range map[string]int{
		"use strict 1; $x = 1;": 1, "use strict v1; $x = 1;": 1, "use 5.010; use strict 1.0; $x = 1;": 1,
		"use v5.36; no strict 1; $x = 1;": 0, "use strict 1 'refs'; $x = 1;": 0, "$x = 1; sub X(); no strict X;": 0,
	} {
		res, _, tree := buildCST(t, src, infer.Options{Loaded: load.Load([]byte(src))})
		if len(res.Diagnostics) > 0 || len(res.Strict) != strict {
			t.Errorf("%q: %v and strict errors %v, want nothing and %d", src, res.Diagnostics, res.Strict, strict)
		}
		for _, n := range preorder(tree.Root()) {
			if n.Marks()&cst.Unsettled != 0 {
				t.Errorf("%q: a %s is unsettled", src, n.Symbol())
			}
		}
	}
}

// TestLoadedModuleMayHavePackage: a module a use loads may name a package the loader does not list, so the arity of a sub
// new is no certain error after one, unless it is a pragma, whose packages are known. perl 5.42.0 -c accepts each row
// but those reported, and the one with Zip, which it refuses: that nothing in Foo or Bar names Zip is not known here.
func TestLoadedModuleMayHavePackage(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{"Foo.pm": "package Foo; use Bar; 1;", "Bar.pm": "package Bar; our $z = 1; 1;"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const sub = "package P; sub new ($$;$) {} my $x = "
	for src, reported := range map[string]bool{
		"use Foo; " + sub + "new Bar (1);": false, "use Foo; " + sub + "new Bar;": false, "use Foo; " + sub + "new Zip (1);": false,
		"use IO::Socket; " + sub + "new IO::Socket (1);": false, "use IO::Socket; " + sub + "new IO::Socket::INET (1);": false,
		"use IO::Socket; " + sub + "new Socket (1);": false, "use strict; " + sub + "new Carp (1);": false,
		sub + "new Zip (1);": true, "use strict; use warnings; use constant A => 1; " + sub + "new Zip (1);": true,
	} {
		res, _, _ := buildCST(t, src, infer.Options{Loaded: load.Load([]byte(src), dir)})
		if got := len(res.Diagnostics) > 0; got != reported {
			t.Errorf("%q: reported %v, want %v: %v", src, got, reported, res.Diagnostics)
		}
	}
}

// TestSettledWithoutUnreadPackage: `f g(1) OP x`, with f declared and g not yet, is the call f(g(1) OP x) though a module
// loaded before it may have a package g, for all its readings differ in type. perl 5.42.0 reads each row so
// (-MO=Deparse,-p).
func TestSettledWithoutUnreadPackage(t *testing.T) {
	for _, src := range []string{
		"use Test::More; ok count(3) == 3; sub count { $_[0] }",
		"use Test::More; diag f(1) . 'x'; sub f { $_[0] }",
		"use Carp; croak usage(1) . 'x'; sub usage { $_[0] }",
		"use POSIX 'floor'; print floor f(1) + 1; sub f { $_[0] }",
		"use Data::Dumper; print Dumper f(1) . 'x'; sub f { $_[0] }",
	} {
		res, _, tree := buildCST(t, src, infer.Options{Loaded: load.Load([]byte(src), t.TempDir())})
		if len(res.Diagnostics) > 0 {
			t.Errorf("%q: %v, want nothing", src, res.Diagnostics)
		}
		for _, n := range preorder(tree.Root()) {
			if at := n.Span(); src[at.Start:at.End] == "ok count(3) == 3" && res.Types[n.ID()] != ptypes.Unknown {
				t.Errorf("%q: a %s has type %v, though its readings differ in type", src, n.Symbol(), res.Types[n.ID()])
			}
			if n.Symbol() == "indirob" || n.Marks()&cst.Unsettled != 0 {
				t.Errorf("%q: %v is a %s, unsettled or an object", src, n.Span(), n.Symbol())
			}
		}
	}
}

// TestUseListLeavesNoState: what the list of a use does to a variable is as a BEGIN block's: the type after it is not
// the list's alone. perl 5.42.0 -w runs each row without a warning.
func TestUseListLeavesNoState(t *testing.T) {
	for _, src := range []string{
		"my $u = 1; use constant Y => do { $u = undef; 1 }; $u + 1;",
		"our $u = 1; use lib ($u = undef); $u + 1;",
		"our $u = 1; use constant Y => do { local $u = undef; 1 }; $u + 1;",
		"my $u; use constant Y => do { $u = 5; 1 }; $u + 1;",
		"my @a = (1); use constant Y => do { @a = (undef); 1 }; $a[0] + 1;",
		"my @a = (1); use constant Y => do { $a[0] = undef; 1 }; $a[0] + 1;",
		"my %h = (k => 1); use constant Y => do { $h{k} = undef; 1 }; $h{k} + 1;",
		"my $u = 1; no strict do { $u = undef; 'refs' }; $u + 1;",
		"my $u = 1; use constant Y => do { use constant Z => do { $u = undef; 2 }; 1 }; $u + 1;",
		"my $u = 1; use if do { $u = undef; 0 }, 'Dyn'; $u + 1;",
		"my $u = 1; use constant Y => do { if (defined $u) { 1 } else { die } }; $u + 1;",
		"sub f($$); use constant Y => do { package Q; 1 }; f(1, 2);",
	} {
		if res, _ := analyzeLoaded(t, src); len(res.Diagnostics) > 0 {
			t.Errorf("%q: %v, want nothing", src, res.Diagnostics)
		}
	}
	// A return in the list is not the sub's around it, and a package or strict set in it ends with it.
	src := "sub f { use constant Y => do { return []; 1 }; return 1 } f();"
	res, root := analyzeLoaded(t, src)
	if got := typeText(t, res, root, src, "f()"); got != ptypes.Int {
		t.Errorf("%q: f() is %v, want Int", src, got)
	}
	// A sub in it stays declared, with its type.
	src = "use constant Y => do { sub g { [] } 1 }; g();"
	res, root = analyzeLoaded(t, src)
	if got := typeText(t, res, root, src, "g()"); got != ptypes.ArrayRef {
		t.Errorf("%q: g() is %v, want ArrayRef", src, got)
	}
	src = "sub q2 { 1 } use constant Y => do { package Q; sub q2 { [] } use strict; 1 }; $zz = 1; q2();"
	res, root = analyzeLoaded(t, src)
	if got := typeText(t, res, root, src, "q2()"); got != ptypes.Int || len(res.Strict) > 0 {
		t.Errorf("%q: q2() is %v, want main's Int; %v", src, got, res.Strict)
	}
}

// TestG8SubDeclaredInCutNode: a sub declared in a node the bound cuts is declared after it, as perl 5.42.0 has it: with
// its prototype `$$`, `f(1)` is "Not enough arguments for main::f".
func TestG8SubDeclaredInCutNode(t *testing.T) {
	src := nestedPrints(7, "do { sub f :prototype($$) { 1 } sub X() { 3 } 1 }") + " my $x = X; f(1);"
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
