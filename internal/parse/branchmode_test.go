// ABOUTME: RD never enables the lexer's opt-in branching mode: no non-test
// ABOUTME: source under internal/parse, cmd/ included, names its entry points, so its tokens stay Tokenize's.
package parse_test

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

const lexerPath = "tamarou.com/pvm/internal/lexer"

// branchEntries are internal/lexer's package-level names the branching mode
// is entered through: a Cursor is made by NewCursor, and its Fork, Branch
// and Rejoins are reached only through one, so naming the type catches a
// declaration of one too. Point, Branch and BranchBound are what the mode
// emits.
var branchEntries = map[string]bool{"NewCursor": true, "Cursor": true, "Point": true, "Branch": true, "BranchBound": true}

// branchModeUses scans the non-test Go files under dir and returns how many
// it read and where any of them names a branching entry point of the lexer
// package: as a selector on the name the file imports it by, or bare where
// the file dot-imports it. A method or field of another type spelled the
// same is not a use.
func branchModeUses(t *testing.T, dir string) (int, []string) {
	t.Helper()
	var files int
	var hits []string
	fset := token.NewFileSet()
	err := filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(fset, p, nil, 0)
		if err != nil {
			return err
		}
		files++
		name, dot := "", false
		for _, im := range f.Imports {
			if path, _ := strconv.Unquote(im.Path.Value); path == lexerPath {
				switch {
				case im.Name == nil:
					name = "lexer"
				case im.Name.Name == ".":
					dot = true
				default:
					name = im.Name.Name
				}
			}
		}
		hit := func(n ast.Node, s string) { hits = append(hits, fset.Position(n.Pos()).String()+": "+s) }
		var visit func(ast.Node) bool
		visit = func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				if x, ok := n.X.(*ast.Ident); ok && name != "" && x.Name == name && branchEntries[n.Sel.Name] {
					hit(n, name+"."+n.Sel.Name)
				}
				// A selector's own name is a field or method, never the
				// dot-imported package's.
				ast.Inspect(n.X, visit)
				return false
			// A method's or a field's name is not the package's either.
			case *ast.FuncDecl:
				if n.Recv != nil {
					ast.Inspect(n.Recv, visit)
					ast.Inspect(n.Type, visit)
					if n.Body != nil {
						ast.Inspect(n.Body, visit)
					}
					return false
				}
			case *ast.Field:
				ast.Inspect(n.Type, visit)
				return false
			case *ast.Ident:
				if dot && branchEntries[n.Name] {
					hit(n, n.Name)
				}
			}
			return true
		}
		ast.Inspect(f, visit)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files, hits
}

func TestParseNeverEnablesBranchMode(t *testing.T) {
	files, hits := branchModeUses(t, ".")
	if files == 0 {
		t.Fatal("scanned no non-test Go files in internal/parse: the scan is not looking at the package")
	}
	if _, err := os.Stat(filepath.Join("cmd", "subject", "main.go")); err != nil {
		t.Fatalf("internal/parse/cmd/subject is gone; recheck what the scan covers: %v", err)
	}
	for _, h := range hits {
		t.Errorf("RD must not enable the lexer's branching mode: %s", h)
	}

	// The scan must be able to fail: each planted use is found, in a
	// subdirectory, and a method that only shares a name is not.
	for _, c := range []struct {
		name, src string
		want      int
	}{
		{"selector", "import \"" + lexerPath + "\"\n\nfunc f() { _ = lexer.NewCursor(nil, lexer.StartState()) }\n", 1},
		{"alias", "import lx \"" + lexerPath + "\"\n\nvar c *lx.Cursor\n", 1},
		{"dot", "import . \"" + lexerPath + "\"\n\nfunc f() { _ = NewCursor(nil, StartState()) }\n", 1},
		{"unrelated", "type tree struct{}\n\nfunc (tree) Branch() {}\n\nfunc f() { tree{}.Branch() }\n", 0},
		{"dot, unrelated", "import . \"" + lexerPath + "\"\n\nvar _ = StartState\n\ntype tree struct{}\n\nfunc (tree) Branch() {}\n\nfunc f() { tree{}.Branch() }\n", 0},
	} {
		dir := t.TempDir()
		sub := filepath.Join(dir, "cmd", "x")
		if err := os.MkdirAll(sub, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(sub, "p.go"), []byte("package p\n\n"+c.src), 0o644); err != nil {
			t.Fatal(err)
		}
		if n, planted := branchModeUses(t, dir); n != 1 || len(planted) != c.want {
			t.Errorf("%s: the scan found %v in a planted file (files=%d), want %d", c.name, planted, n, c.want)
		}
	}
}
