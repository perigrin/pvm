// ABOUTME: Pins how AnalyzeNode rules a reading out at a node with several, by a declared fact in force and then by a
// ABOUTME: type error another reading lacks, and that the strict pragma's errors are found, held and rule nothing out.

package infer_test

import (
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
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

// TestRuleOutDeclaredFactsFirst: bar is declared before the print, so its handle reading is ruled out, though it is
// the call reading that has a type error, an undef printed. perl 5.42.0 takes the call.
func TestRuleOutDeclaredFactsFirst(t *testing.T) {
	src := "sub bar { return undef } print bar -1;"
	root, print := printBar(t, src)
	checkKept(t, nodeInfer(t, root, src, loaded(src)), print, src, 0)
}

// TestRuleOutLaterDeclarationDoesNotCount: a sub declared after the print or imported after the print makes nothing of its bar; before it, it does.
func TestRuleOutLaterDeclarationDoesNotCount(t *testing.T) {
	for _, later := range []string{"sub bar { 1 }", "sub bar;", "use subs 'bar';"} {
		src := "              ; print bar -1; " + later
		root, print := printBar(t, src)
		checkKept(t, nodeInfer(t, root, src, loaded(src)), print, src, 0, 1)
		src = "                          " + later + " print bar -1;"
		root, print = printBar(t, src)
		checkKept(t, nodeInfer(t, root, src, loaded(src)), print, src, 0)
	}
	// Nor does a prototype: perl 5.42.0 compiles the first, and refuses the second, "Too many arguments for main::f".
	late, early := "f(1); sub f() { 1 }", "sub f() { 1 } f(1);"
	res, _ := analyzeNode(t, late)
	checkCodes(t, res, late, nil, nil)
	res, _ = analyzeNode(t, early)
	checkCodes(t, res, early, []string{infer.CodeCallArity}, nil)
}

// TestRuleOutOtherPackageDeclarationDoesNotCount: P::bar is no sub of main, where the print is.
func TestRuleOutOtherPackageDeclarationDoesNotCount(t *testing.T) {
	src := "package P; sub bar { 1 } package main; print bar -1;"
	root, print := printBar(t, src)
	checkKept(t, nodeInfer(t, root, src, loaded(src)), print, src, 0, 1)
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

// TestWarningOptionDoesNotChangeCST: the readings kept are the same with the option's Warning and without it.
func TestWarningOptionDoesNotChangeCST(t *testing.T) {
	for _, before := range []string{"my $fh = []; ", "my $fh = undef; ", "my $fh = 3; "} {
		src, root, print := printFh(t, before)
		off := nodeInfer(t, root, src, infer.Options{})
		on := nodeInfer(t, root, src, infer.Options{WarnLossyCoercion: true})
		checkKept(t, on, print, src, off.Kept[print.ID()]...)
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
}

// TestRuleOutFeatureNotInForceAtSite: signatures turned on after a sub, to the end of the file or of a block that has
// closed, leave its `($$)` a prototype, so a call of one argument contradicts it; in force at the sub, they make its
// list no prototype. perl 5.42.0
// refuses the first two, "Not enough arguments for main::f", and compiles the third.
func TestRuleOutFeatureNotInForceAtSite(t *testing.T) {
	for _, src := range []string{
		"sub f($$) { 1 } use feature 'signatures'; f(1);",
		"sub f($$) { 1 } { use feature 'signatures'; } f(1);",
	} {
		res, _ := analyzeNode(t, src)
		checkCodes(t, res, src, []string{infer.CodeCallArity}, nil)
	}
	src := "use feature 'signatures'; sub f($x, $y) { 1 } f(1);"
	res, _ := analyzeNode(t, src)
	checkCodes(t, res, src, nil, nil)
	// Neither feature rules a reading out of a node that holds two.
	for _, src := range []string{
		"             ; print bar -1; use feature 'signatures';",
		"{ use feature 'signatures'; } print bar -1;",
	} {
		root, print := printBar(t, src)
		checkKept(t, nodeInfer(t, root, src, loaded(src)), print, src, 0, 1)
	}
}

// TestPrototypeContradictsEveryReading: bar is declared, so it is no handle, and `($$)` does not take one argument, so
// it is no call either. Both readings are kept and perl 5.42.0's error is reported: "Not enough arguments for
// main::bar".
func TestPrototypeContradictsEveryReading(t *testing.T) {
	src := "sub bar ($$) { 1 } print bar -1;"
	root, print := printBar(t, src)
	res := nodeInfer(t, root, src, loaded(src))
	checkKept(t, res, print, src, 0, 1)
	checkCodes(t, res, src, []string{infer.CodeCallArity}, nil)
	if len(res.Diagnostics) == 1 && res.Diagnostics[0].Message != "Not enough arguments for main::bar" {
		t.Errorf("%q: %v", src, res.Diagnostics)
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
	} {
		var want []string
		if c.refused {
			want = []string{infer.CodeCallArity}
		}
		res, _ := analyzeNode(t, c.src)
		checkCodes(t, res, c.src, want, nil)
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

	src = "use strict; print bar -1;"
	root := copied(nodeSPPF(t, src).Root(), 0)
	print := builtText(t, root, src, "listop", "print bar -1")
	list := copied(printFhMinusOne(nil), len("use strict; "))
	list.rules, list.kids = list.rules[:1], list.kids[:1]
	for _, n := range preorder(list) {
		if n.sym == "term" && n.rules[0] == "term ::= scalar" {
			n.rules[0], n.kids[0] = "term ::= BAREWORD", []*built{leaf("BAREWORD", n.span.Start, n.span.End)}
		}
	}
	addReading(t, print, list)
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
	} {
		res, _ := analyzeNode(t, src)
		checkCodes(t, res, src, nil, nil)
	}
}

// TestConstantKeepsBarewordReading: a constant, a sub of prototype `()` and builtin's true keep both the readings the
// parse holds, a word and a call, and are no bare word. perl 5.42.0 compiles each; without the declaration it refuses
// the word.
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
				two = slices.Equal(res.Kept[n.ID()], []int{0, 1})
			}
		}
		if !two {
			t.Errorf("%q: %s does not keep its two readings", src, word)
		}
	}
	src := "use strict; my $x = PI;"
	res, _ := analyzeNode(t, src)
	checkCodes(t, res, src, nil, []string{infer.CodeStrictSubs})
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
	}, "; ") + ";"
	src = "use feature 'isa'; L: { " + src + " }"
	res, _ := analyzeNode(t, src)
	checkCodes(t, res, src, nil, nil)
	src = "use strict; my $x = time * STDIN;"
	res, _ = analyzeNode(t, src)
	checkCodes(t, res, src, nil, []string{infer.CodeStrictSubs})
}
