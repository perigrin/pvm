// ABOUTME: Prefix: a refused chart's forest up to the token it died at, for the loader to read the statements before it.
// ABOUTME: It holds each symbol completed there and, above them, each way the constructs still open there nest.

package forest

import (
	"slices"

	"tamarou.com/pvm/internal/chart/grammar"
	"tamarou.com/pvm/internal/chart/lex"
	"tamarou.com/pvm/internal/chart/recognize"
)

// Prefix is the forest of what l, whose chart c by r is refused, holds before the token it dies at: every reading of the
// tokens up to there, a block or sub still open included. Those tokens are recognized again as if the file ended there,
// since the token it dies at is one that nothing it follows expects, and so may keep the statement just before it from
// completing (`no M; isa(1);`, where isa is an operator until the no is read). Where the file cannot end after a token
// (`for my $x`), it is left out too, and so on back to one it can end after, so the statements before it stand. The root
// and the nodes above an open construct are of no rule: each has an Alt for each way to stand there, whose Right is what
// the construct holds so far and whose Left is the construct it stands in. nil where Build is, or where r cannot
// recognize.
func Prefix(tab *grammar.Tables, r *recognize.Recognizer, c *recognize.Chart, l *lex.Lattice[lex.None]) *Forest {
	for {
		d := slices.Index(c.Sets, nil)
		if d < 0 {
			f := buildAt(tab, c, l, 0, true)
			if d = len(l.Nodes) - 1; f == nil || f.Nodes[f.Root].Alt != 0 || d == 0 {
				return f
			}
		}
		end := slices.IndexFunc(l.Edges, func(e lex.Edge) bool { return e.To >= d })
		l = &lex.Lattice[lex.None]{Nodes: l.Nodes[:d], Edges: l.Edges[:end]}
		var err error
		if c, err = recognize.Recognize(r, l); err != nil {
			return nil
		}
	}
}

// open is the node of what stands before node at where sym may begin, or, where sym is -1, of all that stands there: an
// Alt for each item of its set that awaits sym, itself or through a rule predicted there, and has begun; 0 where none
// has, which is the start of the file. A complete item awaits nothing, and what it completed is in the items it
// advanced. A nested call for a node still being made is 0 too, and its Alt is left out, since a construct opened inside
// itself over no token holds no statement more.
func (b *builder) open(at, sym int, made map[[2]int]int32) int32 {
	key := [2]int{at, sym}
	if n, ok := made[key]; ok {
		return n
	}
	made[key] = 0
	var alts []Alt
	awaited := map[int]bool{sym: true}
	for work := []int{sym}; len(work) > 0; {
		x := work[0]
		work = work[1:]
		for _, it := range b.c.Sets[at].Items() {
			b.stop.Step(1)
			for _, i := range b.tab.States[it.State].Items {
				item := b.tab.Items[i]
				rule := b.tab.Rules[item.Rule]
				if item.Dot == len(rule.RHS) || x >= 0 && rule.RHS[item.Dot] != x {
					continue
				}
				from := at - it.Dist
				if item.Dot == 0 {
					if x >= 0 && !awaited[rule.LHS] {
						awaited[rule.LHS] = true
						work = append(work, rule.LHS)
					}
					continue
				}
				right := int32(0)
				if item.Dot == 1 {
					right = b.child(rule.RHS[0], from, at)
				} else {
					right = b.prefix(item.Rule, item.Dot, from, at)
				}
				left := b.open(from, rule.LHS, made)
				if right != 0 && (left != 0 || from == 0) {
					alts = append(alts, Alt{Rule: -1, Left: left, Right: right})
				}
			}
		}
	}
	if len(alts) == 0 && sym >= 0 {
		return 0
	}
	n := b.newNode(Node{Sym: -1, Rule: -1, To: int32(at)})
	for _, a := range alts {
		b.add(n, a)
	}
	made[key] = n
	return n
}
