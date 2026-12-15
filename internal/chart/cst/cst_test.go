// ABOUTME: Tests the CST: it reads through Node as the SPPF does, keeps exactly the readings chosen, one per node,
// ABOUTME: refuses two or a missing choice, makes a node kept with none unsettled and opaque, and outlives its forest.

package cst

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// ambiguous is a source some node of whose SPPF has two readings: perl leaves Foo::bar's braces to the grammar.
const ambiguous = "Foo::bar { a => 1 };"

// dump is everything a walk written against Node reads from n down, one line per node and one per reading.
func dump[N Node[N]](n N) string {
	var b strings.Builder
	var walk func(n N, depth int)
	walk = func(n N, depth int) {
		fmt.Fprintf(&b, "%*s%s %v %v %d\n", depth, "", n.Symbol(), n.Span(), n.ID(), n.Marks())
		for r := range n.Readings() {
			fmt.Fprintf(&b, "%*s| %s\n", depth, "", n.Rule(r))
			for i := range n.Children(r) {
				walk(n.Child(r, i), depth+1)
			}
		}
	}
	walk(n, 0)
	return b.String()
}

// all is every node a walk written against Node reaches from n, n first, a node reached twice listed twice.
func all[N Node[N]](n N) []N {
	out := []N{n}
	for r := range n.Readings() {
		for i := range n.Children(r) {
			out = append(out, all(n.Child(r, i))...)
		}
	}
	return out
}

// pick keeps, at every node of s with two or more readings, the reading choose gives.
func pick(s *SPPF, choose func(n SPPFNode) int) map[SPPFNode][]int {
	kept := map[SPPFNode][]int{}
	for _, n := range nodes(s) {
		if n.Readings() > 1 {
			kept[n] = []int{choose(n)}
		}
	}
	return kept
}

// firsts keeps each multi-reading node's first reading.
func firsts(s *SPPF) map[SPPFNode][]int { return pick(s, func(SPPFNode) int { return 0 }) }

// firstMulti is the first node, root first, with two or more readings: every node above it has one, so any choice
// reaches it.
func firstMulti(t *testing.T, s *SPPF) SPPFNode {
	t.Helper()
	for _, n := range nodes(s) {
		if n.Readings() > 1 {
			return n
		}
	}
	t.Fatal("no node has two readings")
	return SPPFNode{}
}

// build is the CST of s with kept, failing the test where it is refused.
func build(t *testing.T, s *SPPF, kept map[SPPFNode][]int) *CST {
	t.Helper()
	c, err := NewCST(s, kept)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// TestCSTSatisfiesNode: the CST and the SPPF both satisfy Node, and one walk written against Node reads either: over
// a source with one reading per node, the CST built with nothing kept reads exactly as its SPPF does.
func TestCSTSatisfiesNode(t *testing.T) {
	var _ Node[CSTNode] = CSTNode{}
	var _ Node[SPPFNode] = SPPFNode{}
	compared := 0
	for _, src := range sources {
		s := view(t, src)
		if slices.ContainsFunc(nodes(s), func(n SPPFNode) bool { return n.Readings() > 1 }) {
			continue
		}
		compared++
		want, got := dump(s.Root()), dump(build(t, s, nil).Root())
		if got != want {
			t.Errorf("%q: the CST reads\n%s\nits SPPF\n%s", src, got, want)
		}
	}
	if compared < 2 {
		t.Fatalf("only %d sources have one reading per node", compared)
	}
}

// TestCSTOutlivesForest: a CST answers every query as it did after its view and forest are released and collected.
func TestCSTOutlivesForest(t *testing.T) {
	released := make(chan struct{})
	c, want := func() (*CST, string) {
		s := view(t, sources[0])
		runtime.AddCleanup(s.f, func(ch chan struct{}) { close(ch) }, released)
		c := build(t, s, nil)
		return c, dump(c.Root())
	}()
	for i := 0; ; i++ {
		runtime.GC()
		select {
		case <-released:
		case <-time.After(10 * time.Millisecond):
			if i < 50 {
				continue
			}
			t.Fatal("the forest is never collected while its CST is live: the CST holds it")
		}
		break
	}
	if got := dump(c.Root()); got != want {
		t.Errorf("after its forest is released the CST reads\n%s\nnot\n%s", got, want)
	}
}

// TestCSTDoesNotAliasForest: a CST answers unchanged after every element of its forest's arrays is overwritten by
// another parse's, so it shares no memory with them.
func TestCSTDoesNotAliasForest(t *testing.T) {
	s := view(t, sources[0])
	c := build(t, s, nil)
	want := dump(c.Root())
	o := view(t, sources[4]).f
	for i := range s.f.Nodes {
		s.f.Nodes[i] = o.Nodes[i%len(o.Nodes)]
	}
	for i := range s.f.Alts {
		s.f.Alts[i] = o.Alts[i%len(o.Alts)]
	}
	for i := range s.f.Spans {
		s.f.Spans[i] = o.Spans[i%len(o.Spans)]
	}
	if got := dump(c.Root()); got != want {
		t.Errorf("after its forest's arrays are overwritten the CST reads\n%s\nnot\n%s", got, want)
	}
}

// TestCSTRefusesSpanlessForest: a forest with no token spans, as tpm.Read's and a toy's, is refused with an error,
// since a CST node keeps its span.
func TestCSTRefusesSpanlessForest(t *testing.T) {
	s := toyView(t, []string{"S ::= a"}, "a")
	if c, err := NewCST(s, nil); err == nil || c != nil {
		t.Errorf("a spanless forest built %v, %v", c, err)
	}
}

// TestCSTUnsettledNodeHasNoReading: a node kept with no reading has none in the CST and carries Unsettled, keeping
// its symbol, span and identity; no other node carries the mark.
func TestCSTUnsettledNodeHasNoReading(t *testing.T) {
	s := view(t, ambiguous)
	m, kept := firstMulti(t, s), firsts(s)
	kept[m] = []int{}
	found := 0
	for _, n := range all(build(t, s, kept).Root()) {
		if n.ID() != m.ID() {
			if n.Marks()&Unsettled != 0 {
				t.Errorf("%s %v carries Unsettled, kept with a reading", n.Symbol(), n.Span())
			}
			continue
		}
		found++
		if n.Readings() != 0 || n.Marks()&Unsettled == 0 || n.Symbol() != m.Symbol() || n.Span() != m.Span() {
			t.Errorf("unsettled %s %v has %d readings and marks %d, the SPPF's %s %v", n.Symbol(), n.Span(), n.Readings(), n.Marks(), m.Symbol(), m.Span())
		}
	}
	if found != 1 {
		t.Fatalf("the CST has %d nodes of %s's identity", found, m.Symbol())
	}
}

// TestCSTUnsettledNodeOpaque: an unsettled node exposes no reading and no children to a walk: one at the root is all
// a walk reaches, reading its reading 0 panics, and one inside hides every non-empty node beneath it.
func TestCSTUnsettledNodeOpaque(t *testing.T) {
	s := view(t, ambiguous)
	kept := firsts(s)
	kept[s.Root()] = []int{}
	root := build(t, s, kept).Root()
	if got := all(root); len(got) != 1 || root.Readings() != 0 {
		t.Errorf("an unsettled root has %d readings and a walk reaches %d nodes", root.Readings(), len(got))
	}
	for name, read := range map[string]func(){
		"Rule":     func() { root.Rule(0) },
		"Children": func() { root.Children(0) },
		"Child":    func() { root.Child(0, 0) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s(0) of an unsettled node does not panic", name)
				}
			}()
			read()
		}()
	}

	m, kept := firstMulti(t, s), firsts(s)
	kept[m] = []int{}
	under := map[ID]bool{}
	for _, n := range all(m)[1:] {
		if sp := n.Span(); sp.Start < sp.End {
			under[n.ID()] = true
		}
	}
	if len(under) == 0 {
		t.Fatalf("%s has no non-empty node beneath it", m.Symbol())
	}
	for _, n := range all(build(t, s, kept).Root()) {
		if under[n.ID()] {
			t.Errorf("a walk reaches %s %v, beneath unsettled %s", n.Symbol(), n.Span(), m.Symbol())
		}
	}
}
