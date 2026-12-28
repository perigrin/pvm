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
	start = start.WithFeatures(&hook{src: src[bom:], bom: bom})
	if !opt.Branching {
		return linearChart(lexFile(src, tt))
	}
	if toks, plain := lexer.NewCursor(src[bom:], start).PlainUnlessCandidate(); plain {
		return linearChart(Map(src, shifted(toks, bom), tt)) // plain mode: no word a declaration could read otherwise
	}
	g := onDemand(lexer.NewCursor(src[bom:], start))
	var forks []int
	for _, n := range g.Nodes {
		for _, e := range n.Out[min(1, len(n.Out)):] {
			if g.Diverges(e) {
				forks = append(forks, e)
			}
		}
	}
	if len(forks) == 0 {
		return linearChart(Map(src, shifted(g.Plain, bom), tt))
	}
	return branchedChart(src, bom, tt, g, forks)
}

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
func branchedChart(src []byte, bom int, tt *grammar.TokenTable, g *lexer.Lattice, forks []int) (*Lattice[None], []lexer.Token, []Path) {
	own := func(n int) (es []int) {
		for ; len(g.Nodes[n].Out) > 0; n = g.Edges[g.Nodes[n].Out[0]].To {
			es = append(es, g.Nodes[n].Out[0])
		}
		return es
	}
	plain := own(0)
	step := map[int]int{} // a plain node's step's index in plain
	for k, e := range plain {
		step[g.Edges[e].From] = k
	}
	parent := map[int]int{} // a node off the plain path's first edge in, in creation order
	for e := len(g.Edges) - 1; e >= 0; e-- {
		if to := g.Edges[e].To; !g.Nodes[to].Plain {
			parent[to] = e
		}
	}
	// route is the edges from node 0 to n: the plain lex to a plain node, else the route to its first edge in, then it.
	var route func(n int) []int
	route = func(n int) []int {
		if g.Nodes[n].Plain {
			return slices.Clone(plain[:step[n]])
		}
		e := parent[n]
		return append(route(g.Edges[e].From), e)
	}
	walks := [][]int{plain}
	for _, e := range forks {
		walks = append(walks, append(append(route(g.Edges[e].From), e), own(g.Edges[e].To)...))
	}

	var raw []lexer.Token
	base := map[int]int{} // a lattice edge's first token's index in raw
	// A node's key is the lattice node after its token's step, or len(g.Nodes) and its token's index in raw where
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
			ts := g.Edges[e].Toks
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
				key = append(key, len(g.Nodes)+b+j)
				if j == last {
					key[len(key)-1] = g.Edges[e].To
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

// Choices is src's lattice of words (lexer.Words), lexed as Path and Changes ask for it, from which Path takes one path
// by the reading decided at each branch point. It is for one goroutine.
type Choices struct {
	hook    // src's bytes past its byte order mark, and the hints they are lexed under
	decoded bool
	file    []byte
	tt      *grammar.TokenTable
	words   *lexer.Words  // nil for a file lexed in plain mode
	plain   []lexer.Token // plain mode's tokens, where words is nil

	Guess func(at int) lexer.Reading // the reading Path starts the word at byte at with while it is not decided, if set
	Stop  *Stop                      // what Path asks as it walks, if set
}

// Point is a branch point on a path: the lattice node where the word's readings part, the byte the word starts at,
// the readings that lex otherwise than the node's own step, and the one of them the path takes, ReadDefault for that step.
// Prefix is a prefix keyword, read as the prefix of the sub after it, which the word before it makes an indirect object's
// class if nothing declares that word: the token map's to read, as ReadList for the class, with node -1 where the lexer's
// readings of it do not part.
type Point struct {
	Node, Byte int
	Readings   []lexer.Reading
	Taken      lexer.Reading
	Prefix     bool
}

// LexChoices is src's Choices (decoded as Chart's) under hints: a file with no word a declaration could read otherwise
// is lexed in plain mode, as Chart lexes it, and any other as it is asked.
func LexChoices(src []byte, decoded bool, tt *grammar.TokenTable, hints ...Hint) *Choices {
	start, bom := lexer.StartState(), BOM(src)
	if decoded {
		start, bom = lexer.StartStateUTF8(), 0
	}
	c := &Choices{hook: hook{src[bom:], bom, hints, tt}, decoded: decoded, file: src, tt: tt}
	start = c.hook.from(start)
	if toks, plain := lexer.NewCursor(c.src, start).PlainUnlessCandidate(); plain {
		c.plain = toks
		return c
	}
	c.words = lexer.NewCursor(c.src, start).Words()
	return c
}

// Under is c's source lexed again under hints.
func (c *Choices) Under(hints ...Hint) *Choices { return LexChoices(c.file, c.decoded, c.tt, hints...) }

// Path is the path from the lattice's first node that takes, at each word dec decides, by its byte, the edge of its
// reading where that lexes otherwise than the node's own step, and the node's own step everywhere else, mapped as a stream;
// and the points on it, in byte order. With dec empty it is the plain lex's path.
// A path with a decision lets go of what c holds beside it (lexer.Words.Keep), so ask Changes only of the last path's
// points, and what an earlier path lexed is lexed again if one returns to it.
// hints are those c was lexed under and any since that turn neither signatures nor class on or off (Retold).
func (c *Choices) Path(dec map[int]lexer.Reading, hints ...Hint) (Path, []Point) {
	if c.words == nil {
		p := linearPath(Map(c.file, shifted(c.plain, c.bom), c.tt, hints...))
		return p, nil
	}
	n, ts := c.words.Start()
	toks := slices.Clone(ts)
	var pts []Point
	on := map[int]lexer.Reading{}
	for n != lexer.End {
		c.Stop.Step(1)
		var rs []lexer.Reading
		r, at := lexer.ReadDefault, c.words.Pos(n)+c.bom
		for _, x := range []lexer.Reading{lexer.ReadOperator, lexer.ReadList, lexer.ReadBlock} {
			if c.words.Diverges(n, x) {
				rs = append(rs, x)
			}
		}
		if len(rs) > 0 {
			want, decided := dec[at]
			if !decided && c.Guess != nil {
				want = c.Guess(at)
			}
			if slices.Contains(rs, want) {
				r = want
			}
			pts = append(pts, Point{Node: n, Byte: at, Readings: rs, Taken: r})
		}
		on[n] = r
		n, ts = c.words.Edge(n, r)
		toks = append(toks, ts...)
	}
	if len(dec) > 0 { // the plain path's side readings are held until a decision, no more than one walk's
		c.words.Keep(on)
	}
	if c.bom != 0 {
		toks = shifted(toks, c.bom)
	}
	c.Stop.Ask()
	class := func(at int) bool { return dec[at] == lexer.ReadList }
	s, unmapped := mapTokens(c.file, toks, c.tt, nil, false, hints, class)
	for _, at := range s.unsure {
		i, found := slices.BinarySearchFunc(pts, at, func(p Point, at int) int { return p.Byte - at })
		if !found {
			pts = slices.Insert(pts, i, Point{Node: -1, Byte: at})
		}
		pts[i].Prefix = true
	}
	return linearPath(s, unmapped), pts
}

// Changes reports whether deciding r at point n takes another edge from n than its own step.
func (c *Choices) Changes(n int, r lexer.Reading) bool { return n >= 0 && c.words.Diverges(n, r) }

// Size is how many nodes of the lattice have been met, and how many tokens the edges asked for hold (lexer.Words.Size).
func (c *Choices) Size() (nodes, toks int) {
	if c.words == nil {
		return 0, len(c.plain)
	}
	return c.words.Size()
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
