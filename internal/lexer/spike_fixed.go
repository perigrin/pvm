// ABOUTME: SPIKE (throwaway, never merged): fork-and-rejoin with the bea2 review's two fixes.
// ABOUTME: Forks copy only a bounded tail of the token history; rejoin verification stops at a statement boundary.

package lexer

import "slices"

// historyBehind is how many significant tokens of history a shared-prefix
// fork copies: twice rejoinBehind, extended over a run of `x` words, which
// endsTerm reads back through without limit.
const historyBehind = 2 * rejoinBehind

// historyTail is the index in toks a fork's copied history starts at. In
// typed mode with a `[` open, containerTypeSigil walks back to balance it
// with no bound, so the whole history is kept there.
func (l *lexer) historyTail() int {
	if l.typed && l.openSquares > 0 {
		return 0
	}
	i := tail(l.toks, historyBehind)
	for i > 0 {
		j := l.significantBefore(i)
		if j < 0 || l.toks[j].Kind != Word || string(l.src[l.toks[j].Start:l.toks[j].End]) != "x" {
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

// ForkShared is Fork without the quadratic copy: the fork carries a copy of
// the history's tail, not of the whole token slice, so its Tokens are that
// tail and what it lexes after it.
func (c *Cursor) ForkShared(at int, r Reading) *Cursor {
	f := &Cursor{State{c.l}.Clone().l}
	f.l.src, f.l.pos, f.l.peekEnd = c.l.src, c.l.pos, c.l.peekEnd
	f.l.toks = slices.Clone(c.l.toks[c.l.historyTail():])
	if r != ReadDefault {
		f.l.branch = branch{at: at, as: r}
	}
	return f
}

// BranchFixed is Branch with followFixed.
func (c *Cursor) BranchFixed(word Token) (Point, bool) {
	if !c.Candidate(word) {
		return Point{}, false
	}
	p := Point{Word: word}
	for _, r := range []Reading{ReadOperator, ReadList, ReadBlock} {
		if r == ReadBlock && !c.braceAfter(word) {
			continue
		}
		if b := c.followFixed(word.Start, r); !b.Rejoined || !slices.Equal(b.Toks, b.Default) {
			p.Branches = append(p.Branches, b)
		}
	}
	return p, len(p.Branches) > 0
}

// followFixed is follow over shared-prefix forks, verifying a candidate
// rejoin with sameToBoundary rather than sameToEnd.
func (c *Cursor) followFixed(at int, r Reading) Branch {
	f, d := c.ForkShared(at, r), c.ForkShared(at, ReadDefault)
	k := len(f.l.toks)
	b := Branch{Reading: r}
	for {
		if len(f.l.toks) > k && len(d.l.toks) > k && f.Rejoins(d, rejoinBehind) &&
			(slices.Equal(f.l.toks[k:], d.l.toks[k:]) || f.sameToBoundary(d)) {
			b.Rejoined = true
			break
		}
		if significantCount(f.l.toks[k:]) > BranchBound || significantCount(d.l.toks[k:]) > BranchBound {
			break
		}
		fs, ds := true, true
		switch {
		case f.Pos() < d.Pos():
			fs = f.Step()
		case d.Pos() < f.Pos():
			ds = d.Step()
		default:
			fs, ds = f.Step(), d.Step()
		}
		if !fs || !ds {
			break
		}
	}
	b.Toks, b.Default = slices.Clone(f.l.toks[k:]), slices.Clone(d.l.toks[k:])
	return b
}

// sameToBoundary is sameToEnd stopped at the first statement boundary (a
// checkpoint-safe `;` or block `}`) where the two have equal states and
// equal tokens since they started: past it nothing a scanner reads differs,
// so the rest of the input lexes alike. Tokens that differ at a common
// position mean the rest differs too.
func (c *Cursor) sameToBoundary(o *Cursor) bool {
	x, y := c.ForkShared(-1, ReadDefault), o.ForkShared(-1, ReadDefault)
	kx, ky := len(x.l.toks), len(y.l.toks)
	// cx, cy: how far the two token runs are already known equal, so each
	// aligned position compares only what was lexed since the last one.
	cx, cy := kx, ky
	for {
		if x.l.pos == y.l.pos {
			if !slices.Equal(x.l.toks[cx:], y.l.toks[cy:]) {
				return false
			}
			cx, cy = len(x.l.toks), len(y.l.toks)
			if len(x.l.toks) > kx && x.l.atCheckpoint() && y.l.atCheckpoint() && (State{x.l}).Equal(State{y.l}) {
				return true
			}
		}
		xs, ys := true, true
		switch {
		case x.Pos() < y.Pos():
			xs = x.Step()
		case y.Pos() < x.Pos():
			ys = y.Step()
		default:
			xs, ys = x.Step(), y.Step()
		}
		if !xs || !ys {
			for x.Step() {
			}
			for y.Step() {
			}
			return slices.Equal(x.l.toks[kx:], y.l.toks[ky:])
		}
	}
}
