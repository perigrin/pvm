// ABOUTME: Tests the loader's loop: a module that turns signatures or class on or off has the file lexed again under it.
// ABOUTME: Each verdict is perl 5.42.0's `perl -I. -c`; the loop's end, its lexes and what it resolves are counted.

package load

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/parse"
)

// againModules: Sg turns signatures on, and its unimport off; Cls does so for class, and M for every feature; Hd
// exports hd, Con the constant FOO, Gap a sub it computes; Quiet's import does nothing. Uses uses Sg for itself.
func againModules(t *testing.T) string {
	t.Helper()
	toggle := func(pkg, names string) string {
		return "package " + pkg + ";\nrequire feature;\nsub import { feature->import(" + names + ") }\nsub unimport { feature->unimport(" + names + ") }\n1;\n"
	}
	return modules(t, map[string]string{
		"Sg.pm": toggle("Sg", "'signatures'"), "Cls.pm": toggle("Cls", "'class'"), "M.pm": toggle("M", "':all'"),
		"Hd.pm":    "package Hd;\nuse Exporter 'import';\nour @EXPORT = qw(hd);\nsub hd { 1 }\n1;\n",
		"Con.pm":   "package Con;\nuse Exporter 'import';\nour @EXPORT = qw(FOO);\nsub FOO () { 3 }\n1;\n",
		"Quiet.pm": "package Quiet;\nsub import {}\n1;\n",
		"Gap.pm":   "package Gap;\nsub import { my $n = shift; no strict 'refs'; *{\"main::$n\"} = sub { 1 } if rand }\n1;\n",
		"Uses.pm":  "package Uses;\nuse Exporter 'import';\nour @EXPORT = qw(two);\nuse Sg;\nsub one ($x, $y = \"a)b\") { $x }\nno Sg;\nsub two ($$) { 1 }\n1;\n",
	})
}

// lexedAgain loads src from dir and is how many times the loader had it lexed again, failing where a module is
// loaded, or a gap reported, twice; where the loader's path is not the one Parse takes under its scope; and where a
// file is lexed again more often than it has statements.
func lexedAgain(t *testing.T, dir, src string) (again int, res *Result, accepted bool) {
	t.Helper()
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	b := buildFile(tab, []byte(src))
	c := &compiler{s: newSession(INC{Include: []string{dir}}, parse.DeclarationFile), tab: tab, src: b.src, sc: &fileScope{}}
	c.take(b)
	forest.Decide(tab, b.src, false, func(at int, p lex.Path, f *forest.Forest) forest.Scope {
		n := len(featureHints(c.sc.hints))
		scope := c.at(at, p, f)
		if p.Stream.Retold(scope.Hints[n:]) >= 0 {
			again++
		}
		return scope
	})
	if statements := len(c.f.uses) + len(c.st.begins); again > statements {
		t.Errorf("%q: lexed again %d times for %d statements", src, again, statements)
	}
	res = Load([]byte(src), dir)
	if len(res.Hints) != len(c.sc.hints) || !slices.Equal(pathTokens(res.File.Stream), pathTokens(c.b.Stream)) {
		t.Errorf("%q: the counted load is not Load's", src)
	}
	for i, m := range res.Loaded {
		if slices.Contains(res.Loaded[:i], m) {
			t.Errorf("%q: %s is loaded twice", src, m)
		}
	}
	for i, u := range res.Unread {
		if u.Module != "BEGIN" && slices.Contains(res.Unread[:i], u) { // a block has a gap for each thing not read
			t.Errorf("%q: the gap %+v is reported twice", src, u)
		}
	}
	for i, k := range res.Skipped {
		if slices.Contains(res.Skipped[:i], k) {
			t.Errorf("%q: the block %+v is skipped twice", src, k)
		}
	}
	f, _ := forest.Parse(tab, []byte(src), res.Scope())
	if f != nil && res.File.Forest == nil {
		t.Errorf("%q: Parse accepts what the loader's path refuses (%+v)", src, res.File.Refusal)
	}
	if f != nil && len(f.Spans) == len(res.File.Stream.Tokens) {
		for i, tk := range pathTokens(res.File.Stream) {
			if sp := f.Spans[i]; int(sp.Start) != tk[0] || int(sp.End) != tk[1] {
				t.Errorf("%q: Parse's token %d is not the loader's", src, i)
				break
			}
		}
	} else if f != nil {
		t.Errorf("%q: Parse has %d tokens, the loader's path %d", src, len(f.Spans), len(res.File.Stream.Tokens))
	}
	return again, res, f != nil
}

// TestLexedAgainWhereAModuleSpeaks: how often a file is lexed again, and its verdict. A statement the chart reads
// itself, one that changes nothing, and one with nothing after it cost none; each other one costs one.
func TestLexedAgainWhereAModuleSpeaks(t *testing.T) {
	dir := againModules(t)
	const p, s = `sub f ($$) { 1 } `, `sub f ($x) { $x } `
	for _, c := range []struct {
		src   string
		again int
		ok    bool // perl 5.42.0's verdict
	}{
		// read by the chart itself
		{`use v5.36; ` + s, 0, true},
		{`use feature "signatures"; ` + s, 0, true},
		{`use experimental "signatures"; ` + s, 0, true},
		{`use experimental qw(signatures class); class P { method m ($x) { $x } } ` + s, 0, true},
		{`use strict; use warnings; use Quiet; use Hd; ` + p, 0, true},
		{`BEGIN { require feature; feature->import("signatures") } ` + s, 1, true},
		// a module's, once each time it changes something
		{`use Sg; ` + s, 1, true},
		{`use Sg; ` + p, 1, false},
		{`use v5.36; use Sg; ` + s, 0, true},
		{`use Sg; use M; use Sg; ` + s, 2, true}, // M turns class on besides
		{`use Sg; use Sg; use Sg; ` + s, 1, true},
		{s + `use Sg;`, 0, true},
		{`use Sg; no Sg; use Sg; no Sg; ` + p, 4, true},
		{`use Sg; no Sg; use Sg; ` + s, 3, true},
		// in a block, a sub, a BEGIN block, a class
		{`{ use Sg; my $f = sub ($x) { $x } } ` + p, 1, true},
		{`{ { use Sg; } ` + p + `}`, 1, true},
		{`sub g { use Sg; my $f = sub ($x) { $x } } ` + p, 1, true},
		{`BEGIN { use Sg; sub g ($x) { $x } } ` + p, 1, true},
		{`use M; class P { no Sg; ` + p + `} sub g ($x) { $x }`, 2, true},
		{`if (1) { no Sg; use Sg; ` + s + `} else { ` + `my $f = sub ($$) { 1 } }`, 1, true},
		// a decision before one is kept, and one after it is asked again under the new tokens
		{`use Hd; my $z = hd / 25; # /; ` + "\n" + `use Sg; sub g ($x) { $x } my $y = hd / 25; # /;`, 1, true},
		{`use Con; my $z = FOO / 25; use Sg; sub g ($x, $y = FOO / 2) { $x / $y } my $q = FOO / 5;`, 1, true},
		{`use Con; use Hd; my $z = FOO / 25; use Sg; my $q = FOO / 5; no Sg; ` + p + `my $r = FOO / hd / 2; # /;`, 2, true},
		// FOO is a word of the code before Sg is on and of a string after: its decision goes with its point
		{`use Con; my $w = FOO / 3; use Sg; sub f ($x = "a) { FOO / 2 }", $y = 1) { $x } my $v = FOO / 5;`, 1, true},
		{`use Con; use Sg; sub f ($x = FOO / 2, $y = "a)b / c") { $x } my $v = FOO / 5;`, 1, true},
		// a sub declared before is a decision's reason after
		{`use Cls; class P { sub hd {1} my $z = hd / 25; # /; ` + "\n" + `} my $y = hd / 25; my $q = 1 / 2;`, 1, true},
		// a file refused before, at and after the statement
		{`my $x = ; use Sg; ` + s, 0, false},
		{`use Sg ) ; ` + s, 0, false},
		{`use Sg; my $x = ; use M; ` + s, 1, false},
		{`use Sg; ` + s + `my $x = ;`, 1, false},
		// refused until it is lexed again, so that the statements after are read
		{`use Sg; sub g ($x, $y = "a)b") { $x } use Hd; my $z = hd / 25; # /;`, 1, true},
		{`use Sg; sub g ($x, $y = "a)b") { $x } no Sg; sub h ($$) { 1 } use Sg; sub i ($x, $y = "a)b") { $x }`, 3, true},
		// a module that uses one for itself is lexed again alone
		{`use Uses; ` + p + `two 1, 2;`, 0, true},
	} {
		again, res, ok := lexedAgain(t, dir, c.src)
		if again != c.again || ok != c.ok {
			t.Errorf("%q: lexed again %d times and accepted %v (%+v), want %d and %v", c.src, again, ok, res.File.Refusal, c.again, c.ok)
		}
	}
}

// TestLexedAgainInAModule: a module's own subs are read by the features its own use statements turn on, so what it
// exports has the prototype perl gives it: two ($$) is one with signatures off again.
func TestLexedAgainInAModule(t *testing.T) {
	res := Load([]byte("use Uses;\n"), againModules(t))
	if d := only(t, res, "two"); !d.PrototypeKnown || d.Prototype != "($$)" || len(res.Unread) > 0 {
		t.Errorf("two is %+v, unread %+v, want the prototype $$ and no gap", d, res.Unread)
	}
}

// TestGapsOnceWhereLexedAgain: a gap before, between and after statements that have the file lexed again is one gap.
func TestGapsOnceWhereLexedAgain(t *testing.T) {
	_, res, _ := lexedAgain(t, againModules(t), `use Gap; use Sg; BEGIN { $x = shift @{+y()} } use Missing (); no Sg; use Gap "b"; use Sg; sub f ($x) { $x }`)
	var at []int
	for _, u := range unread(res, "Gap") {
		at = append(at, u.Pos)
	}
	if !slices.IsSorted(at) || len(slices.Compact(slices.Clone(at))) != len(at) || len(at) != 2 || !slices.Equal(res.Loaded, []string{"Gap", "Sg"}) {
		t.Errorf("Gap is unread at %v and %v loaded, want it unread at its two uses, and each module loaded once", at, res.Loaded)
	}
}

// args is a random list of a use's arguments, none half the time, the brackets and semicolons in them no end of it.
func args(r *rand.Rand) string {
	return []string{"", "", "", "", " { a => 1 }", " sub { 1; 2; }, [ {} ]", " do { use Quiet { b => 1 }; 1; }", " qw{;}, { c => { d => '}' } }"}[r.IntN(8)]
}

// againSource is a random file of statements that turn signatures and class on and off, blocks they stand in, and
// subs, classes and words that read otherwise by them, mostly as the features in force have them compile.
func againSource(r *rand.Rand) string {
	var out strings.Builder
	n := 0
	type state struct{ sig, cls, hd bool }
	var block func(st state, depth int) state
	block = func(st state, depth int) state {
		for range 1 + r.IntN(4) {
			n++
			odd := r.IntN(8) == 0 // what the features in force most likely refuse
			switch k := r.IntN(17); {
			case k < 3:
				out.WriteString([]string{"use Sg" + args(r) + "; ", `use feature "signatures"; `, "BEGIN { require Sg; Sg->import } "}[k])
				st.sig = true
			case k < 5:
				out.WriteString([]string{"no Sg" + args(r) + "; ", `no feature "signatures"; `}[k-3])
				st.sig = false
			case k == 5:
				out.WriteString("use Cls" + args(r) + "; ")
				st.cls = true
			case k == 6:
				out.WriteString("no Cls; ")
				st.cls = false
			case k == 7:
				out.WriteString("use M; ")
				st.sig, st.cls = true, true
			case k == 8:
				out.WriteString("use Quiet; use Con; my $c = FOO / 2; # /;\n")
			case k < 11 && st.sig != odd:
				fmt.Fprintf(&out, "sub f%d ($x, $y = \"a)b\") { $x } ", n)
			case k < 11:
				fmt.Fprintf(&out, "sub f%d ($$) { 1 } ", n)
			case k == 11 && st.hd != odd:
				out.WriteString("my @z = (hd / 25; # /, 1);\n")
			case k == 11:
				out.WriteString("my $z = hd / 25; my $q = 1 / 2; ")
			case depth == 0:
				out.WriteString("1; ")
			case k == 12:
				out.WriteString("{ ")
				block(st, depth-1)
				out.WriteString("} ")
			case k == 13:
				fmt.Fprintf(&out, "sub g%d { ", n)
				block(st, depth-1)
				out.WriteString("} ")
			case k == 14:
				out.WriteString("BEGIN { ")
				block(st, depth-1)
				out.WriteString("} ")
			case st.cls != odd:
				fmt.Fprintf(&out, "class P%d { sub hd {1} ", n)
				block(state{st.sig, st.cls, true}, depth-1)
				out.WriteString("} ")
			default:
				fmt.Fprintf(&out, "package Q%d { sub hd {1} ", n)
				block(state{st.sig, st.cls, true}, depth-1)
				out.WriteString("} ")
			}
		}
		return st
	}
	block(state{}, 3)
	return out.String()
}

// TestLexedAgainEnds: over random files the loader ends, each module and gap once, no more lexes than statements, on
// the path Parse takes under the scope it found. Parse's verdict was perl 5.42.0's on each of 3,000 such files.
func TestLexedAgainEnds(t *testing.T) {
	dir := againModules(t)
	r := rand.New(rand.NewPCG(833, 0))
	again, accepted := 0, 0
	const files = 60
	for range files {
		k, _, ok := lexedAgain(t, dir, againSource(r))
		again += k
		if ok {
			accepted++
		}
	}
	if again < files/2 || accepted < files/4 {
		t.Errorf("%d files, lexed again %d times and %d accepted: too few to test the loop", files, again, accepted)
	}
}

// useEndRows are statements whose arguments hold brackets and semicolons, with perl 5.42.0's verdict: a use or no ends
// at the ; of the block it stands in, or that block's }, whatever its arguments hold. sig is a signature and proto a
// prototype, each refused as the other.
func useEndRows() []struct {
	src   string
	again int
	ok    bool
} {
	const sig, proto = `sub f ($x, $y = "a)b") { $x } `, `sub f ($$) { 1 } `
	const method = `class P { method m ($x, $y = "a)b") { $x } }`
	return []struct {
		src   string
		again int
		ok    bool
	}{
		{`use Sg { a => 1 }; ` + sig, 1, true},
		{`use Sg { a => 1 }; ` + proto, 1, false},
		{`use Sg {}; ` + sig, 1, true},
		{`use Sg { a => { b => [ { c => 1 } ] } }; ` + sig, 1, true},
		{`use Sg [ { a => 1 }, { b => 2 } ], { c => 3 }; ` + sig, 1, true},
		{`use Sg ({ a => 1 }); ` + sig, 1, true},
		{`use Sg sub { 1 }; ` + sig, 1, true},
		{`use Sg sub { my $x = 1; { 2; } $x; }, 3; ` + sig, 1, true},
		{`use Sg do { 1; 2; }; ` + sig, 1, true},
		{`use Sg do { my $h = { a => 1 }; %$h }, map { ; $_ => 1 } 1, 2; ` + sig, 1, true},
		{`use Sg do { use strict; 1; }; ` + sig, 1, true},
		{`use Sg do { use Quiet { a => 1 }; no strict; 1 }; ` + sig, 1, true},
		{`use Quiet do { use Sg { a => 1 }; ` + sig + `1 }; ` + proto, 1, true},
		{`use Quiet do { use Sg; 1 }; ` + proto, 1, true},
		{`use Sg qw{ a b }; ` + sig, 1, true},
		{`use Sg map { $_ } 1; ` + sig, 1, true},
		{`use Sg @{[1]}; ` + sig, 1, true},
		{`use Sg $ENV{a}; ` + sig, 1, true},
		{`use if 1, Sg => {}; ` + sig, 1, true},
		{`use Sg sub { no strict; 1 }; ` + sig, 1, true},
		{`use Sg do { no strict; 1 }; ` + sig, 1, true},
		{`use Sg (no => { use => 1 }); ` + sig, 1, true},
		{`use Sg no => 1, use => { no => 2 }; ` + sig, 1, true},
		{`use Sg main->can("use"), \&no, $h{use}, $h{no}{use}; ` + sig, 1, true},
		{`use Quiet; use Sg Quiet->can("x"), { a => 1 }; ` + sig, 1, true},
		{`use feature "signatures", do { no strict; () }; sub f ($x) { $x }`, 0, true},
		{`use Con; use Sg { a => FOO / 2, b => sub { FOO / 3; } }; ` + sig + `my $q = FOO / 5;`, 1, true},
		{`use Sg q{;}, "}", '{'; ` + sig, 1, true},
		{"use Sg { a => <<E };\n};{\nE\n" + sig, 1, true},
		{"use Sg <<E, { b => 1 };\n;\nE\n" + sig, 1, true},
		{`use Sg 1.2 { a => 1 }; ` + sig, 1, true},
		{`use Sg 1.2, { a => 1 }; ` + sig, 1, true},
		{`{ use Sg { a => 1 } } ` + proto, 1, true},
		{`{ use Sg { a => 1 } } ` + sig, 1, false},
		{`{ use Sg } ` + proto, 1, true},
		{`{ use Sg { a => 1 }; ` + sig + `} ` + proto, 1, true},
		{`package P { use Sg { a => 1 }; ` + sig + `} ` + proto, 1, true},
		{`package P { use Sg { a => 1 }; } ` + proto, 1, true},
		{`sub g { use Sg { a => 1 }; my $f = sub ($x, $y = "a)b") { $x } } ` + proto, 1, true},
		{`BEGIN { use Sg { a => 1 }; ` + sig + `} sub g ($$) { 1 }`, 1, true},
		{`use Sg { a => 1 }; no Sg { a => 1 }; ` + proto, 2, true},
		{`use v5.36; no Sg { a => 1 }; ` + proto, 1, true},
		{`use v5.36; no Sg { a => 1 }; ` + sig, 1, false},
		{`use v5.36; { no Sg { a => 1 }; ` + proto + `} sub g ($x, $y = "a)b") { $x }`, 1, true},
		{`use Cls { a => 1 }; use feature "signatures"; ` + method, 1, true},
		{`use Cls { a => 1 }; ` + method, 1, true},
		{`no Cls { a => 1 }; ` + method, 0, false},
		{`use Cls sub { 1; }; class P { sub hd {1} } my $z = hd / 25; my $q = 1 / 2;`, 1, true},
		{`sub use { 1 } sub no { 2 } use Sg { a => 1 }; ` + sig, 1, true},
		{`my %h = (use => { no => 1 }); $h{use}{no}; main->can("x"); use Sg { a => 1 }; ` + sig, 1, true},
	}
}

// TestUseEndsAtItsOwnSemicolon: useEndRows' verdicts and how often each is lexed again.
func TestUseEndsAtItsOwnSemicolon(t *testing.T) {
	dir := againModules(t)
	for _, c := range useEndRows() {
		again, res, ok := lexedAgain(t, dir, c.src)
		if ok != c.ok || again != c.again {
			t.Errorf("%q: accepted %v, lexed again %d times; want %v, %d (refused at %d: %s)", c.src, ok, again, c.ok, c.again, res.File.Refusal.Byte, res.File.Refusal.Reason)
		}
	}
}
