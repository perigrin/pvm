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
//
// The brackets open below the innermost are no part of a node: paths that differ only there are one node until the
// innermost closes, and the closer's step then has an edge for each kind it may show (LatticeEdge.top). So a path is
// followed as a Place, which carries its open brackets; Nodes and Edges alone do not say which edge is a path's own.
type Lattice struct {
	Nodes []LatticeNode
	Edges []LatticeEdge
	// Plain is the plain path's tokens: every word read as Tokenize reads it.
	Plain []Token

	bottom open      // no bracket open; every other open is pushed from it
	opened []bracket // the brackets the edges open, each edge's a run
}

// LatticeNode is a step boundary on one or more paths.
type LatticeNode struct {
	Pos int
	// Plain is whether the plain path passes the node. Others may pass it too, with other brackets open.
	Plain bool
	// Out are the node's edges: its own step first, one per bracket that step may show, then one per other reading of
	// the word at Pos. A node merged into another, which no edge reaches, and one at the end of input have none.
	Out []int

	rep  int    // the node this one was merged into, itself if none
	l    *lexer // the state awaiting its step
	open *below // the brackets open on the paths to it
}

// LatticeEdge is the step or steps (Lattice) from node From to node To: the word read as Reading, ReadDefault for the
// node's own step.
type LatticeEdge struct {
	From, To int
	Reading  Reading
	Toks     []Token

	pops     int32 // how many of the brackets open at From the edge closes
	from, to int32 // those it opens and leaves open, in Lattice.opened
	top      uint8 // the innermost bracket left where it closes any, if one is
}

// open is the innermost of the brackets open on a path, and those around it. A stack is pushed once, so two are equal
// where their pointers are.
type open struct {
	kind   bracket
	up     *open
	pushed [square + 1]*open
}

// Place is where a path stands: a node, and the brackets open on that path.
type Place struct {
	Node int
	open *open
}

// Start is the place every path starts at.
func (g *Lattice) Start() Place { return Place{0, &g.bottom} }

// Own is the edge of p's own step.
func (g *Lattice) Own(p Place) int {
	out := g.Nodes[p.Node].Out
	for _, e := range out[1:] {
		x := &g.Edges[e]
		if x.Reading != ReadDefault {
			break
		}
		o := p.open
		for range x.pops {
			o = o.up
		}
		if o.kind == bracket(x.top) {
			return e
		}
	}
	return out[0]
}

// Readings are the edges that read the word at node n otherwise than its own step.
func (g *Lattice) Readings(n int) []int {
	if out := g.Nodes[n].Out; len(out) > 1 && g.Edges[out[1]].Reading != ReadDefault {
		return out[1:]
	}
	return nil
}

// Follow is the place edge e leads to from p.
func (g *Lattice) Follow(p Place, e int) Place {
	x := &g.Edges[e]
	o := p.open
	for range x.pops {
		o = o.up
	}
	for _, k := range g.opened[x.from:x.to] {
		if o.pushed[k] == nil {
			o.pushed[k] = &open{kind: k, up: o}
		}
		o = o.pushed[k]
	}
	return Place{x.To, o}
}

// Step is a place some path stands at, and the edge that first led there from the place at From, which is before it:
// -1 and -1 at the start.
type Step struct {
	Place
	From, Edge int
}

// Places are the places the paths from node 0 stand at, each once, as they are first met: in byte order, the plain
// path's first at a byte.
// shortcut: they multiply with nested readings where nodes do not; only the census and Chart ask for every one.
func (g *Lattice) Places() []Step {
	plain := map[Place]bool{}
	for _, p := range g.plainPath() {
		plain[p] = true
	}
	steps, met := []Step{{g.Start(), -1, -1}}, map[Place]bool{g.Start(): true}
	at := make([][]int, g.Nodes[len(g.Nodes)-1].Pos+1) // the steps to each byte
	at[g.Nodes[0].Pos] = []int{0}
	for p := range at {
		for _, i := range at[p] {
			from := steps[i].Place
			if len(g.Nodes[from.Node].Out) == 0 {
				continue
			}
			for _, e := range append([]int{g.Own(from)}, g.Readings(from.Node)...) {
				to := g.Follow(from, e)
				if met[to] {
					continue
				}
				met[to] = true
				b := &at[g.Nodes[to.Node].Pos]
				if plain[to] {
					*b = slices.Insert(*b, 0, len(steps))
				} else {
					*b = append(*b, len(steps))
				}
				steps = append(steps, Step{to, i, e})
			}
		}
	}
	return steps
}

// plainPath are the plain path's places.
func (g *Lattice) plainPath() []Place {
	ps := []Place{g.Start()}
	for p := ps[0]; len(g.Nodes[p.Node].Out) > 0; {
		p = g.Follow(p, g.Own(p))
		ps = append(ps, p)
	}
	return ps
}

// OnDemand lexes c's source as a token lattice (Lattice), c having lexed none of it yet. Nodes are taken in byte order,
// and those at one byte whose memo keys are equal are merged before either is lexed: that is the memo, keyed by the
// byte, the State, of its open brackets the innermost and their number (Lattice), and the tokens the scanners read
// behind the cursor (keyWindow), and nothing behind the lowest byte still awaited is asked for again. A path off the plain path asks its words' readings as the plain path does, and lexes on
// in its own state until it merges or the input ends, however far: BranchBound bounds only Points. c is not moved.
func (c *Cursor) OnDemand() *Lattice {
	g := &Lattice{}
	var one [1]*below // the backing of under where the step shows one bracket
	root := c.l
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
	edge := func(from, to int, r Reading, toks []Token) *LatticeEdge {
		g.Edges = append(g.Edges, LatticeEdge{From: from, To: to, Reading: r, Toks: toks})
		return &g.Edges[len(g.Edges)-1]
	}
	var belows []below // the backing of the brackets opened, a new one when full, as they are pointed at
	push := func(b *below, ks []bracket) *below {
		for _, k := range ks {
			if len(belows) == cap(belows) {
				belows = make([]below, 0, max(16, 2*cap(belows)))
			}
			belows = append(belows, below{kind: k})
			n := &belows[len(belows)-1]
			if b != nil {
				n.one[0] = b
				n.around = n.one[:]
			}
			b = n
		}
		return b
	}
	add(LatticeNode{Pos: root.pos, Plain: true, l: &root})
	var kept []int // the nodes at the byte taken that merged into no other
	for len(waiting) > 0 {
		p := g.Nodes[waiting[len(waiting)-1]].Pos
		kept = kept[:0]
		for len(waiting) > 0 && g.Nodes[waiting[len(waiting)-1]].Pos == p {
			id := waiting[len(waiting)-1]
			waiting = waiting[:len(waiting)-1]
			n := &g.Nodes[id]
			if k := slices.IndexFunc(kept, func(k int) bool { return sameKey(g.Nodes[k].l, n.l) }); k >= 0 {
				o := &g.Nodes[kept[k]]
				o.open = o.open.merge(n.open)
				n.rep, n.l, n.open = kept[k], nil, nil
				continue
			}
			kept = append(kept, id)
		}
		for _, id := range kept {
			n := g.Nodes[id]
			l := n.l
			g.Nodes[id].l, g.Nodes[id].open = nil, nil
			if l.pos >= len(l.src) {
				continue
			}
			var pre *lexer
			if l.mayBeCandidate() {
				pre = l.fork()
			}
			// under are the brackets the paths have open when the step has closed pops of them, one for each kind that
			// may be innermost, and low their number.
			under, pops, low := append(one[:0], n.open), int32(0), len(l.brackets)
			closed := func() {
				if len(l.brackets) == low-1 {
					under, pops, low = under[0].under(), pops+1, low-1
				}
			}
			k := len(l.toks)
			l.step(scanOne)
			closed()
			// With no other path awaiting a step none can merge with this one, so it needs no node until a word may fork it.
			for pre == nil && n.Plain && len(under) == 1 && len(kept) == 1 && len(waiting) == 0 && l.pos < len(l.src) && !l.mayBeCandidate() {
				l.step(scanOne)
				closed()
			}
			toks := l.toks[k:len(l.toks):len(l.toks)]
			from := len(g.opened)
			g.opened = append(g.opened, l.brackets[low:]...)
			for _, u := range under {
				x := l
				if low > 0 && u.kind != l.brackets[low-1] { // l's below the innermost may be a path's that parted from it
					x = l.fork()
					x.brackets[low-1] = u.kind
				}
				e := edge(id, add(LatticeNode{Pos: l.pos, Plain: n.Plain && x == l, l: x, open: push(u, g.opened[from:])}), ReadDefault, toks)
				if e.pops, e.from, e.to = pops, int32(from), int32(len(g.opened)); pops > 0 && u != nil {
					e.top = uint8(u.kind)
				}
			}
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
				edge(id, add(LatticeNode{Pos: f.pos, l: f, open: n.open}), r, ft)
			}
		}
	}
	// A node's edges are made together, so its Out is a run of the edges' indexes.
	all := make([]int, len(g.Edges))
	for i := range g.Edges {
		e := &g.Edges[i]
		e.To, all[i] = g.rep(e.To), i
		n := &g.Nodes[e.From]
		n.Out = all[i-len(n.Out) : i+1 : i+1]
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

// below is a bracket open on the paths to a node, and those that may be open around it, none for the outermost.
type below struct {
	kind   bracket
	around []*below
	one    [1]*below // the backing of around where it is one
}

// merge is a bracket of a's kind, which is b's, with what may be around either around it.
func (a *below) merge(b *below) *below {
	if a == b {
		return a
	}
	m := a
	for _, x := range b.around {
		if !slices.Contains(m.around, x) {
			m = &below{kind: a.kind, around: append(slices.Clip(m.around), x)}
		}
	}
	return m
}

// outermost is what is around the outermost bracket.
var outermost = []*below{nil}

// under are the brackets that may be innermost once b closes, one of each kind.
func (b *below) under() []*below {
	switch len(b.around) {
	case 0:
		return outermost
	case 1:
		return b.around
	}
	var us []*below
	for _, x := range b.around {
		if i := slices.IndexFunc(us, func(u *below) bool { return u.kind == x.kind }); i >= 0 {
			us[i] = us[i].merge(x)
		} else {
			us = append(us, x)
		}
	}
	return us
}

// Points are the points Branch reports at the plain path's words, read off the lattice: at a plain place where a word
// is read otherwise, each reading's path, followed in its own state until it reaches the plain path or has lexed more
// than BranchBound significant tokens, beside the plain tokens over the same span. An unrejoined reading's Default is
// the plain tokens as many as its own.
func (g *Lattice) Points() []Point {
	plain, index := g.plainPath(), map[Place]int{} // the plain path's places, and each's index into Plain
	i := 0
	for _, p := range plain {
		if index[p] = i; len(g.Nodes[p.Node].Out) > 0 {
			i += len(g.Edges[g.Own(p)].Toks)
		}
	}
	var pts []Point
	for _, at := range plain {
		rs := g.Readings(at.Node)
		if len(rs) == 0 {
			continue
		}
		i := index[at]
		p := Point{Word: g.Plain[i]}
		for _, e := range rs {
			b := Branch{Reading: g.Edges[e].Reading, Toks: slices.Clone(g.Edges[e].Toks)}
			sig := significantCount(b.Toks)
			for m := g.Follow(at, e); ; {
				if j, ok := index[m]; ok {
					b.Rejoined, b.Default = true, slices.Clone(g.Plain[i:j])
					break
				}
				if sig > BranchBound || len(g.Nodes[m.Node].Out) == 0 {
					b.Default = slices.Clone(g.Plain[i:min(len(g.Plain), i+len(b.Toks))])
					break
				}
				own := g.Own(m)
				toks, k := g.Edges[own].Toks, 0
				for ; k < len(toks) && sig <= BranchBound; k++ {
					sig += significantCount(toks[k : k+1])
				}
				b.Toks = append(b.Toks, toks[:k]...)
				if k == len(toks) { // else a run of the plain path's goes on past the bound
					m = g.Follow(m, own)
				}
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

// Diverges reports whether the reading edge e from p, followed in its own state, gives other tokens than p's own step
// and the steps after it, before the two paths meet at a place or end.
func (g *Lattice) Diverges(p Place, e int) bool {
	o := g.Own(p)
	ta, tb := slices.Clone(g.Edges[e].Toks), slices.Clone(g.Edges[o].Toks)
	a, b, same := g.Follow(p, e), g.Follow(p, o), 0
	for {
		k := min(len(ta), len(tb))
		if !slices.Equal(ta[same:k], tb[same:k]) {
			return true
		}
		same = k
		pa, pb := g.Nodes[a.Node].Pos, g.Nodes[b.Node].Pos
		enda, endb := len(g.Nodes[a.Node].Out) == 0, len(g.Nodes[b.Node].Out) == 0
		if a == b || enda && endb {
			return len(ta) != len(tb)
		}
		if !enda && (pa <= pb || endb) {
			x := g.Own(a)
			ta, a = append(ta, g.Edges[x].Toks...), g.Follow(a, x)
		}
		if !endb && (pb <= pa || enda) {
			x := g.Own(b)
			tb, b = append(tb, g.Edges[x].Toks...), g.Follow(b, x)
		}
	}
}

// InReading counts the words off the plain path, inside another word's reading, that some reading lexes otherwise
// (Diverges).
func (g *Lattice) InReading() int {
	plain := map[Place]bool{}
	for _, p := range g.plainPath() {
		plain[p] = true
	}
	n := 0
	for _, s := range g.Places() {
		if !plain[s.Place] && slices.ContainsFunc(g.Readings(s.Node), func(e int) bool { return g.Diverges(s.Place, e) }) {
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
// equal to a missing one, as State.Equal compares them, but by type, with nothing copied or boxed. Of the open brackets
// only the innermost and their number are compared: a scanner reads no other until the innermost closes, and the
// lattice keeps the rest apart (Lattice). A scanner that reads further down must compare more here.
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
		a.inSubAttrs == b.inSubAttrs && a.sawAttrColon == b.sawAttrColon && a.attrArgDepth == b.attrArgDepth &&
		a.sawLabelWord == b.sawLabelWord && a.useHead == b.useHead && a.signatures == b.signatures &&
		a.noApostropheSeparator == b.noApostropheSeparator && a.typed == b.typed &&
		a.pendingVersionMajor == b.pendingVersionMajor && a.pendingPragma == b.pendingPragma &&
		a.sawFormatWord == b.sawFormatWord && a.pendingFormat == b.pendingFormat && a.inFormat == b.inFormat &&
		a.constState == b.constState && a.constDepth == b.constDepth && a.constKey == b.constKey &&
		a.constLexical == b.constLexical && a.branch == b.branch && a.listSlot == b.listSlot &&
		slices.Equal(a.barewordOps, b.barewordOps) && slices.Equal(a.pragmaScopes, b.pragmaScopes) &&
		sameTop(a.brackets, b.brackets) && slices.Equal(a.lexSubs, b.lexSubs) &&
		slices.Equal(a.lexSubBodies, b.lexSubBodies) && slices.Equal(a.packages, b.packages) &&
		slices.EqualFunc(a.pending, b.pending, func(x, y pendingHeredoc) bool {
			return bytes.Equal(x.term, y.term) && x.indent == y.indent && x.openPos == y.openPos
		}) &&
		slices.Equal(a.keyWindow(), b.keyWindow()) && sameDecls(a.constSubs, b.constSubs) && sameDecls(a.subs, b.subs)
}

// sameTop reports whether as many brackets are open in a as in b, and the innermost are of one kind.
func sameTop(a, b []bracket) bool {
	return len(a) == len(b) && (len(a) == 0 || a[len(a)-1] == b[len(b)-1])
}

// sameDecls compares two declared-subs sets by content, without walking one two forks still share.
func sameDecls(a, b map[string]bool) bool {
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
// and no `x` unless it may run on past the word bytes (`::`, `'`, or a UTF-8 identifier byte).
func (l *lexer) mayBeCandidate() bool {
	if l.pos >= len(l.src) || l.expect == XOperator || l.expect == XPostDeref || l.globStar || l.sawAttrColon || l.attrArgDepth > 0 {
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
	return !perlKeywords[string(l.src[l.pos:e])] && string(l.src[l.pos:e]) != "x"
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
