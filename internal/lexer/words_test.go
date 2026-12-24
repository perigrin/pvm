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
			for len(states) < len(w.nodes) {
				n := w.nodes[len(states)]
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

// TestWordsKeepOnePath: Keep leaves a path's nodes their numbers, bytes and readings, however often it is called, and a
// path walked after it is the one a lattice that keeps all gives. A node it let go panics wherever it is asked for, and
// its number is not given again.
func TestWordsKeepOnePath(t *testing.T) {
	src := []byte("foo { bar / 2; } baz { foo => 1, bar { 2 } } / 3; #/\nfoo { bar { baz / 4 } }; bar $x, { foo <<A }\nq / 2\nA\n;")
	r := rand.New(rand.NewPCG(43, 0))
	w, all := NewCursor(src, StartState()).Words(), NewCursor(src, StartState()).Words()
	gone := map[int]bool{}
	for range 200 {
		path := map[int]Reading{}
		n, toks := w.Start()
		m, want := all.Start()
		for n != End && m != End && slices.Equal(toks, want) && w.Pos(n) == all.Pos(m) {
			if gone[n] {
				t.Fatalf("node %d is on a path again after it was let go", n)
			}
			rd := Reading(r.IntN(4))
			if w.Diverges(n, rd) != all.Diverges(m, rd) {
				t.Fatalf("reading %d of the word at %d diverges in one lattice only", rd, w.Pos(n))
			}
			if !all.Diverges(m, rd) {
				rd = ReadDefault
			}
			path[n] = rd
			n, toks = w.Edge(n, rd)
			m, want = all.Edge(m, rd)
		}
		if n != End || m != End || !slices.Equal(toks, want) {
			t.Fatalf("a path is not what it is in a lattice that keeps all")
		}
		pos := map[int]int{}
		for n := range w.nodes {
			pos[n] = w.Pos(n)
		}
		w.Keep(path)
		for n, at := range pos {
			if _, on := path[n]; on {
				if w.Pos(n) != at {
					t.Fatalf("node %d is at byte %d, and was at %d", n, w.Pos(n), at)
				}
				continue
			}
			gone[n] = true
			for name, use := range map[string]func(){"Pos": func() { w.Pos(n) }, "Edge": func() { w.Edge(n, ReadDefault) }, "Diverges": func() { w.Diverges(n, ReadList) }} {
				func() {
					defer func() {
						if recover() == nil {
							t.Fatalf("%s answers for node %d, which was let go", name, n)
						}
					}()
					use()
				}()
			}
		}
	}
	if len(gone) < 200 {
		t.Errorf("%d nodes were let go, want 200 or more: the check checked little", len(gone))
	}
}

// TestWordsKeepLexesNoMoreThanItMust: the tokens of the path Keep leaves are not lexed again, and a reading beside it is
// lexed only up to the first word it meets that path at in one state. Neither changes a result, only what it costs.
func TestWordsKeepLexesNoMoreThanItMust(t *testing.T) {
	w := NewCursor([]byte("foo / 2; #/;\nbar 1; baz 2; bar 3; baz 4;"), StartState()).Words()
	walk := func(first Reading) (path []int) {
		n, _ := w.Start()
		for r := first; n != End; r = ReadDefault {
			path = append(path, n)
			n, _ = w.Edge(n, r)
		}
		return path
	}
	kept, on := walk(ReadDefault), map[int]Reading{}
	for _, n := range kept {
		on[n] = ReadDefault
	}
	w.Keep(on)
	nodes, toks := w.Size()
	if walk(ReadDefault); len(kept) != 5 {
		t.Fatalf("the path has %d nodes, want 5", len(kept))
	}
	if n, k := w.Size(); n != nodes || k != toks {
		t.Errorf("the kept path is lexed again: %d nodes and %d tokens, %d and %d before", n, k, nodes, toks)
	}
	if !w.Diverges(kept[0], ReadOperator) && !w.Diverges(kept[0], ReadList) {
		t.Fatal("no reading of the first word lexes otherwise")
	}
	for _, r := range []Reading{ReadOperator, ReadList} {
		if got := walk(r); got[len(got)-1] != kept[len(kept)-1] {
			t.Errorf("reading %d goes by nodes %v, and never back to the kept path's, %v", r, got, kept)
		}
	}
}
