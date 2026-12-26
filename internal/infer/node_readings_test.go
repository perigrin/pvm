// ABOUTME: Pins how AnalyzeNode rules a reading out at a node with several, by a declared fact in force and then by a
// ABOUTME: type error another reading lacks, and that the strict pragma's errors are found, held and rule nothing out.

package infer_test

import (
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
	ptypes "tamarou.com/pvm/internal/types"
)

// copied is the parse under n as built nodes, off bytes further on, so a test can give one of its nodes a second
// reading. A node two parents share stays one node.
func copied[N cst.Node[N]](n N, off int) *built {
	done := map[cst.ID]*built{}
	var walk func(n N) *built
	walk = func(n N) *built {
		if b := done[n.ID()]; b != nil {
			return b
		}
		sp := n.Span()
		b := leaf(n.Symbol(), sp.Start+off, sp.End+off)
		done[n.ID()] = b
		for r := range n.Readings() {
			var kids []*built
			for i := range n.Children(r) {
				kids = append(kids, walk(n.Child(r, i)))
			}
			b.rules, b.kids = append(b.rules, n.Rule(r)), append(b.kids, kids)
		}
		return b
	}
	return walk(n)
}

// builtText is the outermost node under root that reads text and is of symbol sym.
func builtText(t testing.TB, root *built, src, sym, text string) *built {
	t.Helper()
	for _, n := range preorder(root) {
		if n.sym == sym && src[n.span.Start:n.span.End] == text {
			return n
		}
	}
	t.Fatalf("%q: no %s reads %q", src, sym, text)
	return nil
}

// addReading gives n of reading other, a node of the same symbol, as a second reading.
func addReading(t testing.TB, n, other *built) {
	t.Helper()
	if n.sym != other.sym || len(n.rules) != 1 || len(other.rules) != 1 {
		t.Fatalf("%s of %d readings and %s of %d: want one symbol, a reading each", n.sym, len(n.rules), other.sym, len(other.rules))
	}
	n.rules, n.kids = append(n.rules, other.rules...), append(n.kids, other.kids...)
}

// The two sides of `print bar -1`. perl 5.42.0 reads it by whether bar is declared before it: `-MO=Deparse,-p` gives
// `print(bar((-1)))` after `sub bar {1}` and `print(bar (-1))`, bar a filehandle, with no sub or a later one.
const (
	barPrint    = "print bar -1"
	barDeclared = "sub bar { 1 }"
)

// printBar is the parse of src, which holds one barPrint, with its call reading first and its handle reading second,
// and that node. The chart settles this print by the declarations it reads, so each reading is the parse of a source
// that has it: bar declared just before the print, or nowhere. src's other statements are its own.
func printBar(t *testing.T, src string) (root, print *built) {
	t.Helper()
	at := strings.Index(src, barPrint)
	pad := at - len(barDeclared) - 1
	if at < 0 || pad < 0 {
		t.Fatalf("%q: want %q after at least %d bytes", src, barPrint, len(barDeclared)+1)
	}
	of := func(before string) *built {
		s := before + barPrint + ";"
		return builtText(t, copied(nodeSPPF(t, s).Root(), 0), s, "listop", barPrint)
	}
	call, handle := of(strings.Repeat(" ", pad)+barDeclared+" "), of(strings.Repeat(" ", at))
	if call.rules[0] == handle.rules[0] {
		t.Fatalf("both sides of %q read it by %q", barPrint, call.rules[0])
	}
	root = copied(nodeSPPF(t, src).Root(), 0)
	print = builtText(t, root, src, "listop", barPrint)
	print.rules, print.kids = call.rules, call.kids
	addReading(t, print, handle)
	return root, print
}

// printFh is the parse of before and `print $fh -1;` with the reading perl 5.42.0 takes, the handle $fh and `-1`,
// first, and the list `$fh - 1` second; and that print.
func printFh(t *testing.T, before string) (src string, root, print *built) {
	t.Helper()
	const text = "print $fh -1"
	src = before + text + ";"
	root = copied(nodeSPPF(t, src).Root(), 0)
	print = builtText(t, root, src, "listop", text)
	list := copied(printFhMinusOne(nil), len(before))
	list.rules, list.kids = list.rules[:1], list.kids[:1]
	addReading(t, print, list)
	return src, root, print
}

// loaded is the options an analysis of src takes from the loader, which finds no module.
func loaded(src string) infer.Options {
	return infer.Options{Loaded: load.Load([]byte(src))}
}

// analyzeLoaded analyses src with what the loader reads of it, and returns the analysis and its root.
func analyzeLoaded(t *testing.T, src string) (*infer.NodeAnalysis, cst.SPPFNode) {
	t.Helper()
	root := nodeSPPF(t, src).Root()
	return nodeInfer(t, root, src, loaded(src)), root
}

// codes are the codes of ds, in order.
func codes(ds []infer.Diagnostic) []string {
	var out []string
	for _, d := range ds {
		out = append(out, d.Code)
	}
	return out
}

// checkKept checks the readings kept at n.
func checkKept(t *testing.T, res *infer.NodeAnalysis, n *built, src string, want ...int) {
	t.Helper()
	if got := res.Kept[n.ID()]; !slices.Equal(got, want) {
		t.Errorf("%q: readings %v are kept, want %v", src, got, want)
	}
}

// checkCodes checks what is reported and what is held of the strict pragma.
func checkCodes(t *testing.T, res *infer.NodeAnalysis, src string, reported, strict []string) {
	t.Helper()
	if got := codes(res.Diagnostics); !slices.Equal(got, reported) {
		t.Errorf("%q: reported %v, want codes %v", src, res.Diagnostics, reported)
	}
	if got := codes(res.Strict); !slices.Equal(got, strict) {
		t.Errorf("%q: strict errors %v, want codes %v", src, res.Strict, strict)
	}
}

// keptHandle is what is kept at the one node of res's parse with a reading that takes the word text for a handle and
// one that does not: whether a reading of each kind is. It is false, false where the parse holds no such node.
func keptHandle[N cst.Node[N]](res *infer.NodeAnalysis, root N, src, text string) (handle, other bool) {
	for _, n := range preorder(root) {
		if n.Readings() < 2 {
			continue
		}
		takes := make([]bool, n.Readings())
		for r := range n.Readings() {
			for i := range n.Children(r) {
				sp := n.Child(r, i).Span()
				takes[r] = takes[r] || n.Child(r, i).Symbol() == "indirob" && src[sp.Start:sp.End] == text
			}
		}
		if !slices.Contains(takes, true) || !slices.Contains(takes, false) {
			continue
		}
		for _, r := range res.Kept[n.ID()] {
			handle, other = handle || takes[r], other || !takes[r]
		}
		return handle, other
	}
	return false, false
}

// calledWords are sources whose bar is a declared sub perl 5.42.0 calls (`-MO=Deparse,-p`), which has a type error or
// an arity error only the call has, and what is reported of them.
var calledWords = []struct{ src, report string }{
	{"sub bar { return undef } print(bar(1));", "call to print: argument 1 expects Str, got Undef"},
	{"sub bar { return undef } print bar(1);", "call to print: argument 1 expects Str, got Undef"},
	{"sub bar { return undef } printf(bar(1));", ""},
	{"sub bar { return undef } die bar(1);", "call to die: argument 1 expects Boolean|Str|DualVar|Ref, got Undef"},
	{"sub bar { return undef } join(bar(1), 2);", "call to join: argument 1 expects Str, got Undef"},
	{"sub bar($$) { 1 } sub h { return bar(1) }", "Not enough arguments for main::bar"},
	{"sub bar($$) { 1 } die bar(1);", "Not enough arguments for main::bar"},
	{"sub bar($$) { 1 } warn(bar(1));", "Not enough arguments for main::bar"},
	{"sub bar($$) { 1 } reverse bar(1);", "Not enough arguments for main::bar"},
	{"sub bar($$) { 1 } print(bar(1));", "Not enough arguments for main::bar"},
}

// TestRuleOutDeclaredFactsFirst: bar is declared before the print, so its handle reading is ruled out, though it is
// the call reading that has a type error, an undef printed. perl 5.42.0 takes the call, after every builtin.
func TestRuleOutDeclaredFactsFirst(t *testing.T) {
	src := "sub bar { return undef } print bar -1;"
	root, print := printBar(t, src)
	checkKept(t, nodeInfer(t, root, src, loaded(src)), print, src, 0)
	for _, c := range calledWords {
		res, root := analyzeNode(t, c.src)
		if handle, other := keptHandle(res, root, c.src, "bar"); handle || !other {
			t.Errorf("%q: the handle reading is kept: %v, the call: %v; want the call alone", c.src, handle, other)
		}
	}
}

// handleWords are sources whose word perl 5.42.0 reads as the handle (`-MO=Deparse,-p`), with no sub of its name, or
// one that does not count, and what follows it a type error only that reading has: the call it might have been takes
// the same argument. Each is what is reported.
var handleWords = []struct{ src, word, report string }{
	{"my $u = undef; print STDERR ($u);", "STDERR", "call to print: argument 1 expects Str, got Undef"},
	{"my $u = undef; open(OUT, '>x'); print OUT ($u);", "OUT", "call to print: argument 1 expects Str, got Undef"},
	{"sub g { return undef } print OUT (g());", "OUT", "call to print: argument 1 expects Str, got Undef"},
	{"print bar (undef); sub bar { 1 }", "bar", "call to print: argument 1 expects Str, got Undef"},
	{"package P; sub bar { 1 } package main; print bar (undef);", "bar", "call to print: argument 1 expects Str, got Undef"},
	{"print(bar (undef));", "bar", "call to print: argument 1 expects Str, got Undef"},
	{"use feature 'say'; say STDERR (undef);", "STDERR", "call to say: argument 1 expects Str, got Undef"},
	{"exec bar (undef);", "bar", "call to exec: argument 1 expects Str, got Undef"},
}

// TestRuleOutHandleByAbsentDeclaration: a word nothing declares is no call, so the call reading is ruled out before
// type errors are weighed, though it is the handle reading that has one, and the error is reported.
func TestRuleOutHandleByAbsentDeclaration(t *testing.T) {
	for _, c := range handleWords {
		src := c.src
		res, root := analyzeLoaded(t, src)
		if handle, other := keptHandle(res, root, src, c.word); !handle || other {
			t.Errorf("%q: the handle reading is kept: %v, the call: %v; want the handle alone", src, handle, other)
		}
		var got []string
		for _, d := range res.Diagnostics {
			got = append(got, d.Message)
		}
		if !slices.Equal(got, []string{c.report}) {
			t.Errorf("%q: %q, want %q", src, got, c.report)
		}
	}
}

// TestUnreadDeclarationLeavesBoth: where something the loader could not read before the print may have declared bar,
// both readings are kept, and the handle's type error, which is not certain and not reported, rules neither out, here or
// at a node around them. After the print, or naming another sub, it is no gap.
func TestUnreadDeclarationLeavesBoth(t *testing.T) {
	for _, c := range []struct {
		src   string
		other bool
	}{
		{"BEGIN { foo() } print bar (undef);", true},
		{"use subs @x; print bar (undef);", true},
		{"use Test::More; print bar (undef);", false}, // its hints alone are unread, and bar is none of its names
		{"use List::Util; print P::bar (undef);", true},
		{"print bar (undef); BEGIN { foo() }", false},
		{"BEGIN { $x = 1 } print bar (undef);", false},
		{"print P::bar (undef);", false},
		{"BEGIN { foo() } print bar(undef);", true},
	} {
		word := "bar"
		if strings.Contains(c.src, "P::bar") {
			word = "P::bar"
		}
		res, root := analyzeLoaded(t, c.src)
		handle, other := keptHandle(res, root, c.src, word)
		if want := !strings.Contains(c.src, "bar("); handle != want || other != c.other {
			t.Errorf("%q: the handle reading is kept: %v, the call: %v; want %v, %v", c.src, handle, other, want, c.other)
		}
		// Only the handle is given it, so where both readings are left they differ, and the word gets a G8.
		want := []string{infer.CodeTypeMismatch}
		if handle && other {
			want = []string{infer.CodeAmbiguous} // the call, which perl may take, has no such error
		}
		if handle && !slices.Equal(codes(res.Diagnostics), want) {
			t.Errorf("%q: %v, want codes %v", c.src, res.Diagnostics, want)
		}
	}

	// `$u . "a"` beside the print's reading has an error too: the print's, which bar may not have, does not rule its
	// reading out, and the sum's does.
	const text = "print bar (undef)"
	src := "BEGIN { foo() } my $u = undef; $u + 1; " + text + ";"
	root := copied(nodeSPPF(t, src).Root(), 0)
	outer := builtText(t, root, src, "term", text)
	addReading(t, outer, node("term ::= scalar", builtText(t, root, src, "scalar", "$u")))
	res := nodeInfer(t, root, src, loaded(src))
	checkKept(t, res, outer, src, 0, 1)
}

// TestObjectSlotReads: `new Foo (1)` after a `sub new` is a method's call where Foo is a module the loader read, and
// new(Foo(1)) where Foo is a sub, as perl 5.42.0 reads them. Of another word both readings stay, since the loader does
// not list every package.
func TestObjectSlotReads(t *testing.T) {
	for _, c := range []struct {
		src  string
		kept int
	}{
		{"use List::Util; sub new { 2 } my $x = new List::Util (1);", 1},
		{"BEGIN { foo() } sub new { 2 } my $x = new Foo (1);", 2},
	} {
		res, root := analyzeLoaded(t, c.src)
		found := false
		for _, n := range preorder(root) {
			if n.Symbol() == "term" && n.Readings() == 2 && ruleOf(n, 0) == "term ::= listop" {
				found = true
				if k := res.Kept[n.ID()]; len(k) != c.kept || k[0] != 0 {
					t.Errorf("%q: readings %v are kept, want %d, the method's among them", c.src, k, c.kept)
				}
			}
		}
		if !found {
			t.Errorf("%q: no term has a method's reading and another, so this shows nothing", c.src)
		}
	}
}

// ruleOf is n's rule in reading r, without its perly.y line.
func ruleOf(n cst.SPPFNode, r int) string {
	rule, _, _ := strings.Cut(n.Rule(r), " #")
	return strings.TrimSpace(rule)
}

// TestHandleSlotIsEveryRulesIndirob: in every rule of the committed grammar with an indirob, either the rule is a
// listop's, and a word there that names a declared sub contradicts it, or the indirob follows a sigil, whose variable,
// glob or sub it names.
func TestHandleSlotIsEveryRulesIndirob(t *testing.T) {
	g, err := committedGrammar()
	if err != nil {
		t.Fatal(err)
	}
	sigils := []string{"CAST_DOLLAR", "CAST_SNAIL", "CAST_PERCENT_SIGN", "CAST_DOLSHARP", "PERLY_STAR", "PERLY_AMPERSAND"}
	slots := 0
	seen := map[string]bool{}
	for _, name := range grammar.RuleKeys(g) {
		rule, _, _ := strings.Cut(name, " #")
		rule = strings.TrimSpace(rule)
		lhs, rhs, _ := strings.Cut(rule, " ::=")
		syms := strings.Fields(rhs)
		at := slices.Index(syms, "indirob")
		if at < 0 || seen[rule] {
			continue
		}
		seen[rule] = true
		if lhs != "listop" {
			if at != 1 || !slices.Contains(sigils, syms[0]) {
				t.Errorf("%s: its indirob is no listop's and follows no sigil", rule)
			}
			continue
		}
		slots++
		// Each symbol of the rule is one word of src; the word in the slot is bar.
		src := "sub bar { 1 }"
		root := copied(nodeSPPF(t, src).Root(), 0)
		var kids []*built
		for i, sym := range syms {
			word := "x" + strconv.Itoa(i)
			if sym == "indirob" {
				word = "bar"
			}
			start := len(src) + 1
			src += " " + word
			kid := leaf(sym, start, len(src))
			if sym == "indirob" {
				kid = node("indirob ::= BAREWORD", leaf("BAREWORD", start, len(src)))
			}
			kids = append(kids, kid)
		}
		n := node(rule, kids...)
		addReading(t, n, node("listop ::= LSTOP optlistexpr", leaf("LSTOP", n.span.Start, n.span.Start+2),
			leaf("optlistexpr", n.span.Start+3, n.span.End)))
		res := nodeInfer(t, node("grammar ::= remember stmtseq", root, n), src, infer.Options{})
		checkKept(t, res, n, rule, 1)
	}
	if slots == 0 {
		t.Error("no listop rule has an indirob")
	}
}

// TestRuleOutLaterDeclarationDoesNotCount: a sub declared or imported after the print makes no call of its bar, which
// stays the handle it is with no sub at all; before it, it does.
func TestRuleOutLaterDeclarationDoesNotCount(t *testing.T) {
	for _, later := range []string{"sub bar { 1 }", "sub bar;", "use subs 'bar';"} {
		src := "              ; print bar -1; " + later
		root, print := printBar(t, src)
		checkKept(t, nodeInfer(t, root, src, loaded(src)), print, src, 1)
		src = "                          " + later + " print bar -1;"
		root, print = printBar(t, src)
		checkKept(t, nodeInfer(t, root, src, loaded(src)), print, src, 0)
	}
	// Nor does a prototype: perl 5.42.0 compiles the first, and refuses the second, "Too many arguments for main::f".
	late, early := "f(1); sub f() { 1 }", "sub f() { 1 } f(1);"
	res, _ := analyzeNode(t, late)
	checkCodes(t, res, late, nil, nil)
	res, _ = analyzeLoaded(t, early)
	checkCodes(t, res, early, []string{infer.CodeCallArity}, nil)
}

// TestRuleOutOtherPackageDeclarationDoesNotCount: P::bar is no sub of main, where the print is.
func TestRuleOutOtherPackageDeclarationDoesNotCount(t *testing.T) {
	src := "package P; sub bar { 1 } package main; print bar -1;"
	root, print := printBar(t, src)
	checkKept(t, nodeInfer(t, root, src, loaded(src)), print, src, 1)
	src = "package P; sub bar { 1 } package Q; package P; print bar -1;"
	root, print = printBar(t, src)
	checkKept(t, nodeInfer(t, root, src, loaded(src)), print, src, 0)
}

// TestRuleOutByTypeError: `$fh - 1` of an undef is a type error the handle reading lacks, so it is ruled out, and its
// error is not reported.
func TestRuleOutByTypeError(t *testing.T) {
	src, root, print := printFh(t, "my $fh = undef; ")
	res := nodeInfer(t, root, src, infer.Options{})
	checkKept(t, res, print, src, 0)
	checkCodes(t, res, src, nil, nil)
	src, root, print = printFh(t, "my $fh = 3; ")
	checkKept(t, nodeInfer(t, root, src, infer.Options{}), print, src, 0, 1)
}

// TestRuleOutOnlyErrorSeverity: `$fh - 1` of a reference is a Warning, given only under WarnLossyCoercion, and rules
// nothing out: it is reported and both readings are kept.
func TestRuleOutOnlyErrorSeverity(t *testing.T) {
	src, root, print := printFh(t, "my $fh = []; ")
	res := nodeInfer(t, root, src, infer.Options{WarnLossyCoercion: true})
	checkKept(t, res, print, src, 0, 1)
	if len(res.Diagnostics) != 1 || res.Diagnostics[0].Severity != infer.Warning {
		t.Errorf("%q: %v, want one warning", src, res.Diagnostics)
	}
}

// TestWarningOptionDoesNotChangeCST: the readings kept, and the one each node is settled on, are the same with the
// option's Warning and without it.
func TestWarningOptionDoesNotChangeCST(t *testing.T) {
	for _, before := range []string{"my $fh = []; ", "my $fh = undef; ", "my $fh = 3; "} {
		src, root, print := printFh(t, before)
		off := nodeInfer(t, root, src, infer.Options{})
		on := nodeInfer(t, root, src, infer.Options{WarnLossyCoercion: true})
		checkKept(t, on, print, src, off.Kept[print.ID()]...)
		if !maps.Equal(on.Settled, off.Settled) {
			t.Errorf("%q: settled on %v with the option, %v without", src, on.Settled, off.Settled)
		}
		if before == "my $fh = []; " && len(on.Diagnostics) == len(off.Diagnostics) {
			t.Errorf("%q: the option adds no warning, so this shows nothing", src)
		}
	}
}

// TestRuleOutNoneLeftReportsAll: `1 + $x . "a"` read as `(1 + $x) . "a"`, perl's, and as `1 + ($x . "a")` has $x, an
// undef, a type error in each that the other lacks. Neither is ruled out and both errors are reported.
func TestRuleOutNoneLeftReportsAll(t *testing.T) {
	const text = "1 + $x . \"a\""
	src := "my $x = undef; my $y = " + text + ";"
	root := copied(nodeSPPF(t, src).Root(), 0)
	// The assignment is a termbinop too, so the sum is found by its whole text.
	sum := builtText(t, root, src, "termbinop", text)
	at := sum.span.Start
	scalar := builtText(t, sum, src, "scalar", "$x")
	addReading(t, sum, node("termbinop ::= term ADDOP term",
		node("term ::= THING", leaf("THING", at, at+1)), leaf("ADDOP", at+2, at+3),
		node("term ::= termbinop", node("termbinop ::= term ADDOP term", node("term ::= scalar", scalar),
			leaf("ADDOP", at+7, at+8), node("term ::= THING", leaf("THING", at+9, at+12))))))
	res := nodeInfer(t, root, src, infer.Options{})
	checkKept(t, res, sum, src, 0, 1)
	for _, op := range []string{`right operand of "+"`, `left operand of "."`} {
		if !slices.ContainsFunc(res.Diagnostics, func(d infer.Diagnostic) bool { return strings.HasPrefix(d.Message, op) }) {
			t.Errorf("%q: %v, want an error for the %s", src, res.Diagnostics, op)
		}
	}
}

// TestRuleOutAllContradictedKeepsAll: where a declared fact contradicts every reading, none is ruled out by it.
func TestRuleOutAllContradictedKeepsAll(t *testing.T) {
	src := barDeclared + " " + barPrint + ";"
	root, print := printBar(t, src)
	print.rules[0], print.kids[0] = print.rules[1], print.kids[1] // both take bar, a sub, for a handle
	checkKept(t, nodeInfer(t, root, src, loaded(src)), print, src, 0, 1)
}

// TestRuleOutDeclaredFactLeavesOneThenReport: the declaration leaves the call alone, so its type error is reported and
// rules nothing out.
func TestRuleOutDeclaredFactLeavesOneThenReport(t *testing.T) {
	src := "sub bar { return undef } print bar -1;"
	root, print := printBar(t, src)
	res := nodeInfer(t, root, src, loaded(src))
	checkKept(t, res, print, src, 0)
	if len(res.Diagnostics) != 1 || res.Diagnostics[0].Message != "call to print: argument 1 expects Str, got Undef" {
		t.Errorf("%q: %v, want the undef print is given", src, res.Diagnostics)
	}
	for _, c := range calledWords {
		res, _ := analyzeLoaded(t, c.src)
		if c.report == "" && len(res.Diagnostics) == 0 {
			continue
		}
		if len(res.Diagnostics) != 1 || res.Diagnostics[0].Message != c.report {
			t.Errorf("%q: %v, want %q", c.src, res.Diagnostics, c.report)
		}
	}
}

// TestRuleOutFeatureNotInForceAtSite: signatures turned on after a sub, to the end of the file or of a block that has
// closed, leave its `($$)` a prototype, so a call of one argument contradicts it; in force at the sub, they make its
// list no prototype. perl 5.42.0 refuses the first two, "Not enough arguments for main::f", and compiles the
// third.
func TestRuleOutFeatureNotInForceAtSite(t *testing.T) {
	for _, src := range []string{
		"sub f($$) { 1 } use feature 'signatures'; f(1);",
		"sub f($$) { 1 } { use feature 'signatures'; } f(1);",
	} {
		res, _ := analyzeLoaded(t, src)
		checkCodes(t, res, src, []string{infer.CodeCallArity}, nil)
	}
	src := "use feature 'signatures'; sub f($x, $y) { 1 } f(1);"
	res, _ := analyzeNode(t, src)
	checkCodes(t, res, src, nil, nil)
	// The walk consults no feature, so these show only that it does not start to, bar being the handle it is with no
	// feature: the chart decides every feature before it builds a node, and leaves none whose readings a feature tells
	// apart.
	for _, src := range []string{
		"             ; print bar -1; use feature 'signatures';",
		"{ use feature 'signatures'; } print bar -1;",
	} {
		root, print := printBar(t, src)
		checkKept(t, nodeInfer(t, root, src, loaded(src)), print, src, 1)
	}
}

// TestPrototypeContradictsEveryReading: bar is declared, so it is no handle, and `($$)` does not take one argument, so
// it is no call either. The handle reading is not walked, the call is kept, and perl 5.42.0's error is reported: "Not
// enough arguments for main::bar".
func TestPrototypeContradictsEveryReading(t *testing.T) {
	src := "sub bar ($$) { 1 } print bar -1;"
	root, print := printBar(t, src)
	res := nodeInfer(t, root, src, loaded(src))
	checkKept(t, res, print, src, 0)
	checkCodes(t, res, src, []string{infer.CodeCallArity}, nil)
	if len(res.Diagnostics) == 1 && res.Diagnostics[0].Message != "Not enough arguments for main::bar" {
		t.Errorf("%q: %v", src, res.Diagnostics)
	}
	// A type error only the call has does not lose the arity error with it: here the call's list is given a `$y + 1`,
	// of an undef, that the handle's lacks.
	src = "my $y = undef; $y + 1; sub bar ($$) { 1 } print bar -1;"
	root, print = printBar(t, src)
	list := print.kids[0][1]
	more := node("listexpr ::= listexpr PERLY_COMMA term", list.kids[0][0], leaf("PERLY_COMMA", len(src)-1, len(src)),
		builtText(t, root, src, "term", "$y + 1"))
	more.span = cst.Span{Start: list.span.Start, End: len(src)}
	list.kids[0][0] = more
	res = nodeInfer(t, root, src, loaded(src))
	checkKept(t, res, print, src, 0)
	if !slices.Contains(codes(res.Diagnostics), infer.CodeCallArity) {
		t.Errorf("%q: %v, want the arity error", src, res.Diagnostics)
	}
	// Each checked with perl 5.42.0 -c.
	for _, c := range []struct {
		src     string
		refused bool
	}{
		{"sub f($$); f(1);", true},
		{"sub f(_) { 1 } f(1,2);", true},
		{"sub f(\\@\\@) { 1 } my @a; f(@a);", true},
		{"sub f(\\[$@%];$) { 1 } my @a; f(@a, 1, 2);", true},
		{"sub f(_) { 1 } f; f(1);", false},
		{"sub f($) { 1 } f((1,2)); f(1,);", false},
		{"sub f($$) { 1 } f(1, qw(a b));", false},
		{"sub f(&@) { 1 } f { 1 } 2, 3; f { 1 }; f(sub { 1 }, 2);", false},
		{"sub f($$) { 1 } &f(1); my @l = sort f 1, 2, 3; main->f;", false},
		// A prototype is in force from the end of its sub, or from a declaration before it.
		{"sub f($$) { my ($x, $y) = @_; return $x > $y ? $x : f($y) }", false},
		{"my sub f($$) { f(1) }", false},
		{"sub f($$); sub f($$) { f(1) }", true},
		{"sub f :prototype($$) { 1 } f(1);", true},
		{"sub f($) :prototype($$) { 1 } f(1);", true},
		{"{ our sub f($$) { 1 } } f(1);", true},
		{"my sub f($$) { 1 } f(1);", true},
		{"{ my sub f($$) { 1 } } f(1);", false},
		{"my sub f($$); f(1);", true},
		// One with no body changes nothing where the sub has a body, or an import.
		{"sub f { 1 } sub f($$); f(1);", false},
		{"sub f($) { 1 } sub f($$); f(1);", false},
		{"sub f($$) { 1 } sub f; f(1);", true},
		{"sub f($$) { 1 } { our sub f; f(1); }", true},
		{"use constant f => 1; sub f; f(1);", true},
		{"sub f($$); sub f; f(1);", false},
		{"sub f; sub f($$); f(1);", true},
		{"sub f($$); sub f { 1 } f(1);", false},
		{"sub f($$) { 1 } sub f($) { 1 } f(1);", false},
		{"BEGIN { *f = sub ($$) { 1 } } f(1);", true},
		{"BEGIN { package P; *f = sub ($$) { 1 } } f(1);", false},
		{"BEGIN { package P; *f = sub ($$) { 1 } } P::f(1);", true},
		{"sub main'f($$) { 1 } f(1);", true},
		{"sub f($$) { 1 } main'f(1);", true},
		{"sub f($$) { 1 } sub main'f($) { 1 } f(1);", false},
	} {
		var want []string
		if c.refused {
			want = []string{infer.CodeCallArity}
		}
		res, _ := analyzeLoaded(t, c.src)
		checkCodes(t, res, c.src, want, nil)
	}
	for _, src := range []string{"sub f($$) { 1 } BEGIN { undef *f } f(1);", "sub f($$) { 1 } BEGIN { undef &f } f(1);"} {
		if res, _ := analyzeLoaded(t, src); len(res.Diagnostics) != 1 || res.Diagnostics[0].Severity != infer.Info {
			t.Errorf("%q: %v, want a note, since the BEGIN block may undefine it", src, res.Diagnostics)
		}
	}
}

// TestOwnSubAndImport: of an import and a sub of the file's own by one name the later is what a call means, and the
// error of an import's prototype names the module's sub. The first two compile on perl 5.42.0 and the last two give
// "Not enough arguments for Exports::two".
func TestOwnSubAndImport(t *testing.T) {
	lib := writeFiles(t, t.TempDir(), map[string]string{"Exports.pm": exportsPM})
	for _, c := range []struct{ src, want string }{
		{"use Exports 'two'; sub two { 1 } two(1);", ""},
		{"use Exports 'typed'; sub typed { 1 } typed();", ""},
		{"use Exports 'two'; two(1);", "Not enough arguments for Exports::two"},
		{"sub two { 1 } use Exports 'two'; two(1);", "Not enough arguments for Exports::two"},
	} {
		_, res, _ := indexed(t, load.INC{Default: []string{lib}, Known: true}, c.src)
		var got []string
		for _, d := range res.Diagnostics {
			got = append(got, d.Message)
		}
		if strings.Join(got, "; ") != c.want {
			t.Errorf("%q: %q, want %q", c.src, got, c.want)
		}
	}
}

// exportsPM is a module exporting bar by default, and two and typed, each with a prototype.
const exportsPM = "package Exports; use Exporter 'import'; our @EXPORT = 'bar'; our @EXPORT_OK = ('two', 'typed');\n" +
	"sub bar { return undef }\nsub two($$) { 1 }\nsub typed($) { 1 }\n1;\n"

// TestKeptFactsWhicheverReadingIsFirst: what is found of a subtree two readings share is what the reading kept finds
// of it, whichever of the two is walked first. Both hold `print $fh -1`, itself of two readings. The one kept makes
// $fh undef before it, so its list reading is ruled out; the other leaves $fh 3, which rules neither out, and is
// itself ruled out by a type error.
func TestKeptFactsWhicheverReadingIsFirst(t *testing.T) {
	const text = "$fh = undef, print $fh -1"
	for _, first := range []int{0, 1} {
		src, root, print := printFh(t, "my $u = undef; $u + 1; my $fh = 3; $fh = undef, ")
		outer := builtText(t, root, src, "listexpr", text)
		addReading(t, outer, node("listexpr ::= listexpr PERLY_COMMA term",
			node("listexpr ::= term", builtText(t, root, src, "term", "$u + 1")), outer.kids[0][1], outer.kids[0][2]))
		if first == 1 {
			slices.Reverse(outer.rules)
			slices.Reverse(outer.kids)
		}
		res := nodeInfer(t, root, src, infer.Options{})
		checkKept(t, res, outer, src, first)
		checkKept(t, res, print, src, 0)
		fh := cst.Span{Start: print.span.Start + 6, End: print.span.Start + 9}
		for _, n := range preorder(print) {
			if n.sym == "scalar" && n.span == fh && res.Types[n.ID()] != ptypes.Undef {
				t.Errorf("reading %d first: the print's $fh is %v, want Undef", first, res.Types[n.ID()])
			}
		}
	}
}

// TestKeptHasEveryNodeOfTwoReadings: Kept has the readings of a node the walk reads only the name of.
func TestKeptHasEveryNodeOfTwoReadings(t *testing.T) {
	src := "my sub f { 1 } &f(1); print(f(1));"
	res, root := analyzeNode(t, src)
	two := 0
	for _, n := range preorder(root) {
		if n.Readings() > 1 {
			two++
			if len(res.Kept[n.ID()]) == 0 {
				t.Errorf("%q: %s at %v keeps no reading", src, n.Symbol(), n.Span())
			}
			if n.Symbol() == "subname" && settledAt(res, n.ID()) != 0 {
				t.Errorf("%q: the name at %v is settled on no reading", src, n.Span())
			}
		}
	}
	if two == 0 {
		t.Errorf("%q: no node has two readings, so this shows nothing", src)
	}
}

// TestStrictSubsReportedNotRuledOut: a bare word under strict subs is found, held in Strict and not reported, and the
// reading that has it is kept beside one that has none. perigrin, 2026-12-22: "Never rule out; hold reporting
// (Recommended)".
func TestStrictSubsReportedNotRuledOut(t *testing.T) {
	src := "use strict; my $x = Foo;"
	res, _ := analyzeNode(t, src)
	checkCodes(t, res, src, nil, []string{infer.CodeStrictSubs})
	if len(res.Strict) == 1 && res.Strict[0].Message != `Bareword "Foo" not allowed while "strict subs" in use` {
		t.Errorf("%q: %v", src, res.Strict)
	}

	// Only the list reading has the bare word: its `$fh` is made the word it would be with no sigil.
	src, root, print := printFh(t, "use strict; my $fh; ")
	for _, n := range preorder(print.kids[1][1]) {
		if n.sym == "term" && n.rules[0] == "term ::= scalar" {
			n.rules[0], n.kids[0] = "term ::= BAREWORD", []*built{leaf("BAREWORD", n.span.Start+1, n.span.End)}
			n.span.Start++
		}
	}
	res = nodeInfer(t, root, src, loaded(src))
	checkKept(t, res, print, src, 0, 1)
	checkCodes(t, res, src, nil, []string{infer.CodeStrictSubs})
}

// TestStrictVarsRefsReportedNotRuledOut: an undeclared variable under strict vars is found and held the same way, and
// rules nothing out. perigrin, 2026-12-22: "Same as strict subs (Recommended)". A symbolic reference is no compile
// error on perl 5.42.0 (`perl -c` accepts it), so there is none to find.
func TestStrictVarsRefsReportedNotRuledOut(t *testing.T) {
	src := "use strict; $y = 1;"
	res, _ := analyzeNode(t, src)
	checkCodes(t, res, src, nil, []string{infer.CodeStrictVars})
	if len(res.Strict) == 1 && res.Strict[0].Message != `Global symbol "$y" requires explicit package name (did you forget to declare "my $y"?)` {
		t.Errorf("%q: %v", src, res.Strict)
	}
	src = "use strict; my $n = 'foo'; my $x = $$n; my @y = @{'foo'};"
	res, _ = analyzeNode(t, src)
	checkCodes(t, res, src, nil, nil)

	// Only the list reading names $fh here: the handle is made the word it would be with no sigil.
	src, root, print := printFh(t, "use strict; ")
	at := print.span.Start + len("print ")
	print.kids[0][1] = node("indirob ::= BAREWORD", leaf("BAREWORD", at, at+3))
	res = nodeInfer(t, root, src, loaded(src))
	checkKept(t, res, print, src, 0, 1)
	checkCodes(t, res, src, nil, []string{infer.CodeStrictVars})

	for _, src := range []string{
		"use strict; our $y; $y = $main::z; use vars qw(@v); $v[0] = $a <=> $b; print $ENV{A}, $1, $_, @ARGV;",
		"use strict; my (@l, %h); print $l[0], $h{a}, @h{qw(a b)}, %h{a}, @l[0, 1];",
		"use strict; { no strict 'vars'; $y = 1 }",
		"{ use strict; } $y = 1;",
		"no strict 'vars'; use v5.12; $y = 1;",
		// What use vars declares is no lexical: it is not narrowed, and P's $x is not main's.
		"use strict; use vars qw(@All); @All = grep { $_ } @All; my @x = map { $_ } @All;",
		"use strict; use vars '$x'; package P; use vars '$x'; $x = undef; package main; my $y = $x + 1;",
	} {
		res, _ := analyzeNode(t, src)
		checkCodes(t, res, src, nil, nil)
	}
	src = "use strict; use vars '$x'; package P; $x = 1;"
	res, _ = analyzeNode(t, src)
	checkCodes(t, res, src, nil, []string{infer.CodeStrictVars})
}

// TestConstantKeepsBarewordReading: of the two readings the parse holds of a constant, a sub of prototype `()` and
// builtin's true, a word and a call, the call alone is kept, so it is no bare word. perl 5.42.0 compiles each, and calls
// the sub; without the declaration it refuses the word.
func TestConstantKeepsBarewordReading(t *testing.T) {
	for _, src := range []string{
		"use strict; use constant PI => 3; my $x = PI;",
		"use strict; sub PI() { 3 } my $x = PI;",
		"use strict; use builtin 'true'; my $x = true;",
		"use v5.40; my $x = true;",
	} {
		root := nodeSPPF(t, src).Root()
		res := nodeInfer(t, root, src, loaded(src))
		checkCodes(t, res, src, nil, nil)
		word := src[strings.LastIndex(src, " ")+1 : len(src)-1]
		two := false
		for _, n := range preorder(root) {
			if sp := n.Span(); n.Readings() == 2 && src[sp.Start:sp.End] == word {
				k := res.Kept[n.ID()]
				two = len(k) == 1 && ruleOf(n, k[0]) == "term ::= FUNC0SUB"
			}
		}
		if !two {
			t.Errorf("%q: %s does not keep its call alone", src, word)
		}
	}
	src := "use strict; my $x = PI;"
	res, _ := analyzeNode(t, src)
	checkCodes(t, res, src, nil, []string{infer.CodeStrictSubs})
}

// TestDeclaredWordIsACall: a word that names a sub declared before it is its call, and a name where perl has it so, as
// perl 5.42.0 reads each row (`-MO=Concise`: an entersub or the constant for the call). X is the last word X of src, and
// the word is what the CST has it as.
func TestDeclaredWordIsACall(t *testing.T) {
	const call, word = "FUNC0SUB", "BAREWORD"
	for _, c := range []struct{ src, want string }{
		{"use constant X => 3; my $x = X;", call},
		{"sub X() { 3 } my $x = X;", call},
		{"sub X(); my $x = X;", call},
		{"use constant X => 3; X->new;", call},
		{"use constant X => 'P'; my $x = [X, 1];", call},
		{"use constant X => 3; use constant Y => X;", call},
		{"use constant X => 3; BEGIN { foo() } my $x = X;", call},
		{"use constant X => 3; package P; my $x = main::X;", call},
		{"use constant X => 3; my %h; $h{+X};", call},
		{"use constant X => 3; *{X} = 1;", word},
		{"use constant X => 3; *{ X } = 1;", word},
		{"use constant X => 3; *{X # c\n} = 1;", word},
		{"use constant X => 3; &{X};", word},
		{"use constant X => 3; *{X . 'a'} = 1;", call},
		{"use constant X => 3; my %h; $h{X};", word},
		{"use constant X => 3; my %h = (X => 1);", word},
		{"use constant X => 3; package P; my $x = X;", word},
		{"my $x = X; use constant X => 3;", word},
	} {
		src := c.src
		at := strings.LastIndex(src, "X")
		if strings.HasPrefix(src, "my $x = X") {
			at = strings.Index(src, "X")
		}
		_, _, tree := buildCST(t, src, loaded(src))
		got := ""
		for _, n := range preorder(tree.Root()) {
			if n.Readings() == 0 && n.Span().End == at+1 && (n.Symbol() == call || n.Symbol() == word) {
				got = n.Symbol()
			}
		}
		if got != c.want {
			t.Errorf("%q: X is a %s, want a %s", c.src, got, c.want)
		}
	}
}

// TestClassThatIsASub: a method called on a class by name makes an object of it, though the parse reads the name two
// ways, and a sub declared by the class's name is called instead, so what it returns is the class (perl 5.42.0
// -MO=Concise).
func TestClassThatIsASub(t *testing.T) {
	for _, c := range []struct {
		src  string
		want ptypes.Type
	}{
		{"my $x = Foo->new;", ptypes.BlessedRef},
		{"my $x = new Foo;", ptypes.BlessedRef},
		{"my $x = new Foo (1);", ptypes.BlessedRef},
		{"my $x = new Foo::;", ptypes.BlessedRef},
		{"use constant Foo => 'Bar'; my $x = Foo->new;", ptypes.Unknown},
		{"use constant Foo => 'Bar'; my $x = Foo::->new;", ptypes.BlessedRef},
	} {
		res, root := analyzeLoaded(t, c.src)
		call := strings.TrimSuffix(c.src[strings.Index(c.src, "$x = ")+5:], ";")
		if got := typeText(t, res, root, c.src, call); got != c.want {
			t.Errorf("%q: typed %v, want %v", c.src, got, c.want)
		}
	}
}

// TestNoStrictSubsAfterUnreadImport: a module the loader cannot find turns no strict on, so a bare word after it is no
// error; a `use strict` beside it does.
func TestNoStrictSubsAfterUnreadImport(t *testing.T) {
	for _, c := range []struct {
		src  string
		want []string
	}{
		{"use Unread::Module; my $v = bar;", nil},
		{"use strict; use Unread::Module; my $v = bar;", []string{infer.CodeStrictSubs}},
	} {
		res := nodeInfer(t, nodeSPPF(t, c.src).Root(), c.src, loaded(c.src))
		checkCodes(t, res, c.src, nil, c.want)
	}
}

// TestStrictSubsWordPlaces: a word perl 5.42.0 takes as a name is no bare word, each checked with `perl -c`, and the
// product `time * STDIN`, which it refuses, holds one.
func TestStrictSubsWordPlaces(t *testing.T) {
	src := "use strict; my (%h, $o); " + strings.Join([]string{
		"Foo->new", "$h{foo}", "$h{foo}{bar}", "@h{foo}", "my %g = (foo => 1)", "my $m = -foo", "my $p = Foo::",
		"my $i = $o isa Foo", "print STDOUT 1", "open(FH, 'x')", "binmode STDOUT", "close FH", "my $t = -t STDIN",
		"my $l = -l _", "untie *STDIN", "close *AutoSplit::IN if defined *AutoSplit::IN{IO}", "next L if 0",
		"select FH", "select(FH)", "chdir DH", "truncate FH, 0",
		"open(my $dup, '>&', STDOUT)", "open(FH, '<&=', DH)", "our $late = 1 unless defined $late", "our ($p1, $p2) = (1, $p1)",
		"my %p = (+foo => 1)", "my $q = -+foo", "close +FH", "my $s = $o isa +Foo",
	}, "; ") + ";"
	src = "use feature 'isa'; L: { " + src + " }"
	res, _ := analyzeNode(t, src)
	if len(res.Strict) > 0 {
		t.Errorf("%q: strict errors %v, want none", src, res.Strict)
	}
	src = "use strict; my $x = time * STDIN;"
	res, _ = analyzeNode(t, src)
	checkCodes(t, res, src, nil, []string{infer.CodeStrictSubs})
	for src, code := range map[string]string{
		"my $x = defined FH":            infer.CodeStrictSubs, // no handle's slot
		"open(my $f, '>', FH)":          infer.CodeStrictSubs,
		"my %h; my $x = $h{+foo}":       infer.CodeStrictSubs,
		"our $n = sub { $n }":           infer.CodeStrictVars,
		"my $y = $n; our $n; my $z; $n": infer.CodeStrictVars,
	} {
		src = "use strict; " + src + ";"
		res, _ = analyzeNode(t, src)
		checkCodes(t, res, src, nil, []string{code})
	}
}

// TestQualifiedGlobDeclares: a sub assigned to a glob in a BEGIN block is that glob's package's, whichever package the
// block is in and however the call names it; and a `sub f` in the scope of a lexical f gives that f its body, an `our
// sub` being its own package's. Each row is what perl 5.42.0 does (`-c`, `-MO=Deparse`), except
// that it spells the package in an error as the sub's declaration did, `main::A::f`.
func TestQualifiedGlobDeclares(t *testing.T) {
	for _, c := range []struct {
		src, word string
		call      bool
	}{
		{"BEGIN { *main::bar = sub {1} } print bar (undef);", "bar", true},
		{"BEGIN { *::bar = sub {1} } print bar (undef);", "bar", true},
		{"package P; BEGIN { *main::bar = sub {1} } package main; print bar (undef);", "bar", true},
		{"BEGIN { *P::bar = sub {1} } package P; print bar (undef);", "bar", true},
		{"BEGIN { *P::bar = sub {1} } print P::bar (undef);", "P::bar", true},
		{"BEGIN { *bar = sub {1} } print main::bar (undef);", "main::bar", true},
		{"package P; our sub bar {1} package main; print bar (undef);", "bar", true},
		{"package P; our sub bar; package main; sub bar {1} print bar (undef);", "bar", true},
		{"package P; BEGIN { *main::bar = sub {1} } print bar (undef);", "bar", false},
		{"package P; BEGIN { *bar = sub {1} } package main; print bar (undef);", "bar", false},
		{"BEGIN { *P::bar = sub {1} } print bar (undef);", "bar", false},
		{"print bar (undef); BEGIN { *main::bar = sub {1} }", "bar", false},
		// In the body of a sub that completes a lexical one, the name is the one declared before it.
		{"my sub bar; sub bar { print bar (undef); }", "bar", true},
		{"my sub bar; { sub bar { print bar (undef); } }", "bar", true},
		{"my sub bar; sub bar { my $c = sub { print bar (undef); }; }", "bar", true},
		{"use feature 'state'; state sub bar; sub bar { print bar (undef); }", "bar", true},
		{"my sub bar; my $x = new Foo (do { sub bar { print bar (undef); } 1 });", "bar", true},
		{"my sub bar { print bar (undef); }", "bar", false},
		{"sub bar { print bar (undef); }", "bar", false},
		{"our sub bar { print bar (undef); }", "bar", false},
		{"BEGIN { *::A::bar = sub {1} } print A::bar (undef);", "A::bar", true},
	} {
		res, root := analyzeLoaded(t, c.src)
		if handle, other := keptHandle(res, root, c.src, c.word); handle == c.call || other != c.call {
			t.Errorf("%q: the handle reading is kept: %v, the call: %v; want %v, %v", c.src, handle, other, !c.call, c.call)
		}
	}
	for _, c := range []struct{ src, report string }{
		{"sub f($$) {1} BEGIN { *main::f = sub ($) {1} } f(1);", ""},
		{"BEGIN { *main::f = sub ($$) {1} } f(1);", "Not enough arguments for main::f"},
		{"BEGIN { *main::f = sub ($$) {1} } main::f(1);", "Not enough arguments for main::f"},
		{"BEGIN { *f = sub ($$) {1} } main::f(1);", "Not enough arguments for main::f"},
		{"BEGIN { *P::f = sub ($$) {1} } P::f(1);", "Not enough arguments for P::f"},
		{"BEGIN { *P::f = sub ($$) {1} } f(1);", ""},
		{"BEGIN { *main::f = sub ($$) {1} } sub f($) {1} f(1);", ""},
		{"use constant X => 1; main::X(1);", "Too many arguments for main::X"},
		{"package P; our sub f($$) {1} package main; sub f($) {1} f(1);", ""},
		{"package P; our sub f($) {1} package main; sub f($$) {1} f(1);", "Not enough arguments for P::f"},
		{"package P; our sub f($$) {1} package main; f(1);", "Not enough arguments for P::f"},
		{"package P; our sub f($$) {1} package main; sub main::f($) {1} f(1);", "Not enough arguments for P::f"},
		{"package P; our sub f($$) {1} package main; sub f($) {1} P::f(1);", ""},
		{"package P; { our sub f($) {1} } package main; sub f($$) {1} f(1);", "Not enough arguments for main::f"},
		{"our sub f($$) {1} sub f($) {1} f(1);", ""},
		{"our sub f($$) {1} BEGIN { *main::f = sub ($) {1} } f(1);", ""},
		{"our sub f($) {1} BEGIN { *main::f = sub ($$) {1} } f(1);", "Not enough arguments for main::f"},
		{"my sub f; sub f($$) {1} f(1);", "Not enough arguments for f"},
		{"my sub f; { sub f($$) {1} } f(1);", "Not enough arguments for f"},
		{"my sub f($$); sub f($) {1} f(1);", ""},
		{"my sub f; sub f($$) {1} main::f(1);", ""},
		{"my sub f($) {1} sub f($$); f(1);", ""},
		{"my sub f($$); sub f($); f(1);", ""},
		{"my sub f; sub f($$); f(1);", "Not enough arguments for f"},
		{"my sub f($$); sub f; f(1);", "Not enough arguments for f"},
		// A sub's prototype holds from the end of its body; what was declared before it holds inside.
		{"sub f($) {1} my sub f($$); sub f($$) { f(1,2) }", ""},
		{"my sub f($$); sub f($$) { f(1) }", "Not enough arguments for f"},
		{"my sub f($$); sub f($) { f(1) }", "Not enough arguments for f"},
		{"my sub f($$); sub f($$) { { { f(1) } } }", "Not enough arguments for f"},
		{"my sub f($$); sub f($$) { my $c = sub { f(1) } }", "Not enough arguments for f"},
		{"use feature 'state'; state sub f($$); sub f($$) { f(1) }", "Not enough arguments for f"},
		{"my sub f($$); my $x = new Foo (do { sub f($$) { f(1) } 1 });", "Not enough arguments for f"},
		{"sub f($$) {1} my sub f; sub f($) { f(1) }", ""},
		{"my sub f; sub f($$) { f(1) }", ""},
		{"my sub f; sub f($$) { my $c = sub { f(1) } }", ""},
		{"my sub f; sub f($$) { f(1) } f(1);", "Not enough arguments for f"},
		{"sub f($$) {1} my sub f($) { f(1) }", "Not enough arguments for main::f"},
		{"sub f($) {1} my sub f($$) { f(1) }", ""},
		{"my sub f($$) {1} { my sub f($) { f(1) } }", "Not enough arguments for f"},
		{"my sub f($) {1} { my sub f($$) { f(1) } }", ""},
		{"my sub f; sub f($$) { my sub f($) {1} f(1) }", ""},
		{"sub f($$) { f(1) }", ""},
		{"sub f($$); sub f($$) { f(1) }", "Not enough arguments for main::f"},
		{"sub f($$) {1} sub f($) { f(1) }", "Not enough arguments for main::f"},
		{"our sub f($$) { f(1) }", ""},
		{"package P; our sub f($$) {1} package main; our sub f($) { f(1) }", "Not enough arguments for P::f"},
		{"package P; our sub f($) {1} package main; our sub f($$) { f(1) }", ""},
		{"package P; our sub f($$) {1} package main; sub f($) { f(1) }", "Not enough arguments for P::f"},
		// `main::` and `::` before another package name that package.
		{"sub main::A::f($$) {1} A::f(1);", "Not enough arguments for A::f"},
		{"BEGIN { *::A::f = sub ($$) {1} } A::f(1);", "Not enough arguments for A::f"},
		{"sub A::f($$) {1} ::A::f(1);", "Not enough arguments for A::f"},
		{"sub f($$) {1} main::main::f(1);", "Not enough arguments for main::f"},
		{"package main::P; sub f($$) {1} package P; f(1);", "Not enough arguments for P::f"},
		{"sub A::main::f($$) {1} A::main::f(1);", "Not enough arguments for A::main::f"},
		{"my sub f($$) {1} BEGIN { *main::f = sub ($) {1} } f(1);", "Not enough arguments for f"},
	} {
		res, _ := analyzeLoaded(t, c.src)
		got := ""
		for _, d := range res.Diagnostics {
			got += d.Message
		}
		if got != c.report {
			t.Errorf("%q: reported %q, want %q", c.src, got, c.report)
		}
	}
}
