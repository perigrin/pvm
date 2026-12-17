// ABOUTME: A branching lattice's branches, each a linear stream of its own, and the forest's projection onto one.
// ABOUTME: Parse's stages after Build read a branching lattice branch by branch: resolve, ChartRefusal and SubjectFacts.

package forest

import (
	"cmp"
	"errors"
	"slices"
	"strings"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
	"tamarou.com/pvm/internal/lexer"
)

// Branch is one path through a lattice from its first node to its last: Stream is the linear stream its tokens make,
// with the features and heredoc bodies its own lex gives them, and Edges is the lattice edge each of its tokens is,
// in order.
type Branch struct {
	Stream *lex.Stream
	Edges  []int
}

// project is f's derivations along b, a branch of l, f's lattice, as a forest of b's own linear lattice: every node a
// derivation whose leaves are all b's edges reaches from the root, numbered afresh, its span moved onto b's token
// boundaries, with Spans b's tokens'. alts is the alternative of f each of its alternatives is. It is nil where no
// derivation of the root is b's.
func project(tab *grammar.Tables, f *Forest, l *lex.Lattice[lex.None], b Branch) (p *Forest, alts []int32) {
	pos := make([]int32, len(l.Nodes)) // each lattice node's boundary on b, -1 off it
	for i := range pos {
		pos[i] = -1
	}
	pos[0] = 0
	for k, e := range b.Edges {
		pos[l.Edges[e].To] = int32(k + 1)
	}
	const (
		onPath = 1 + iota
		yes
		no
	)
	// shortcut: a node found no while an ancestor is onPath stays no after the ancestor is found yes, exact only on an
	// acyclic forest, which perly.y's are (readings.go); memo per path if a cyclic forest is ever projected.
	state := make([]uint8, len(f.Nodes))
	var along func(n int32) bool
	alongAlt := func(nd Node, a Alt) bool {
		if a.Left == 0 && a.Right == 0 {
			return pos[nd.From] >= 0 // an empty rule's
		}
		return (a.Left == 0 || along(a.Left)) && (a.Right == 0 || along(a.Right))
	}
	along = func(n int32) bool {
		switch state[n] {
		case yes:
			return true
		case onPath, no:
			return false
		}
		nd, ok := f.Nodes[n], false
		switch k := pos[nd.From]; {
		case nd.Alt != 0:
			state[n] = onPath
			for x := nd.Alt; x != 0 && !ok; x = f.Alts[x].Next {
				ok = alongAlt(nd, f.Alts[x])
			}
		case nd.From == nd.To: // the slipper's zero-width ;
			ok = k >= 0
		case k >= 0 && int(k) < len(b.Edges): // a token's leaf: b's edge leaving its node, whose set admits it
			e := l.Edges[b.Edges[k]]
			ok = int(nd.To) == e.To && slices.Contains(tab.TerminalSets[e.Token.TerminalSet], int(nd.Sym))
		}
		state[n] = no
		if ok {
			state[n] = yes
		}
		return ok
	}
	if !along(f.Root) {
		return nil, nil
	}
	p = &Forest{Nodes: []Node{{}}, Alts: []Alt{{}}}
	alts = []int32{0}
	idx := make([]int32, len(f.Nodes))
	var copyNode func(n int32) int32
	copyNode = func(n int32) int32 {
		if idx[n] != 0 {
			return idx[n]
		}
		nd := f.Nodes[n]
		m := p.newNode(Node{Sym: nd.Sym, Rule: nd.Rule, Dot: nd.Dot, From: pos[nd.From], To: pos[nd.To]})
		idx[n] = m
		var kept []int32
		for x := nd.Alt; x != 0; x = f.Alts[x].Next {
			if alongAlt(nd, f.Alts[x]) {
				kept = append(kept, x)
			}
		}
		for _, x := range slices.Backward(kept) { // add puts each first, so f's order is kept
			a, left, right := f.Alts[x], int32(0), int32(0)
			if a.Left != 0 {
				left = copyNode(a.Left)
			}
			if a.Right != 0 {
				right = copyNode(a.Right)
			}
			p.add(m, Alt{Rule: a.Rule, Left: left, Right: right})
			alts = append(alts, x)
		}
		return m
	}
	p.Root = copyNode(f.Root)
	s := b.Stream
	p.Spans = make([]Span, len(s.Tokens))
	for k, t := range s.Tokens {
		p.Spans[k] = Span{int32(s.Raw[t.Index].Start), int32(s.Raw[t.Index].End)}
	}
	return p, alts
}

// reached is every alternative of f a derivation of its root reaches.
func reached(f *Forest) []bool {
	out, seen := make([]bool, len(f.Alts)), make([]bool, len(f.Nodes))
	var walk func(n int32)
	walk = func(n int32) {
		if n == 0 || seen[n] {
			return
		}
		seen[n] = true
		for x := f.Nodes[n].Alt; x != 0; x = f.Alts[x].Next {
			out[x] = true
			walk(f.Alts[x].Left)
			walk(f.Alts[x].Right)
		}
	}
	walk(f.Root)
	return out
}

// resolveBranches is resolve over f, the forest of l, a branching lattice whose branches are bs: each branch's
// projection is resolved as a linear forest is, under its own tokens, and f keeps the alternatives some branch's
// resolved derivations hold. It returns -1 where a branch keeps a derivation, else the furthest byte resolve refused
// a branch at; an error where no branch holds a derivation of the accepted forest at all, so bs misses its paths.
// shortcut: f's nodes after a rejoin are every branch's, so a reading one branch drops there stands on the
// derivations through a sibling that keeps it: readings added, never perl's dropped; split the nodes after a rejoin
// per branch if a branch point the fix-up keeps both sides of declares differently past it.
func resolveBranches(tab *grammar.Tables, f *Forest, l *lex.Lattice[lex.None], bs []Branch, src []byte, scope Scope) (int, error) {
	keep, at, live := make([]bool, len(f.Alts)), -1, false
	var refused []Gap // the refused branches' gaps, which a refusal of every branch keeps
	for _, b := range bs {
		p, alts := project(tab, f, l, b)
		if p == nil {
			continue // a branch the chart left no derivation
		}
		if a := resolve(tab, p, b.Stream, src, scope); a >= 0 {
			at = max(at, a)
			refused = append(refused, p.Gaps...)
			continue
		}
		live = true
		for _, g := range p.Gaps {
			if !slices.Contains(f.Gaps, g) {
				f.Gaps = append(f.Gaps, g)
			}
		}
		for x, ok := range reached(p) {
			if ok {
				keep[alts[x]] = true
			}
		}
	}
	if !live && at < 0 {
		return -1, errors.New("forest: no branch holds a derivation of the accepted lattice")
	}
	if !live {
		for _, g := range refused {
			if !slices.Contains(f.Gaps, g) {
				f.Gaps = append(f.Gaps, g)
			}
		}
		slices.SortFunc(f.Gaps, func(a, b Gap) int { return cmp.Or(a.Pos-b.Pos, strings.Compare(a.Name, b.Name)) })
		return at, nil
	}
	seen := make([]bool, len(f.Nodes))
	var unlink func(n int32)
	unlink = func(n int32) {
		if n == 0 || seen[n] {
			return
		}
		seen[n] = true
		var first, last int32
		for x := f.Nodes[n].Alt; x != 0; x = f.Alts[x].Next {
			if !keep[x] {
				continue
			}
			if first == 0 {
				first = x
			} else {
				f.Alts[last].Next = x
			}
			last = x
		}
		if first != 0 {
			f.Alts[last].Next = 0
			f.Nodes[n].Alt = first
		}
		for x := first; x != 0; x = f.Alts[x].Next {
			unlink(f.Alts[x].Left)
			unlink(f.Alts[x].Right)
		}
	}
	unlink(f.Root)
	return -1, nil
}

// branchRefusal is ChartRefusal over l, a branching lattice (narrowed where Narrow narrowed it) whose branches are
// bs: each branch is recognized with r as a linear lattice of its own and refused as ChartRefusal refuses a linear
// one, and the file is refused as the branch that died furthest in it is, the first of those that tie. A branch's
// internal error is the refusal at once; so is every branch accepting the lattice refused, since bs then misses a path.
func branchRefusal(tab *grammar.Tables, r *recognize.Recognizer, l *lex.Lattice[lex.None], bs []Branch, size int) Refusal {
	worst := Refusal{Byte: -1}
	for _, b := range bs {
		bl, narrowed := lex.Linear(b.Stream), false
		for k, e := range b.Edges {
			if set := l.Edges[e].Token.TerminalSet; set != bl.Edges[k].Token.TerminalSet {
				bl.Edges[k].Token.TerminalSet, narrowed = set, true
			}
		}
		c, err := recognize.Recognize(r, bl)
		if err != nil {
			return Refusal{Reason: err.Error()}
		}
		if c.Accepted() {
			continue
		}
		unmapped := -1
		if k := slices.IndexFunc(b.Stream.Tokens, func(t lex.Token) bool { return t.TerminalSet == 0 }); k >= 0 {
			unmapped = b.Stream.Raw[b.Stream.Tokens[k].Index].Start
		}
		ref := ChartRefusal(tab, r, c, b.Stream, bl, size, unmapped, narrowed)
		if !grammarRefusal(ref) {
			return ref
		}
		if ref.Byte > worst.Byte {
			worst = ref
		}
	}
	if worst.Byte < 0 {
		return Refusal{Reason: "forest: the lattice is refused but no branch is"}
	}
	return worst
}

// parseBranches is ParseWith over l, a branching lattice of src whose edges' tokens index raw and whose branches are
// bs: l narrowed (narrowLattice, on a copy of its edges) and recognized by r; refused as branchRefusal refuses it;
// else its forest, Spans and Joins by edge, resolved branch by branch (resolveBranches) and its readings counted.
func parseBranches(tab *grammar.Tables, r *recognize.Recognizer, l *lex.Lattice[lex.None], raw []lexer.Token, bs []Branch, src []byte, scope Scope) (*Forest, Refusal) {
	if err := r.Err(); err != nil {
		return nil, Refusal{Reason: err.Error()}
	}
	nl, _ := narrowLattice(tab, &lex.Lattice[lex.None]{Nodes: l.Nodes, Edges: slices.Clone(l.Edges)}, raw, src, scope)
	c, err := recognize.Recognize(r, nl)
	if err != nil {
		return nil, Refusal{Reason: err.Error()}
	}
	if !c.Accepted() {
		return nil, branchRefusal(tab, r, nl, bs, len(src))
	}
	f := Build(tab, c, nl)
	if f == nil {
		return nil, Refusal{Reason: "forest: a ; inserted at a fork, which Build refuses"}
	}
	f.Spans, f.Joins = make([]Span, len(nl.Edges)), make([][2]int32, len(nl.Edges))
	for k, e := range nl.Edges {
		f.Spans[k] = Span{int32(raw[e.Token.Index].Start), int32(raw[e.Token.Index].End)}
		f.Joins[k] = [2]int32{int32(e.From), int32(e.To)}
	}
	if at, err := resolveBranches(tab, f, nl, bs, src, scope); err != nil {
		return nil, Refusal{Reason: err.Error()}
	} else if at >= 0 {
		return nil, Refusal{Byte: at, Reason: "scope", Gaps: f.Gaps}
	}
	f.Readings = f.CountReadings(tab)
	return f, Refusal{}
}

// grammarRefusal is whether ref refuses at a byte of the file, as Mapped's reasons do, rather than reporting an error.
func grammarRefusal(ref Refusal) bool {
	switch ref.Reason {
	case "lex-unmapped", "grammar", "scope", "precedence":
		return true
	}
	return false
}
