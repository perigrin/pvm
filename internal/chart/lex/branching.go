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
	var forks []int
	for _, n := range g.Nodes {
		for _, e := range n.Out[min(1, len(n.Out)):] {
			if diverges(g, e) {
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
	p := Path{Stream: s, Edges: make([]int, len(s.Tokens)), Unmapped: unmapped}
	for k := range p.Edges {
		p.Edges[k] = k
	}
	return Linear(s), s.Raw, []Path{p}
}

// shifted is a copy of ts n bytes on.
func shifted(ts []lexer.Token, n int) []lexer.Token {
	out := slices.Clone(ts)
	for i := range out {
		out[i].Start, out[i].End = out[i].Start+n, out[i].End+n
	}
	return out
}

// diverges reports whether the reading edge e, followed in its own state, gives other tokens than its node's own step
// and the steps after it, before the two paths meet at a node or end.
func diverges(g *lexer.Lattice, e int) bool {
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
	walks := [][]int{plain}
	for _, e := range forks { // every fork leaves a plain node: readings are asked only there
		k := step[g.Edges[e].From]
		walks = append(walks, append(append(slices.Clone(plain[:k]), e), own(g.Edges[e].To)...))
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

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
