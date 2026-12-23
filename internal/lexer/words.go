// ABOUTME: The branching mode's lattice as the fix-up reads it: a node per word a declaration may read otherwise and state it is met in.
// ABOUTME: A reading's tokens up to the next such word are lexed when first asked for, and kept, so one nobody asks for costs nothing.

package lexer

import "slices"

// Words is a source's lattice of words, lexed as it is asked for. A node is a word a declaration could read otherwise
// (Candidate) in the lexer state it is met in; its edges are the word's readings, each with the tokens from the word
// up to the next node. Two paths that meet a word in one state (sameKey) are one node from there on. An edge is
// lexed when it is first asked for, and kept, so a Words is for one goroutine; the same text is lexed again in each
// state it is reached in. The caller must not change the tokens it gives.
type Words struct {
	start wordEdge
	nodes []wordNode
	at    map[wordKey]int // the last node made at each key, counted from 1
}

type wordNode struct {
	next int    // the node made at this key before it, -1 if none
	pre  *lexer // the state before the word, only ever forked
	own  *lexer // the state after it as Tokenize reads it, until that edge is lexed
	from int    // the word's index in own's tokens
	mid  *lexer // the state on its own step's edge after the significant token that follows, compared only
	out  [ReadBlock + 1]wordEdge
	div  [ReadBlock + 1]int8 // Diverges: 0 not asked, 1 yes, -1 no
}

// wordEdge is a reading's tokens up to node to, End after the last.
type wordEdge struct {
	done bool
	to   int
	toks []Token
}

// wordKey is a byte and a hash of what states met there mostly differ in, so sameKey is asked of few of them.
type wordKey struct {
	pos  int
	hash uint64
}

func (l *lexer) wordKey() wordKey {
	h := uint64(len(l.subs))
	for _, n := range [...]int{len(l.constSubs), len(l.lexSubs), len(l.packages), len(l.pending)} {
		h = h*1099511628211 + uint64(n)
	}
	for _, b := range l.brackets {
		h = h*1099511628211 + uint64(b)
	}
	return wordKey{l.pos, h}
}

// End is where every path ends.
const End = -1

// Words is c's source's lattice of words. c has lexed none of it yet.
func (c *Cursor) Words() *Words {
	w := &Words{at: map[wordKey]int{}}
	l := c.l
	w.start = w.lex(&l, 0)
	return w
}

// lex steps l up to the next node or the end: the edge whose tokens are l's from index k on.
func (w *Words) lex(l *lexer, k int) wordEdge {
	for l.pos < len(l.src) {
		if !l.mayBeCandidate() {
			l.step(scanOne)
			continue
		}
		i, key := len(l.toks), l.wordKey()
		for n := w.at[key] - 1; n >= 0; n = w.nodes[n].next {
			if sameKey(w.nodes[n].pre, l) {
				return wordEdge{true, n, l.toks[k:i:i]}
			}
		}
		pre := l.fork()
		l.step(scanOne)
		if !(&Cursor{*pre}).Candidate(l.toks[i]) {
			continue
		}
		w.nodes = append(w.nodes, wordNode{pre: pre, own: l, from: i, next: w.at[key] - 1})
		w.at[key] = len(w.nodes)
		return wordEdge{true, len(w.nodes) - 1, l.toks[k:i:i]}
	}
	return wordEdge{true, End, l.toks[k:len(l.toks):len(l.toks)]}
}

// Start is the first node, and the tokens before it.
func (w *Words) Start() (int, []Token) { return w.start.to, w.start.toks }

// Pos is the byte node n's word starts at.
func (w *Words) Pos(n int) int { return w.nodes[n].pre.pos }

// Size is how many nodes have been met, and how many tokens their edges asked for hold.
func (w *Words) Size() (nodes, toks int) {
	for _, n := range w.nodes {
		for _, e := range n.out {
			toks += len(e.toks)
		}
	}
	return len(w.nodes), toks + len(w.start.toks)
}

// Edge is the tokens from node n's word, read as r, up to the next node, and that node.
func (w *Words) Edge(n int, r Reading) (int, []Token) {
	if !w.nodes[n].out[r].done {
		e := w.edge(n, r) // which may grow nodes
		w.nodes[n].out[r] = e
	}
	e := &w.nodes[n].out[r]
	return e.to, e.toks
}

func (w *Words) edge(n int, r Reading) wordEdge {
	x := &w.nodes[n]
	if r == ReadDefault {
		l, k := x.own, x.from
		x.own = nil
		if w.toMid(l, nil) {
			x.mid = l.fork()
		}
		return w.lex(l, k)
	}
	w.Edge(n, ReadDefault)
	x = &w.nodes[n]
	l := x.pre.fork()
	l.branch = branch{at: l.pos, as: r}
	k := len(l.toks)
	l.step(scanOne)
	if x.mid != nil && w.toMid(l, x.mid) && sameKey(l, x.mid) {
		// Most readings are back on the word's own path here. sameKey has compared the tokens since the word too: keyWindow
		// reaches back further than the one significant token between.
		return x.out[ReadDefault]
	}
	return w.lex(l, k)
}

// toMid steps l, just past a node's word, over the significant token that follows, or, where m is given, to m's byte,
// and reports whether it got there: not where the next node may be first.
func (w *Words) toMid(l, m *lexer) bool {
	for l.pos < len(l.src) && !l.mayBeCandidate() && (m == nil || l.pos < m.pos) {
		k := len(l.toks)
		l.step(scanOne)
		if m == nil && !IsTrivia(l.toks[k].Kind) || m != nil && l.pos == m.pos {
			return true
		}
	}
	return false
}

// Diverges reports whether node n's word read as r, and lexed on in its own state, gives other tokens than its own
// step and the steps after it, before the two paths meet at a node or end.
func (w *Words) Diverges(n int, r Reading) bool {
	if d := w.nodes[n].div[r]; d != 0 {
		return d > 0
	}
	d := w.diverges(n, r)
	w.nodes[n].div[r] = -1
	if d {
		w.nodes[n].div[r] = 1
	}
	return d
}

func (w *Words) diverges(n int, r Reading) bool {
	b, tb := w.Edge(n, ReadDefault)
	if r == ReadDefault || r == ReadBlock && !(&Cursor{*w.nodes[n].pre}).braceAfter(tb[0]) {
		return false
	}
	a, ta := w.Edge(n, r)
	for {
		k := min(len(ta), len(tb))
		if !slices.Equal(ta[:k], tb[:k]) {
			return true
		}
		ta, tb = ta[k:], tb[k:]
		if a == b && len(ta) == len(tb) {
			return false
		}
		switch {
		case len(ta) == 0 && a != End:
			a, ta = w.Edge(a, ReadDefault)
		case len(tb) == 0 && b != End:
			b, tb = w.Edge(b, ReadDefault)
		default:
			return true // one path ended, or met the other's node, with tokens over
		}
	}
}
