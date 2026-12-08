// ABOUTME: Holds the .tpm reader apart from perly's grammar: it may build its own tables, never read perly's classes.
// ABOUTME: Every selector the package's non-test files take on chart/grammar must be on the table-building list.

package tpm

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// grammarBuilding is what the tpm reader may take from chart/grammar: the types and the builder of its own tables.
// Anything else there is perly's (its classes, terminals and keyword lists), which are generated from CORE.tpm in
// later issues, so reading them here would make the .tpm reader depend on its own output (decision §5.1).
var grammarBuilding = map[string]bool{
	"Rule": true, "Symbol": true, "Name": true, "Seq": true, "Star": true, "Plus": true,
	"Grammar": true, "Tables": true, "BuildTables": true,
}

// TestTPMReadsNoPerlyClasses: no non-test file of the package takes from chart/grammar anything but its table
// building, so a builtin's shape comes from CORE.tpm's facts as RD's deriveShapes reads them.
func TestTPMReadsNoPerlyClasses(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	checked := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		local := ""
		for _, imp := range f.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); p == "tamarou.com/pvm/internal/chart/grammar" {
				local = "grammar"
				if imp.Name != nil {
					local = imp.Name.Name
				}
			}
		}
		if local == "" {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if s, ok := n.(*ast.SelectorExpr); ok {
				if x, ok := s.X.(*ast.Ident); ok && x.Name == local {
					checked++
					if !grammarBuilding[s.Sel.Name] {
						t.Errorf("%s: grammar.%s is perly's, not the .tpm reader's", fset.Position(s.Pos()), s.Sel.Name)
					}
				}
			}
			return true
		})
	}
	if checked == 0 {
		t.Fatal("no selector on chart/grammar found; the check observes nothing")
	}
}
