// ABOUTME: RD never enables the lexer's opt-in branching mode: no non-test
// ABOUTME: source in this package reaches a Cursor, so its tokens stay Tokenize's.
package parse_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// branchEntries are the exported names internal/lexer's branching mode is
// entered through: a Cursor is made by NewCursor and its branching is Fork,
// Branch and Rejoins. Cursor names the type, so a declaration of one is caught too.
var branchEntries = map[string]bool{"NewCursor": true, "Fork": true, "Branch": true, "Rejoins": true, "Cursor": true}

// branchModeUses scans the non-test Go files of dir and returns how many it
// read and where any of them names a branching entry point.
func branchModeUses(t *testing.T, dir string) (int, []string) {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	var files int
	var hits []string
	fset := token.NewFileSet()
	for _, p := range paths {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, p, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", p, err)
		}
		files++
		ast.Inspect(f, func(n ast.Node) bool {
			if s, ok := n.(*ast.SelectorExpr); ok && branchEntries[s.Sel.Name] {
				hits = append(hits, fset.Position(s.Sel.Pos()).String()+": "+s.Sel.Name)
			}
			return true
		})
	}
	return files, hits
}

func TestParseNeverEnablesBranchMode(t *testing.T) {
	files, hits := branchModeUses(t, ".")
	if files == 0 {
		t.Fatal("scanned no non-test Go files in internal/parse: the scan is not looking at the package")
	}
	for _, h := range hits {
		t.Errorf("RD must not enable the lexer's branching mode: %s", h)
	}

	// The scan must be able to fail: a planted call is found.
	dir := t.TempDir()
	src := "package p\n\nimport \"tamarou.com/pvm/internal/lexer\"\n\nfunc f() { _ = lexer.NewCursor(nil, lexer.StartState()) }\n"
	if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if n, planted := branchModeUses(t, dir); n != 1 || len(planted) != 1 {
		t.Fatalf("the scan missed a planted lexer.NewCursor: files=%d hits=%v", n, planted)
	}
}
