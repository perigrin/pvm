// ABOUTME: The chart's lattice behind an option: linear by default, else lexed on demand, a path per reading that differs.
// ABOUTME: Each path is mapped as a stream of its own; a node sits at the end of the significant token before it.

package lex

import (
	"cmp"
	"slices"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/lexer"
)

// Options are the chart lattice's switches. The zero value is the linear lattice of Lex's stream.
type Options struct {
	// Branching lexes the file on demand (lexer.Cursor.OnDemand), so each reading a declaration could give a word is
	// a path wherever it lexes the bytes after the word otherwise than the plain lex does. A file with no word a
	// declaration could read otherwise is lexed in plain mode, by the plain lexer alone; one where no reading lexes
	// otherwise has the linear lattice too.
	Branching bool
}

// Path is one path through a chart lattice from its first node to its last: the linear stream its tokens make, mapped
// as a stream of its own, the lattice edge each of its tokens is, and the byte of its first token no class admits, or
// -1.
type Path struct {
	Stream   *Stream
	Edges    []int
	Unmapped int
}

// Chart is src's lattice as the chart reads it, the raw tokens its edges' Index reads, and its paths, the plain lex's
// first. decoded is whether src is a source Decode decoded from UTF-16, lexed with use utf8 on from byte 0.
//
// With opt off, or where no reading of a word lexes src otherwise than the plain lex, it is Lex's (LexDecoded's)
// stream as Linear's lattice, Raw that stream's, and that stream its one path. A file with no word a declaration could
// read otherwise (lexer.Cursor.PlainUnlessCandidate) is lexed in plain mode, by the plain lexer alone and never on
// demand. Else every path is a token sequence the
// lattice lexed on demand holds, from byte 0 to the end of input: the plain path, and for each reading that lexes
// otherwise than its node's own step before the two meet again, a path to that node, the reading, and its own steps on
// to the end. Each is mapped as a stream of its own (Map). A node is the end of the significant token before it, so
// readings that end a token at different bytes end it on different nodes; every path ends on the last node.
func Chart(src []byte, decoded bool, tt *grammar.TokenTable, opt Options) (*Lattice[None], []lexer.Token, []Path) {
	lexFile, start, bom := Lex, lexer.StartState(), BOM(src)
	if decoded {
		lexFile, start, bom = LexDecoded, lexer.StartStateUTF8(), 0
	}
	if !opt.Branching {
		return linearChart(lexFile(src, tt))
	}
	if toks, plain := lexer.NewCursor(src[bom:], start).PlainUnlessCandidate(); plain {
		return linearChart(Map(src, shifted(toks, bom), tt)) // plain mode: no word a declaration could read otherwise
	}
	g := onDemand(lexer.NewCursor(src[bom:], start))
	var forks []fork
	places := g.Places()
	for i, p := range places {
		for _, e := range g.Readings(p.Node) {
			if g.Diverges(p.Place, e) {
				forks = append(forks, fork{i, e})
			}
		}
	}
	if len(forks) == 0 {
		return linearChart(Map(src, shifted(g.Plain, bom), tt))
	}
	return branchedChart(src, bom, tt, g, places, forks)
}

// fork is an edge from a place, by the place's index.
type fork struct{ place, edge int }

// onDemand is the on-demand lex Chart runs on a file with a candidate word; a variable so a test can see it is not run.
var onDemand = (*lexer.Cursor).OnDemand

// linearChart is s, whose first unmapped token is at byte unmapped, as a chart: Linear's lattice and one path.
func linearChart(s *Stream, unmapped int) (*Lattice[None], []lexer.Token, []Path) {
	return Linear(s), s.Raw, []Path{linearPath(s, unmapped)}
}

// shifted is a copy of ts n bytes on.
func shifted(ts []lexer.Token, n int) []lexer.Token {
	out := slices.Clone(ts)
	for i := range out {
		out[i].Start, out[i].End = out[i].Start+n, out[i].End+n
	}
	return out
}

// branchedChart is the chart of g, src's lattice lexed on demand bom bytes into src, whose readings forks lex otherwise
// than their nodes' own steps (Chart).
func branchedChart(src []byte, bom int, tt *grammar.TokenTable, g *lexer.Lattice, places []lexer.Step, forks []fork) (*Lattice[None], []lexer.Token, []Path) {
	num := make(map[lexer.Place]int, len(places)) // a place's index
	for i, p := range places {
		num[p.Place] = i
	}
	own := func(i int) (es []fork) {
		for p := places[i].Place; len(g.Nodes[p.Node].Out) > 0; {
			e := g.Own(p)
			es = append(es, fork{num[p], e})
			p = g.Follow(p, e)
		}
		return es
	}
	plain := own(0)
	step := map[int]int{} // a plain place's step's index in plain
	for k, f := range plain {
		step[f.place] = k
	}
	// route is the edges to place i: the plain lex to a plain place, else the route to the one it was first met from,
	// then the edge from there.
	var route func(i int) []fork
	route = func(i int) []fork {
		if k, ok := step[i]; ok {
			return slices.Clone(plain[:k])
		}
		return append(route(places[i].From), fork{places[i].From, places[i].Edge})
	}
	walks := [][]fork{plain}
	for _, f := range forks {
		walks = append(walks, append(append(route(f.place), f), own(num[g.Follow(places[f.place].Place, f.edge)])...))
	}

	var raw []lexer.Token
	base := map[fork]int{} // an edge's first token's index in raw, by the place it is taken from
	// A node's key is the place after its token's step, or len(places) and its token's index in raw where
	// another significant token follows in the step, or final after a path's last token; and its offset, which is
	// that token's end. The last node's offset is the furthest a path's last token ends.
	const final = -1
	nodeOf := map[[2]int]int{{0, 0}: 0}
	offsets, order := []int{0}, []int{0}
	node := func(key, offset int) int {
		k := [2]int{key, offset}
		if key == final {
			k[1] = 0
		}
		n, ok := nodeOf[k]
		if !ok {
			n = len(offsets)
			nodeOf[k] = n
			offsets, order = append(offsets, offset), append(order, n)
		}
		offsets[n] = max(offsets[n], offset)
		return n
	}
	type edgeKey struct{ from, to, index, set int }
	edgeOf := map[edgeKey]int{}
	var edges []Edge
	paths := make([]Path, len(walks))
	for w, walk := range walks {
		var toks []lexer.Token
		var index, key []int // each token's index in raw, and the key of the node after it
		for _, e := range walk {
			ts := g.Edges[e.edge].Toks
			b, ok := base[e]
			if !ok {
				b = len(raw)
				base[e] = b
				raw = append(raw, shifted(ts, bom)...)
			}
			last := len(ts) - 1
			for last >= 0 && lexer.IsTrivia(ts[last].Kind) {
				last--
			}
			for j := range ts {
				toks, index = append(toks, raw[b+j]), append(index, b+j)
				key = append(key, len(places)+b+j)
				if j == last {
					key[len(key)-1] = num[g.Follow(places[e.place].Place, e.edge)]
				}
			}
		}
		s, unmapped := Map(src, toks, tt)
		p := Path{Stream: s, Unmapped: unmapped}
		from := 0
		for k, t := range s.Tokens {
			at := key[t.Index]
			if k == len(s.Tokens)-1 {
				at = final
			}
			to := node(at, toks[t.Index].End)
			ek := edgeKey{from, to, index[t.Index], t.TerminalSet}
			id, ok := edgeOf[ek]
			if !ok {
				id = len(edges)
				edgeOf[ek] = id
				edges = append(edges, Edge{From: from, To: to, Token: Token{Index: ek.index, TerminalSet: ek.set}})
			}
			p.Edges = append(p.Edges, id)
			from = to
		}
		paths[w] = p
	}
	// Number the nodes by offset, the last node last, so every edge runs forward.
	last := nodeOf[[2]int{final, 0}]
	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Or(cmp.Compare(boolInt(a == last), boolInt(b == last)), cmp.Compare(offsets[a], offsets[b]))
	})
	renum := make([]int, len(order))
	l := &Lattice[None]{Nodes: make([]Node[None], len(order))}
	for i, n := range order {
		renum[n] = i
		l.Nodes[i] = Node[None]{Offset: offsets[n]}
	}
	for _, e := range edges {
		e.From, e.To = renum[e.From], renum[e.To]
		if e.From >= e.To {
			panic("lex: an on-demand lattice edge runs backward")
		}
		l.Edges = append(l.Edges, e)
	}
	return l, raw, paths
}

// Choices is src's lattice lexed on demand, as Chart lexes it with its option on, from which Path takes one path by
// the reading decided at each branch point.
type Choices struct {
	src      []byte
	bom      int
	tt       *grammar.TokenTable
	g        *lexer.Lattice // nil for a file lexed in plain mode
	plain    []lexer.Token  // plain mode's tokens, where g is nil
	diverges map[openEdge]bool
	points   map[int]lexer.Place // the places of the points on the path last taken, by node
}

// openEdge is a reading's edge from a place.
type openEdge struct {
	from lexer.Place
	edge int
}

// Point is a branch point on a path: the lattice node where the word's readings part, the byte the word starts at,
// and the readings that lex otherwise than the node's own step.
type Point struct {
	Node, Byte int
	Readings   []lexer.Reading
}

// LexChoices lexes src as Chart does with its option on (decoded as Chart's), once: a file with no word a declaration
// could read otherwise in plain mode, any other on demand.
func LexChoices(src []byte, decoded bool, tt *grammar.TokenTable) *Choices {
	start, bom := lexer.StartState(), BOM(src)
	if decoded {
		start, bom = lexer.StartStateUTF8(), 0
	}
	c := &Choices{src: src, bom: bom, tt: tt, diverges: map[openEdge]bool{}, points: map[int]lexer.Place{}}
	if toks, plain := lexer.NewCursor(src[bom:], start).PlainUnlessCandidate(); plain {
		c.plain = toks
		return c
	}
	c.g = onDemand(lexer.NewCursor(src[bom:], start))
	return c
}

// Path is the path from the lattice's first node that takes, at each node dec decides, the edge of its reading where
// that reading lexes otherwise than the node's own step, and the node's own step everywhere else, mapped as a stream;
// and the points on it, in byte order. With dec empty it is the plain lex's path.
func (c *Choices) Path(dec map[int]lexer.Reading, hints ...Hint) (Path, []Point) {
	if c.g == nil {
		p := linearPath(Map(c.src, shifted(c.plain, c.bom), c.tt, hints...))
		return p, nil
	}
	toks := make([]lexer.Token, 0, len(c.g.Plain))
	var pts []Point
	for p := c.g.Start(); len(c.g.Nodes[p.Node].Out) > 0; {
		e := c.edge(p, dec[p.Node])
		if rs := c.readings(p); len(rs) > 0 {
			c.points[p.Node] = p
			pts = append(pts, Point{Node: p.Node, Byte: c.g.Nodes[p.Node].Pos + c.bom, Readings: rs})
		}
		toks = append(toks, c.g.Edges[e].Toks...)
		p = c.g.Follow(p, e)
	}
	if c.bom != 0 {
		toks = shifted(toks, c.bom)
	}
	return linearPath(Map(c.src, toks, c.tt, hints...)), pts
}

// Changes reports whether deciding r at point n, on the path last taken, takes another edge from n than its own step.
func (c *Choices) Changes(n int, r lexer.Reading) bool {
	p := c.points[n]
	return c.edge(p, r) != c.g.Own(p)
}

// edge is the edge Path takes from p where r is decided there: r's, where it lexes otherwise than p's own step, else
// p's own step.
func (c *Choices) edge(p lexer.Place, r lexer.Reading) int {
	for _, e := range c.g.Readings(p.Node) {
		if c.g.Edges[e].Reading == r && c.diverge(p, e) {
			return e
		}
	}
	return c.g.Own(p)
}

// readings are the readings of the word at p that lex otherwise than its own step.
func (c *Choices) readings(p lexer.Place) []lexer.Reading {
	var rs []lexer.Reading
	for _, e := range c.g.Readings(p.Node) {
		if c.diverge(p, e) {
			rs = append(rs, c.g.Edges[e].Reading)
		}
	}
	return rs
}

func (c *Choices) diverge(p lexer.Place, e int) bool {
	k := openEdge{p, e}
	d, ok := c.diverges[k]
	if !ok {
		d = c.g.Diverges(p, e)
		c.diverges[k] = d
	}
	return d
}

// linearPath is s, whose first unmapped token is at byte unmapped, as one path: edge k its token k.
func linearPath(s *Stream, unmapped int) Path {
	p := Path{Stream: s, Edges: make([]int, len(s.Tokens)), Unmapped: unmapped}
	for k := range p.Edges {
		p.Edges[k] = k
	}
	return p
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
