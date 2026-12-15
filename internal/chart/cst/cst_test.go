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

// TestCSTFromChoices: a CST built from a choice per multi-reading SPPF node has, at each node, exactly the reading
// chosen there, and at a one-reading node its one reading, with the same symbol, span, identity and children; two
// different choices build two different CSTs.
func TestCSTFromChoices(t *testing.T) {
	s := view(t, ambiguous)
	var dumps []string
	for _, choose := range []func(SPPFNode) int{
		func(SPPFNode) int { return 0 },
		func(n SPPFNode) int { return n.Readings() - 1 },
	} {
		kept := pick(s, choose)
		c := build(t, s, kept)
		var same func(n SPPFNode, m CSTNode)
		same = func(n SPPFNode, m CSTNode) {
			if m.Symbol() != n.Symbol() || m.Span() != n.Span() || m.ID() != n.ID() || m.Marks() != n.Marks() {
				t.Fatalf("CST node %s %v %v %d is SPPF node %s %v %v %d", m.Symbol(), m.Span(), m.ID(), m.Marks(), n.Symbol(), n.Span(), n.ID(), n.Marks())
			}
			if n.Readings() == 0 {
				if m.Readings() != 0 {
					t.Fatalf("leaf %s has %d readings in the CST", n.Symbol(), m.Readings())
				}
				return
			}
			r := 0
			if n.Readings() > 1 {
				r = kept[n][0]
			}
			if m.Readings() != 1 || m.Rule(0) != n.Rule(r) || m.Children(0) != n.Children(r) {
				t.Fatalf("%s's CST reading is not its kept %q", n.Symbol(), n.Rule(r))
			}
			for i := range n.Children(r) {
				same(n.Child(r, i), m.Child(0, i))
			}
		}
		same(s.Root(), c.Root())
		dumps = append(dumps, dump(c.Root()))
	}
	if dumps[0] == dumps[1] {
		t.Errorf("keeping each node's first reading and its last build one CST:\n%s", dumps[0])
	}
}

// TestCSTRejectsTwoReadings: keeping two readings at a node is refused with an error, never a pick; keeping one of
// them builds.
func TestCSTRejectsTwoReadings(t *testing.T) {
	s := view(t, ambiguous)
	m, kept := firstMulti(t, s), firsts(s)
	build(t, s, kept)
	kept[m] = []int{0, 1}
	if c, err := NewCST(s, kept); err == nil || c != nil {
		t.Errorf("keeping two readings of %s built %v, %v", m.Symbol(), c, err)
	}
}

// TestCSTFromChoicesMissingChoiceErrors: a multi-reading node the choices do not name is an error, never a silent
// pick of its first reading; with it named, the same choices build.
func TestCSTFromChoicesMissingChoiceErrors(t *testing.T) {
	s := view(t, ambiguous)
	m, kept := firstMulti(t, s), firsts(s)
	build(t, s, kept)
	delete(kept, m)
	if c, err := NewCST(s, kept); err == nil || c != nil {
		t.Errorf("no choice at %s, of %d readings, built %v, %v", m.Symbol(), m.Readings(), c, err)
	}
	if c, err := NewCST(s, nil); err == nil || c != nil {
		t.Errorf("no choices at all over an ambiguous source built %v, %v", c, err)
	}
}

// TestCSTFromChoicesInvalidReadingErrors: a choice naming a reading the node does not have, past its last, before its
// first, or at a terminal's leaf, is an error, not a panic.
func TestCSTFromChoicesInvalidReadingErrors(t *testing.T) {
	s := view(t, ambiguous)
	m := firstMulti(t, s)
	var leaf SPPFNode
	for _, n := range nodes(s) {
		if n.Readings() == 0 {
			leaf = n
			break
		}
	}
	for name, change := range map[string]func(map[SPPFNode][]int){
		"past the last":         func(k map[SPPFNode][]int) { k[m] = []int{m.Readings()} },
		"negative":              func(k map[SPPFNode][]int) { k[m] = []int{-1} },
		"at a leaf":             func(k map[SPPFNode][]int) { k[leaf] = []int{0} },
		"a leaf kept with none": func(k map[SPPFNode][]int) { k[leaf] = []int{} },
	} {
		kept := firsts(s)
		change(kept)
		if c, err := NewCST(s, kept); err == nil || c != nil {
			t.Errorf("%s: built %v, %v", name, c, err)
		}
	}
}

// TestCSTNoAllocPerRead: reading every node, reading and child of a CST, through Node, allocates nothing.
func TestCSTNoAllocPerRead(t *testing.T) {
	for _, src := range []string{ambiguous, sources[0], sources[3]} {
		s := view(t, src)
		ns := all(build(t, s, firsts(s)).Root())
		sum := 0
		if allocs := testing.AllocsPerRun(20, func() {
			for _, n := range ns {
				sum += read(n)
			}
		}); allocs != 0 {
			t.Errorf("%q: reading its CST's %d nodes allocates %v times a run, want 0", src, len(ns), allocs)
		}
		if sum == 0 {
			t.Errorf("%q: the reads summed to 0", src)
		}
	}
}

// TestCSTSharedNodeIsOneNode: an SPPF node two parents reach, as sub { 1 }'s empty node is, is one CST node, so no
// two CST nodes share an identity.
func TestCSTSharedNodeIsOneNode(t *testing.T) {
	s := view(t, "sub { 1 };")
	byID, shared := map[ID]CSTNode{}, 0
	for _, n := range all(build(t, s, firsts(s)).Root()) {
		m, seen := byID[n.ID()]
		switch {
		case !seen:
			byID[n.ID()] = n
		case m == n:
			shared++
		default:
			t.Errorf("two CST nodes share %s %v's identity %v", n.Symbol(), n.Span(), n.ID())
		}
	}
	if shared == 0 {
		t.Fatal("a walk reaches no CST node twice, so none was shared")
	}
}

// TestCSTKeptCycleErrors: kept readings that lead back to a node being built are an error, not a stack overflow:
// S ::= T | and T ::= S | over no input, kept S ::= T and T ::= S, cycle through S and T. Kept as empties, they build.
func TestCSTKeptCycleErrors(t *testing.T) {
	s := toyView(t, []string{"S ::= T", "S ::= ", "T ::= S", "T ::= "})
	reading := func(n SPPFNode, rule string) int {
		for r := range n.Readings() {
			if n.Rule(r) == rule {
				return r
			}
		}
		t.Fatalf("%s has no reading %q", n.Symbol(), rule)
		return 0
	}
	root := s.Root()
	toT := reading(root, "S ::= T")
	tn := root.Child(toT, 0)
	if c, err := NewCST(s, map[SPPFNode][]int{root: {toT}, tn: {reading(tn, "T ::= ")}}); err != nil || c == nil {
		t.Fatalf("an acyclic choice is refused: %v", err)
	}
	if c, err := NewCST(s, map[SPPFNode][]int{root: {toT}, tn: {reading(tn, "T ::= S")}}); err == nil || c != nil {
		t.Errorf("kept readings cycling through S and T built %v, %v", c, err)
	}
}
