// ABOUTME: Holds testdata/branching/ to its rules: the construct table's rows and columns, the census recomputed from
// ABOUTME: the corpora against census.txt and points/, and the census inside the stop the spike's range sets.

package chart

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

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
