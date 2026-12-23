// ABOUTME: The lattice of words forest.Parse reads loses no reading: random decisions give what lexing afresh gives.
// ABOUTME: Paths and points are held to a cursor forked at each decided word, which merges nothing, and to OnDemand's lattice.

package chart

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/lexer"
)

// lexOn is c lexed on to the end of input, each word dec names read as it says.
func lexOn(c *lexer.Cursor, dec map[int]lexer.Reading) []lexer.Token {
	c = c.Fork(0, lexer.ReadDefault)
	for ok := true; ok; ok = c.Step() {
		if r := dec[c.Pos()]; r != lexer.ReadDefault {
			c = c.Fork(c.Pos(), r)
		}
	}
	return c.Tokens()
}

// forkedPoints are the words of the path dec decides that some reading lexes otherwise, by byte, each reading lexed on
// to the end of input.
func forkedPoints(src []byte, dec map[int]lexer.Reading) map[int][]lexer.Reading {
	pts := map[int][]lexer.Reading{}
	own := lexOn(lexer.NewCursor(src, lexer.StartState()), dec)
	c := lexer.NewCursor(src, lexer.StartState())
	for n := 0; n < len(own); n = len(c.Tokens()) {
		at := c.Pos()
		if w := own[n]; w.Kind == lexer.Word && c.Candidate(w) {
			plain := lexOn(c, nil)
			for _, r := range BranchReadings {
				if r == lexer.ReadBlock && nextByte(src, w.End) != '{' {
					continue
				}
				if !slices.Equal(lexOn(c.Fork(at, r), nil), plain) {
					pts[at] = append(pts[at], r)
				}
			}
		}
		if r := dec[at]; r != lexer.ReadDefault {
			c = c.Fork(at, r)
		}
		c.Step()
	}
	return pts
}

// nestedSource is a random nest of words' blocks, depth levels at most, over words nothing declares, words that take
// blocks, and code that lexes otherwise after a value than before a term.
func nestedSource(r *rand.Rand, depth int) string {
	heads := []string{"foo", "bar", "it", "Foo::Bar", "new Foo", "foo $x,", "bar $y", "foo bar", "has x =>", "if ($x)", "my $s = sub", "map", "do", "try", "foo -", "$h->", "sub"}
	leaves := []string{"1", "foo", "bar baz", "foo / 2", "a => 1", "%$x", "foo / 1; #/", "<<A;\nq\nA\n", "-foo", "/re/", "x => foo", "sub bar(&@);", "foo ? 1 : 2", "foo <$x>",
		"sub baz { foo / 2 }", "use constant bar => foo / 2", "package P::Q", "my sub foo { bar / 2 }", "use constant { bar => 1, baz => foo / 1 }"}
	pair := []string{"{}", "{}", "{}", "()", "[]"}[r.IntN(5)]
	s := heads[r.IntN(len(heads))] + " " + pair[:1] + " "
	for range 1 + r.IntN(2) {
		if depth > 1 && r.IntN(4) > 0 {
			s += nestedSource(r, depth-1)
		} else {
			s += leaves[r.IntN(len(leaves))]
		}
		s += []string{"; ", ", ", " "}[r.IntN(3)]
	}
	if r.IntN(12) > 0 {
		s += pair[1:]
	}
	return s
}

// onDemandPath is the path dec decides in g, and its points by byte, as forkedPoints gives them.
func onDemandPath(g *lexer.Lattice, dec map[int]lexer.Reading) ([]lexer.Token, map[int][]lexer.Reading) {
	var toks []lexer.Token
	pts := map[int][]lexer.Reading{}
	for n := 0; len(g.Nodes[n].Out) > 0; {
		at, take := g.Nodes[n].Pos, g.Nodes[n].Out[0]
		for _, e := range g.Nodes[n].Out[1:] {
			if rd := g.Edges[e].Reading; g.Diverges(e) {
				pts[at] = append(pts[at], rd)
				if dec[at] == rd {
					take = e
				}
			}
		}
		toks = append(toks, g.Edges[take].Toks...)
		n = g.Edges[take].To
	}
	return toks, pts
}

// TestWordsMergeOnlyEqualStates: once the plain path is lexed, as the fix-up lexes it first, each reading of the first
// `foo` here meets a word at the plain path's byte with the same wordKey but in a state that lexes on otherwise. A merge
// on the key alone, with no sameKey, gives the decided path the plain one's tokens.
func TestWordsMergeOnlyEqualStates(t *testing.T) {
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	src := []byte("foo {foo : { foo ? 1 : 2, $h{s}; } / foo <=> 1; } / 2;foo $x, [ return { foo ?a? : 1\n} <<~'B' . foo;\n  ]}\n  B\n;  %x;")
	for _, rd := range []lexer.Reading{lexer.ReadOperator, lexer.ReadList} {
		c := lex.LexChoices(src, false, tab.Tokens)
		_, pts := c.Path(nil)
		if len(pts) == 0 || pts[0].Byte != 0 || !slices.Contains(pts[0].Readings, rd) {
			t.Fatalf("reading %d of the first `foo` is no point: %v", rd, pts)
		}
		path, _ := c.Path(map[int]lexer.Reading{pts[0].Node: rd})
		if want := lexOn(lexer.NewCursor(src, lexer.StartState()), map[int]lexer.Reading{0: rd}); !slices.Equal(path.Stream.Raw, want) {
			t.Errorf("the first `foo` read as %d: the path is not the forked cursor's", rd)
		}
	}
}

// TestWordsMatchForks: over random nests of blocks and of declarations a pattern may run over, and random readings
// decided at the points met, the path Choices takes and the points on it are those of a cursor forked at each decided
// word and lexed on alone, and those of OnDemand's lattice. Each source is walked twice over one Choices, so the second
// walk asks a lattice the first has built.
func TestWordsMatchForks(t *testing.T) {
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	r := rand.New(rand.NewPCG(3595, 0))
	changed := 0
	for range 800 {
		src := []byte(nestedSource(r, 1+r.IntN(3)) + ";\n")
		c := lex.LexChoices(src, false, tab.Tokens)
		g := lexer.NewCursor(src, lexer.StartState()).OnDemand()
		for range 2 {
			dec, byByte := map[int]lexer.Reading{}, map[int]lexer.Reading{}
			for done := false; !done; {
				path, pts := c.Path(dec)
				got := map[int][]lexer.Reading{}
				for _, p := range pts {
					got[p.Byte] = p.Readings
				}
				if want := lexOn(lexer.NewCursor(src, lexer.StartState()), byByte); !slices.Equal(path.Stream.Raw, want) {
					t.Fatalf("%q decided %v: the path is not the forked cursor's", src, byByte)
				}
				if want := forkedPoints(src, byByte); fmt.Sprint(got) != fmt.Sprint(want) {
					t.Fatalf("%q decided %v: points %v, want the forked cursor's %v", src, byByte, got, want)
				}
				if toks, want := onDemandPath(g, byByte); !slices.Equal(path.Stream.Raw, toks) || fmt.Sprint(got) != fmt.Sprint(want) {
					t.Fatalf("%q decided %v: the path or its points %v are not OnDemand's, %v", src, byByte, got, want)
				}
				done = true
				for _, p := range pts {
					if _, ok := dec[p.Node]; ok {
						continue
					}
					rd := lexer.Reading(r.IntN(4))
					dec[p.Node] = rd
					if c.Changes(p.Node, rd) {
						byByte[p.Byte] = rd
						changed++
						done = false
						break
					}
				}
			}
		}
	}
	if changed < 400 {
		t.Errorf("%d decisions changed a path, want 400 or more: the check checked little", changed)
	}
}
