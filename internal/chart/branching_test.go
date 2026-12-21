// ABOUTME: Holds testdata/branching/ to its rules: the construct table, the census against census.txt and points/ and
// ABOUTME: inside the spike's stop, the branched lattice's readings, and every linear-only reader pinned or reasoned.

package chart

import (
	"bufio"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/forest"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/load"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/lexer"
)

// branchConstructs are the constructs constructs.txt has a row for, each named by what follows the word.
var branchConstructs = []string{"&", "/", "<", "%", "<<", "{", "*", ".5", "x", "//", "-e", "-bar", "[", "<$fh>",
	"handle slot", "foo (", "foo ?", "foo $x", "foo Bar", ":infix"}

// constructRow is one record of constructs.txt.
type constructRow struct {
	disposition string
	cols        map[string]string // column -> reading
	cells       map[string]string // column -> the whole cell
}

func readConstructs(t *testing.T) (map[string]*constructRow, []string) {
	t.Helper()
	f, err := os.Open("testdata/branching/constructs.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := map[string]*constructRow{}
	var order []string
	var cur *constructRow
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		l := sc.Text()
		switch {
		case l == "" || strings.HasPrefix(l, "#"):
		case strings.HasPrefix(l, "row "):
			name := strings.TrimPrefix(l, "row ")
			cur = &constructRow{cols: map[string]string{}, cells: map[string]string{}}
			rows[name] = cur
			order = append(order, name)
		case cur == nil:
			t.Fatalf("constructs.txt: %q before any row", l)
		case strings.HasPrefix(l, "disposition: "):
			cur.disposition = strings.TrimPrefix(l, "disposition: ")
		case strings.HasPrefix(l, "note: "):
		default:
			col, cell, ok := strings.Cut(l, ": ")
			parts := strings.Split(cell, " | ")
			if !ok || len(parts) < 3 || !strings.HasPrefix(parts[len(parts)-1], "perl -MO=") {
				t.Errorf("constructs.txt: %q is not \"<column>: <reading> | <perl's output> | <one-liner>\"", l)
				continue
			}
			cur.cols[col], cur.cells[col] = parts[0], cell
		}
	}
	return rows, order
}

// TestBranchConstructTable: every construct has a row with a disposition, and a branched row carries perl
// 5.42.0's reading in every declaration column.
func TestBranchConstructTable(t *testing.T) {
	rows, _ := readConstructs(t)
	readings := map[string]bool{"operator": true, "term": true, "block": true, "call": true, "syntax-error": true}
	for _, name := range branchConstructs {
		r := rows[name]
		if r == nil {
			t.Errorf("constructs.txt has no row for %q", name)
			continue
		}
		switch d := r.disposition; {
		case d == "branched":
			for _, col := range []string{"undeclared", "sub foo();", "sub foo;", "($)", "(&…)"} {
				if !readings[r.cols[col]] {
					t.Errorf("row %q, branched, has no reading in column %q (got %q)", name, col, r.cols[col])
				}
			}
		case strings.HasPrefix(d, "same segmentation: "), strings.HasPrefix(d, "excluded: "):
			if len(r.cols) == 0 {
				t.Errorf("row %q gives no perl reading for its disposition", name)
			}
		default:
			t.Errorf("row %q: disposition %q is not branched, same segmentation: <why> or excluded: <why>", name, d)
		}
		for col, rd := range r.cols {
			if !readings[rd] {
				t.Errorf("row %q, column %q: reading %q is none of operator, term, block, call, syntax-error", name, col, rd)
			}
		}
	}
}

// rowStreams lexes row r's minimal case, its undeclared column's one-liner
// and four filler statements, once under each reading its declaration
// columns give the first `foo`, and returns the token streams.
func rowStreams(t *testing.T, name string, r *constructRow) [][]lexer.Token {
	t.Helper()
	var lines []string
	for _, m := range regexp.MustCompile(`-e '([^']*)'`).FindAllStringSubmatch(r.cells["undeclared"][strings.LastIndex(r.cells["undeclared"], "| perl "):], -1) {
		lines = append(lines, m[1])
	}
	src := []byte(strings.Join(lines, "\n") + "\n1;\n2;\n3;\n4;\n")
	readings := map[string]lexer.Reading{"operator": lexer.ReadOperator, "term": lexer.ReadList, "block": lexer.ReadBlock}
	c := lexer.NewCursor(src, lexer.StartState())
	plain := lexer.Tokenize(src)
	for len(c.Tokens()) < len(plain) && string(src[plain[len(c.Tokens())].Start:plain[len(c.Tokens())].End]) != "foo" {
		c.Step()
	}
	var out [][]lexer.Token
	var seen []lexer.Reading
	for _, rd := range r.cols {
		lr, ok := readings[rd]
		if !ok || slices.Contains(seen, lr) {
			continue
		}
		if len(c.Tokens()) == len(plain) {
			t.Fatalf("row %q: %q has no word foo to read", name, src)
		}
		seen = append(seen, lr)
		f := c.Fork(c.Pos(), lr)
		for f.Step() {
		}
		out = append(out, f.Tokens())
	}
	return out
}

// TestBranchConstructDispositionsLex: a branched row's readings lex its
// minimal case to different token streams, and a same-segmentation row's to
// one, so a row labelled for the grammar's difference rather than the
// tokens' fails here.
func TestBranchConstructDispositionsLex(t *testing.T) {
	rows, _ := readConstructs(t)
	n := 0
	for _, name := range branchConstructs {
		r := rows[name]
		if r == nil {
			continue
		}
		branched := r.disposition == "branched"
		if !branched && !strings.HasPrefix(r.disposition, "same segmentation: ") {
			continue
		}
		ss := rowStreams(t, name, r)
		alike := !slices.ContainsFunc(ss, func(s []lexer.Token) bool { return !slices.Equal(s, ss[0]) })
		if branched && alike {
			t.Errorf("row %q is branched, but every reading lexes its minimal case to the same tokens", name)
		}
		if !branched && !alike {
			t.Errorf("row %q is same segmentation, but its readings lex its minimal case to different tokens", name)
		}
		n++
	}
	if n == 0 {
		t.Fatal("checked no rows")
	}
}

// TestBranchConstructTableBraceUsesIndirect: the `{` row is decided by the indirect feature and the `(&…)`
// prototype, not by the empty prototype alone.
func TestBranchConstructTableBraceUsesIndirect(t *testing.T) {
	rows, _ := readConstructs(t)
	r := rows["{"]
	if r == nil {
		t.Fatal("constructs.txt has no `{` row")
	}
	for _, col := range []string{"indirect on", "indirect off", "(&…)"} {
		if r.cols[col] == "" {
			t.Errorf("the `{` row has no %q column", col)
		}
	}
	if r.cols["indirect on"] == r.cols["indirect off"] {
		t.Errorf("the `{` row reads %q with indirect on and off alike", r.cols["indirect on"])
	}
	if r.cols["(&…)"] != "block" {
		t.Errorf("the `{` row's (&…) column reads %q, want block", r.cols["(&…)"])
	}
}

func censusLines(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile("testdata/branching/census.txt")
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}

// TestBranchCensusRecord: census.txt's lexer lines and each points file's lexer columns are what the census
// gives over the corpora today, and the tool's perl and cost lines are there for each corpus.
func TestBranchCensusRecord(t *testing.T) {
	if os.Getenv("T1_CORPUS") == "" {
		t.Skip("T1_CORPUS is not set; the census reads T1, perl.git t/ and chalk")
	}
	corpora, err := BranchCorpora()
	if errors.Is(err, ErrNoCorpus) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, l := range censusLines(t) {
		have[l] = true
	}
	var all []BranchFile
	for _, c := range corpora {
		var files []BranchFile
		for _, name := range c.Files {
			src, err := os.ReadFile(filepath.Join(c.Root, name))
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, CensusFile(name, src))
		}
		all = append(all, files...)
		for _, l := range CensusLines(c.Name, files) {
			if !have[l] {
				t.Errorf("census.txt lacks %q; re-run go run ./internal/chart/offline/census", l)
			}
		}
		pts, err := os.ReadFile(filepath.Join("testdata/branching/points", c.Name+".txt"))
		if err != nil {
			t.Fatal(err)
		}
		var lines []string
		for _, l := range strings.Split(strings.TrimSuffix(string(pts), "\n"), "\n") {
			if !strings.HasPrefix(l, "#") {
				lines = append(lines, l)
			}
		}
		n := 0
		for _, f := range files {
			for _, p := range f.Points {
				if !slices.Contains(branchConstructs, p.Construct) && !strings.HasPrefix(p.Construct, "other ") {
					t.Errorf("%s byte %d: construct %q is neither a constructs.txt row nor other", f.Name, p.Byte, p.Construct)
				}
				want := strings.Join(PointColumns(f, p), "\t") + "\t"
				if n >= len(lines) || !strings.HasPrefix(lines[n], want) {
					t.Errorf("points/%s.txt line %d is not %q...", c.Name, n+1, want)
				} else if cols := strings.Split(lines[n], "\t"); len(cols) != len(PointHeader)+3 || cols[len(cols)-2] == "" {
					t.Errorf("points/%s.txt line %d lacks perl's reading: %q", c.Name, n+1, lines[n])
				}
				n++
			}
		}
		if n != len(lines) {
			t.Errorf("points/%s.txt has %d points, the census %d", c.Name, len(lines), n)
		}
		for _, pre := range []string{"perl " + c.Name + " ", "linear " + c.Name + " ", "cost " + c.Name + " aggregate "} {
			if !hasPrefixLine(have, pre) {
				t.Errorf("census.txt has no %q line", pre)
			}
		}
	}
	if l := AggregateRate(all); !have[l] {
		t.Errorf("census.txt lacks %q", l)
	}
}

func hasPrefixLine(have map[string]bool, pre string) bool {
	for l := range have {
		if strings.HasPrefix(l, pre) {
			return true
		}
	}
	return false
}

// TestBranchCensusWithinStop: the census is inside the range the spike set (D21): at most 0.42 points per
// thousand tokens over the three corpora, and no corpus aggregate's recognition cost above 1.25.
func TestBranchCensusWithinStop(t *testing.T) {
	rates, costs := 0, map[string]float64{}
	for _, l := range censusLines(t) {
		fs := strings.Fields(l)
		switch {
		case len(fs) == 2 && fs[0] == "aggregate-rate":
			rates++
			if v, err := strconv.ParseFloat(fs[1], 64); err != nil || v > 0.42 {
				t.Errorf("%q: above 0.42 points per thousand tokens, the stop (%v)", l, err)
			}
		case len(fs) > 3 && fs[0] == "cost" && fs[2] == "aggregate":
			v, err := strconv.ParseFloat(fs[len(fs)-1], 64)
			if err != nil || fs[len(fs)-2] != "ratio" || v <= 0 {
				t.Errorf("%q does not end in a positive ratio", l)
			}
			costs[fs[1]] = v
		}
	}
	if rates != 1 {
		t.Errorf("census.txt has %d aggregate-rate lines, want 1", rates)
	}
	for _, c := range []string{"t1", "perlgit", "chalk"} {
		v, ok := costs[c]
		switch {
		case !ok:
			t.Errorf("census.txt has no cost %s aggregate line", c)
		case v > 1.25:
			t.Errorf("cost %s aggregate ratio %.3f is above 1.25, the stop", c, v)
		}
	}
}

// TestCensusFileBOM: a leading UTF-8 byte order mark, which perl 5.42.0 drops, is dropped before the census, so a
// file with it has the census it has without it, every offset three bytes on and the source its own.
func TestCensusFileBOM(t *testing.T) {
	src := "BEGIN { *foo = sub {} }\npackage X { 1 }\nfoo <<'end', 1;\nx\nend\n"
	plain, marked := CensusFile("t.pl", []byte(src)), CensusFile("t.pl", []byte("\xef\xbb\xbf"+src))
	if len(plain.Points) == 0 {
		t.Fatal("no branch point without the mark, so nothing is compared")
	}
	if string(marked.Source) != "\xef\xbb\xbf"+src {
		t.Errorf("the census's source is %q, not the file", marked.Source)
	}
	shift := func(ts []lexer.Token) []lexer.Token {
		out := slices.Clone(ts)
		for i := range out {
			out[i].Start, out[i].End = out[i].Start+3, out[i].End+3
		}
		return out
	}
	want := plain
	want.Source, want.Plain, want.Points = marked.Source, shift(plain.Plain), slices.Clone(plain.Points)
	for i := range want.Points {
		p := &want.Points[i]
		p.Byte, p.Stmt, p.End = p.Byte+3, p.Stmt+3, p.End+3
		p.Paths = slices.Clone(p.Paths)
		for j := range p.Paths {
			p.Paths[j].Toks = shift(p.Paths[j].Toks)
		}
	}
	if !reflect.DeepEqual(marked, want) {
		t.Errorf("the census with the mark\n%+v\nis not the census without it, three bytes on\n%+v", marked, want)
	}
}

// TestBranchLatticeHoldsEachReading: BranchLattice maps each reading's whole token sequence as a stream of its own
// and narrows it (the census's narrow, forest.Narrow), so every reading of every point is a path through the
// branched lattice, edge for edge by set and bytes, as is the plain lex: a token two readings share keeps each
// reading's own set where its neighbours differ (`foo $x -1;`, whose word maps by the token after it).
func TestBranchLatticeHoldsEachReading(t *testing.T) {
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{"$x = foo / 25 ; # /;\n", "foo {a => 1};\n", "foo $x -1;\n", "foo <<EOT;\nx\nEOT\n",
		"foo / 1; #/\nbar {a => 1};\n"} {
		b := []byte(src)
		narrow := func(s *lex.Stream) *lex.Lattice[lex.None] { return forest.Narrow(tab, s, b, forest.Scope{}) }
		f := CensusFile("src", b)
		if len(f.Points) == 0 {
			t.Errorf("%q: no branch point", src)
			continue
		}
		lin, br := BranchLattice(tab, narrow, b, f)
		if !latticeHolds(br, lin) {
			t.Errorf("%q: the plain lex is no path through the branched lattice", src)
		}
		for _, p := range f.Points {
			for _, bp := range p.Paths {
				alt := append(append(slices.Clone(f.Plain[:p.Index]), bp.Toks...), f.Plain[bp.Plain:]...)
				as, _ := lex.Map(b, alt, tab.Tokens)
				if !latticeHolds(br, narrow(as)) {
					t.Errorf("%q: the %s reading of %s at byte %d is no path through the branched lattice", src, ReadingName(bp.Reading), p.Word, p.Byte)
				}
			}
		}
	}
}

// latticeHolds is whether path, a linear lattice, is a path through l from its first node to its last, edge for
// edge by terminal set and the offsets of the nodes each joins. The last node is every branch's, at the end of the
// plain lex's last token, so a reading that never rejoins ends there whatever its own last token's end.
func latticeHolds(l, path *lex.Lattice[lex.None]) bool {
	last := len(l.Nodes) - 1
	var walk func(node, k int) bool
	walk = func(node, k int) bool {
		if k == len(path.Edges) {
			return node == last
		}
		pe := path.Edges[k]
		for _, e := range l.Edges {
			at := l.Nodes[e.To].Offset == path.Nodes[pe.To].Offset || e.To == last && k == len(path.Edges)-1
			if e.From == node && e.Token.TerminalSet == pe.Token.TerminalSet && at && walk(e.To, k+1) {
				return true
			}
		}
		return false
	}
	return walk(0, 0)
}

// linearReadersFile lists every linear-only reader and its pin (TestLinearReadersListed).
const linearReadersFile = "testdata/branching/linear-readers.txt"

// linearUses is every reader under root, the internal/chart tree: "<path>:<declaration>" for each non-test
// declaration that names *lex.Stream (*Stream in package lex), calls lex.Linear, indexes or ranges over a .Tokens
// field, or reads a .Spans field.
func linearUses(root string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		for _, u := range fileLinearUses(f) {
			out = append(out, filepath.ToSlash(rel)+":"+u)
		}
		return nil
	})
	slices.Sort(out)
	return slices.Compact(out), err
}

// fileLinearUses is the declarations of f that read linearly, as linearUses names them after the path.
func fileLinearUses(f *ast.File) []string {
	inLex := f.Name.Name == "lex"
	is := func(e ast.Expr, name string) bool { // lex.<name>, or <name> inside package lex
		switch x := e.(type) {
		case *ast.SelectorExpr:
			id, ok := x.X.(*ast.Ident)
			return ok && id.Name == "lex" && x.Sel.Name == name
		case *ast.Ident:
			return inLex && x.Name == name
		}
		return false
	}
	tokens := func(e ast.Expr) bool {
		s, ok := e.(*ast.SelectorExpr)
		return ok && s.Sel.Name == "Tokens"
	}
	field := func(e ast.Expr, names ...string) bool {
		s, ok := e.(*ast.SelectorExpr)
		return ok && slices.Contains(names, s.Sel.Name)
	}
	// position is whether e reads a node's From or To, a forest's or lattice's, which a linear reader takes for a
	// token's index.
	position := func(e ast.Expr) bool {
		found := false
		ast.Inspect(e, func(n ast.Node) bool {
			if x, ok := n.(ast.Expr); ok && field(x, "From", "To") {
				found = true
			}
			return !found
		})
		return found
	}
	makes := func(e ast.Expr) bool { // a lex function that makes a *Stream, called or held
		return slices.ContainsFunc([]string{"Lex", "LexDecoded", "Map", "MapTyped", "NewTrace"}, func(s string) bool { return is(e, s) })
	}
	reads := func(n ast.Node, self *ast.Ident) bool {
		found := false
		ast.Inspect(n, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.StarExpr:
				found = found || is(n.X, "Stream")
			case *ast.SelectorExpr:
				found = found || is(n, "Linear") || n.Sel.Name == "Spans" || makes(n)
			case *ast.Ident:
				found = found || n != self && (is(n, "Linear") || makes(n))
			case *ast.CallExpr:
				id, ok := n.Fun.(*ast.Ident)
				found = found || ok && id.Name == "len" && len(n.Args) == 1 && tokens(n.Args[0])
			case *ast.IndexExpr:
				found = found || tokens(n.X) || field(n.X, "Raw") || position(n.Index)
			case *ast.SliceExpr:
				found = found || tokens(n.X) || field(n.X, "Raw") || n.Low != nil && position(n.Low) || n.High != nil && position(n.High)
			case *ast.RangeStmt:
				found = found || tokens(n.X)
			}
			return true
		})
		return found
	}
	var out []string
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			name := d.Name.Name
			if d.Recv != nil && len(d.Recv.List) > 0 {
				r := d.Recv.List[0].Type
				if s, ok := r.(*ast.StarExpr); ok {
					r = s.X
				}
				if ix, ok := r.(*ast.IndexExpr); ok {
					r = ix.X
				}
				if id, ok := r.(*ast.Ident); ok {
					name = id.Name + "." + name
				}
			}
			if reads(d, d.Name) {
				out = append(out, name)
			}
		case *ast.GenDecl:
			for _, sp := range d.Specs {
				var name string
				switch sp := sp.(type) {
				case *ast.TypeSpec:
					name = sp.Name.Name
				case *ast.ValueSpec:
					name = sp.Names[0].Name
				default:
					continue
				}
				if reads(sp, nil) {
					out = append(out, name)
				}
			}
		}
	}
	return out
}

// linearReader is a line of linear-readers.txt: a reader and its pin, a test as "<dir>:<Test>" or "unreachable: ...",
// "unreachable(linear-parse): ..." where only forest.Parse's linear lex keeps a branching lattice from it.
type linearReader struct{ reader, pin string }

// linearParse is the tag of a reason that holds only while forest.Parse lexes linearly.
const linearParse = "unreachable(linear-parse): "

// unreachable is pin's reason, and whether pin is one.
func unreachable(pin string) (string, bool) {
	if why, ok := strings.CutPrefix(pin, "unreachable: "); ok {
		return why, true
	}
	return strings.CutPrefix(pin, linearParse)
}

func readLinearReaders(t *testing.T) []linearReader {
	t.Helper()
	b, err := os.ReadFile(linearReadersFile)
	if err != nil {
		t.Fatal(err)
	}
	var out []linearReader
	for i, l := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
		if strings.HasPrefix(l, "#") {
			continue
		}
		r, pin, ok := strings.Cut(l, "\t")
		if !ok || r == "" || pin == "" {
			t.Fatalf("%s:%d: %q is no <reader> TAB <pin> line", linearReadersFile, i+1, l)
		}
		out = append(out, linearReader{r, pin})
	}
	return out
}

// testExists is whether a _test.go file in dir, under internal/chart, declares func name(.
func testExists(dir, name string) bool {
	paths, _ := filepath.Glob(filepath.Join(dir, "*_test.go"))
	for _, p := range paths {
		if b, err := os.ReadFile(p); err == nil && strings.Contains(string(b), "\nfunc "+name+"(") {
			return true
		}
	}
	return false
}

// checkLinearReaders is every way list fails uses, the readers in the code: a use no line lists, a line whose reader
// is no use, a line listed twice, a pin that is neither a test nor "unreachable: " with a reason, and a pinned test
// that exists reports missing.
func checkLinearReaders(uses []string, list []linearReader, exists func(dir, name string) bool) []error {
	var errs []error
	listed := map[string]bool{}
	for _, l := range list {
		switch {
		case listed[l.reader]:
			errs = append(errs, fmt.Errorf("%s is listed twice", l.reader))
		case !slices.Contains(uses, l.reader):
			errs = append(errs, fmt.Errorf("%s is listed but reads nothing linearly, or no longer exists", l.reader))
		}
		listed[l.reader] = true
		if why, ok := unreachable(l.pin); ok {
			if strings.TrimSpace(why) == "" {
				errs = append(errs, fmt.Errorf("%s is unreachable for no reason", l.reader))
			}
			continue
		}
		dir, name, ok := strings.Cut(l.pin, ":")
		if !ok || !strings.HasPrefix(name, "Test") || strings.ContainsAny(name, " \t") {
			errs = append(errs, fmt.Errorf("%s: pin %q is neither <dir>:<Test> nor \"unreachable: <reason>\"", l.reader, l.pin))
			continue
		}
		if !exists(dir, name) {
			errs = append(errs, fmt.Errorf("%s: pinned by %s in %s, which does not exist", l.reader, name, dir))
		}
	}
	for _, u := range uses {
		if !listed[u] {
			errs = append(errs, fmt.Errorf("%s reads linearly and is not listed in %s", u, linearReadersFile))
		}
	}
	return errs
}

// TestLinearReadersListed: every linear-only reader in internal/chart is listed in linear-readers.txt with the test
// that pins it on a branching lattice or the reason none reaches it, every listed reader is still one, and every
// test the list names exists (A13, F12, H4, K15).
func TestLinearReadersListed(t *testing.T) {
	uses, err := linearUses(".")
	if err != nil {
		t.Fatal(err)
	}
	list := readLinearReaders(t)
	pinned := 0
	for _, l := range list {
		if _, ok := unreachable(l.pin); !ok {
			pinned++
		}
	}
	t.Logf("readers: %d listed: %d pinned by a test: %d unreachable: %d", len(uses), len(list), pinned, len(list)-pinned)
	if len(uses) < 50 {
		t.Errorf("%d readers found under internal/chart; the scan found too few to be reading the tree", len(uses))
	}
	for _, e := range checkLinearReaders(uses, list, testExists) {
		t.Error(e)
	}
}

// TestLinearReadersListedRangeForm: a range over .Tokens is a linear read as an index into it is, so the loop form
// cannot dodge the listing; a declaration that reads neither is no reader.
func TestLinearReadersListedRangeForm(t *testing.T) {
	for _, c := range []struct {
		src  string
		want []string
	}{
		{"package p\nfunc f(s *S) { for _, t := range s.Tokens { _ = t } }\n", []string{"f"}},
		{"package p\nfunc f(s *S) { for range s.Tokens {} }\n", []string{"f"}},
		{"package p\nfunc f(s *S) { _ = s.Tokens[0] }\n", []string{"f"}},
		{"package p\nfunc f(s *S) int { return len(s.Raw) }\n", nil},
		{"package p\nfunc f(s *S) int { return len(s.Tokens) }\n", []string{"f"}},
		{"package p\nfunc f(s *S) int { return s.Raw[0].Start }\n", []string{"f"}},
		{"package p\nfunc f(s *S, n N) int { return s.Raw[n.From : n.To][0].Start }\n", []string{"f"}},
		{"package p\nfunc f(sp []int, nd N) int { return sp[nd.To-1] }\n", []string{"f"}},
		{"package p\nfunc f(nd N) bool { return nd.From == nd.To }\n", nil},
		{"package p\nimport \"x/lex\"\nfunc f(b []byte) { s, _ := lex.Map(b, nil, nil); g(s) }\n", []string{"f"}},
		{"package p\nimport \"x/lex\"\nfunc f(b []byte) { g(lex.Lex(b, nil)) }\n", []string{"f"}},
		{"package p\nimport \"x/lex\"\nvar m = lex.MapTyped\n", []string{"m"}},
		{"package lex\nfunc f(b []byte) { g(LexDecoded(b, nil)) }\n", []string{"f"}},
		{"package lex\nfunc f(b []byte) { g(NewTrace(b, nil, nil)) }\n", []string{"f"}},
	} {
		f, err := parser.ParseFile(token.NewFileSet(), "p.go", c.src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		if got := fileLinearUses(f); !slices.Equal(got, c.want) {
			t.Errorf("%q reads %v linearly, want %v", c.src, got, c.want)
		}
	}
	if errs := checkLinearReaders([]string{"x.go:f"}, nil, testExists); len(errs) != 1 {
		t.Errorf("an unlisted range reader: %v, want one error", errs)
	}
}

// TestLinearReadersListedMissingTestFails: a listed test that does not exist fails the listing, and one that does
// passes it.
func TestLinearReadersListedMissingTestFails(t *testing.T) {
	uses := []string{"x.go:f"}
	if errs := checkLinearReaders(uses, []linearReader{{"x.go:f", ".:TestNoSuchTestAnywhere"}}, testExists); len(errs) != 1 ||
		!strings.Contains(errs[0].Error(), "does not exist") {
		t.Errorf("a missing test: %v, want it named", errs)
	}
	if errs := checkLinearReaders(uses, []linearReader{{"x.go:f", ".:TestLinearReadersListed"}}, testExists); len(errs) != 0 {
		t.Errorf("an existing test: %v, want none", errs)
	}
	if errs := checkLinearReaders(uses, []linearReader{{"x.go:f", "unreachable: "}}, testExists); len(errs) != 1 {
		t.Errorf("an unreachable reader with no reason: %v, want one error", errs)
	}
}

// TestLinearReadersListedStaleEntryFails: a listed reader that no longer reads linearly, or no longer exists, fails
// the listing, so the list cannot go stale in the other direction.
func TestLinearReadersListedStaleEntryFails(t *testing.T) {
	list := []linearReader{{"x.go:f", "unreachable: a reason"}, {"x.go:gone", "unreachable: a reason"}}
	errs := checkLinearReaders([]string{"x.go:f"}, list, testExists)
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "x.go:gone") {
		t.Errorf("a stale entry: %v, want x.go:gone named", errs)
	}
}

// branchFixture is a file with a branch point: `/` after `Foo::foo` reads as a division or opens a match, which lex
// the rest of the line differently (forest's TestBranchNodesOwnTheirEndByte).
const branchFixture = "$x = Foo::foo / 25 ; # /;\n1;\n"

// parsesBranching is whether parse, given branchFixture, gives a forest over a branching lattice (Forest.Joins set).
func parsesBranching(t *testing.T, parse func(tab *grammar.Tables, src []byte) *forest.Forest) bool {
	t.Helper()
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	f := parse(tab, []byte(branchFixture))
	return f != nil && f.Joins != nil
}

// decideFixture is a file whose one branch point the plain lex and a decision read differently: the plain lex reads
// an undeclared foo's / as opening a pattern, and perl 5.42.0, deciding, as a division (`'foo' / 25`).
const decideFixture = "$x = foo / 25 ; # /;\n1;\n"

// decidedSpans is the number of tokens parse gives decideFixture a forest over, 0 for none.
func decidedSpans(t *testing.T, parse func(tab *grammar.Tables, src []byte) *forest.Forest) int {
	t.Helper()
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	if f := parse(tab, []byte(decideFixture)); f != nil {
		return len(f.Spans)
	}
	return 0
}

// linearParseStale is every line of list whose reason holds only while neither forest.Parse nor the loader decides a
// branch point, where one of them does (why says which).
func linearParseStale(list []linearReader, why string) []error {
	var errs []error
	for _, l := range list {
		if why != "" && strings.HasPrefix(l.pin, linearParse) {
			errs = append(errs, fmt.Errorf("%s: %q, but %s: pin it or give another reason", l.reader, l.pin, why))
		}
	}
	return errs
}

// TestLinearParseReasonsWhileParseLinear: a reader linear-readers.txt calls unreachable only because the file it reads
// is lexed on one linear path fails the list once forest.Parse, with its default options, parses a file with a branch
// point branching, or forest.Parse or the loader decides a branch point, reading the decided path rather than the plain
// lex's. The probes are held to tell: ParseWithOptions with the branching option on parses the same file branching,
// and with Decide on gives a path the plain lex does not.
func TestLinearParseReasonsWhileParseLinear(t *testing.T) {
	list := readLinearReaders(t)
	if !parsesBranching(t, func(tab *grammar.Tables, src []byte) *forest.Forest {
		f, _ := forest.ParseWithOptions(tab, recognize.New(tab, recognize.Options{}), src, forest.Scope{}, forest.Options{Branching: true})
		return f
	}) {
		t.Fatalf("%q does not parse branching with the branching option on: the probe cannot tell Parse branching", branchFixture)
	}
	plain := len(load.Build([]byte(decideFixture)).Stream.Tokens)
	if d := decidedSpans(t, func(tab *grammar.Tables, src []byte) *forest.Forest {
		f, _ := forest.ParseWithOptions(tab, recognize.New(tab, recognize.Options{}), src, forest.Scope{}, forest.Options{Decide: true})
		return f
	}); d == 0 || d == plain {
		t.Fatalf("%q decides over %d tokens with Decide on, the plain lex %d: the probe cannot tell a decided path", decideFixture, d, plain)
	}
	tagged := len(linearParseStale(list, "probe"))
	var why []string
	if parsesBranching(t, func(tab *grammar.Tables, src []byte) *forest.Forest {
		f, _ := forest.Parse(tab, src, forest.Scope{})
		return f
	}) {
		why = append(why, "forest.Parse parses a branch point branching")
	}
	if d := decidedSpans(t, func(tab *grammar.Tables, src []byte) *forest.Forest {
		f, _ := forest.Parse(tab, src, forest.Scope{})
		return f
	}); d != 0 && d != plain {
		why = append(why, "forest.Parse decides a branch point")
	}
	if s := load.Load([]byte(decideFixture)).File.Stream; s != nil && len(s.Tokens) != plain {
		why = append(why, "the loader decides a branch point")
	}
	if tagged == 0 && len(why) == 0 {
		t.Fatalf("no %q line in %s while neither Parse nor the loader decides: the guard guards nothing", linearParse, linearReadersFile)
	}
	t.Logf("%d linear-parse reasons; deciding or branching: %q", tagged, why)
	for _, e := range linearParseStale(list, strings.Join(why, ", and ")) {
		t.Error(e)
	}
}
