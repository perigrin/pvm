// ABOUTME: Undeclared words' blocks nested deep: the on-demand lattice grows with the source, and loses no reading.
// ABOUTME: Paths are held to a plain cursor forked at each decided word, which shares and merges nothing.

package chart

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/lexer"
)

// TestNestedUndeclaredBlocksStayLinear: each level of an undeclared word's block adds as many lattice nodes as the
// one before, counted as nodes per byte of source up to 40 levels. A word's readings open its `{` as three kinds of
// bracket, so a lattice that keeps paths apart by all the brackets open on them triples at each level.
func TestNestedUndeclaredBlocksStayLinear(t *testing.T) {
	const perByte = 16
	for _, s := range []struct{ name, open, close string }{
		{"closed", "foo { 1; ", " };"},
		{"unclosed", "foo { ", ""},
		{"hash config", "node { name => 'n', child => ", "}"},
		{"async", "async { ", "await go; };"},
		{"new Foo", "new Foo { child => ", "}"},
		{"lives_ok", "lives_ok { is $x, 1; ", "} 'fine';"},
		{"div", "div { class is 'c'; ", "};"},
	} {
		for d := 1; d <= 40; d++ {
			src := strings.Repeat(s.open, d) + strings.Repeat(s.close, d)
			if n := len(lexer.NewCursor([]byte(src), lexer.StartState()).OnDemand().Nodes); n > perByte*len(src) {
				t.Errorf("%s: %d nodes at %d levels, %d bytes; want at most %d a byte", s.name, n, d, len(src), perByte)
				break
			}
		}
	}
}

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
	leaves := []string{"1", "foo", "bar baz", "foo / 2", "a => 1", "%$x", "foo / 1; #/", "<<A;\nq\nA\n", "-foo", "/re/", "x => foo", "sub bar(&@);", "foo ? 1 : 2", "foo <$x>"}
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

// TestNestedReadingsMatchForks: over random nests, and random readings decided at the points met, the path Choices
// takes and the points on it are those of a cursor forked at each decided word and lexed on alone.
func TestNestedReadingsMatchForks(t *testing.T) {
	tab, err := recognize.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	// The first path went wrong where a closer showed a bracket of a path merged into this one, with one kind below.
	srcs := []string{"my $s = sub { foo $x, { foo / 2 }; }; new Foo ( a => 1, foo { /re/; do { try { -foo; bar $y { %$x, }; }; } }, );\n"}
	r := rand.New(rand.NewPCG(3595, 0))
	for range 400 {
		srcs = append(srcs, nestedSource(r, 1+r.IntN(4))+";\n")
	}
	changed := 0
	for _, text := range srcs {
		src := []byte(text)
		for walk := range 4 {
			c := lex.LexChoices(src, false, tab.Tokens)
			dec, byByte := map[int]lexer.Reading{}, map[int]lexer.Reading{}
			for done := false; !done; {
				path, pts := c.Path(dec)
				if want := lexOn(lexer.NewCursor(src, lexer.StartState()), byByte); !slices.Equal(path.Stream.Raw, want) {
					t.Fatalf("%q decided %v: the path is not the forked cursor's", src, byByte)
				}
				got := map[int][]lexer.Reading{}
				for _, p := range pts {
					got[p.Byte] = p.Readings
				}
				if want := forkedPoints(src, byByte); fmt.Sprint(got) != fmt.Sprint(want) {
					t.Fatalf("%q decided %v: points %v, want %v", src, byByte, got, want)
				}
				done = true
				for _, p := range pts {
					if _, ok := dec[p.Node]; ok {
						continue
					}
					rd := p.Readings[len(p.Readings)-1]
					if walk > 0 {
						rd = lexer.Reading(r.IntN(4))
					}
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
