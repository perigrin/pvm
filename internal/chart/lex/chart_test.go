// ABOUTME: Tests the chart's lattice behind its branching option: off it is Linear's, on it holds perl's segmentation.
// ABOUTME: A file with no branch point lexes in plain mode, and two readings ending a token at two bytes end on two nodes.

package lex_test

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart"
	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/lexer"
)

func embedded(t *testing.T) *grammar.Tables {
	t.Helper()
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	return tab
}

// corpus is every census corpus file's bytes, by corpus and name.
func corpus(t *testing.T) map[string]map[string][]byte {
	t.Helper()
	if os.Getenv("T1_CORPUS") == "" {
		t.Skip("T1_CORPUS is not set; the check reads T1, perl.git t/ and chalk")
	}
	cs, err := chart.BranchCorpora()
	if errors.Is(err, chart.ErrNoCorpus) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]map[string][]byte{}
	for _, c := range cs {
		out[c.Name] = map[string][]byte{}
		for _, f := range c.Files {
			b, err := os.ReadFile(filepath.Join(c.Root, f))
			if err != nil {
				t.Fatal(err)
			}
			out[c.Name][f] = b
		}
	}
	return out
}

// censusPoint is a points/ line: the point's file and byte, and perl 5.42.0's reading's segmentation as the census
// rendered it, "" where perl's reading is unknown.
type censusPoint struct {
	file string
	at   int
	perl string
}

// censusPoints are points/<corpus>.txt's points.
func censusPoints(t *testing.T, corpus string) []censusPoint {
	t.Helper()
	f, err := os.Open(filepath.Join("..", "testdata", "branching", "points", corpus+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []censusPoint
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	col := map[string]int{}
	for sc.Scan() {
		fs := strings.Split(sc.Text(), "\t")
		if strings.HasPrefix(fs[0], "#") {
			fs[0] = strings.TrimPrefix(fs[0], "# "+corpus+": ")
			for i, c := range fs {
				col[c] = i
			}
			continue
		}
		at, err := strconv.Atoi(fs[col["byte"]])
		if err != nil {
			t.Fatal(err)
		}
		p := censusPoint{file: fs[col["file"]], at: at}
		if r := fs[col["perl"]]; r == "operator" || r == "term" || r == "block" {
			p.perl = fs[col[r]]
		}
		out = append(out, p)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// renders are the census's renders of the first n significant tokens after the word, for n from 0 to 5, then the
// five with the census's mark for more: each token's kind and text, + where it opens or closes a block, > where a
// term follows it.
func renders(src []byte, after []lexer.Token) []string {
	var parts []string
	for _, t := range after {
		if len(parts) == 6 {
			break
		}
		tx := string(src[t.Start:t.End])
		if len(tx) > 16 {
			tx = tx[:16] + "..."
		}
		s := fmt.Sprintf("%s%q", t.Kind, tx)
		if t.OpensBlock {
			s += "+"
		}
		if t.TermFollows {
			s += ">"
		}
		parts = append(parts, s)
	}
	out := []string{"(end)"}
	for n := 1; n <= min(5, len(parts)); n++ {
		out = append(out, strings.Join(parts[:n], " "))
	}
	if len(parts) > 5 {
		out = append(out, strings.Join(parts[:5], " ")+" ...")
	}
	return out
}

// TestChartLatticeHoldsPerlSegmentation: with the branching option on, at every census point (points/) whose reading
// perl 5.42.0 reported, some path of the chart's lattice has the word at the point's byte and lexes the tokens after
// it as perl's reading does, the census's render of perl's column: its first five significant tokens, or as many as
// the census took before the latest rejoin.
func TestChartLatticeHoldsPerlSegmentation(t *testing.T) {
	tab := embedded(t)
	files := corpus(t)
	checked := 0
	for _, c := range []string{"t1", "perlgit", "chalk"} {
		byFile := map[string][]censusPoint{}
		for _, p := range censusPoints(t, c) {
			if p.perl != "" {
				byFile[p.file] = append(byFile[p.file], p)
			}
		}
		for name, pts := range byFile {
			src, ok := files[c][name]
			if !ok {
				t.Fatalf("%s %s: a census file the corpus lacks", c, name)
			}
			_, _, paths := lex.Chart(src, false, tab.Tokens, lex.Options{Branching: true})
			for _, p := range pts {
				checked++
				var seen []string
				found := false
				for _, path := range paths {
					s := path.Stream
					k := slices.IndexFunc(s.Tokens, func(tk lex.Token) bool { return s.Raw[tk.Index].Start == p.at })
					if k < 0 {
						continue
					}
					var after []lexer.Token // the census renders raw tokens, heredoc bodies among them
					for _, r := range s.Raw[s.Tokens[k].Index+1:] {
						if !lexer.IsTrivia(r.Kind) {
							after = append(after, r)
						}
					}
					rs := renders(src, after)
					if slices.Contains(rs, p.perl) {
						found = true
						break
					}
					seen = append(seen, rs[len(rs)-1])
				}
				if !found {
					t.Errorf("%s %s byte %d: no path lexes perl's reading %s; the paths give %q", c, name, p.at, p.perl, seen)
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no census point with perl's reading: the check checked nothing")
	}
	t.Logf("%d census points hold perl's segmentation", checked)
}

// TestChartLatticeOptionOffIsLinear: with the option off the chart's lattice is Linear's of Lex's stream, edge for
// edge, its raw tokens that stream's and that stream its one path, over every census corpus file.
func TestChartLatticeOptionOffIsLinear(t *testing.T) {
	tab := embedded(t)
	check := func(name string, src []byte) {
		s, unmapped := lex.Lex(src, tab.Tokens)
		l, raw, paths := lex.Chart(src, false, tab.Tokens, lex.Options{})
		if !reflect.DeepEqual(l, lex.Linear(s)) || !reflect.DeepEqual(raw, s.Raw) || len(paths) != 1 ||
			!reflect.DeepEqual(paths[0].Stream, s) || paths[0].Unmapped != unmapped {
			t.Errorf("%s: with the option off the chart is not Lex's linear lattice", name)
		}
	}
	for _, src := range []string{"$x = Foo::foo / 25 ; # /;\n1;\n", "foo /1/ x x x x x*%y;\n", "\xef\xbb\xbfprint 1;\n"} {
		check(fmt.Sprintf("%q", src), []byte(src)) // branch points, and a byte order mark, all linear with the option off
	}
	n := 0
	for _, files := range corpus(t) {
		for name, src := range files {
			n++
			check(name, src)
		}
	}
	if n == 0 {
		t.Fatal("no corpus file")
	}
}

// TestChartLatticeOptionOnNoPointsIsLinear: with the option on, a file with no census point and no word inside a
// reading that lexes otherwise (lexer.Lattice.InReading) has Linear's lattice of Lex's stream edge for edge and its
// one path that stream, over every census corpus file; and so do small files whose words' readings lex alike, while
// one whose readings differ branches. A file with no point but such a word branches: its reading lexes the plain
// tokens in another state, where a word inside it is read otherwise.
func TestChartLatticeOptionOnNoPointsIsLinear(t *testing.T) {
	tab := embedded(t)
	linear := func(src []byte) bool {
		s, _ := lex.Lex(src, tab.Tokens)
		l, raw, paths := lex.Chart(src, false, tab.Tokens, lex.Options{Branching: true})
		return reflect.DeepEqual(l, lex.Linear(s)) && reflect.DeepEqual(raw, s.Raw) && len(paths) == 1 && reflect.DeepEqual(paths[0].Stream, s)
	}
	for _, c := range []struct {
		src  string
		want bool
	}{
		{"foo;\nbar(1);\n", true},
		{"print foo;\nmy $x = Foo::bar;\n", true},
		{"$x = Foo::foo / 25 ; # /;\n", false},
		{"is *_{ARRAY}, undef;\n", false},
	} {
		if got := linear([]byte(c.src)); got != c.want {
			t.Errorf("%q: linear %v, want %v", c.src, got, c.want)
		}
	}
	files := corpus(t)
	n, inReading := 0, 0
	for _, c := range []string{"t1", "perlgit", "chalk"} {
		pointed := map[string]bool{}
		for _, p := range censusPoints(t, c) {
			pointed[p.file] = true
		}
		for name, src := range files[c] {
			if pointed[name] {
				continue
			}
			if lexer.NewCursor(src, lexer.StartState()).OnDemand().InReading() > 0 {
				inReading++
				if linear(src) {
					t.Errorf("%s %s: a word inside a reading lexes otherwise, but the lattice is linear", c, name)
				}
				continue
			}
			n++
			if !linear(src) {
				t.Errorf("%s %s: no census point, but the lattice branches", c, name)
			}
		}
	}
	if n == 0 {
		t.Fatal("no corpus file without a point: the check checked nothing")
	}
	t.Logf("%d files without a point lex linearly; %d more branch only inside a reading", n, inReading)
}

// TestChartLatticeHoldsNestedReading: perl 5.42.0 reads `foo / bar / 2; #/` as `('foo' / 'bar') / 2`, which reads
// `bar` as an operator's left side on `foo`'s operator reading, off the plain path. The chart's lattice holds a path
// whose significant tokens are that segmentation.
func TestChartLatticeHoldsNestedReading(t *testing.T) {
	tab := embedded(t)
	src := []byte("foo / bar / 2; #/\n")
	_, _, paths := lex.Chart(src, false, tab.Tokens, lex.Options{Branching: true})
	want := []string{"foo", "/", "bar", "/", "2", ";"}
	var seen [][]string
	for _, p := range paths {
		var got []string
		for _, tk := range p.Stream.Tokens {
			r := p.Stream.Raw[tk.Index]
			got = append(got, string(src[r.Start:r.End]))
		}
		if slices.Equal(got, want) {
			return
		}
		seen = append(seen, got)
	}
	t.Errorf("no path lexes %q; the paths give %q", want, seen)
}

// TestChoicesPathByDecisions: LexChoices lexes a file once, and Path takes the path its decisions name. Undecided, it is
// the plain lex, with each point on it; deciding `foo`'s operator reading in `foo / bar / 2; #/` takes that reading's
// edge, and the path then holds `bar`, a point inside the reading, and deciding it too gives perl 5.42.0's `('foo' / 'bar')
// / 2`;
// deciding a reading that lexes as the plain lex does keeps the plain path. A file with no candidate word is Lex's
// stream, with no point.
func TestChoicesPathByDecisions(t *testing.T) {
	tab := embedded(t)
	texts := func(src []byte, p lex.Path) []string {
		var out []string
		for _, tk := range p.Stream.Tokens {
			r := p.Stream.Raw[tk.Index]
			out = append(out, string(src[r.Start:r.End]))
		}
		return out
	}
	bytes := func(pts []lex.Point) []int {
		var out []int
		for _, p := range pts {
			out = append(out, p.Byte)
		}
		return out
	}
	src := []byte("foo / bar / 2; #/\n")
	c := lex.LexChoices(src, false, tab.Tokens)
	plain, pts := c.Path(nil)
	if got, want := texts(src, plain), []string{"foo", "/ bar /", "2", ";"}; !slices.Equal(got, want) {
		t.Errorf("undecided: %q, want the plain lex %q", got, want)
	}
	if len(pts) != 1 || pts[0].Byte != 0 || !slices.Equal(pts[0].Readings, []lexer.Reading{lexer.ReadOperator}) {
		t.Fatalf("undecided points %+v, want foo's at byte 0, its operator reading lexing otherwise", pts)
	}
	if !c.Changes(pts[0].Node, lexer.ReadOperator) || c.Changes(pts[0].Node, lexer.ReadList) {
		t.Errorf("the operator reading should change the path at foo, and the term reading not")
	}
	dec := map[int]lexer.Reading{pts[0].Byte: lexer.ReadOperator}
	op, pts := c.Path(dec)
	if got, want := texts(src, op), []string{"foo", "/", "bar", "/ 2; #/"}; !slices.Equal(got, want) {
		t.Errorf("foo an operator's: %q, want %q", got, want)
	}
	if got := bytes(pts); !slices.Equal(got, []int{0, 6}) {
		t.Fatalf("foo an operator's: points at %v, want foo's and bar's, [0 6]", got)
	}
	dec[pts[1].Byte] = lexer.ReadOperator
	if both, _ := c.Path(dec); !slices.Equal(texts(src, both), []string{"foo", "/", "bar", "/", "2", ";"}) {
		t.Errorf("foo and bar operators': %q, want perl's segmentation", texts(src, both))
	}
	if same, _ := c.Path(map[int]lexer.Reading{0: lexer.ReadList}); !reflect.DeepEqual(same, plain) {
		t.Errorf("deciding the reading the plain lex gives leaves the plain path")
	}
	src = []byte("foo;\nbar(1);\n")
	s, unmapped := lex.Lex(src, tab.Tokens)
	p, pts := lex.LexChoices(src, false, tab.Tokens).Path(nil)
	if !reflect.DeepEqual(p.Stream, s) || p.Unmapped != unmapped || pts != nil {
		t.Errorf("a file with no candidate word: not Lex's stream with no point")
	}
}
