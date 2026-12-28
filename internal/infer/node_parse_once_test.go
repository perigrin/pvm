// ABOUTME: Tests that the index's analysis of a file, over the forest the loader built, is the one a second parse gives.
// ABOUTME: Over a sample of T1 and over shapes: classes, signatures, refusals, gaps, UTF-16 and a library operator.

package infer_test

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/declarations"
	"tamarou.com/pvm/internal/infer"
)

// sppfShape is s from its root: each node's symbol, span and readings, a node met again by its number.
func sppfShape(s *cst.SPPF) string {
	var b strings.Builder
	seen := map[cst.SPPFNode]int{}
	var walk func(n cst.SPPFNode)
	walk = func(n cst.SPPFNode) {
		if k, ok := seen[n]; ok {
			fmt.Fprintf(&b, "#%d ", k)
			return
		}
		seen[n] = len(seen)
		fmt.Fprintf(&b, "(%s %v", n.Symbol(), n.Span())
		for r := range n.Readings() {
			fmt.Fprintf(&b, " |%s ", n.Rule(r))
			for i := range n.Children(r) {
				walk(n.Child(r, i))
			}
		}
		b.WriteString(")")
	}
	walk(s.Root())
	return b.String()
}

// brokenPrograms are small programs, most refused: a statement with a word or a character put in at each place, or with
// the token there left out, with and without the features and the operators that would make some of them good.
func brokenPrograms() []string {
	var out []string
	for _, before := range []string{
		"", "use utf8; ", "use strict; use feature qw(say isa try class); ", "use Mod; ", "use utf8; use Lib::Add; ", "sub foo() { 1 } ",
	} {
		for _, statement := range []string{
			"my $x = $y + 2 ;", "if ( $p eq $q ) { f ( 1 ) ; }", "print STDERR $x , 'a' ;", "$h { a } -> [ 0 ] = two 1 , 2 ;",
			"sub g { return none / 2 ; }", "for my $i ( 1 .. 3 ) { next unless $i ; }", "$x =~ s/a/b/ ? 1 : 0 ;", "new Foo ( 1 ) ;",
			"use Mod 1.0 qw(two) , none ;", "sub f :lvalue { x 3 }",
		} {
			tokens := strings.Fields(statement)
			for at := range len(tokens) + 1 {
				for _, put := range []string{"foo", "eqq", "isa", "⊕", "say", "x", "/", "?", "}", ";", "\x01", "'"} {
					out = append(out, before+strings.Join(slices.Insert(slices.Clone(tokens), at, put), " ")+"\n")
				}
				if at < len(tokens) {
					out = append(out, before+strings.Join(slices.Delete(slices.Clone(tokens), at, at+1), " ")+"\n")
				}
			}
		}
	}
	return out
}

// TestAnalysisParsesOnce: AnalyzeSource resolves the forest the loader built in place of parsing the file again. The
// tree, the refusal, the types and the reports are those of a second parse, for files that parse and for brokenPrograms,
// most of which do not. A file that uses a library operator
// and a UTF-16 one are parsed again.
func TestAnalysisParsesOnce(t *testing.T) {
	defer declarations.OverlayDeclarations(fstest.MapFS{
		"declarations/Lib/Add.tpm": {Data: []byte("package Lib::Add;\nsub ⊕ :infix(ADD) (Num $x, Num $y) Num;\n")},
	})()
	inc := load.INC{Include: []string{t.TempDir()}}
	const mod = "package Mod;\nuse Exporter 'import';\nour @EXPORT = qw(two none);\nsub two($$) { 2 }\nsub none() { 1 }\n1;\n"
	if err := os.WriteFile(filepath.Join(inc.Include[0], "Mod.pm"), []byte(mod), 0o644); err != nil {
		t.Fatal(err)
	}
	cache := load.NewModuleCache()

	// check is whether the file's own forest was used, and whether the chart refuses it.
	check := func(name string, src []byte) (reused, refused bool) {
		t.Helper()
		idx := infer.NewNodeProjectIndex(inc)
		idx.Cache = cache
		got, err := idx.AnalyzeSource(name, src)

		loaded := cache.LoadINC(src, inc)
		s, ref, perr := cst.Parse(src, loaded.Scope())
		if perr != nil {
			t.Fatal(perr)
		}
		built, _ := cache.LoadINC(src, inc).Resolved(src, nil)
		reused = built != nil
		if s == nil {
			if f, rerr := loaded.Retry(src, ref, nil); rerr != nil {
				t.Fatal(rerr)
			} else if f != nil {
				if s, ref, perr = cst.Parse(src, loaded.Scope()); perr != nil {
					t.Fatal(perr)
				}
			}
		}
		if s == nil {
			var r *infer.NodeRefusal
			var undeclared []string
			for _, w := range ref.Wants {
				if w.Byte >= ref.Byte {
					undeclared = append(undeclared, w.Name)
				}
			}
			if !errors.As(err, &r) || r.Byte != ref.Byte || r.Reason != ref.Reason || !slices.Equal(r.Undeclared, undeclared) {
				t.Errorf("%s: %v; a parse refuses it at byte %d: %s, for %v", name, err, ref.Byte, ref.Reason, undeclared)
			}
			return reused, true
		}
		if err != nil {
			t.Errorf("%s: %v; a parse accepts it", name, err)
			return reused, false
		}
		if f, _ := got.Loaded.Resolved(src, nil); f != nil {
			t.Errorf("%s: the loader's forest was left unused", name)
		}
		if sppfShape(got.SPPF) != sppfShape(s) {
			t.Errorf("%s: the tree is not the parse's", name)
		}
		want, err := infer.AnalyzeNode(s.Root(), src, infer.Options{Loaded: loaded, Index: infer.NewNodeProjectIndex(inc)})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got.NodeAnalysis, want) {
			t.Errorf("%s: the analysis is not the one over the parse; reports %v, want %v", name, got.Diagnostics, want.Diagnostics)
		}
		return reused, false
	}

	class := "use 5.42.0;\nuse utf8;\nuse experimental 'class';\nclass P::Q :isa(Mod) {\n    field $x :param :reader = 1;\n" +
		"    my sub fact($n, $c = 2) { return $n->{f} // $c }\n    method m($y, %o) { return fact({ f => $x }) + $y / 2 }\n}\n1;\n"
	utf16 := []byte{0xFE, 0xFF}
	for _, c := range []byte("my $x = 1;\n") {
		utf16 = append(utf16, 0, c)
	}
	for _, c := range []struct {
		name            string
		src             []byte
		reused, refused bool
	}{
		{"class", []byte(strings.Replace(class, " :isa(Mod)", "", 1)), true, false},
		{"a base class that is none", []byte(class), true, false},
		{"imports", []byte("use strict;\nuse Mod;\nmy @x = (two 1, 2);\nprint none / 2, \"\\n\"; #/\nprint 'a' + 1;\n"), true, false},
		{"an indirect object", []byte("my $o = new Foo(1);\nmy %h = map { lc($_) => 1 } @ARGV;\n"), true, false},
		{"a gap", []byte("use Mod;\nuse Missing::One;\nMissing::One::f(1);\n"), true, false},
		{"refused by the grammar", []byte("my $x = ;\n"), false, true},
		{"refused by the scope", []byte("use strict;\nfoo 1, 2;\n"), false, true},
		{"UTF-16", utf16, false, false},
		{"a library operator", []byte("use Lib::Add;\nmy $x = 1 ⊕ 2 * 3;\n"), false, false},
		{"a library operator not used", []byte("use Lib::Add;\nmy $x = 1 + 2;\n"), true, false},
		// each has a forest until the scope says that no library operator has the name
		{"a mistyped operator", []byte("if ($p eqq $q) { 1 }\n"), false, true},
		{"a word for an operator", []byte("1 foo 2;\n"), false, true},
		{"an operator not imported", []byte("my $x = 1 ⊕ 2;\n"), false, true},
		{"isa without its feature", []byte("$x isa Foo;\n"), false, true},
		{"a word after a sub of no arguments", []byte("sub foo() {1} foo bar 1;\n"), true, false},
	} {
		if reused, refused := check(c.name, c.src); reused != c.reused || refused != c.refused {
			t.Errorf("%s: the loader's forest used %v and the file refused %v, want %v and %v", c.name, reused, refused, c.reused, c.refused)
		}
	}

	for i, src := range brokenPrograms() {
		if i%13 == 0 {
			check(strconv.Quote(src), []byte(src))
		}
	}

	paths, err := filepath.Glob(filepath.Join(cmp.Or(os.Getenv("T1_CORPUS"), filepath.Join("..", "..", "testdata", "perlonjava", "unit")), "*.t"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no T1 files: %v", err)
	}
	reused := 0
	for i := 3; i < len(paths); i += 8 {
		src, err := os.ReadFile(paths[i])
		if err != nil {
			t.Fatal(err)
		}
		if ok, _ := check(filepath.Base(paths[i]), src); ok {
			reused++
		}
	}
	if reused < len(paths)/8*9/10 {
		t.Errorf("the loader's forest was used for %d files of %d", reused, len(paths)/8)
	}
}
