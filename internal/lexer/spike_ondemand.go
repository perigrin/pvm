// ABOUTME: SPIKE (throwaway, never merged): lexing on demand, a token lattice built from a memo keyed by (byte, state).
// ABOUTME: Readings of a word are lexer states; paths in equal states at one byte are one node, so nothing forks or rejoins.

package lexer

import (
	"container/heap"
	"os"
	"slices"
	"unsafe"
)

// ODOptions are the on-demand driver's switches.
type ODOptions struct {
	// Nested asks a word's readings on every path, not only the plain one,
	// as a recognizer whose items expect them would.
	Nested bool
	// Keep retains what extraction needs: each node's lexer where a path
	// was closed, and the reading successors of every node.
	Keep bool
}

// ODStats are the memo's measurements.
type ODStats struct {
	Requests   int // steps lexed: (byte, state) pairs asked once each
	Clones     int // states copied before a word, to read it otherwise
	Candidates int // words read in more than one state
	Hits       int // a path reaching a (byte, state) another had reached: merged, not lexed again
	Closed     int // paths closed BranchBound significant tokens off the plain path
	PeakLive   int // most nodes awaiting their step at once: the memo's live size
	KeyFixed   int // bytes of a state's fixed part
	KeyMax     int // largest state + history window, in bytes, at a merge comparison
	KeySum     int // sum of the same, over Compares
	Compares   int // state comparisons at a byte with more than one node
	Edges      int
}

// ODNode is a lattice node: a step boundary and the lexer state there.
type ODNode struct {
	Pos   int
	Plain bool // reached by reading every word as Tokenize does
	// TokIndex is, on a plain node, its index into the plain tokens.
	TokIndex int
	// Next is the successor lexed in the node's own state; ByReading the
	// successors with the word at Pos read otherwise. -1 where none.
	Next      int
	NextToks  []Token
	ByReading [4]int
	ReadToks  [4][]Token
	rep       int
	div       int
	l         *lexer
	closed    bool
}

// ODLattice is OnDemand's output.
type ODLattice struct {
	Nodes []*ODNode
	Plain []Token
	Stats ODStats
}

// Rep is the node n was merged into, if any.
func (g *ODLattice) Rep(n int) int {
	for g.Nodes[n].rep != n {
		n = g.Nodes[n].rep
	}
	return n
}

// Lexer is a node's retained lexer, positioned at it, as a Cursor (Keep only).
func (g *ODLattice) Lexer(n int) *Cursor {
	if g.Nodes[n].l == nil {
		return nil
	}
	return &Cursor{*g.Nodes[n].l}
}

// Closed reports whether the path through n was closed at BranchBound.
func (g *ODLattice) Closed(n int) bool { return g.Nodes[n].closed }

type posHeap []int

func (h posHeap) Len() int           { return len(h) }
func (h posHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h posHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *posHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *posHeap) Pop() any {
	o := *h
	x := o[len(o)-1]
	*h = o[:len(o)-1]
	return x
}

// spikeNoXRun drops the `x`-run extension, to measure what it costs.
var spikeNoXRun = os.Getenv("SPIKE_NO_XRUN") != ""

// keyWindow is the token history a state's memo key must carry beside the
// State: what Rejoins compares, the last rejoinBehind significant tokens
// and the trivia among and after them, extended back over a run of `x`
// words that endsTerm reads through.
func (l *lexer) keyWindow() []Token {
	i := tail(l.toks, rejoinBehind)
	for i > 0 && !spikeNoXRun {
		j := l.significantBefore(i)
		if j < 0 || l.toks[j].Kind != Word || string(l.src[l.toks[j].Start:l.toks[j].End]) != "x" {
			break
		}
		i = j
	}
	// endsTerm, recursing through the run, reads the token before it too.
	if !spikeNoXRun && i > 0 && l.toks[i].Kind == Word && string(l.src[l.toks[i].Start:l.toks[i].End]) == "x" {
		if j := l.significantBefore(i); j >= 0 {
			i = j
		}
	}
	return l.toks[i:]
}

// keyBytes is the size of the memo key at l: the State with its
// collections, and the history window.
func (l *lexer) keyBytes() int {
	n := int(unsafe.Sizeof(*l)) - int(unsafe.Sizeof(l.toks)) - int(unsafe.Sizeof(l.src))
	n += len(l.barewordOps) * 16
	n += len(l.brackets) * int(unsafe.Sizeof(bracket(0)))
	n += (len(l.lexSubs) + len(l.lexSubBodies) + len(l.packages)) * int(unsafe.Sizeof(lexSub{}))
	n += len(l.pragmaScopes) * int(unsafe.Sizeof(pragmaScope{}))
	for _, p := range l.pending {
		n += int(unsafe.Sizeof(p)) + len(p.term)
	}
	for k := range l.subs {
		n += len(k) + 17
	}
	for k := range l.constSubs {
		n += len(k) + 17
	}
	return n + len(l.keyWindow())*int(unsafe.Sizeof(Token{}))
}

// sameKey reports whether a and b, at one byte, lex forward alike.
func sameKey(a, b *lexer) bool {
	return slices.Equal(a.keyWindow(), b.keyWindow()) && State{*a}.Equal(State{*b})
}

// mayBeCandidate is Candidate's cheap half, before the word is lexed: a
// word may start at pos and the state reads words by their declaration.
func (l *lexer) mayBeCandidate() bool {
	if l.pos >= len(l.src) || l.expect == XOperator || l.expect == XPostDeref || l.globStar || l.sawAttrColon || l.attrArgDepth > 0 {
		return false
	}
	c := l.src[l.pos]
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == ':' || c >= 0x80
}

// cloneLexer copies l with its history's tail, so it can be stepped apart.
func cloneLexer(l *lexer) *lexer {
	c := State{*l}.Clone().l
	c.src, c.pos, c.peekEnd = l.src, l.pos, l.peekEnd
	c.toks = slices.Clone(l.toks[l.historyTail():])
	return &c
}

// OnDemand lexes src from start as a lattice. Every node is stepped once in
// its own state; at a word Candidate reads by its declaration the node is
// also stepped once in each other reading's state. Nodes are taken in byte
// order, and nodes at one byte whose states (with the history window) are
// equal are merged before either is stepped: that is the memo, keyed by
// (byte, state), and it needs nothing behind the lowest byte still awaited.
func OnDemand(src []byte, start State, opt ODOptions) *ODLattice {
	g := &ODLattice{}
	g.Stats.KeyFixed = int(unsafe.Sizeof(lexer{})) - int(unsafe.Sizeof([]Token{})) - int(unsafe.Sizeof([]byte{}))
	root := start.Clone().l
	root.src = src
	pending := map[int][]int{}
	h := &posHeap{}
	live := 0
	add := func(n *ODNode) int {
		id := len(g.Nodes)
		n.rep, n.Next = id, -1
		n.ByReading = [4]int{-1, -1, -1, -1}
		g.Nodes = append(g.Nodes, n)
		if len(pending[n.Pos]) == 0 {
			heap.Push(h, n.Pos)
		}
		pending[n.Pos] = append(pending[n.Pos], id)
		live++
		g.Stats.PeakLive = max(g.Stats.PeakLive, live)
		return id
	}
	add(&ODNode{Pos: 0, Plain: true, l: &root})
	for h.Len() > 0 {
		p := heap.Pop(h).(int)
		ids := pending[p]
		delete(pending, p)
		live -= len(ids)
		// Merge: the plain node first, so a path that reaches it is rejoined.
		slices.SortStableFunc(ids, func(a, b int) int {
			if g.Nodes[a].Plain != g.Nodes[b].Plain {
				if g.Nodes[a].Plain {
					return -1
				}
				return 1
			}
			return 0
		})
		var kept []int
		for _, id := range ids {
			n := g.Nodes[id]
			merged := false
			for _, k := range kept {
				m := g.Nodes[k]
				g.Stats.Compares++
				kb := n.l.keyBytes()
				g.Stats.KeySum += kb
				g.Stats.KeyMax = max(g.Stats.KeyMax, kb)
				if sameKey(m.l, n.l) {
					n.rep = k
					m.div = min(m.div, n.div)
					g.Stats.Hits++
					merged = true
					break
				}
			}
			if !merged {
				kept = append(kept, id)
			}
		}
		for _, id := range kept {
			n := g.Nodes[id]
			l := n.l
			if !opt.Keep {
				n.l = nil
			}
			if l.pos >= len(l.src) {
				continue
			}
			if !n.Plain && n.div > BranchBound {
				n.closed = true
				g.Stats.Closed++
				continue
			}
			var pre *lexer
			if (n.Plain || opt.Nested) && l.mayBeCandidate() {
				pre = cloneLexer(l)
				g.Stats.Clones++
			}
			k := len(l.toks)
			l.step(scanOne)
			g.Stats.Requests++
			toks := l.toks[k:]
			next := l
			if opt.Keep && !n.Plain {
				// The successor must not share a lexer a closed node keeps.
				next = cloneLexer(l)
			}
			sid := add(&ODNode{Pos: l.pos, Plain: n.Plain, TokIndex: len(l.toks), l: next, div: n.div + significantCount(toks)})
			if n.Plain {
				g.Nodes[sid].div = 0
			}
			n.Next, n.NextToks = sid, toks
			g.Stats.Edges++
			if pre == nil {
				continue
			}
			cursor := Cursor{*pre}
			if !cursor.Candidate(toks[0]) {
				continue
			}
			g.Stats.Candidates++
			for _, r := range []Reading{ReadOperator, ReadList, ReadBlock} {
				if r == ReadBlock && !cursor.braceAfter(toks[0]) {
					continue
				}
				f := cloneLexer(pre)
				f.branch = branch{at: p, as: r}
				kf := len(f.toks)
				f.step(scanOne)
				g.Stats.Requests++
				ft := f.toks[kf:]
				rid := add(&ODNode{Pos: f.pos, l: f, div: n.div*b2i(!n.Plain) + significantCount(ft)})
				n.ByReading[r], n.ReadToks[r] = rid, ft
				g.Stats.Edges++
			}
		}
	}
	g.Plain = root.toks
	return g
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
