// ABOUTME: Tests that the chart's internals stay behind the consumer API: no package outside internal/chart imports
// ABOUTME: forest, recognize or lex, and no exported name of cst takes or gives a lattice node, item, Alt or rule position.

package cst

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// internals are the chart's packages a consumer reaches only through this one.
var internals = []string{"tamarou.com/pvm/internal/chart/forest", "tamarou.com/pvm/internal/chart/recognize", "tamarou.com/pvm/internal/chart/lex"}

// internalImports is each import of an internal package by a Go file under root outside internal/chart, as
// "file: path". Hidden directories and testdata are skipped.
func internalImports(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel != "." && (strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata" || rel == "internal/chart") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			for _, in := range internals {
				if p == in || strings.HasPrefix(p, in+"/") {
					out = append(out, rel+": "+p)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestNoConsumerImportsChartInternals: no package outside internal/chart imports forest, recognize or lex; it reads a
// parse through this package. A scratch tree with one such import is caught, so the walk can fail.
func TestNoConsumerImportsChartInternals(t *testing.T) {
	if got := internalImports(t, filepath.Join("..", "..", "..")); len(got) > 0 {
		t.Errorf("packages outside internal/chart import its internals, not internal/chart/cst:\n%s", strings.Join(got, "\n"))
	}
	scratch := t.TempDir()
	for name, body := range map[string]string{
		"internal/psc/x.go":            "package psc\nimport _ \"tamarou.com/pvm/internal/chart/forest\"\n",
		"internal/infer/y.go":          "package infer\nimport _ \"tamarou.com/pvm/internal/chart/cst\"\n",
		"internal/chart/load/z.go":     "package load\nimport _ \"tamarou.com/pvm/internal/chart/lex\"\n",
		"internal/chart/README.md":     "",
		"internal/lower/testdata/a.go": "package a\nimport _ \"tamarou.com/pvm/internal/chart/recognize\"\n",
	} {
		p := filepath.Join(scratch, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := internalImports(t, scratch); strings.Join(got, ";") != "internal/psc/x.go: tamarou.com/pvm/internal/chart/forest" {
		t.Errorf("the scratch tree's internal imports are %q, want only internal/psc/x.go's of forest", got)
	}
}

// forbidden is a type expression an exported name of this package may not take or give: any of lex's or recognize's,
// and forest's Node (a symbol or rule-position node by lattice nodes) and Alt.
func forbidden(e ast.Expr) string {
	var hit string
	ast.Inspect(e, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if x, ok := sel.X.(*ast.Ident); ok {
				switch {
				case x.Name == "lex", x.Name == "recognize", x.Name == "forest" && (sel.Sel.Name == "Node" || sel.Sel.Name == "Alt"):
					hit = x.Name + "." + sel.Sel.Name
				}
			}
		}
		return hit == ""
	})
	return hit
}

// exposures is each exported name in the non-test Go files of dir whose signature, fields or definition names a
// forbidden type, as "name: type".
func exposures(t *testing.T, dir string) []string {
	t.Helper()
	pkgs, err := parser.ParseDir(token.NewFileSet(), dir, func(fi fs.FileInfo) bool { return !strings.HasSuffix(fi.Name(), "_test.go") }, 0)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	note := func(name string, e ast.Expr) {
		if e != nil {
			if hit := forbidden(e); hit != "" {
				out = append(out, name+": "+hit)
			}
		}
	}
	for _, pkg := range pkgs {
		for _, f := range pkg.Files {
			for _, decl := range f.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if d.Name.IsExported() && (d.Recv == nil || ast.IsExported(recvName(d.Recv.List[0].Type))) {
						note(d.Name.Name, d.Type)
					}
				case *ast.GenDecl:
					for _, spec := range d.Specs {
						switch s := spec.(type) {
						case *ast.TypeSpec:
							if s.Name.IsExported() {
								note(s.Name.Name, exportedPart(s.Type))
							}
						case *ast.ValueSpec:
							for _, n := range s.Names {
								if n.IsExported() {
									note(n.Name, s.Type)
								}
							}
						}
					}
				}
			}
		}
	}
	return out
}

// recvName is a method receiver's type name.
func recvName(e ast.Expr) string {
	switch r := e.(type) {
	case *ast.StarExpr:
		return recvName(r.X)
	case *ast.IndexExpr:
		return recvName(r.X)
	case *ast.Ident:
		return r.Name
	}
	return ""
}

// exportedPart is a type definition with its unexported struct fields removed, since a consumer cannot reach them.
func exportedPart(e ast.Expr) ast.Expr {
	st, ok := e.(*ast.StructType)
	if !ok {
		return e
	}
	out := &ast.StructType{Fields: &ast.FieldList{}}
	for _, fld := range st.Fields.List {
		if len(fld.Names) == 0 || fld.Names[0].IsExported() {
			out.Fields.List = append(out.Fields.List, fld)
		}
	}
	return out
}

// TestAPIExposesNoChartInternals: no exported function, method, type or value of this package takes or gives a
// lattice node, an Earley item, an Alt or a rule-position node. A scratch package exposing each is caught.
func TestAPIExposesNoChartInternals(t *testing.T) {
	if got := exposures(t, "."); len(got) > 0 {
		t.Errorf("the API exposes chart internals:\n%s", strings.Join(got, "\n"))
	}
	scratch := t.TempDir()
	src := `package x
func A() forest.Alt { return forest.Alt{} }
func (V) B(n []forest.Node) {}
type V struct{ E lex.Edge; f forest.Node }
type W = recognize.Item
var X func() *forest.Forest
func (V) c() forest.Alt { return forest.Alt{} }
`
	if err := os.WriteFile(filepath.Join(scratch, "x.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(exposures(t, scratch), ";"); got != "A: forest.Alt;B: forest.Node;V: lex.Edge;W: recognize.Item" {
		t.Errorf("the scratch package's exposures are %q, want A's, B's, V's and W's", got)
	}
}
