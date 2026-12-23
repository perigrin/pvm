// ABOUTME: Tests that the readings of Words, lexed by forks of one another in any order, share no slice a later one writes.
// ABOUTME: Tokens given and the states kept before each word are held to copies of them taken when they were made.

package lexer

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// TestWordsShareNoWrittenSlice: a node's own step goes on in the lexer the edge before it was cut from, and every other
// reading in a fork of the state before the word. So an edge given must not change as others are lexed, nor the next
// one by an append to it, nor the brackets, tokens and declared names of the state a word was met in.
func TestWordsShareNoWrittenSlice(t *testing.T) {
	parts := []string{"foo {", "{", "}", "}", "(", ")", "[", "]", "foo / 2;", "bar /", "foo $x,", "bar baz", "-foo", "=> 1,", ";", ";", "$x",
		"sub foo;", "sub bar(&@);", "my sub baz { foo }", "use constant foo => 1;", "package P;", "<<A;\nq\nA\n", "#/\n", "x x", "do {", "%$x{"}
	type edge struct {
		n int
		r Reading
	}
	type given struct {
		to         int
		toks, copy []Token
	}
	r := rand.New(rand.NewPCG(322, 0))
	asked := 0
	for range 1500 {
		var src []byte
		for range 4 + r.IntN(20) {
			src = append(append(src, parts[r.IntN(len(parts))]...), ' ')
		}
		w, clean := NewCursor(src, StartState()).Words(), NewCursor(src, StartState()).Words() // clean is only read
		var states []State
		var hist [][]Token
		edges := map[edge]given{}
		met := func() {
			for _, n := range w.nodes[len(states):] {
				states, hist = append(states, State{*n.pre}.Clone()), append(hist, slices.Clone(n.pre.toks))
			}
		}
		met()
		for range 40 {
			if len(w.nodes) == 0 {
				break
			}
			e := edge{r.IntN(len(w.nodes)), Reading(r.IntN(4))}
			to, toks := w.Edge(e.n, e.r)
			met()
			if ct, ctoks := clean.Edge(e.n, e.r); ct != to || !slices.Equal(ctoks, toks) {
				t.Fatalf("%q: reading %d of node %d is not what it is where nothing is appended to an edge", src, e.r, e.n)
			}
			edges[e] = given{to, toks, slices.Clone(toks)}
			_ = append(toks, Token{Start: -1})
			asked++
		}
		for e, g := range edges {
			if !slices.Equal(g.toks, g.copy) {
				t.Fatalf("%q: the tokens given for reading %d of node %d changed", src, e.r, e.n)
			}
		}
		for i, n := range w.nodes {
			if !(State{*n.pre}).Equal(states[i]) || !slices.Equal(n.pre.toks, hist[i]) {
				t.Fatalf("%q: the state node %d was met in changed", src, i)
			}
		}
	}
	if asked < 20000 {
		t.Errorf("%d readings were asked, want 20000 or more: the check checked little", asked)
	}
}
