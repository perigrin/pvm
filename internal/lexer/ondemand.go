// ABOUTME: Lexing on demand, the branching mode's lattice: nodes (byte, lexer state), each lexed once, joined by steps.
// ABOUTME: A word's readings are states, asked on every path; paths whose memo keys are equal at one byte merge.

package lexer

import (
	"bytes"
	"maps"
	"reflect"
	"slices"
)

// Lattice is Cursor.OnDemand's token lattice. A node is a step boundary and the lexer state there; an edge is one
// step's tokens, or, on the plain path while it is the only path, those of every step up to the next word that may be
// a candidate. Every node is lexed once in its own state, and a node where a word is read by its declaration also
// once in each other reading's state: on the plain path as Branch reads the words of the plain lex, and off it the
// same way within a reading. Edges run forward and every path from node 0 ends at the end of input.
type Lattice struct {
	Nodes []LatticeNode
	Edges []LatticeEdge
	// Plain is the plain path's tokens: every word read as Tokenize reads it.
	Plain []Token
}

// LatticeNode is a step boundary on one or more paths.
type LatticeNode struct {
	Pos int
	// Plain is whether the node is on the plain path, and TokIndex its index into Plain there.
	Plain    bool
	TokIndex int
	// Out are the node's edges: its own step first, then one per other reading of the word at Pos. A node merged into another, which no edge reaches, and one at the end of input have none.
	Out []int

	rep int    // the node this one was merged into, itself if none
	l   *lexer // the state awaiting its step
}

// LatticeEdge is the step or steps (Lattice) from node From to node To: the word read as Reading, ReadDefault for the
// node's own step.
type LatticeEdge struct {
	From, To int
	Reading  Reading
	Toks     []Token
}

// OnDemand lexes c's source from where c stands as a token lattice (Lattice). Nodes are taken in byte order, and
// those at one byte whose memo keys are equal are merged before either is lexed: that is the memo, keyed by the byte,
// the State and the tokens the scanners read behind the cursor (keyWindow), and nothing behind the lowest byte still
// awaited is asked for again. A path off the plain path asks its words' readings as the plain path does, and lexes on
// in its own state until it merges or the input ends, however far: BranchBound bounds only Points. c is not moved.
func (c *Cursor) OnDemand() *Lattice {
	g := &Lattice{}
	root := c.l
	root.toks = slices.Clone(c.l.toks)
	// waiting are the nodes awaiting their step, the next to take last: the lowest byte's, and there the plain node
	// first, so a path that merges with it has rejoined the plain path, then in the order they were made.
	var waiting []int
	add := func(n LatticeNode) int {
		id := len(g.Nodes)
		n.rep = id
		g.Nodes = append(g.Nodes, n)
		// shortcut: an insertion, linear in the paths alive, which are few; a heap if many readings never rejoin.
		waiting = append(waiting, id)
		for i := len(waiting) - 1; i > 0; i-- {
			if o := &g.Nodes[waiting[i-1]]; o.Pos > n.Pos || o.Pos == n.Pos && n.Plain {
				break
			}
			waiting[i-1], waiting[i] = waiting[i], waiting[i-1]
		}
		return id
	}
	var outs []int // the backing of the nodes' Out, each capped at the one edge most have
	edge := func(from, to int, r Reading, toks []Token) {
		if n := &g.Nodes[from]; n.Out == nil {
			if len(outs) == cap(outs) {
				outs = make([]int, 0, max(16, 2*cap(outs)))
			}
			outs = append(outs, len(g.Edges))
			n.Out = outs[len(outs)-1 : len(outs) : len(outs)]
		} else {
			n.Out = append(n.Out, len(g.Edges))
		}
		g.Edges = append(g.Edges, LatticeEdge{From: from, To: to, Reading: r, Toks: toks})
	}
	add(LatticeNode{Pos: root.pos, Plain: true, TokIndex: len(root.toks), l: &root})
	var kept []int // the nodes at the byte taken that merged into no other
	for len(waiting) > 0 {
		p := g.Nodes[waiting[len(waiting)-1]].Pos
		kept = kept[:0]
		for len(waiting) > 0 && g.Nodes[waiting[len(waiting)-1]].Pos == p {
			id := waiting[len(waiting)-1]
			waiting = waiting[:len(waiting)-1]
			n := &g.Nodes[id]
			if k := slices.IndexFunc(kept, func(k int) bool { return sameKey(g.Nodes[k].l, n.l) }); k >= 0 {
				n.rep, n.l = kept[k], nil
				continue
			}
			kept = append(kept, id)
		}
		for _, id := range kept {
			n := g.Nodes[id]
			l := n.l
			g.Nodes[id].l = nil
			if l.pos >= len(l.src) {
				continue
			}
			var pre *lexer
			if l.mayBeCandidate() {
				pre = l.fork()
			}
			k := len(l.toks)
			l.step(scanOne)
			// With no other path awaiting a step none can merge with this one, so it needs no node until a word may fork it.
			for pre == nil && n.Plain && len(kept) == 1 && len(waiting) == 0 && l.pos < len(l.src) && !l.mayBeCandidate() {
				l.step(scanOne)
			}
			toks := l.toks[k:len(l.toks):len(l.toks)]
			edge(id, add(LatticeNode{Pos: l.pos, Plain: n.Plain, TokIndex: len(l.toks), l: l}), ReadDefault, toks)
			if pre == nil || !(&Cursor{*pre}).Candidate(toks[0]) {
				continue
			}
			for _, r := range []Reading{ReadOperator, ReadList, ReadBlock} {
				if r == ReadBlock && !(&Cursor{*pre}).braceAfter(toks[0]) {
					continue
				}
				f := pre.fork()
				f.branch = branch{at: p, as: r}
				kf := len(f.toks)
				f.step(scanOne)
				ft := f.toks[kf:len(f.toks):len(f.toks)]
				edge(id, add(LatticeNode{Pos: f.pos, l: f}), r, ft)
			}
		}
	}
	for i := range g.Edges {
		g.Edges[i].To = g.rep(g.Edges[i].To)
	}
	g.Plain = root.toks
	return g
}

// rep is the node n was merged into, n where it was not.
func (g *Lattice) rep(n int) int {
	for g.Nodes[n].rep != n {
		n = g.Nodes[n].rep
	}
	return n
}

// Points are the points Branch reports at the plain path's words, read off the lattice: at a plain node where a word
// is read otherwise, each reading's path, followed in its own state until it reaches the plain path or has lexed more
// than BranchBound significant tokens, beside the plain tokens over the same span. An unrejoined reading's Default is
// the plain tokens as many as its own.
func (g *Lattice) Points() []Point {
	var pts []Point
	for _, n := range g.Nodes {
		if !n.Plain || len(n.Out) < 2 {
			continue
		}
		p := Point{Word: g.Edges[n.Out[0]].Toks[0]}
		for _, e := range n.Out[1:] {
			b := Branch{Reading: g.Edges[e].Reading, Toks: slices.Clone(g.Edges[e].Toks)}
			sig := significantCount(b.Toks)
			for m := g.Edges[e].To; ; {
				nd := g.Nodes[m]
				if nd.Plain {
					b.Rejoined, b.Default = true, slices.Clone(g.Plain[n.TokIndex:nd.TokIndex])
					break
				}
				if sig > BranchBound || len(nd.Out) == 0 {
					b.Default = slices.Clone(g.Plain[n.TokIndex:min(len(g.Plain), n.TokIndex+len(b.Toks))])
					break
				}
				own := g.Edges[nd.Out[0]]
				b.Toks = append(b.Toks, own.Toks...)
				sig += significantCount(own.Toks)
				m = own.To
			}
			if !b.Rejoined || !slices.Equal(b.Toks, b.Default) {
				p.Branches = append(p.Branches, b)
			}
		}
		if len(p.Branches) > 0 {
			pts = append(pts, p)
		}
	}
	return pts
}

// Diverges reports whether the reading edge e, followed in its own state, gives other tokens than its node's own step
// and the steps after it, before the two paths meet at a node or end.
func (g *Lattice) Diverges(e int) bool {
	a, b := g.Edges[e], g.Edges[g.Nodes[g.Edges[e].From].Out[0]]
	ta, tb := slices.Clone(a.Toks), slices.Clone(b.Toks)
	na, nb, same := a.To, b.To, 0
	for {
		k := min(len(ta), len(tb))
		if !slices.Equal(ta[same:k], tb[same:k]) {
			return true
		}
		same = k
		if na == nb {
			return len(ta) != len(tb)
		}
		pa, pb := g.Nodes[na].Pos, g.Nodes[nb].Pos
		enda, endb := len(g.Nodes[na].Out) == 0, len(g.Nodes[nb].Out) == 0
		switch {
		case enda && endb:
			return len(ta) != len(tb)
		case !enda && (pa < pb || endb || pa == pb):
			x := g.Edges[g.Nodes[na].Out[0]]
			ta, na = append(ta, x.Toks...), x.To
		}
		if !endb && (pb < pa || enda || pa == pb) {
			x := g.Edges[g.Nodes[nb].Out[0]]
			tb, nb = append(tb, x.Toks...), x.To
		}
	}
}

// InReading counts the words off the plain path, inside another word's reading, that some reading lexes otherwise
// (Diverges).
func (g *Lattice) InReading() int {
	n := 0
	for _, nd := range g.Nodes {
		if !nd.Plain && len(nd.Out) > 1 && slices.ContainsFunc(nd.Out[1:], g.Diverges) {
			n++
		}
	}
	return n
}

// keyWindow is the token history a node's memo key carries beside its State: the last rejoinBehind significant tokens
// and the trivia among and after them (significantBefore, afterUserWord, inHandleSlot and wordTakesTerm read no
// further), extended back over a run of `x` words and the token before it, which endsTerm reads through. In typed mode
// containerTypeSigil walks back over a `[` still open or a balanced `[...]` without limit, so the window is the whole
// history. A scanner that
// reads further back must widen this window: a merge is final, and nothing verifies it.
func (l *lexer) keyWindow() []Token {
	if l.typed {
		return l.toks
	}
	i := tail(l.toks, rejoinBehind)
	for i > 0 {
		j := l.significantBefore(i)
		if j < 0 || !l.isX(j) {
			break
		}
		i = j
	}
	if i > 0 && l.isX(i) {
		if j := l.significantBefore(i); j >= 0 {
			i = j
		}
	}
	return l.toks[i:]
}

// isX reports whether toks[i] is the word `x`.
func (l *lexer) isX(i int) bool {
	t := l.toks[i]
	return t.Kind == Word && t.End-t.Start == 1 && l.src[t.Start] == 'x'
}

// sameKey reports whether a and b, at one byte, lex forward alike: equal windows and equal States, an empty collection
// equal to a missing one, as State.Equal compares them, but by type, with nothing copied or boxed.
// TestSameKeyListsEveryLexerField fails on a field it neither compares nor is said there to leave out.
func sameKey(a, b *lexer) bool {
	return a.expect == b.expect && a.utf8Pragma == b.utf8Pragma && a.utf8Always == b.utf8Always &&
		a.bytesPragma == b.bytesPragma && a.utf8Scoped == b.utf8Scoped && a.openSquares == b.openSquares &&
		a.closedBlock == b.closedBlock && a.closedTermBlock == b.closedTermBlock && a.openedBlock == b.openedBlock &&
		a.listOpParen == b.listOpParen && a.listOpEmptyHash == b.listOpEmptyHash && a.xrefBlock == b.xrefBlock &&
		a.listOpXref == b.listOpXref && a.sawSubWord == b.sawSubWord && a.expectPrototype == b.expectPrototype &&
		a.anonHead == b.anonHead && a.methodHead == b.methodHead && a.sigPending == b.sigPending &&
		a.sigDepth == b.sigDepth && a.globStar == b.globStar && a.sawPackageWord == b.sawPackageWord &&
		a.classSyntax == b.classSyntax && a.classFeature == b.classFeature && a.sawPackageName == b.sawPackageName &&
		a.inSubAttrs == b.inSubAttrs && a.sawAttrColon == b.sawAttrColon && a.attrArgDepth == b.attrArgDepth && a.decl == b.decl &&
		a.sawLabelWord == b.sawLabelWord && a.useHead == b.useHead && a.signatures == b.signatures &&
		a.told == b.told && slices.Equal(a.openUses, b.openUses) && slices.Equal(a.toldScopes, b.toldScopes) &&
		a.noApostropheSeparator == b.noApostropheSeparator && a.typed == b.typed &&
		a.pendingVersionMajor == b.pendingVersionMajor && a.pendingPragma == b.pendingPragma &&
		a.sawFormatWord == b.sawFormatWord && a.pendingFormat == b.pendingFormat && a.inFormat == b.inFormat &&
		a.constState == b.constState && a.constDepth == b.constDepth && a.constKey == b.constKey &&
		a.constLexical == b.constLexical && a.branch == b.branch && a.listSlot == b.listSlot &&
		slices.Equal(a.barewordOps, b.barewordOps) && slices.Equal(a.pragmaScopes, b.pragmaScopes) &&
		slices.Equal(a.brackets, b.brackets) && slices.Equal(a.lexSubs, b.lexSubs) &&
		slices.Equal(a.lexSubBodies, b.lexSubBodies) && slices.Equal(a.packages, b.packages) &&
		slices.EqualFunc(a.pending, b.pending, func(x, y pendingHeredoc) bool {
			return bytes.Equal(x.term, y.term) && x.indent == y.indent && x.openPos == y.openPos
		}) &&
		slices.Equal(a.keyWindow(), b.keyWindow()) && sameDecls(a.constSubs, b.constSubs) && sameDecls(a.subs, b.subs)
}

// sameDecls compares two declared-subs sets by content, without walking one two forks still share.
func sameDecls[P comparable](a, b map[string]P) bool {
	return reflect.ValueOf(a).Pointer() == reflect.ValueOf(b).Pointer() || maps.Equal(a, b)
}

// fork is a copy of l to step apart from it, with the tail of its history that the scanners and keyWindow read, and
// its declared-subs sets shared until either writes them (ownDecls).
func (l *lexer) fork() *lexer {
	subs, consts := l.subs, l.constSubs
	l.subs, l.constSubs = nil, nil
	c := State{*l}.Clone().l
	l.subs, l.constSubs = subs, consts
	c.subs, c.constSubs = subs, consts
	l.declsShared, c.declsShared = true, true
	c.src, c.pos, c.peekEnd = l.src, l.pos, l.peekEnd
	c.toks = slices.Clone(l.toks[l.historyTail():])
	return &c
}

// ownDecls gives l its own declared-subs sets before it writes one, where a fork shares them.
func (l *lexer) ownDecls() {
	if l.declsShared {
		l.subs, l.constSubs, l.declsShared = maps.Clone(l.subs), maps.Clone(l.constSubs), false
	}
}

// historyTail is the index in toks a fork's history starts at: twice keyWindow's significant tokens, extended back
// over a run of `x` words and the token before it; in typed mode, the whole history.
func (l *lexer) historyTail() int {
	if l.typed {
		return 0
	}
	i := tail(l.toks, 2*rejoinBehind)
	for i > 0 {
		j := l.significantBefore(i)
		if j < 0 || !l.isX(j) {
			break
		}
		i = j
	}
	if i > 0 {
		if j := l.significantBefore(i); j >= 0 {
			i = j
		}
	}
	return i
}

// mayBeCandidate is Candidate's half that needs no token, checked before the word is lexed so a state is copied
// only where a word may be read by its declaration: a word starts at pos where a term may stand, and it is no keyword
// but `x` unless it may run on past the word bytes (`::`, `'`, or a UTF-8 identifier byte).
func (l *lexer) mayBeCandidate() bool {
	if l.pos >= len(l.src) || l.expect == XOperator || l.expect == XPostDeref || l.globStar || l.sawAttrColon || l.attrArgDepth > 0 || l.decl == declAttrs {
		return false
	}
	if c := l.src[l.pos]; !(c == '_' || isAsciiLetter(c) || c == ':' || c >= 0x80) {
		return false
	}
	e := l.pos
	for e < len(l.src) && isWordByte(l.src[e]) {
		e++
	}
	if e < len(l.src) && (l.src[e] == ':' || l.src[e] == '\'' || l.src[e] >= 0x80) {
		return true
	}
	w := l.src[l.pos:e]
	return !perlKeywords[string(w)] || string(w) == "x" || l.replaced != nil && l.replaced(string(w), l.pkg(), l.pos) >= 0
}

// PlainUnlessCandidate lexes c's source plainly, as Tokenize does, and reports false at the first word OnDemand would
// read otherwise (Candidate on the plain path), where it stops; else it gives the plain tokens to the end. A file with
// no such word has no branch point, so this is its whole lex. c is moved.
func (c *Cursor) PlainUnlessCandidate() ([]Token, bool) {
	for c.l.pos < len(c.l.src) {
		if !c.l.mayBeCandidate() {
			c.l.step(scanOne)
			continue
		}
		// pre is the state before the word, as fork keeps it: the declared-subs sets shared until the step writes them.
		pre, shared := c.l, c.l.declsShared
		c.l.declsShared = true
		k := len(c.l.toks)
		c.l.step(scanOne)
		if (&Cursor{pre}).Candidate(c.l.toks[k]) {
			return nil, false
		}
		if c.l.declsShared { // the step wrote no set, so it copied none
			c.l.declsShared = shared
		}
	}
	return c.l.toks, true
}
