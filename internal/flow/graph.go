// ABOUTME: Where the versions of a place meet: the dominators of the blocks, and the blocks that need a version of
// ABOUTME: their own. With them a place costs something only where something writes it.

package flow

import (
	"slices"
	"sort"
)

// graph is what the edges between a program's blocks say, whichever of them are taken.
type graph struct {
	// over is the block that each way into a block leads through last, or none.
	over []blockID
	// meets is, for each block, those where what is written in it meets what is written elsewhere.
	meets [][]blockID
	// Of the tree that over makes, first and last are the numbers of a block and of the last one under it, and root is
	// the block at the top.
	first, last []int32
	root        []blockID
	// seen is, for each block, which of the searches that meeting was asked for found it last.
	seen   []int32
	search int32
}

// graphOf works out the graph of blocks. A block that nothing leads to has nothing over it.
func graphOf(blocks []block) *graph {
	g := &graph{over: make([]blockID, len(blocks)), meets: make([][]blockID, len(blocks)), seen: make([]int32, len(blocks)),
		first: make([]int32, len(blocks)), last: make([]int32, len(blocks)), root: make([]blockID, len(blocks))}
	next := make([][]blockID, len(blocks))
	for b := range blocks {
		g.over[b] = none
		for _, e := range blocks[b].preds {
			next[e.from] = append(next[e.from], blockID(b))
		}
	}
	// The blocks from which each edge that is no loop's goes to a later one.
	at := make([]int32, len(blocks)) // 1 and up; 0 is not seen
	order := make([]blockID, 0, len(blocks))
	type visit struct {
		b blockID
		i int
	}
	for b := range blocks {
		if at[b] != 0 || !blocks[b].entry {
			continue
		}
		at[b] = -1
		stack := []visit{{b: blockID(b)}}
		for len(stack) > 0 {
			v := &stack[len(stack)-1]
			if v.i < len(next[v.b]) {
				to := next[v.b][v.i]
				v.i++
				if at[to] == 0 {
					at[to] = -1
					stack = append(stack, visit{b: to})
				}
				continue
			}
			order = append(order, v.b)
			stack = stack[:len(stack)-1]
		}
	}
	slices.Reverse(order)
	for i, b := range order {
		at[b] = int32(i + 1)
	}
	// An entry is under nothing, and so is what several lead to.
	common := func(a, b blockID) blockID {
		for a != b {
			if a == none || b == none {
				return none
			}
			if at[a] > at[b] {
				a = g.over[a]
			} else {
				b = g.over[b]
			}
		}
		return a
	}
	done := make([]bool, len(blocks))
	for changed := true; changed; {
		changed = false
		for _, b := range order {
			if blocks[b].entry {
				done[b] = true
				continue
			}
			over, first := blockID(none), true
			for _, e := range blocks[b].preds {
				if at[e.from] == 0 || !done[e.from] {
					continue
				}
				if first {
					over, first = e.from, false
				} else {
					over = common(over, e.from)
				}
			}
			if !done[b] || over != g.over[b] {
				done[b], g.over[b], changed = true, over, true
			}
		}
	}
	for _, b := range order {
		if len(blocks[b].preds) < 2 && !blocks[b].entry {
			continue
		}
		for _, e := range blocks[b].preds {
			if at[e.from] == 0 {
				continue
			}
			for f := e.from; f != none && f != g.over[b]; f = g.over[f] {
				if !slices.Contains(g.meets[f], b) {
					g.meets[f] = append(g.meets[f], b)
				}
			}
		}
	}
	for b := range blocks {
		if at[b] == 0 {
			order = append(order, blockID(b))
		}
	}
	size, next2 := make([]int32, len(blocks)), make([]int32, len(blocks))
	for _, b := range slices.Backward(order) {
		if size[b]++; g.over[b] != none {
			size[g.over[b]] += size[b]
		}
	}
	top := int32(0)
	for _, b := range order {
		from := &top
		if g.root[b] = b; g.over[b] != none {
			from, g.root[b] = &next2[g.over[b]], g.root[g.over[b]]
		}
		g.first[b], g.last[b] = *from, *from+size[b]-1
		*from += size[b]
		next2[b] = g.first[b] + 1
	}
	return g
}

// marks are blocks of which one is looked for that is over another: in the order of graph.first, each with the one of
// them that is next over it.
type marks struct {
	at []blockID
	up []int32
}

func (g *graph) mark(blocks []blockID) *marks {
	slices.SortFunc(blocks, func(a, b blockID) int { return int(g.first[a] - g.first[b]) })
	m := &marks{at: slices.Compact(blocks)}
	m.up = make([]int32, len(m.at))
	for i, b := range m.at {
		over := int32(i) - 1
		for over >= 0 && g.last[m.at[over]] < g.first[b] {
			over = m.up[over]
		}
		m.up[i] = over
	}
	return m
}

// above is the last of m that each way to b leads through before it, or the first block of all those.
func (g *graph) above(m *marks, b blockID) blockID {
	i := int32(sort.Search(len(m.at), func(i int) bool { return g.first[m.at[i]] >= g.first[b] })) - 1
	for i >= 0 && g.last[m.at[i]] < g.first[b] {
		i = m.up[i]
	}
	if i < 0 {
		return g.root[b]
	}
	return m.at[i]
}

// meeting is the blocks where a version has to be made of what is written in from, and those of proved, in order. That of
// two sets together is what both have, so that the operations which many places share are gone through once.
func (g *graph) meeting(from, proved []blockID) []blockID {
	g.search++
	var found []blockID
	for _, b := range proved {
		if g.seen[b] != g.search {
			g.seen[b] = g.search
			found = append(found, b)
		}
	}
	from = append(from, proved...)
	for len(from) > 0 {
		b := from[len(from)-1]
		from = from[:len(from)-1]
		for _, m := range g.meets[b] {
			if g.seen[m] != g.search {
				g.seen[m] = g.search
				found = append(found, m)
				from = append(from, m)
			}
		}
	}
	slices.Sort(found)
	return found
}
