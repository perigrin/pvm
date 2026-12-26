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
	"strings"
	"testing"
	"testing/fstest"

	"tamarou.com/pvm/internal/chart/cst"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/infer"
	"tamarou.com/pvm/internal/parse"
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

// TestAnalysisParsesOnce: AnalyzeSource resolves the forest the loader built in place of parsing the file again. The
// tree, the refusal, the types and the reports are those of a second parse. A file that brings in a library operator and
// a UTF-16 one are parsed again.
func TestAnalysisParsesOnce(t *testing.T) {
	defer parse.OverlayDeclarations(fstest.MapFS{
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
		reused = cache.LoadINC(src, inc).Resolved(src) != nil
		if s == nil {
			var r *infer.NodeRefusal
			if ok, aerr := loaded.Accepts(src); aerr != nil {
				t.Fatal(aerr)
			} else if ok {
				if err != nil {
					t.Errorf("%s: %v, and the loader's own parse accepts it", name, err)
				}
				return reused, false
			}
			var undeclared []string
			for _, w := range ref.Wants {
				undeclared = append(undeclared, w.Name)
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
		if got.Loaded.Resolved(src) != nil {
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
	} {
		if reused, refused := check(c.name, c.src); reused != c.reused || refused != c.refused {
			t.Errorf("%s: the loader's forest used %v and the file refused %v, want %v and %v", c.name, reused, refused, c.reused, c.refused)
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
