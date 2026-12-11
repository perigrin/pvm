// ABOUTME: Holds the two M1a lists left for M6 equal to their sources: the chart's references into internal/parse
// ABOUTME: (found by parsing the Go source) and the loader's unreached facts (rd-differences.txt, skipped-begin.txt).

package chart

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const parseImportPath = "tamarou.com/pvm/internal/parse"

// parseRefs lists each reference to internal/parse's exported API: the file, the top-level declaration holding it and the
// symbol, joined by tabs, once each.
func parseRefs(name string, src any) ([]string, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, src, 0)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", name, err)
	}
	local := ""
	for _, imp := range f.Imports {
		if p, _ := strconv.Unquote(imp.Path.Value); p == parseImportPath {
			local = "parse"
			if imp.Name != nil {
				local = imp.Name.Name
			}
		}
	}
	if local == "." || local == "_" {
		return nil, fmt.Errorf("%s: an import of internal/parse named %q hides its references from the finder; name it", name, local)
	}
	if local == "" {
		return nil, nil
	}
	var refs []string
	for _, d := range f.Decls {
		fn := "(package)"
		switch d := d.(type) {
		case *ast.FuncDecl:
			fn = d.Name.Name
			if d.Recv != nil && len(d.Recv.List) == 1 {
				fn = recvName(d.Recv.List[0].Type) + "." + fn
			}
		case *ast.GenDecl:
			for _, s := range d.Specs {
				switch s := s.(type) {
				case *ast.ValueSpec:
					fn = s.Names[0].Name
				case *ast.TypeSpec:
					fn = s.Name.Name
				}
			}
		}
		ast.Inspect(d, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if id, ok := sel.X.(*ast.Ident); ok && id.Name == local && id.Obj == nil {
					if r := name + "\t" + fn + "\t" + sel.Sel.Name; !slices.Contains(refs, r) {
						refs = append(refs, r)
					}
				}
			}
			return true
		})
	}
	return refs, nil
}

func recvName(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.StarExpr:
		return recvName(e.X)
	case *ast.IndexExpr:
		return recvName(e.X)
	case *ast.Ident:
		return e.Name
	}
	return "?"
}

// listedParseRefs reads parse-calls-m6.txt: file, function, symbol and why, tab-separated; each line's key is its
// first three columns. A line with no reason is an error.
func listedParseRefs(t *testing.T) map[string]bool {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "m1a", "parse-calls-m6.txt"))
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, line := range strings.Split(string(b), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		c := strings.Split(line, "\t")
		if len(c) != 4 || strings.TrimSpace(c[3]) == "" {
			t.Errorf("parse-calls-m6.txt: want file, function, symbol and why, tab-separated: %q", line)
			continue
		}
		key := strings.Join(c[:3], "\t")
		if listed[key] {
			t.Errorf("parse-calls-m6.txt: %q is listed twice", key)
		}
		listed[key] = true
	}
	return listed
}

// chartParseRefs is every reference to internal/parse in the chart's non-test Go files, as parseRefs gives them,
// paths relative to internal/chart.
func chartParseRefs(t *testing.T) []string {
	t.Helper()
	var refs []string
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		r, err := parseRefs(filepath.ToSlash(p), nil)
		if err != nil {
			return err
		}
		refs = append(refs, r...)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return refs
}

// diffParseRefs names every found reference missing from listed and every listed one not found.
func diffParseRefs(found []string, listed map[string]bool) (unlisted, gone []string) {
	seen := map[string]bool{}
	for _, r := range found {
		seen[r] = true
		if !listed[r] {
			unlisted = append(unlisted, r)
		}
	}
	for k := range listed {
		if !seen[k] {
			gone = append(gone, k)
		}
	}
	sort.Strings(gone)
	return
}

// TestParseCallsListedForM6: every reference from the chart's non-test code into internal/parse is on
// testdata/m1a/parse-calls-m6.txt with its reason, and every listed one exists (M1a §5.4, D14).
func TestParseCallsListedForM6(t *testing.T) {
	found := chartParseRefs(t)
	if len(found) == 0 {
		t.Fatal("found no reference into internal/parse: the finder is broken")
	}
	unlisted, gone := diffParseRefs(found, listedParseRefs(t))
	for _, r := range unlisted {
		t.Errorf("not listed for M6: %q", r)
	}
	for _, r := range gone {
		t.Errorf("listed but not in the source: %q", r)
	}
}

// TestParseCallsListedForM6AliasedImport: a call through an aliased import of internal/parse is found, so it must be
// listed; a file that does not import it, with a local called parse, yields nothing.
func TestParseCallsListedForM6AliasedImport(t *testing.T) {
	aliased := "package x\nimport p \"" + parseImportPath + "\"\nfunc f() { p.Imports(nil) }\n"
	got, err := parseRefs("x/x.go", aliased)
	if err != nil {
		t.Fatal(err)
	}
	want := "x/x.go\tf\tImports"
	if len(got) != 1 || got[0] != want {
		t.Fatalf("aliased import: found %q, want [%q]", got, want)
	}
	if unlisted, _ := diffParseRefs(got, map[string]bool{}); len(unlisted) != 1 {
		t.Errorf("an aliased call must be unlisted until listed, got %q", unlisted)
	}
	local := "package x\ntype T struct{}\nfunc (T) Imports() {}\nfunc f() { parse := T{}; parse.Imports() }\n"
	if got, err := parseRefs("x/y.go", local); err != nil || len(got) != 0 {
		t.Errorf("a local named parse is not the package: found %q", got)
	}
}

// dataLines is a file's lines that are neither blank nor comments, split on tabs.
func dataLines(t *testing.T, path string) [][]string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var rows [][]string
	for _, line := range strings.Split(string(b), "\n") {
		if line != "" && !strings.HasPrefix(line, "#") {
			rows = append(rows, strings.Split(line, "\t"))
		}
	}
	return rows
}

// unreachedFacts is every fact the loader does not reach, as a list line (source, subject, detail, reason): each
// block in skipped-begin.txt, and each row of rd-differences.txt where RD holds a fact the chart holds nothing of or
// leaves unread. The reason is the source's own.
func unreachedFacts(t *testing.T) []string {
	t.Helper()
	var want []string
	for _, r := range dataLines(t, filepath.Join("testdata", "m1a", "skipped-begin.txt")) {
		if len(r) != 3 {
			t.Fatalf("skipped-begin.txt: want file, line and reason: %q", r)
		}
		want = append(want, "skipped-begin\t"+strings.Join(r, "\t"))
	}
	for _, r := range dataLines(t, filepath.Join("load", "testdata", "rd-differences.txt")) {
		if len(r) != 5 {
			t.Fatalf("rd-differences.txt: want module, fact, rd, chart and cause: %q", r)
		}
		if rdRowUnreached(r) {
			want = append(want, "rd-differences\t"+r[0]+"\t"+r[1]+"\t"+strings.TrimPrefix(r[4], "cause: "))
		}
	}
	return want
}

// TestLoaderUnreachedListed: every fact the loader does not reach, from its differences from RD and its skipped
// BEGIN blocks, is on testdata/m1a/loader-unreached.txt with its reason, and every listed fact is still one (M1a §5.4).
func TestLoaderUnreachedListed(t *testing.T) {
	want := unreachedFacts(t)
	listed := map[string]bool{}
	for _, r := range dataLines(t, filepath.Join("testdata", "m1a", "loader-unreached.txt")) {
		if len(r) != 4 || strings.TrimSpace(r[3]) == "" {
			t.Errorf("loader-unreached.txt: want source, subject, detail and reason: %q", r)
			continue
		}
		listed[strings.Join(r, "\t")] = true
	}
	seen := map[string]bool{}
	for _, w := range want {
		seen[w] = true
		if !listed[w] {
			t.Errorf("unreached fact not listed with its reason: %q", w)
		}
	}
	for l := range listed {
		if !seen[l] {
			t.Errorf("listed but not an unreached fact in its source: %q", l)
		}
	}
	if len(want) == 0 {
		t.Error("no unreached fact found in skipped-begin.txt: the reader is broken")
	}
}

// rdRowUnreached: an rd-differences.txt row (module, fact, rd, chart, cause) is an unreached fact where the chart holds
// nothing of it, or where the module was not read (the fact column is `unread` and the chart column its reason).
func rdRowUnreached(r []string) bool {
	return r[1] == "unread" || strings.TrimPrefix(r[3], "chart: ") == "(none)"
}

// TestParseCallsDotAndBlankImportFail: an import of internal/parse named . or _ hides its references from the finder,
// so it is an error naming the file.
func TestParseCallsDotAndBlankImportFail(t *testing.T) {
	for _, name := range []string{".", "_"} {
		src := "package x\nimport " + name + " \"" + parseImportPath + "\"\n"
		if _, err := parseRefs("x/dot.go", src); err == nil || !strings.Contains(err.Error(), "x/dot.go") {
			t.Errorf("import %s of internal/parse: want an error naming the file, got %v", name, err)
		}
	}
}

// TestRDRowUnreached: a row where the chart holds nothing, or where the module is unread, is unreached; a row where
// the chart holds a value RD lacks is not.
func TestRDRowUnreached(t *testing.T) {
	for _, c := range []struct {
		row  []string
		want bool
	}{
		{[]string{"./M.pm", "proto f", "rd: ($)", "chart: (none)", "cause: x"}, true},
		{[]string{"./M.pm", "unread", "rd: (none)", "chart: not found", "cause: x"}, true},
		{[]string{"./M.pm", "proto f", "rd: (none)", "chart: ($)", "cause: x"}, false},
		{[]string{"./M.pm", "dynamic", "rd: (none)", "chart: true", "cause: x"}, false},
	} {
		if got := rdRowUnreached(c.row); got != c.want {
			t.Errorf("%q: unreached %v, want %v", c.row, got, c.want)
		}
	}
}
