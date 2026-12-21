// ABOUTME: Tests the on-demand lattice's readings off the plain path: a word inside another word's reading is read too.
// ABOUTME: perl 5.42.0's reading of `foo / bar / 2; #/` lies on a path that reads both words as operators' left sides.

package lexer

import (
	"slices"
	"strings"
	"testing"
)

// latticeTexts is every path's significant tokens from node n to the end of input, as source text joined by `|`.
func latticeTexts(g *Lattice, src []byte, n int) []string {
	n = g.rep(n)
	if len(g.Nodes[n].Out) == 0 {
		return []string{""}
	}
	var out []string
	for _, e := range g.Nodes[n].Out {
		var words []string
		for _, t := range g.Edges[e].Toks {
			if !IsTrivia(t.Kind) {
				words = append(words, string(src[t.Start:t.End]))
			}
		}
		for _, rest := range latticeTexts(g, src, g.Edges[e].To) {
			out = append(out, strings.Trim(strings.Join(append(words, rest), "|"), "|"))
		}
	}
	return out
}

// TestOnDemandForksInsideReadings: perl 5.42.0 reads `foo / bar / 2; #/` with neither sub declared as
// `('foo' / 'bar') / 2` (perl -MO=Deparse). That reading needs `bar` read as an operator's left side on `foo`'s
// operator reading, off the plain path, so the lattice asks a word's readings on every path: one word off the plain
// path is read otherwise (InReading), while Points, which are Branch's, stay at the plain path's words.
func TestOnDemandForksInsideReadings(t *testing.T) {
	src := []byte("foo / bar / 2; #/\n")
	g := NewCursor(src, StartState()).OnDemand()
	texts := latticeTexts(g, src, 0)
	if want := "foo|/|bar|/|2|;"; !slices.Contains(texts, want) {
		t.Errorf("no path lexes %q; the paths give %q", want, texts)
	}
	if n := g.InReading(); n != 1 {
		t.Errorf("InReading %d, want 1: `bar` on `foo`'s operator reading", n)
	}
	pts := g.Points()
	if len(pts) != 1 || string(src[pts[0].Word.Start:pts[0].Word.End]) != "foo" {
		t.Errorf("Points are not the one point at `foo`: %+v", pts)
	}
}
