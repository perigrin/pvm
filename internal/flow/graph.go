// ABOUTME: Where the versions of a place meet: the dominators of the blocks, and the blocks that need a version of
// ABOUTME: their own. With them a place costs something only where something writes it.

package flow

import "slices"

// graph is what the edges between a program's blocks say, whichever of them are taken.
type graph struct {
	// over is the block that each way into a block leads through last, or none.
	over []blockID
	// meets is, for each block, those where what is written in it meets what is written elsewhere.
	meets [][]blockID
}

// graphOf works out the graph of blocks. A block that nothing leads to has nothing over it.
func graphOf(blocks []block) *graph {
	g := &graph{over: make([]blockID, len(blocks)), meets: make([][]blockID, len(blocks))}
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
	return g
}

// meeting adds to found each block where a version has to be made of what is written in from, and is them all.
func (g *graph) meeting(from []blockID, found map[blockID]bool) map[blockID]bool {
	for len(from) > 0 {
		b := from[len(from)-1]
		from = from[:len(from)-1]
		for _, m := range g.meets[b] {
			if !found[m] {
				found[m] = true
				from = append(from, m)
			}
		}
	}
	return found
}
