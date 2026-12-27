// ABOUTME: Tests ask's rule for the facts of a module read once and loaded again: over random graphs of modules that load
// ABOUTME: each other in circles, evals and autouse, the loader gives what one that keeps nothing between loads gives.

package load

import (
	"fmt"
	"math/rand"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/declarations"
)

// graph writes n modules of a random graph in dir and gives a file that loads some of them.
func graph(t *testing.T, r *rand.Rand, dir string) string {
	names := []string{"Ga", "Gb", "Gc", "Gd"}
	pick := func(of ...string) string { return of[r.Intn(len(of))] }
	proto := func() string { return pick("", "($)", "(&)", "()", "($$)") }
	load := func(m string) string {
		return strings.ReplaceAll(pick("use M;", "use M ();", "BEGIN { require M }", "require M;", "BEGIN { require M; M->import }",
			"BEGIN { eval { require M } }", "BEGIN { eval { require M; 1 } }", "eval { require M };", "use autouse M => 'f';",
			"use autouse M => 'f($)', 'g';", "BEGIN { require 'M.pl' }", "use parent 'M';", "use if 1, 'M';"), "M", m)
	}
	redefine := func() string { return "*" + pick(names...) + "::f = sub " + proto() + " {1}" }
	for i, m := range names {
		body := []string{"sub f " + proto() + " {1}", "sub g {1}", load(pick(names...)), load(pick(names[min(i+1, 3):]...))}
		for _, extra := range []string{"die if $ENV{NOPE};", "use Exporter 'import'; our @EXPORT = ('f');", redefine() + ";", "use strict;",
			"use warnings;", "chk();", "require feature; feature->import('say');", "sub main::h" + proto() + " {1}", "if ($x) { " + redefine() + " } else { " + redefine() + " }"} {
			if r.Intn(4) == 0 {
				body = append(body, extra)
			}
		}
		r.Shuffle(len(body), func(i, j int) { body[i], body[j] = body[j], body[i] })
		src := strings.Join(body[r.Intn(2):], "\n") + "\n1;\n"
		for file, src := range map[string]string{m + ".pm": "package " + m + ";\n" + src, m + ".pl": pick(names...) + "::f(1);\n" + load(pick(names...)) + "\n1;\n"} {
			if err := os.WriteFile(dir+"/"+file, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	var file []string
	for range 1 + r.Intn(4) {
		file = append(file, load(pick(names...)))
		if r.Intn(6) == 0 {
			file = append(file, "BEGIN { "+redefine()+" }")
		}
	}
	return strings.Join(file, "\n") + "\n"
}

// TestLoaderReadAgain: the result is the one a loader that reads a module again at every load gives, until it has run,
// with no cache and with one that holds what other files' loads of the same modules read.
// LOAD_GRAPHS is how many graphs to try, 300 where it is not set.
func TestLoaderReadAgain(t *testing.T) {
	n, err := strconv.Atoi(os.Getenv("LOAD_GRAPHS"))
	if err != nil {
		n = 300
	}
	failed := 0
	seeds := []int{809, 1611, 2230} // each tells a rule with one of its asks left out, as no graph of the first 300 does
	for seed := range n {
		seeds = append(seeds, seed)
	}
	cache, last := NewModuleCache(), ""
	for _, seed := range seeds {
		dir := t.TempDir()
		src := graph(t, rand.New(rand.NewSource(int64(seed))), dir)
		load := func(src string, afresh bool, cache *ModuleCache) *Result {
			s := newSession(INC{Include: []string{dir}, Cwd: dir}, declarations.DeclarationFile)
			s.afresh, s.cache = afresh, cache
			return s.load([]byte(src))
		}
		compare := func(what, src string, kept, afresh *Result) {
			for i, part := range [][2]any{{kept.Decls, afresh.Decls}, {kept.Defined, afresh.Defined}, {kept.Hints, afresh.Hints},
				{kept.Unread, afresh.Unread}, {kept.Error, afresh.Error}} {
				if !reflect.DeepEqual(part[0], part[1]) {
					t.Errorf("graph %d, %s, %s:\n%s\nkept    %s\nafresh  %s", seed, what, []string{"declarations", "definitions", "hints", "unread", "error"}[i], src,
						fmt.Sprintf("%+v", part[0]), fmt.Sprintf("%+v", part[1]))
					failed++
					break
				}
			}
		}
		afresh := load(src, true, nil)
		compare("no cache", src, load(src, false, nil), afresh)
		compare("cached", src, load(src, false, cache), afresh)
		compare("the last graph's file, cached", last, load(last, false, cache), load(last, true, nil))
		compare("cached again", src, load(src, false, cache), afresh)
		last = src
		if failed == 5 {
			t.FailNow()
		}
	}
}

// ring writes n modules, each loading out others in evals, with extra lines in each.
func ring(t *testing.T, n, out int, extra func(i int) string) string {
	files := map[string]string{}
	for i := range n {
		var b strings.Builder
		fmt.Fprintf(&b, "package B%d;\n", i)
		for k := 1; k <= out; k++ {
			fmt.Fprintf(&b, "BEGIN { eval { require B%d } }\n", (i+k*(k+1)/2)%n)
		}
		fmt.Fprintf(&b, "%s\nsub f%d ($) {1}\n1;\n", extra(i), i)
		files[fmt.Sprintf("B%d.pm", i)] = b.String()
	}
	return modules(t, files)
}

// TestLoaderReadAgainLimit: modules that load each other in too many ways are read maxAgain times again and no more, a gap
// naming each not fully read, and no error rests on one; fewer ways reach no limit. perl 5.42.0 compiles all but the last
// program, whose B7 it tries once and fails.
func TestLoaderReadAgainLimit(t *testing.T) {
	die := func(int) string { return "use strict; die if $ENV{NOPE};" }
	for _, test := range []struct {
		n, out int
		extra  func(i int) string
		src    string
		cut    bool
		sub    string // with its prototype, "?" for unknown
	}{
		{8, 7, die, "use B0; use B1; my $x = B1::f1 3;", true, "B1::f1($)"},
		{14, 3, die, "use B0; use B1; my $x = B1::f1 3;", true, "B1::f1($)"},
		{4, 3, die, "use B0; use B1; my $x = B1::f1 3;", false, "B1::f1($)"},
		// what another of them may have put in its place leaves its prototype open
		{8, 7, func(i int) string {
			return die(i) + fmt.Sprintf(" use B%d; *B%[1]d::f%[1]d = sub ($$) {1};", (i+1)%8)
		}, "use B0; use B1; my $x = B4::f4(3, 4);", true, "B4::f4?"},
		// one the chart refuses where B0 was being compiled: a gap, and no error
		{8, 7, func(i int) string {
			if i == 7 {
				return die(i) + " my $y = B0::f0 3;"
			}
			return die(i)
		}, "use B0; use B7 'f7';", true, "B0::f0($)"},
	} {
		dir := ring(t, test.n, test.out, test.extra)
		s := newSession(INC{Include: []string{dir}, Cwd: dir}, declarations.DeclarationFile)
		res := s.load([]byte(test.src + "\n"))
		if (s.again == maxAgain) != test.cut {
			t.Errorf("%d modules, %d loads each: read again %d times; want the limit reached %v", test.n, test.out, s.again, test.cut)
		}
		if got := slices.ContainsFunc(res.Unread, func(u Unread) bool { return strings.Contains(u.Reason, "not fully read") }); got != test.cut {
			t.Errorf("%d modules, %d loads each: a gap for one not fully read %v, want %v", test.n, test.out, got, test.cut)
		}
		got := ""
		for _, d := range res.Defined {
			if name, _, _ := strings.Cut(strings.TrimSuffix(test.sub, "?"), "("); d.Name == name {
				got = d.Name + d.Prototype
				if !d.PrototypeKnown {
					got = d.Name + "?"
				}
			}
		}
		if got != test.sub || res.Error != nil {
			t.Errorf("%s: %q, error %v; want %q", test.src, got, res.Error, test.sub)
		}
	}
	limited := func(first, src string, extra func(i int) string, op string) *Result {
		dir := ring(t, 8, 7, func(i int) string {
			if i == 0 {
				return first + die(i) + extra(i)
			}
			return die(i) + extra(i)
		})
		if err := os.WriteFile(dir+"/Op.pm", []byte("package Op;\n"+op+"\nuse Not::There;\nsub main::h ($$) {1}\n1;\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		s := newSession(INC{Include: []string{dir}, Cwd: dir}, declarations.DeclarationFile)
		res := s.load([]byte(src))
		if s.again != maxAgain {
			t.Errorf("%s, %s: read again %d times; want the limit reached", first, src, s.again)
		}
		return res
	}
	// a sub its own last reading lacks, since the module defining it was being compiled, by each way to load that one
	for _, load := range []string{"use B%d;", "BEGIN { require B%d }", "require B%d;"} {
		res := limited("", "use B0; use B1; my $x = h7 3;\n", func(i int) string { return fmt.Sprintf(" "+load+" sub main::h%d ($) {1}", (i+1)%8, i) }, "")
		if len(definedAs(res, "main::h7")) == 0 {
			t.Errorf("%s: main::h7 is not defined", load)
		}
	}
	// what a module perl dropped would define is not there, though it was being compiled at a load: h is a method
	for _, first := range []string{"BEGIN { eval { require Op } } ", "eval { require Op }; ", "BEGIN { Op->import } "} {
		for _, op := range []string{"", "use B0;"} {
			res := limited(first, "BEGIN { eval { require Op } } use B0; use B1; my $z = 'Fo'; my $o = h $z 1, 2;\n", func(int) string { return "" }, op)
			if len(definedAs(res, "main::h")) != 0 {
				t.Errorf("%s in B0, %q in Op: main::h is defined", first, op)
			}
		}
	}
	// modules that load each other for certain are followed once (a loader that follows them again never ends)
	followed := map[string]string{}
	for i, loads := range []string{"5231u64", "20u3u654", "351406", "125604", "u6250u31", "1630u42", "5102u3u4"} {
		var b strings.Builder
		fmt.Fprintf(&b, "package B%d;\n", i)
		form := "BEGIN { eval { require B%c } }\n"
		for _, c := range loads {
			if c == 'u' {
				form = "use B%c;\n"
				continue
			}
			fmt.Fprintf(&b, form, c)
			form = "BEGIN { eval { require B%c } }\n"
		}
		followed[fmt.Sprintf("B%d.pm", i)] = b.String() + map[bool]string{true: "die if $ENV{NOPE};\n"}[i == 1 || i == 4 || i == 5] + "1;\n"
	}
	s := newSession(INC{Include: []string{modules(t, followed)}}, declarations.DeclarationFile)
	if s.load([]byte("BEGIN { eval { require B5 } } BEGIN { eval { require B4 } } use B0;\n")); s.again != maxAgain {
		t.Errorf("modules that load each other for certain: read again %d times; want the limit reached", s.again)
	}
	// nor what one that was being compiled when another of them last asked for it, and died after, would define
	circle := func(but int) (loads string) {
		for i := range 7 {
			if i != but {
				loads += fmt.Sprintf("BEGIN { eval { require B%d } }\n", i)
			}
		}
		return loads
	}
	files := map[string]string{
		"X.pm": "package X;\n" + circle(-1) + "BEGIN { eval { require Y } }\nuse Not::There;\nsub main::h ($$) {1}\n1;\n",
		"Y.pm": "package Y;\n" + circle(-1) + "use X;\n1;\n",
		"C.pm": "package C;\nsub c ($) {1}\ndie if $ENV{NOPE};\n1;\n",
	}
	for i := range 7 {
		files[fmt.Sprintf("B%d.pm", i)] = fmt.Sprintf("package B%d;\n%sBEGIN { eval { require Y } }\nBEGIN { eval { require X } }\ndie if $ENV{NOPE};\n1;\n", i, circle(i))
	}
	dir := modules(t, files)
	if res := Load([]byte("BEGIN { eval { require X } } BEGIN { eval { require Y } } my $z = 'Fo'; my $o = h $z 1, 2;\n"), dir); len(definedAs(res, "main::h")) != 0 {
		t.Error("main::h of X, which died, is defined by Y")
	}
	// a module that asked nothing of them is as it was read, though not run yet
	if res := Load([]byte("BEGIN { eval { require C } } use B0; use B1; use C;\n"), dir); slices.ContainsFunc(res.Unread, func(u Unread) bool {
		return strings.Contains(u.Reason, "C is not fully read")
	}) {
		t.Errorf("C is cut with the modules of the circle: %+v", res.Unread)
	}
}
